package web

import (
	"bytes"
	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/remote/remotetest"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFilesThatOnlyNeedRenamingAreRenamedOnlyWhenSwitchedOn(t *testing.T) {
	for _, on := range []bool{false, true} {
		dir := t.TempDir()
		image := bytes.Repeat([]byte("disk image "), 50000)
		image[510], image[511] = 0x55, 0xaa
		os.WriteFile(filepath.Join(dir, "FydeOS_for_PC_iris_v22.0-SP1-io.bin"), image, 0o644)
		s := newServer(t, testDirs(t), dir)
		if on {
			request(t, s, http.MethodPost, "/api/settings", map[string]bool{"auto_rename": true})
		}
		// Only a Ventoy drive flags a .bin as one the boot menu won't list.
		request(t, s, http.MethodPost, "/api/target", map[string]string{"path": dir, "profile": "ventoy"})
		waitIdle(t, s)
		request(t, s, http.MethodPost, "/api/scan", nil)
		waitIdle(t, s)
		_, err := os.Stat(filepath.Join(dir, "FydeOS_for_PC_iris_v22.0-SP1-io.img"))
		if (err == nil) != on {
			t.Errorf("auto_rename %v: renamed = %v", on, err == nil)
		}
	}
}

func TestTheScheduleWaitsForItsHoursAndNotifiesWithoutUpdating(t *testing.T) {
	got := make(chan string, 4)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- string(b)
	}))
	defer hook.Close()

	// A clock the test can move while the server's own goroutines read it.
	var hour atomic.Int32
	hour.Store(12)
	cat, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	s := New(Config{
		Dirs: testDirs(t), Catalog: cat, HTTP: &http.Client{Transport: remotetest.Recorded()},
		Version: "dev", Token: testToken, Target: sampleDrive(t),
		Now: func() time.Time { return time.Date(2026, 12, 7, int(hour.Load()), 0, 0, 0, time.Local) },
	})
	request(t, s, http.MethodPost, "/api/settings", map[string]any{"notice_url": hook.URL, "auto_update_window": "1-6"})
	s.autoUpdateIfDue() // noon: outside 1-6
	s.mu.Lock()
	started := s.scanning != nil
	s.mu.Unlock()
	if started {
		t.Fatal("the schedule ran outside its hours")
	}

	hour.Store(3)
	s.autoUpdateIfDue()
	waitIdle(t, s)
	select {
	case msg := <-got:
		if !strings.Contains(msg, "updates are available") || strings.Contains(msg, os.TempDir()) {
			t.Errorf("notice = %q", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no notice arrived")
	}
	s.mu.Lock()
	queued := len(s.queue) + len(s.running)
	s.mu.Unlock()
	if queued != 0 {
		t.Errorf("a notice-only run downloaded %d images", queued)
	}
}
