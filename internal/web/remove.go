package web

import (
	"encoding/json"
	"net/http"

	"github.com/ZachCurry13/isoshelf/internal/update"
)

// remove moves files aside or deletes them, after the page has asked.
func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Paths []string `json:"paths"`
		How   string   `json:"how"` // "move-aside" or "delete"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.target == "" || s.st == nil:
		writeError(w, http.StatusBadRequest, "Choose a folder first.")
		return
	case s.scanningLocked() != "":
		writeError(w, http.StatusConflict, s.scanningLocked())
		return
	case len(req.Paths) == 0:
		writeError(w, http.StatusBadRequest, "Nothing was chosen to remove. Pick an image and try again.")
		return
	}
	for _, p := range req.Paths {
		if s.updatingLocked(p) {
			writeError(w, http.StatusConflict, p+" is being replaced by the download running now. Wait for it to finish.")
			return
		}
	}

	base := s.st.Clone()
	removed, err := update.Remove(s.target, req.Paths, update.Removal(req.How), s.st, s.cat, s.cfg.Now())
	if saveErr := s.saveStateLocked(base); err == nil {
		err = saveErr
	}
	if len(removed) > 0 {
		// isoshelf changed the folder itself just now, so this is not a
		// change worth offering a scan for: the report is kept in step below.
		s.updatedAt = s.cfg.Now()
	}
	if len(removed) > 0 && s.report != nil {
		gone := map[string]bool{}
		for _, p := range removed {
			gone[p] = true
		}
		items := s.report.Items[:0]
		for _, it := range s.report.Items {
			if !gone[it.Path] {
				items = append(items, it)
			}
		}
		s.report.Items = items
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.stateLocked(s.recentTargetsLocked(), s.room))
}

// emptyRemoved deletes everything waiting in .isoshelf/removed.
func (s *Server) emptyRemoved(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.target == "":
		writeError(w, http.StatusBadRequest, "Choose a folder first.")
		return
	case s.busyLocked() != "":
		// A download can be archiving an old file into that folder right now.
		writeError(w, http.StatusConflict, s.busyLocked())
		return
	}
	if _, err := update.EmptyRemoved(s.target); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.stateLocked(s.recentTargetsLocked(), s.room))
}

// recentTargetsLocked is recentTargets for callers that already hold the lock;
// it only reads the config folder.
func (s *Server) recentTargetsLocked() []rememberedJSON {
	return s.recentTargets()
}
