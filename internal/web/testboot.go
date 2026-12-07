package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ZachCurry13/isoshelf/internal/testboot"
)

// Test boot: try an image in QEMU before it goes on a USB stick. The window
// opens on the computer isoshelf runs on, so it is only offered when the page
// is open on that computer: when isoshelf answers to a network, whoever
// clicked is not looking at that screen.

// findQEMU is where QEMU is looked for. Tests replace it.
var findQEMU = testboot.Find

type testBootJSON struct {
	// Available is true when QEMU is installed and this page can start it.
	Available bool `json:"available"`
	// Why says what is missing, when it isn't available.
	Why string `json:"why,omitempty"`
	// UEFI is true when QEMU's UEFI firmware was found, so a test can start
	// the way a newer computer does.
	UEFI bool `json:"uefi,omitempty"`
	// Running is the file under test right now, by its path in the folder.
	Running string `json:"running,omitempty"`
}

type testBootRequest struct {
	Path string `json:"path"`
	UEFI bool   `json:"uefi"`
}

// testBootLocked says what the page may offer. s.mu must be held.
func (s *Server) testBootLocked() testBootJSON {
	out := testBootJSON{}
	switch qemu := findQEMU(); {
	case s.cfg.AnyHost:
		out.Why = "Test boot opens a window on the computer isoshelf runs on, so it isn't offered when isoshelf is open to a network."
	case qemu == "":
		out.Why = "QEMU isn't installed. Install it (it's free: qemu on most Linux software lists, qemu.org for Windows), then reload this page."
	default:
		out.Available = true
		out.UEFI = testboot.Firmware(qemu) != ""
	}
	if s.boot != nil && s.boot.Running() {
		out.Running = s.bootPath
	}
	return out
}

func (s *Server) startTestBoot(w http.ResponseWriter, r *http.Request) {
	var req testBootRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.testBootLocked(); !t.Available {
		writeError(w, http.StatusConflict, t.Why)
		return
	}
	if s.target == "" || s.st == nil {
		writeError(w, http.StatusBadRequest, "Choose a folder first.")
		return
	}
	if s.boot != nil && s.boot.Running() {
		writeError(w, http.StatusConflict, "A test is already open. Close its window first.")
		return
	}
	// Only a file the scan found in this folder, and only if it still is
	// inside it once links are followed.
	if _, known := s.st.Files[req.Path]; !known || req.Path == "" {
		writeError(w, http.StatusNotFound, "That file isn't in the folder any more. Scan again.")
		return
	}
	full := filepath.Join(s.target, filepath.FromSlash(req.Path))
	if info, err := os.Stat(full); err != nil || !info.Mode().IsRegular() || !within(s.target, full) {
		writeError(w, http.StatusNotFound, "That file isn't in the folder any more. Scan again.")
		return
	}
	session, err := testboot.Start(findQEMU(), full, req.UEFI)
	if err != nil {
		writeError(w, http.StatusConflict, "Couldn't start the test ("+err.Error()+").")
		return
	}
	s.boot, s.bootPath = session, req.Path
	writeJSON(w, http.StatusAccepted, s.testBootLocked())
}

func (s *Server) stopTestBoot(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	b := s.boot
	s.mu.Unlock()
	if b != nil {
		b.Stop() // not under the lock: it waits for the program to end
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.testBootLocked())
}
