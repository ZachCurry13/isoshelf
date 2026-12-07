package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/verify"
)

// A torrent client's finished file is placed like a download, checked against
// the checksum the project publishes: a good copy goes in, one that doesn't
// match is refused, and so is one that isn't the file the catalog expects.
func TestRunPlacesAFinishedLocalFileOnlyIfTheProjectsChecksumMatches(t *testing.T) {
	finished := func(name, content string) string {
		p := filepath.Join(t.TempDir(), name)
		os.WriteFile(p, []byte(content), 0o644)
		return p
	}
	run := func(local string) (string, error) {
		dir, st := target(t)
		rc, fc := clients(t, site(t, newImageSHA256()))
		_, err := Run(context.Background(), Options{
			Target: dir, Entry: testEntry(t), Client: rc, Fetcher: fc, State: st,
			Old: []string{"example-1.iso"}, Removal: MoveAside, Now: func() time.Time { return now },
			Local: local, LocalFrom: "https://example.org/example-2.iso.torrent",
		})
		return dir, err
	}

	dir, err := run(finished("example-2.iso", newImage))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "example-2.iso")); string(got) != newImage {
		t.Error("the finished file wasn't placed")
	}

	dir, err = run(finished("example-2.iso", "someone else's bytes"))
	var mismatch *verify.Mismatch
	if !errors.As(err, &mismatch) {
		t.Fatalf("a wrong file gave %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "example-1.iso")); err != nil {
		t.Error("the old file was touched by a refused copy")
	}

	if _, err := run(finished("example-9.iso", newImage)); !errors.Is(err, ErrLocalName) {
		t.Errorf("a file with the wrong name gave %v", err)
	}
}
