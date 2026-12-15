package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/fetch"
)

func TestASlowDownloadMovesToTheTorrentOnlyOnceQBittorrentHasIt(t *testing.T) {
	q := &qb{}
	up := httptest.NewServer(q)
	defer up.Close()
	down := httptest.NewServer(http.NotFoundHandler())
	defer down.Close()
	cat, err := catalog.Load(fstest.MapFS{"c.toml": {Data: []byte(torrentCatalog)}}, "c.toml")
	if err != nil {
		t.Fatal(err)
	}
	const fast, slow = 10_000_000, 100_000 // bytes a second; 25 Mbit/s is 3,125,000
	for _, tc := range []struct {
		name, qbit string
		speed      float64
		limit      int64 // our own speed limit, bytes a second
		done       int64
		moves      bool
	}{
		{name: "slow for a minute", qbit: up.URL, speed: slow, moves: true},
		{name: "fast enough", qbit: up.URL, speed: fast},
		{name: "slow because of our own limit", qbit: up.URL, speed: slow, limit: slow},
		{name: "nearly done", qbit: up.URL, speed: slow, done: 999_000_000},
		{name: "qBittorrent can't take it", qbit: down.URL, speed: slow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var clock atomic.Int64
			clock.Store(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano())
			s := New(Config{
				Dirs: testDirs(t), Catalog: cat, Version: "dev", Token: testToken, Target: t.TempDir(),
				Now:  func() time.Time { return time.Unix(0, clock.Load()) },
				HTTP: &http.Client{Transport: site{"example.org/isos/SHA256SUMS": strings.Repeat("a", 64) + "  example-2.iso\n"}},
			})
			request(t, s, http.MethodPost, "/api/scan", nil)
			waitIdle(t, s)
			downloads := useFakeDownloads(s)
			q.mu.Lock()
			q.tags = ""
			q.mu.Unlock()
			request(t, s, http.MethodPost, "/api/torrent/config", map[string]string{"address": tc.qbit, "use": "slow"})
			request(t, s, http.MethodPost, "/api/update", map[string]string{"entry": "ex", "removal": "keep"})
			s.limiter.SetRate(tc.limit)

			look := func(after time.Duration) {
				clock.Add(int64(after))
				s.mu.Lock()
				defer s.mu.Unlock()
				if len(s.running) == 0 {
					return
				}
				r := s.running[0]
				r.from, r.speed = "the internet", tc.speed
				s.watchSlowLocked(r, fetch.Progress{Stage: fetch.Downloading, Done: tc.done, Total: 1_000_000_000})
			}
			look(settleFor)
			look(slowFor / 2)
			if tags, _ := q.state(); tags != "" {
				t.Fatalf("moved before a full minute: %q", tags)
			}
			look(slowFor)

			if tc.moves {
				st := waitDownloads(t, s, func(st stateJSON) bool { return len(st.Downloads.Finished) == 1 })
				tags, _ := q.state()
				if got := st.Downloads.Finished[0]; got.Outcome != "moved" || !strings.Contains(got.Message, "25 Mbit/s") || !strings.Contains(tags, "isoshelf-r:keep") {
					t.Errorf("outcome %q %q, tags %q", got.Outcome, got.Message, tags)
				}
				return
			}
			// Long enough for a refused hand-off to come back.
			time.Sleep(200 * time.Millisecond)
			st := decode[stateJSON](t, request(t, s, http.MethodGet, "/api/state", nil))
			if tags, _ := q.state(); tags != "" || len(st.Downloads.Running) != 1 {
				t.Errorf("the direct download should carry on: %d running, tags %q", len(st.Downloads.Running), tags)
			}
			downloads.end("ex", nil)
			waitIdle(t, s)
		})
	}
}
