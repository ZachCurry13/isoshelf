package web

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/ZachCurry13/isoshelf/internal/drivelist"
	"github.com/ZachCurry13/isoshelf/internal/settings"
)

// Sets: a named group of images, kept in isoshelf's settings, that fills any
// folder - a rescue kit, the images for a lab - through the same fill as a
// drive's list. It is a list of catalog ids; the files themselves always come
// from their projects' own sites.

type setJSON struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type setRequest struct {
	Name string `json:"name"`
}

// setsJSON is what the page shows of the sets.
func (s *Server) setsJSON(saved settings.Settings) []setJSON {
	out := []setJSON{}
	for _, n := range saved.SetNames() {
		out = append(out, setJSON{Name: n, Count: len(saved.Sets[n])})
	}
	return out
}

// saveSet keeps this folder's images under a name, replacing a set of that
// name.
func (s *Server) saveSet(w http.ResponseWriter, r *http.Request) {
	var req setRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	name := settings.CleanSetName(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Give the set a name of up to 60 characters.")
		return
	}
	s.mu.Lock()
	if s.target == "" || s.st == nil {
		s.mu.Unlock()
		writeError(w, http.StatusBadRequest, "Choose a folder first.")
		return
	}
	var ids []string
	for _, img := range s.listLocked().Images {
		if s.cat.Entry(img.ID) != nil && !slices.Contains(ids, img.ID) {
			ids = append(ids, img.ID)
		}
	}
	s.mu.Unlock()
	if len(ids) == 0 {
		writeError(w, http.StatusConflict, "This folder has no images isoshelf knows, so there is nothing to keep.")
		return
	}
	if len(ids) > settings.MaxSetImages {
		writeError(w, http.StatusConflict, "That's more images than a set holds. Keep a drive's list instead.")
		return
	}
	var saveErr string
	s.updateSettings(func(st *settings.Settings) {
		if _, exists := st.Sets[name]; !exists && len(st.Sets) >= settings.MaxSets {
			saveErr = "There are already as many sets as isoshelf keeps. Delete one first."
			return
		}
		if st.Sets == nil {
			st.Sets = map[string][]string{}
		}
		st.Sets[name] = ids
	})
	if saveErr != "" {
		writeError(w, http.StatusConflict, saveErr)
		return
	}
	writeJSON(w, http.StatusOK, s.setsJSON(s.loadSettings()))
}

func (s *Server) deleteSet(w http.ResponseWriter, r *http.Request) {
	var req setRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "That request wasn't understood. Reload the page and try again.")
		return
	}
	s.updateSettings(func(st *settings.Settings) { delete(st.Sets, req.Name) })
	writeJSON(w, http.StatusOK, s.setsJSON(s.loadSettings()))
}

// setListLocked is a set as the list the fill works from; ok is false when
// there is no such set.
func (s *Server) setListLocked(name string) (drivelist.List, bool) {
	ids, ok := s.loadSettings().Sets[name]
	if !ok {
		return drivelist.List{}, false
	}
	l := drivelist.List{Folder: "set: " + name}
	for _, id := range ids {
		l.Images = append(l.Images, s.listImage(id, s.st.Tracks))
	}
	return l, true
}
