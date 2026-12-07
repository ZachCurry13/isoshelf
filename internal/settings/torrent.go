package settings

import "strings"

// Torrent is the hand-off to a qBittorrent on another machine: where it is,
// how to sign in, what isoshelf's torrents are tagged, and what happens when
// one finishes. Off until an address is set.
type Torrent struct {
	// Address is the qBittorrent web page, like http://192.168.1.20:8080.
	Address string `json:"address,omitempty"`
	// User and Password sign in to it. They are kept here in the clear, the
	// way the other isoshelf's login is, and the page says so: somebody who
	// can read this file can read the login for qBittorrent too.
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"`
	// Tag marks the torrents isoshelf added, and is the only thing isoshelf
	// ever acts on: it looks only at torrents carrying it. Default "isoshelf".
	Tag string `json:"tag,omitempty"`
	// Mode says what happens once a torrent has finished and its file has been
	// copied into the folder and checked: "seed" leaves the torrent seeding,
	// "move" removes the torrent and its files from qBittorrent (and only if
	// the project's own checksum matched). Default "seed".
	Mode string `json:"mode,omitempty"`
	// TheirPath and OurPath say where the same folder is on each machine:
	// qBittorrent reports a finished file as /downloads/done/x.iso and
	// isoshelf reads it as /mnt/nas/done/x.iso. Both empty means the same.
	TheirPath string `json:"their_path,omitempty"`
	OurPath   string `json:"our_path,omitempty"`
}

const (
	TorrentSeed = "seed"
	TorrentMove = "move"
)

// Configured says there is somewhere to send torrents.
func (t Torrent) Configured() bool { return t.Address != "" }

// TagOrDefault is the tag, "isoshelf" unless chosen otherwise.
func (t Torrent) TagOrDefault() string { return CleanTorrentTag(t.Tag) }

// CleanTorrentTag keeps a tag qBittorrent can hold: no commas, no spaces at
// the ends, at most 40 characters.
func CleanTorrentTag(tag string) string {
	tag = strings.TrimSpace(strings.ReplaceAll(tag, ",", ""))
	if tag == "" || len(tag) > 40 {
		return "isoshelf"
	}
	return tag
}

// CleanTorrentMode turns anything unexpected into "seed", the one that
// removes nothing.
func CleanTorrentMode(mode string) string {
	if mode == TorrentMove {
		return TorrentMove
	}
	return TorrentSeed
}

// Map turns a path as qBittorrent reports it into the path isoshelf reads.
func (t Torrent) Map(p string) string {
	theirs, ours := strings.TrimRight(strings.ReplaceAll(t.TheirPath, `\`, "/"), "/"), strings.TrimRight(t.OurPath, `/\`)
	norm := strings.ReplaceAll(p, `\`, "/")
	if theirs == "" || ours == "" {
		return p
	}
	if norm == theirs {
		return ours
	}
	if rest, ok := strings.CutPrefix(norm, theirs+"/"); ok {
		return ours + "/" + rest
	}
	return p
}
