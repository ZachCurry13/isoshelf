package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/ZachCurry13/isoshelf/internal/qbit"
	"github.com/ZachCurry13/isoshelf/internal/settings"
)

// setTorrent saves where qBittorrent is and what to do with finished torrents.
// A blank password means "unchanged", so the saved one never has to be sent
// back to the page; an empty address turns the hand-off off.
func (s *Server) setTorrent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address   string `json:"address"`
		User      string `json:"user"`
		Password  string `json:"password"`
		Tag       string `json:"tag"`
		Mode      string `json:"mode"`
		TheirPath string `json:"their_path"`
		OurPath   string `json:"our_path"`
		// Use is "always" to add and update by torrent where there is one, or
		// "slow" to move a direct download under SlowUnder Mbit/s to it.
		Use       string `json:"use"`
		SlowUnder string `json:"slow_under"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	address := strings.TrimSpace(req.Address)
	if address != "" {
		if _, err := qbit.New(address, "", ""); err != nil {
			writeError(w, http.StatusBadRequest, err.Error()+".")
			return
		}
	}
	their, our := strings.TrimSpace(req.TheirPath), strings.TrimSpace(req.OurPath)
	slow := 0
	if req.Use == "slow" {
		n, err := strconv.Atoi(req.SlowUnder)
		if err != nil || n <= 0 {
			n = 25
		}
		slow = settings.CleanDownloadLimit(n)
	}
	s.updateSettings(func(st *settings.Settings) {
		password := req.Password
		if password == "" {
			password = st.Torrent.Password
		}
		if address == "" {
			// A pair typed before v0.20.1 keeps working while its box is unchanged.
			if their == "" && our != "" && our == st.Torrent.OurPath {
				their = st.Torrent.TheirPath
			}
			st.Torrent = settings.Torrent{}
			return
		}
		st.Torrent = settings.Torrent{
			Address: address, User: strings.TrimSpace(req.User), Password: password,
			Tag: settings.CleanTorrentTag(req.Tag), Mode: settings.CleanTorrentMode(req.Mode),
			TheirPath: their, OurPath: our, Always: req.Use == "always", SlowUnder: slow,
		}
	})
	s.mu.Lock()
	s.torrentActive = s.loadSettings().Torrent.Configured()
	s.torrentErr = ""
	state := s.torrentStateLocked(s.loadSettings())
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, state)
}
