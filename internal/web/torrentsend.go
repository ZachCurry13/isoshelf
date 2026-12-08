package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/resolve"
	"github.com/ZachCurry13/isoshelf/internal/settings"
	"github.com/ZachCurry13/isoshelf/internal/source"
	"github.com/ZachCurry13/isoshelf/internal/update"
)

// folderTag names a folder in a tag without spelling its path out.
func folderTag(target string) string {
	sum := sha256.Sum256([]byte(target))
	return hex.EncodeToString(sum[:4])
}

// sendTorrent is the Send to qBittorrent button.
func (s *Server) sendTorrent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Entry string `json:"entry"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	cfg := s.loadSettings().Torrent
	if !cfg.Configured() {
		writeError(w, http.StatusConflict, "Set up qBittorrent in Settings first.")
		return
	}
	s.mu.Lock()
	target := s.target
	entry := s.cat.Entry(req.Entry)
	s.mu.Unlock()
	if target == "" {
		writeError(w, http.StatusBadRequest, "Choose a folder first.")
		return
	}
	if !hasTorrent(entry) {
		writeError(w, http.StatusConflict, "This image's project doesn't publish a torrent isoshelf knows about.")
		return
	}
	s.handTorrent(w, r.Context(), cfg, entry, target)
}

// updateByTorrent takes over an add or update when Settings says to use the
// torrent and this image has one. It reports whether it answered; anything it
// leaves alone downloads directly. A qBittorrent that can't be reached is
// said, never quietly replaced by a direct download.
func (s *Server) updateByTorrent(w http.ResponseWriter, r *http.Request, id string, removal update.Removal) bool {
	cfg := s.loadSettings().Torrent
	if !cfg.Always || !cfg.Configured() {
		return false
	}
	s.mu.Lock()
	target, entry := s.target, s.cat.Entry(id)
	queued := s.queuedLocked(id)
	s.mu.Unlock()
	if target == "" || queued || !hasTorrent(entry) {
		return false
	}
	s.handTorrent(w, r.Context(), cfg, entry, target, cfg.TagOrDefault()+"-r:"+string(removal))
	return true
}

func hasTorrent(e *catalog.Entry) bool {
	return e != nil && e.Artifact != nil && e.Artifact.Torrent != ""
}

// handTorrent gives qBittorrent an image's torrent and answers the page.
func (s *Server) handTorrent(w http.ResponseWriter, ctx context.Context, cfg settings.Torrent, entry *catalog.Entry, target string, extra ...string) {
	sent, err := s.giveTorrent(ctx, cfg, entry, target, extra...)
	var missing *noTorrent
	switch {
	case errors.As(err, &missing):
		writeError(w, http.StatusBadGateway, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusBadGateway, "qBittorrent: "+err.Error()+".")
		return
	}
	s.mu.Lock()
	s.torrentActive = true
	s.mu.Unlock()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "torrent", "sent": sent})
}

// noTorrent is the project's side failing, not qBittorrent's.
type noTorrent struct{ name string }

func (e *noTorrent) Error() string {
	return "Couldn't find the project's torrent for " + e.name + " just now. Try again later."
}

// giveTorrent hands qBittorrent the project's own torrent for an image's
// newest version, tagged with the image and the folder, and returns the file
// name it will arrive as.
func (s *Server) giveTorrent(ctx context.Context, cfg settings.Torrent, entry *catalog.Entry, target string, extra ...string) (string, error) {
	c, err := s.qbitClient(cfg)
	if err != nil {
		return "", err
	}
	rel, err := source.Latest(ctx, s.client(), entry)
	var art *resolve.Artifact
	if err == nil {
		art, err = resolve.Resolve(ctx, s.client(), entry, rel)
	}
	if err != nil || art.TorrentURL == "" {
		return "", &noTorrent{entry.Name}
	}
	tag := cfg.TagOrDefault()
	tags := append([]string{tag, tag + "-id:" + entry.ID, tag + "-f:" + folderTag(target)}, extra...)
	return art.Filename, c.Add(ctx, art.TorrentURL, tags...)
}
