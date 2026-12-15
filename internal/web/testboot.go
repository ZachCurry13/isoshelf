package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ZachCurry13/isoshelf/internal/testboot"
)

// Test boot: try an image in QEMU before it goes on a USB stick. On the
// computer in front of you QEMU opens its own window. On a server (a NAS, a
// container) there is no screen to look at, so QEMU runs with none and its
// screen is carried to the page in your browser instead; that is off until
// the server's owner switches it on, because it uses the server's memory and
// processor and lets everyone who can sign in see and type into a virtual
// computer.

// findQEMU is where QEMU is looked for. Tests replace it.
var findQEMU = testboot.Find

type testBootJSON struct {
	// Available is true when QEMU is installed and this page may start it.
	Available bool `json:"available"`
	// Mode is "window" (QEMU's own window, on this computer) or "browser"
	// (the screen is shown in the page, for a server).
	Mode string `json:"mode"`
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
	// Network is asked for each time; nothing remembers it.
	Network bool `json:"network"`
}

// screenAddr is where a headless test's screen can be reached.
type screenAddr struct{ network, address string }

// testBootLocked says what the page may offer. s.mu must be held.
func (s *Server) testBootLocked() testBootJSON {
	out := testBootJSON{Mode: "window"}
	qemu := findQEMU()
	switch {
	case s.cfg.AnyHost && qemu == "":
		out.Mode = "browser"
		out.Why = "QEMU isn't installed in this isoshelf, so it can't start a test. The container image has it from v0.20.0; a copy installed some other way needs QEMU installed beside it."
	case s.cfg.AnyHost && !s.loadSettings().TestBootOnServer:
		out.Mode = "browser"
		out.Why = "Test boot is switched off on this server. It starts a virtual computer here, using this server's memory and processor, and shows its screen to everyone who can sign in, who can also connect it to this server's network. Switch it on in Settings, Other isoshelfs."
	case s.cfg.AnyHost:
		out.Mode, out.Available, out.UEFI = "browser", true, testboot.Firmware(qemu) != ""
	case qemu == "":
		out.Why = "QEMU isn't installed. Install it (it's free: qemu on most Linux software lists, qemu.org for Windows), then reload this page."
	default:
		out.Available, out.UEFI = true, testboot.Firmware(qemu) != ""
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
	var session *testboot.Session
	var err error
	if s.cfg.AnyHost {
		session, err = s.startHeadlessLocked(full, req.UEFI, req.Network)
	} else {
		session, err = testboot.Start(findQEMU(), full, req.UEFI, testboot.Options{Network: req.Network}, s.testScratch())
	}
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
