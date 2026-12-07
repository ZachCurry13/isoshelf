package settings

import "testing"

func TestTorrentPathsAndTheOneThingItNeverRemoves(t *testing.T) {
	tr := Torrent{TheirPath: "/downloads/done/", OurPath: "/mnt/nas/done"}
	for in, want := range map[string]string{
		"/downloads/done/x.iso":     "/mnt/nas/done/x.iso",
		"/downloads/done/sub/x.iso": "/mnt/nas/done/sub/x.iso",
		"/downloads/done":           "/mnt/nas/done",
		"/downloads/donefoo/x.iso":  "/downloads/donefoo/x.iso", // a different folder that starts the same
		"/elsewhere/x.iso":          "/elsewhere/x.iso",
	} {
		if got := tr.Map(in); got != want {
			t.Errorf("Map(%q) = %q, want %q", in, got, want)
		}
	}
	if got := (Torrent{TheirPath: `D:\Torrents\`, OurPath: `Z:\done`}).Map(`D:\Torrents\x.iso`); got != `Z:\done/x.iso` {
		t.Errorf("backslashes: %q", got)
	}
	if (Torrent{}).Map("/a/b") != "/a/b" {
		t.Error("no mapping should change nothing")
	}
	// Anything but the word "move" means seed, which removes nothing.
	for _, m := range []string{"", "MOVE ", "delete", "all"} {
		if CleanTorrentMode(m) != TorrentSeed {
			t.Errorf("mode %q was not seed", m)
		}
	}
	if CleanTorrentMode("move") != TorrentMove || CleanTorrentTag("a,b ") != "ab" || CleanTorrentTag("") != "isoshelf" {
		t.Error("clean helpers")
	}
}
