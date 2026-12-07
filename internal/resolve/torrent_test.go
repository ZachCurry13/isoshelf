package resolve

import (
	"context"
	"testing"

	"github.com/ZachCurry13/isoshelf/internal/source"
)

// The project's own torrent address is worked out from the catalog's template
// and the file's name, and a catalog entry without one has none.
func TestResolveTheProjectsTorrent(t *testing.T) {
	rel := &source.Release{Version: "12"}
	files := map[string]string{
		"example.org/isos/":                      index,
		"example.org/isos/example-12.iso.sha256": hash12 + "  example-12.iso\n",
	}
	e := loadEntry(t, `base = "https://example.org/isos/"
file = 'example-\d+\.iso'
manifest = "{file}.sha256"
torrent = "{file}.torrent"`)
	a, err := Resolve(context.Background(), client(site(files)), e, rel)
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://example.org/isos/example-12.iso.torrent"; a.TorrentURL != want {
		t.Errorf("torrent = %q, want %q", a.TorrentURL, want)
	}

	e = loadEntry(t, `base = "https://example.org/isos/"
file = 'example-\d+\.iso'
manifest = "{file}.sha256"`)
	if a, _ := Resolve(context.Background(), client(site(files)), e, rel); a == nil || a.TorrentURL != "" {
		t.Errorf("an entry with no torrent got %+v", a)
	}
}
