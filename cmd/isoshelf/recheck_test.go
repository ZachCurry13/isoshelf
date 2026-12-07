package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ZachCurry13/isoshelf/internal/state"
)

func TestRecheckFindsSilentChangeAndChangesNothing(t *testing.T) {
	dirs, drive := installed(t), sampleDrive(t)
	if res := runWith(t, dirs, "scan", "--profile", "folder", drive); res.code != 0 {
		t.Fatalf("scan: %s", res.stderr)
	}
	st, err := state.Load(drive)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	for n, rec := range st.Files {
		if rec.SHA256 != "" {
			name = n
			break
		}
	}
	if name == "" {
		t.Fatal("the scan hashed nothing, so there is nothing to re-check")
	}

	if res := runWith(t, dirs, "recheck", drive); res.code != 0 || !strings.Contains(res.stdout, "ok       "+name) {
		t.Fatalf("clean folder: exit %d\n%s%s", res.code, res.stdout, res.stderr)
	}

	// Same size, same date, different bytes: what a failing stick does.
	full := filepath.Join(drive, name)
	info, _ := os.Stat(full)
	if err := os.WriteFile(full, []byte("STAND-IN"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(full, info.ModTime(), info.ModTime())
	res := runWith(t, dirs, "recheck", drive)
	if res.code != 1 || !strings.Contains(res.stdout, "CHANGED  "+name) {
		t.Errorf("damage not found: exit %d\n%s", res.code, res.stdout)
	}

	// A change on purpose (new date) is not reported as damage.
	later := info.ModTime().Add(48 * 3600e9)
	os.Chtimes(full, later, later)
	if res := runWith(t, dirs, "recheck", drive); res.code != 0 || !strings.Contains(res.stdout, "skipped") {
		t.Errorf("a file changed on purpose was reported: exit %d\n%s", res.code, res.stdout)
	}
}
