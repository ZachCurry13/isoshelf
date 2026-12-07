package web

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// fakeQEMU stands in for QEMU: a script that waits, so there is a window to
// close. It writes where it was started from into log.
func fakeQEMU(t *testing.T) (qemu, log string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for QEMU is a shell script")
	}
	dir := t.TempDir()
	qemu, log = filepath.Join(dir, "qemu-system-x86_64"), filepath.Join(dir, "started")
	os.WriteFile(qemu, []byte("#!/bin/sh\necho \"$@\" > "+log+"\nexec sleep 30\n"), 0o755)
	old := findQEMU
	findQEMU = func() string { return qemu }
	t.Cleanup(func() { findQEMU = old })
	return qemu, log
}

func TestTestBootStartsOnlyAKnownFileAndOnlyOne(t *testing.T) {
	_, log := fakeQEMU(t)
	dir := sampleDrive(t)
	s := newServer(t, testDirs(t), dir)
	request(t, s, http.MethodPost, "/api/scan", nil)
	waitIdle(t, s)

	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "../outside.iso"}); rec.Code != http.StatusNotFound {
		t.Errorf("a file the scan didn't find was accepted: %d", rec.Code)
	}
	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": ""}); rec.Code != http.StatusNotFound {
		t.Errorf("an empty path was accepted: %d", rec.Code)
	}
	rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "netboot.xyz.iso"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	if got := decode[testBootJSON](t, rec); got.Running != "netboot.xyz.iso" {
		t.Errorf("running = %q", got.Running)
	}
	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "netboot.xyz.iso"}); rec.Code != http.StatusConflict {
		t.Errorf("a second test was started: %d", rec.Code)
	}
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(log); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	got := decode[testBootJSON](t, request(t, s, http.MethodPost, "/api/testboot/stop", nil))
	if got.Running != "" {
		t.Errorf("still running after stop: %+v", got)
	}
	if _, err := os.Stat(log); err != nil {
		t.Error("QEMU was never started")
	}
}

func TestTestBootIsNotOfferedOnANetworkOrWithoutQEMU(t *testing.T) {
	fakeQEMU(t)
	s := newServer(t, testDirs(t), sampleDrive(t))
	s.cfg.AnyHost = true
	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "x.iso"}); rec.Code != http.StatusConflict {
		t.Errorf("started while open to a network: %d", rec.Code)
	}
	s.cfg.AnyHost = false
	findQEMU = func() string { return "" }
	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "x.iso"}); rec.Code != http.StatusConflict {
		t.Errorf("started without QEMU: %d", rec.Code)
	}
}
