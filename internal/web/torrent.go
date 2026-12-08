package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/qbit"
	"github.com/ZachCurry13/isoshelf/internal/settings"
	"github.com/ZachCurry13/isoshelf/internal/update"
)

// Torrents: a project that publishes an official torrent for an image can have
// it sent to a qBittorrent on another machine. isoshelf tags what it sends
// (the tag, the image, the folder) and later, when qBittorrent says a tagged
// torrent has finished, copies the file in through the same checks as any
// download: the checksum the project publishes must match. Only torrents
// carrying isoshelf's tag are ever looked at, and a torrent is removed from
// qBittorrent only when the user chose "move" and that checksum matched.

// torrentPoll is how often a pending torrent is looked at.
const torrentPoll = 30 * time.Second

type torrentJSON struct {
	Name     string  `json:"name"`
	Progress float64 `json:"progress"`
	State    string  `json:"state"`
}

// torrentStateJSON is what the page knows of the hand-off. The password is
// never sent back to it.
type torrentStateJSON struct {
	Address     string        `json:"address,omitempty"`
	User        string        `json:"user,omitempty"`
	HasPassword bool          `json:"has_password,omitempty"`
	Tag         string        `json:"tag"`
	Mode        string        `json:"mode"`
	TheirPath   string        `json:"their_path,omitempty"`
	OurPath     string        `json:"our_path,omitempty"`
	Always      bool          `json:"always,omitempty"`
	SlowUnder   int           `json:"slow_under,omitempty"`
	Torrents    []torrentJSON `json:"torrents"`
	Error       string        `json:"error,omitempty"`
}

func (s *Server) torrentStateLocked(saved settings.Settings) torrentStateJSON {
	t := saved.Torrent
	list := s.torrents
	if list == nil {
		list = []torrentJSON{}
	}
	return torrentStateJSON{
		Address: t.Address, User: t.User, HasPassword: t.Password != "", Tag: t.TagOrDefault(),
		Mode: settings.CleanTorrentMode(t.Mode), TheirPath: t.TheirPath, OurPath: t.OurPath, Always: t.Always, SlowUnder: t.SlowUnder,
		Torrents: list, Error: s.torrentErr,
	}
}

func (s *Server) qbitClient(t settings.Torrent) (*qbit.Client, error) {
	if !t.Configured() {
		return nil, errors.New("Set up qBittorrent in Settings first.")
	}
	return qbit.New(t.Address, t.User, t.Password)
}

// testTorrent checks the address and the sign-in.
func (s *Server) testTorrent(w http.ResponseWriter, r *http.Request) {
	c, err := s.qbitClient(s.loadSettings().Torrent)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	v, err := c.Version(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error()+".")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"version": v})
}

// pullTorrents looks at the torrents isoshelf sent, and for each one that has
// finished and belongs to the folder that is open, queues the copy into it.
func (s *Server) pullTorrents(ctx context.Context) {
	cfg := s.loadSettings().Torrent
	s.mu.Lock()
	active, target := s.torrentActive, s.target
	s.mu.Unlock()
	if !cfg.Configured() || !active {
		return
	}
	c, err := s.qbitClient(cfg)
	var list []qbit.Torrent
	if err == nil {
		list, err = c.Tagged(ctx, cfg.TagOrDefault())
	}
	s.mu.Lock()
	if err != nil {
		s.torrentErr = err.Error()
		s.mu.Unlock()
		return
	}
	s.torrentErr = ""
	tag := cfg.TagOrDefault()
	var shown []torrentJSON
	var queued []string
	pending := false
	for _, t := range list {
		if t.HasTag(tag+"-done") || t.HasTag(tag+"-failed") {
			continue
		}
		shown = append(shown, torrentJSON{Name: t.Name, Progress: t.Progress, State: t.State})
		pending = true
		if !t.Done() || t.HasTag(tag+"-queued") {
			continue
		}
		// Only into the folder it was sent for, and only when that folder is
		// the one open and idle: otherwise it waits.
		if target == "" || s.st == nil || t.TagValue(tag+"-f:") != folderTag(target) || s.scanning != nil {
			continue
		}
		if s.queueTorrentLocked(cfg, t) {
			queued = append(queued, t.Hash)
		}
	}
	s.torrents, s.torrentActive = shown, pending
	s.mu.Unlock()
	// Remembered in qBittorrent itself, so a restart doesn't queue one twice;
	// done without the lock, because it waits on another machine.
	for _, hash := range queued {
		c.AddTag(ctx, hash, tag+"-queued")
	}
}

// queueTorrentLocked puts the copy of a finished torrent in the downloads. It
// reports whether it did. s.mu must be held.
func (s *Server) queueTorrentLocked(cfg settings.Torrent, t qbit.Torrent) bool {
	id := t.TagValue(cfg.TagOrDefault() + "-id:")
	entry := s.cat.Entry(id)
	if entry == nil || s.queuedLocked(id) {
		return false
	}
	var old []string
	removal := update.Keep
	for _, item := range s.report.Items {
		if item.Entry != nil && item.Entry.ID == id && item.Path != "" {
			old = append(old, item.Path)
			removal = removalFor(item, s.loadSettings().OldFiles)
		}
	}
	// What the page asked for when it was sent, which "keep" must never lose.
	switch r := update.Removal(t.TagValue(cfg.TagOrDefault() + "-r:")); r {
	case update.Keep, update.MoveAside, update.DeleteNow:
		removal = r
	}
	s.nextJob++
	s.queue = append(s.queue, &job{
		id: s.nextJob, target: s.target, entry: id, name: entry.Name, size: t.Size, removal: removal, old: old,
		local: cfg.Map(t.ContentPath, t.SavePath), localFrom: "qBittorrent", torrentHash: t.Hash,
	})
	s.startNextLocked()
	return true
}

// afterTorrent settles the torrent once its copy has been tried: tagged done
// or failed, and in "move" mode removed - but only when the project's own
// checksum matched, because then the copy in the folder is the whole proof.
func (s *Server) afterTorrent(ctx context.Context, j *job, res *update.Result, err error) string {
	cfg := s.loadSettings().Torrent
	c, cerr := s.qbitClient(cfg)
	if cerr != nil || j.torrentHash == "" {
		return ""
	}
	tag := cfg.TagOrDefault()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), qbit.Timeout)
	defer cancel()
	if err != nil {
		c.AddTag(ctx, j.torrentHash, tag+"-failed")
		return ""
	}
	c.AddTag(ctx, j.torrentHash, tag+"-done")
	if settings.CleanTorrentMode(cfg.Mode) != settings.TorrentMove {
		return ""
	}
	if res == nil || !res.Verified || res.Weak {
		return "It is still in qBittorrent: the project publishes no checksum that proves the copy, so nothing was removed there."
	}
	if rerr := c.Remove(ctx, j.torrentHash, true); rerr != nil {
		return "The copy is in place, but removing the torrent from qBittorrent failed (" + rerr.Error() + ")."
	}
	return "The torrent and its files were removed from qBittorrent."
}
