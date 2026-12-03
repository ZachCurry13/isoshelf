// Command record checks every entry of the built-in catalog against the live
// sites, the same way "isoshelf check" does, reports the ones that fail, and
// saves each response it reads for the tests to replay:
//
//	go run ./internal/remote/remotetest/record
//
// It is the only part of isoshelf's tests that goes online, and it only runs
// when started by hand. It replaces the whole recorded folder, so responses
// no entry needs any more disappear; if a run goes wrong, restore the folder
// with git. Responses are trimmed to what isoshelf reads, to keep the
// repository small.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/remote"
	"github.com/ZachCurry13/isoshelf/internal/resolve"
	"github.com/ZachCurry13/isoshelf/internal/source"
)

var sizes = flag.Bool("sizes", false, "also measure how big each image is, for the catalog's size hints")

func main() {
	flag.Parse()
	measured := map[string]int64{}
	out := filepath.Join("internal", "remote", "remotetest", "recorded")
	if _, err := os.Stat(out); err != nil {
		fmt.Fprintln(os.Stderr, "run this from the repository root:", err)
		os.Exit(1)
	}
	cat, err := catalog.Default()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.RemoveAll(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	client := remote.New("recorder")
	client.HTTP = &http.Client{Timeout: time.Minute, Transport: &recorder{base: http.DefaultTransport, dir: out}}
	client.GitHubToken = os.Getenv("GITHUB_TOKEN")
	ctx := context.Background()

	failed := 0
	for i := range cat.Entries {
		e := &cat.Entries[i]
		if e.Source.Type == catalog.SourceManual {
			continue
		}
		rel, err := source.Latest(ctx, client, e)
		file := ""
		var art *resolve.Artifact
		if err == nil {
			art, err = resolve.Resolve(ctx, client, e, rel)
			switch {
			case errors.Is(err, resolve.ErrNoArtifact):
				err, file = nil, "(check-only)"
			case err == nil:
				file = art.Filename
			}
		}
		if err != nil {
			failed++
			fmt.Printf("FAIL  %-28s %v\n", e.ID, err)
			continue
		}
		// A checksum file can list an image the server doesn't hand out: Kali
		// lists its live images but only offers them as torrents. So the image
		// itself has to answer too.
		if art != nil {
			size, err := measure(ctx, art)
			if err != nil {
				failed++
				fmt.Printf("FAIL  %-28s %s: %v\n", e.ID, art.Filename, err)
				continue
			}
			if *sizes && size > 0 {
				measured[e.ID] = size
			}
		}
		fmt.Printf("ok    %-28s %-12s %s\n", e.ID, rel.Version, file)
	}
	if len(measured) > 0 {
		fmt.Printf("\nSizes, for the size = lines in the catalog:\n")
		for _, id := range slices.Sorted(maps.Keys(measured)) {
			fmt.Printf("size  %-28s %d\n", id, measured[id])
		}
	}
	if failed > 0 {
		fmt.Printf("\n%d entries failed.\n", failed)
		os.Exit(1)
	}
}

// measure checks that an image is there and asks how big it is, without
// downloading it. The catalog keeps the size as a hint, so the page can say
// "about 4.7 GB" and warn when a download wouldn't fit. GitHub already says,
// so nothing is asked of it. A size of 0 with no error means the server
// didn't say.
func measure(ctx context.Context, art *resolve.Artifact) (int64, error) {
	if art.Size > 0 {
		return art.Size, nil
	}
	if len(art.URLs) == 0 {
		return 0, nil
	}
	client := &http.Client{Timeout: time.Minute}
	url := art.URLs[0]

	size, headErr := contentLength(ctx, client, http.MethodHead, url, "")
	if size > 0 {
		return size, nil
	}
	// Some servers refuse HEAD. Asking for the first byte gets the length in
	// a Content-Range header instead, and downloads nothing worth mentioning.
	size, err := contentLength(ctx, client, http.MethodGet, url, "bytes=0-0")
	if err != nil && headErr != nil {
		return 0, fmt.Errorf("the image itself isn't there: %w", err)
	}
	return size, nil
}

func contentLength(ctx context.Context, client *http.Client, method, url, rang string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "isoshelf-recorder")
	if rang != "" {
		req.Header.Set("Range", rang)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return 0, fmt.Errorf("%s answered %s", url, resp.Status)
	}
	if resp.StatusCode == http.StatusPartialContent {
		// "bytes 0-0/4556128256"
		if _, total, ok := strings.Cut(resp.Header.Get("Content-Range"), "/"); ok {
			size, err := strconv.ParseInt(strings.TrimSpace(total), 10, 64)
			if err == nil {
				return size, nil
			}
		}
		return 0, nil
	}
	return max(resp.ContentLength, 0), nil
}
