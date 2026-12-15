package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
)

const torrentCatalog = `schema = 1
[[entry]]
id = "ex"
name = "Example OS"
arch = "x86_64"
match = 'example-(?P<version>\d+)\.iso'
samples = ["example-1.iso"]
page = "https://example.org/"
[entry.source]
type = "static"
version = "2"
[entry.artifact]
base = "https://example.org/isos/"
file = 'example-\d+\.iso'
manifest = "SHA256SUMS"
torrent = "{file}.torrent"
`

// qb is a stand-in qBittorrent: it signs in, takes a torrent, lists it as
// finished (pointing at a file on disk), and records what it was told to do.
type qb struct {
	mu      sync.Mutex
	file    string
	tags    string
	added   string
	removed string
}

func (q *qb) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q.mu.Lock()
	defer q.mu.Unlock()
	r.ParseForm()
	switch r.URL.Path {
	case "/api/v2/auth/login":
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "x", Path: "/"})
		w.Write([]byte("Ok."))
	case "/api/v2/torrents/add":
		q.added, q.tags = r.Form.Get("urls"), r.Form.Get("tags")
		w.Write([]byte("Ok."))
	case "/api/v2/torrents/info":
		json.NewEncoder(w).Encode([]map[string]any{{
			"hash": strings.Repeat("c", 40), "name": "example-2.iso", "progress": 1, "state": "stalledUP",
			"content_path": q.file, "size": 10, "tags": q.tags,
		}})
	case "/api/v2/torrents/addTags":
		q.tags += "," + r.Form.Get("tags")
		w.Write([]byte("Ok."))
	case "/api/v2/torrents/delete":
		q.removed = r.Form.Get("hashes") + " files=" + r.Form.Get("deleteFiles")
		w.Write([]byte("Ok."))
	}
}

func (q *qb) state() (tags, removed string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.tags, q.removed
}

type site map[string]string

func (s site) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := s[r.URL.Host+r.URL.Path]
	if !ok {
		return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}, Request: r}, nil
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func TestATorrentIsSentCopiedInCheckedAndOnlyThenRemoved(t *testing.T) {
	good := "the real image"
	sum := sha256.Sum256([]byte(good))
	for _, tc := range []struct {
		name, content, mode   string
		wantRemoved, wantDone bool
	}{
		{"a matching file in move mode", good, "move", true, true},
		{"a matching file in seed mode", good, "seed", false, true},
		{"a wrong file never removes anything", "someone else's bytes", "move", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &qb{file: filepath.Join(t.TempDir(), "example-2.iso")}
			os.WriteFile(q.file, []byte(tc.content), 0o644)
			srv := httptest.NewServer(q)
			defer srv.Close()
			cat, err := catalog.Load(fstest.MapFS{"c.toml": {Data: []byte(torrentCatalog)}}, "c.toml")
			if err != nil {
				t.Fatal(err)
			}
			folder := t.TempDir()
			s := New(Config{
				Dirs: testDirs(t), Catalog: cat, Version: "dev", Token: testToken, Target: folder,
				HTTP: &http.Client{Transport: site{"example.org/isos/SHA256SUMS": hex.EncodeToString(sum[:]) + "  example-2.iso\n"}},
			})
			request(t, s, http.MethodPost, "/api/scan", nil)
			waitIdle(t, s)

			if rec := request(t, s, http.MethodPost, "/api/torrent/send", map[string]string{"entry": "ex"}); rec.Code != http.StatusConflict {
				t.Fatalf("sending before setting qBittorrent up: %d", rec.Code)
			}
			if rec := request(t, s, http.MethodPost, "/api/torrent/config", map[string]string{"address": "ftp://nope"}); rec.Code != http.StatusBadRequest {
				t.Errorf("a bad address was saved: %d", rec.Code)
			}
			if rec := request(t, s, http.MethodPost, "/api/torrent/config", map[string]string{"address": srv.URL, "user": "me", "password": "pw", "mode": tc.mode}); rec.Code != http.StatusOK {
				t.Fatalf("config: %d %s", rec.Code, rec.Body)
			}
			if strings.Contains(request(t, s, http.MethodGet, "/api/state", nil).Body.String(), "pw") {
				t.Error("the saved password was sent back to the page")
			}

			rec := request(t, s, http.MethodPost, "/api/torrent/send", map[string]string{"entry": "ex"})
			if rec.Code != http.StatusAccepted {
				t.Fatalf("send: %d %s", rec.Code, rec.Body)
			}
			q.mu.Lock()
			added, tags := q.added, q.tags
			q.mu.Unlock()
			if added != "https://example.org/isos/example-2.iso.torrent" || !strings.Contains(tags, "isoshelf-id:ex") || !strings.Contains(tags, "isoshelf-f:") {
				t.Fatalf("added %q with tags %q", added, tags)
			}

			s.pullTorrents(context.Background())
			// Not just the tag: the copy and the scan after it still write into the
			// folder, which Windows then refuses to clean up.
			waitIdle(t, s)
			tags, removed := q.state()
			if got := strings.Contains(tags, "isoshelf-done"); got != tc.wantDone {
				t.Errorf("done = %v, tags %q", got, tags)
			}
			if got := removed != ""; got != tc.wantRemoved {
				t.Errorf("removed = %q, want removed %v", removed, tc.wantRemoved)
			}
			if tc.wantRemoved && removed != strings.Repeat("c", 40)+" files=true" {
				t.Errorf("removed %q", removed)
			}
			_, placed := os.Stat(filepath.Join(folder, "example-2.iso"))
			if (placed == nil) != tc.wantDone {
				t.Errorf("placed in the folder = %v, want %v", placed == nil, tc.wantDone)
			}
			if _, err := os.Stat(q.file); err != nil {
				t.Error("the source file was removed by isoshelf itself")
			}
		})
	}
}

func TestAddingUsesTheTorrentOnlyWhenSettingsSaysSo(t *testing.T) {
	q := &qb{}
	srv := httptest.NewServer(q)
	defer srv.Close()
	cat, err := catalog.Load(fstest.MapFS{"c.toml": {Data: []byte(torrentCatalog)}}, "c.toml")
	if err != nil {
		t.Fatal(err)
	}
	s := New(Config{
		Dirs: testDirs(t), Catalog: cat, Version: "dev", Token: testToken, Target: t.TempDir(),
		HTTP: &http.Client{Transport: site{"example.org/isos/SHA256SUMS": strings.Repeat("a", 64) + "  example-2.iso\n"}},
	})
	request(t, s, http.MethodPost, "/api/scan", nil)
	waitIdle(t, s)
	add := map[string]string{"entry": "ex", "removal": "keep"}
	config := map[string]string{"address": srv.URL}

	request(t, s, http.MethodPost, "/api/torrent/config", config)
	request(t, s, http.MethodPost, "/api/update", add)
	waitIdle(t, s)
	if tags, _ := q.state(); tags != "" {
		t.Fatalf("sent a torrent without being asked: %q", tags)
	}

	config["use"] = "always"
	request(t, s, http.MethodPost, "/api/torrent/config", config)
	rec := request(t, s, http.MethodPost, "/api/update", add)
	if tags, _ := q.state(); rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), "example-2.iso") || !strings.Contains(tags, "isoshelf-r:keep") {
		t.Fatalf("add: %d %s, tags %q", rec.Code, rec.Body, tags)
	}
}
