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
	// OurPath is where isoshelf reads the folder qBittorrent saves finished
	// files in, when that is not the path qBittorrent itself uses. qBittorrent
	// reports its own side with each torrent, so it isn't asked for.
	// TheirPath is only what was typed before v0.20.1, and still honored.
	TheirPath string `json:"their_path,omitempty"`
	OurPath   string `json:"our_path,omitempty"`
	// Always makes adding and updating from the page use the project's
	// torrent wherever there is one. Off unless chosen.
	Always bool `json:"always,omitempty"`
	// SlowUnder, in megabits a second, moves a direct download that stays
	// below it to the torrent. 0 is off. Not used with Always.
	SlowUnder int `json:"slow_under,omitempty"`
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

// Map turns the path of a finished file as qBittorrent reports it into the
// path isoshelf reads; savePath is the torrent's folder as qBittorrent
// reports that.
func (t Torrent) Map(p, savePath string) string {
	theirs := t.TheirPath
	if theirs == "" {
		theirs = savePath
	}
	theirs, ours := strings.TrimRight(strings.ReplaceAll(theirs, `\`, "/"), "/"), strings.TrimRight(t.OurPath, `/\`)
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
