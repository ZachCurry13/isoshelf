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
		if got := tr.Map(in, "/somewhere/else"); got != want {
			t.Errorf("Map(%q) = %q, want %q", in, got, want)
		}
	}
	if got := (Torrent{TheirPath: `D:\Torrents\`, OurPath: `Z:\done`}).Map(`D:\Torrents\x.iso`, ""); got != `Z:\done/x.iso` {
		t.Errorf("backslashes: %q", got)
	}
	if (Torrent{}).Map("/a/b", "/a") != "/a/b" {
		t.Error("no mapping should change nothing")
	}
	// With only isoshelf's side typed, qBittorrent's own folder is the other.
	one := Torrent{OurPath: "/mnt/nas/done"}
	if got := one.Map("/downloads/complete/x.iso", "/downloads/complete/"); got != "/mnt/nas/done/x.iso" {
		t.Errorf("one box: %q", got)
	}
	if got := one.Map("/downloads/complete/pack/x.iso", "/downloads/complete"); got != "/mnt/nas/done/pack/x.iso" {
		t.Errorf("a torrent with a folder: %q", got)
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
