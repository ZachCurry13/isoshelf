package update

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ZachCurry13/isoshelf/internal/scan"
	"github.com/ZachCurry13/isoshelf/internal/state"
)

func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, data := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write(data)
	}
	w.Close()
	return b.Bytes()
}

func TestUnpackAZipThatHoldsOneImage(t *testing.T) {
	dir, st := t.TempDir(), state.New(scan.Ventoy)
	// The name inside is a path that tries to climb out; only its last part is used.
	put(t, dir, "thing-1.zip", zipOf(t, map[string][]byte{"../../outside/thing-1.img": disk(), "README.txt": []byte("hi")}), st)

	fix, err := PlanFix(dir, "thing-1.zip", fixEntry(t, "extract"))
	if err != nil {
		t.Fatal(err)
	}
	if fix.To != "thing-1.img" || fix.Size != int64(len(disk())) {
		t.Fatalf("plan %+v", fix)
	}
	if err := ApplyFix(context.Background(), dir, fix, MoveAside, st, now, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "thing-1.img")); !bytes.Equal(got, disk()) {
		t.Error("the unpacked file isn't what went in")
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "outside")); err == nil {
		t.Error("something was written outside the folder")
	}
	if _, err := os.Stat(filepath.Join(dir, "thing-1.zip")); !os.IsNotExist(err) {
		t.Error("the original wasn't archived")
	}
}

func TestAZipWithSeveralImagesOrNoneIsLeftAlone(t *testing.T) {
	for name, files := range map[string]map[string][]byte{
		"two":  {"a.img": disk(), "b.iso": disk()},
		"none": {"README.txt": []byte("hi")},
	} {
		dir, st := t.TempDir(), state.New(scan.Ventoy)
		put(t, dir, "thing-1.zip", zipOf(t, files), st)
		if _, err := PlanFix(dir, "thing-1.zip", fixEntry(t, "extract")); !errors.Is(err, ErrNoFix) {
			t.Errorf("%s: got %v, want ErrNoFix", name, err)
		}
	}
}
