package qbit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fake is a stand-in qBittorrent: it wants a sign-in, remembers what it was
// asked, and lists one finished torrent.
type fake struct {
	mu      sync.Mutex
	calls   []string
	expire  bool // answer 403 once, as a session that timed out does
	signins int
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r.ParseForm()
	if r.Header.Get("Referer") == "" {
		http.Error(w, "no referer", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/api/v2/auth/login" {
		f.signins++
		if r.Form.Get("username") == "me" && r.Form.Get("password") == "secret" {
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "x", Path: "/"})
			w.Write([]byte("Ok."))
			return
		}
		w.Write([]byte("Fails."))
		return
	}
	if _, err := r.Cookie("SID"); err != nil || f.expire {
		f.expire = false
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	f.calls = append(f.calls, r.Method+" "+r.URL.Path+" "+r.Form.Encode())
	switch r.URL.Path {
	case "/api/v2/app/webapiVersion":
		w.Write([]byte("2.9.3"))
	case "/api/v2/torrents/add":
		w.Write([]byte("Ok."))
	case "/api/v2/torrents/info":
		w.Write([]byte(`[{"hash":"` + strings.Repeat("a", 40) + `","name":"x.iso","progress":1,"state":"stalledUP","content_path":"/dl/x.iso","size":5,"tags":"isoshelf, isoshelf-id:x"}]`))
	default:
		w.Write([]byte("Ok."))
	}
}

func TestClientSignsInAddsListsAndRemoves(t *testing.T) {
	f := &fake{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	ctx := context.Background()

	if _, err := New("ftp://x", "me", "secret"); err == nil {
		t.Error("a non-http address was accepted")
	}
	bad, _ := New(srv.URL, "me", "wrong")
	if _, err := bad.Version(ctx); err == nil || strings.Contains(err.Error(), "wrong") {
		t.Errorf("a wrong password: %v", err)
	}

	c, _ := New(srv.URL, "me", "secret")
	if v, err := c.Version(ctx); err != nil || v != "2.9.3" {
		t.Fatalf("version %q, %v", v, err)
	}
	if err := c.Add(ctx, "https://example.org/x.torrent", "isoshelf", "isoshelf-id:x"); err != nil {
		t.Fatal(err)
	}
	list, err := c.Tagged(ctx, "isoshelf")
	if err != nil || len(list) != 1 || !list[0].Done() || !list[0].HasTag("isoshelf-id:x") || list[0].HasTag("iso") {
		t.Fatalf("list %+v, %v", list, err)
	}

	// A session that timed out is signed in again, once, without the caller knowing.
	f.expire = true
	if _, err := c.Tagged(ctx, "isoshelf"); err != nil || f.signins < 3 {
		t.Errorf("after a timeout: %v, sign-ins %d", err, f.signins)
	}

	for _, bad := range []string{"all", "", strings.Repeat("a", 40) + "|" + strings.Repeat("b", 40), "../x"} {
		if c.Remove(ctx, bad, true) == nil || c.AddTag(ctx, bad, "t") == nil {
			t.Errorf("hash %q was sent", bad)
		}
	}
	if err := c.Remove(ctx, strings.Repeat("a", 40), true); err != nil {
		t.Fatal(err)
	}
	last := f.calls[len(f.calls)-1]
	if !strings.Contains(last, "torrents/delete") || !strings.Contains(last, "deleteFiles=true") {
		t.Errorf("last call %q", last)
	}
}

func TestDoneNeedsEveryPieceAndNotStillWorking(t *testing.T) {
	for state, want := range map[string]bool{"uploading": true, "stalledUP": true, "pausedUP": true, "downloading": false, "checkingUP": false, "error": false} {
		if got := (Torrent{Progress: 1, State: state}).Done(); got != want {
			t.Errorf("%s: %v", state, got)
		}
	}
	if (Torrent{Progress: 0.99, State: "stalledUP"}).Done() {
		t.Error("99% counted as done")
	}
}

// qBittorrent 5.2 changed its answers: a good sign-in is 204 with a cookie
// under another name, a bad one 401, and an add says what it added.
func TestQBittorrent52(t *testing.T) {
	answer, status := `{"success_count":1,"pending_count":0}`, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		switch r.URL.Path {
		case "/api/v2/auth/login":
			if r.Form.Get("password") != "secret" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "QBT_SID_8080", Value: "x", Path: "/"})
			w.WriteHeader(http.StatusNoContent)
		default:
			if _, err := r.Cookie("QBT_SID_8080"); err != nil {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.URL.Path == "/api/v2/torrents/add" {
				w.WriteHeader(status)
				w.Write([]byte(answer))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	c, _ := New(srv.URL, "me", "secret")
	if err := c.Add(ctx, "https://example.org/x.torrent", "t"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := c.AddTag(ctx, strings.Repeat("a", 40), "t"); err != nil {
		t.Errorf("a 204 answer was an error: %v", err)
	}
	answer, status = `{"success_count":0,"pending_count":1}`, http.StatusAccepted
	if err := c.Add(ctx, "magnet:x", "t"); err != nil {
		t.Errorf("still looking up: %v", err)
	}
	answer, status = "", http.StatusConflict
	if err := c.Add(ctx, "magnet:x", "t"); err == nil || !strings.Contains(err.Error(), "didn't accept that torrent") {
		t.Errorf("nothing added: %v", err)
	}
	bad, _ := New(srv.URL, "me", "wrong")
	if _, err := bad.Version(ctx); err == nil || !strings.Contains(err.Error(), "username and password") {
		t.Errorf("wrong password: %v", err)
	}
}
