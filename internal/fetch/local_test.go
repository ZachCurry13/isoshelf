package fetch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ZachCurry13/isoshelf/internal/verify"
)

// A finished file from a torrent client is checked and placed like a download:
// the right checksum places it, the wrong one throws it away, and the source
// is never changed or removed by this.
func TestALocalFileIsCheckedAndPlacedLikeADownload(t *testing.T) {
	src := filepath.Join(t.TempDir(), "example.iso")
	os.WriteFile(src, image, 0o644)
	run := func(sum string) (string, error) {
		dir := t.TempDir()
		res, err := testClient().Download(context.Background(), Request{
			URLs: []string{"https://example.org/example.iso.torrent"}, Filename: "example.iso", Dir: dir,
			Checksum: sha256Checksum(sum), Local: src,
		}, func(Progress) {})
		if err == nil && (!res.Verified || res.SHA256 != imageSHA256) {
			t.Errorf("result %+v", res)
		}
		return dir, err
	}
	dir, err := run(imageSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "example.iso")); string(got) != string(image) {
		t.Error("the placed file isn't what was copied")
	}
	dir, err = run("00" + imageSHA256[2:])
	var mismatch *verify.Mismatch
	if !errors.As(err, &mismatch) {
		t.Fatalf("a wrong checksum gave %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "example.iso")); err == nil {
		t.Error("a file that failed its checksum was placed")
	}
	if _, err := os.Stat(src); err != nil {
		t.Error("the source was removed")
	}
}

func TestALocalPathThatIsNotAPlainFileIsRefused(t *testing.T) {
	_, err := testClient().Download(context.Background(), Request{
		URLs: []string{"https://example.org/x.torrent"}, Filename: "x.iso", Dir: t.TempDir(), Local: t.TempDir(),
	}, func(Progress) {})
	if err == nil {
		t.Error("a folder was taken as the file")
	}
}
