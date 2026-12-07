package web

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

	s := newServer(t, testDirs(t), sampleDrive(t))
	s.cfg.Now = func() time.Time { return time.Date(2026, 12, 7, 12, 0, 0, 0, time.Local) }
	request(t, s, http.MethodPost, "/api/settings", map[string]any{"notice_url": hook.URL, "auto_update_window": "1-6"})
	s.autoUpdateIfDue() // noon: outside 1-6
	s.mu.Lock()
	started := s.scanning != nil
	s.mu.Unlock()
	if started {
		t.Fatal("the schedule ran outside its hours")
	}

	s.cfg.Now = func() time.Time { return time.Date(2026, 12, 7, 3, 0, 0, 0, time.Local) }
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
