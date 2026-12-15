package web

import (
	"context"
	"fmt"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/fetch"
	"github.com/ZachCurry13/isoshelf/internal/qbit"
	"github.com/ZachCurry13/isoshelf/internal/settings"
)

// Switching a slow download to the torrent, when Settings says to. The direct
// download is stopped only after qBittorrent has taken the torrent, so a
// qBittorrent that is off or refuses costs nothing.

const (
	// slowFor is how long a download has to stay slow before it is moved.
	slowFor = time.Minute
	// nearlyDone is how much time left is not worth starting over for.
	nearlyDone = 2 * time.Minute
)

// watchSlowLocked looks at a running download each time it reports, and moves
// it once it has been slow for slowFor. s.mu must be held.
//
// shortcut: a download receiving nothing at all reports nothing, so a dead
// stall is left to the downloader's own timeouts; a timer would catch it.
func (s *Server) watchSlowLocked(r *run, p fetch.Progress) {
	j, now := r.job, s.cfg.Now()
	// Not automatic updates, older versions, copies or unpacking; once only.
	if r.switchTried || j.automatic || j.version != "" || j.local != "" || j.copy != nil || j.fix != nil {
		return
	}
	if p.Stage != fetch.Downloading || r.from != "the internet" || now.Sub(r.started) < settleFor {
		r.slowSince = time.Time{}
		return
	}
	// Reports come many times a second; reading the settings that often is not
	// worth it for a speed measured once a second.
	if now.Sub(r.slowChecked) < time.Second {
		return
	}
	r.slowChecked = now
	cfg := s.loadSettings().Torrent
	under := float64(settings.BytesPerSecond(cfg.SlowUnder))
	entry := s.cat.Entry(j.entry)
	if under <= 0 || !cfg.Configured() || !hasTorrent(entry) {
		return
	}
	// Our own speed limit, shared among what is running, is not the server
	// being slow.
	limit := float64(s.limiter.Rate())
	ourOwnDoing := limit > 0 && limit/float64(len(s.running)) < under
	if ourOwnDoing || r.speed >= under {
		r.slowSince = time.Time{}
		return
	}
	if r.slowSince.IsZero() {
		r.slowSince = now
		return
	}
	left := float64(p.Total - p.Done)
	if now.Sub(r.slowSince) < slowFor || (p.Total > 0 && left < r.speed*nearlyDone.Seconds()) {
		return
	}
	r.switchTried = true
	go s.switchToTorrent(r, cfg, entry)
}

func (s *Server) switchToTorrent(r *run, cfg settings.Torrent, entry *catalog.Entry) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*qbit.Timeout)
	defer cancel()
	j := r.job
	_, err := s.giveTorrent(ctx, cfg, entry, j.target, cfg.TagOrDefault()+"-r:"+string(j.removal))

	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.torrentErr = err.Error()
		return
	}
	s.torrentActive = true
	// shortcut: Stop pressed in the seconds this took leaves the torrent in
	// qBittorrent; removing it needs its hash, which adding doesn't give.
	if s.runOfLocked(j.id) != r {
		return
	}
	r.movedNote = fmt.Sprintf("Moved to qBittorrent: the direct download stayed under %d Mbit/s. The finished file will be copied in and checked.", cfg.SlowUnder)
	r.cancel()
}
