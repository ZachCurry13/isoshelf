package web

import (
	"encoding/csv"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A record of the folder, as a spreadsheet file: every image with its
// version, size, checksum and where it came from. The list in drivelist.go
// is for filling a folder again; this is for keeping, or for showing what a
// drive held and what proved it.

// spreadsheetSafe stops a cell from being read as a formula when the file is
// opened in a spreadsheet: file names and addresses come from outside.
func spreadsheetSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func (s *Server) saveInventory(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.target == "" || s.st == nil || s.report == nil {
		s.mu.Unlock()
		writeError(w, http.StatusBadRequest, "Choose a folder and scan it first.")
		return
	}
	rep := s.report.JSON()
	name := "isoshelf-record-" + filepath.Base(s.target) + ".csv"
	s.mu.Unlock()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	out := csv.NewWriter(w)
	out.Write([]string{"File", "Image", "Version", "Size in bytes", "Status", "SHA-256", "How it arrived", "Came from", "Arrived", "Matched the project's checksum at", "Signature checked"})
	for _, it := range rep.Items {
		if it.Path == "" {
			continue
		}
		when := func(t time.Time) string {
			if t.IsZero() {
				return ""
			}
			return t.UTC().Format("2006-01-02")
		}
		row := []string{it.Path, it.Name, it.Version, strconv.FormatInt(it.Size, 10), it.Status, it.SHA256,
			it.Origin.How, it.Origin.From, when(it.Origin.At), it.Origin.Checked, it.Origin.Signed}
		for i := range row {
			row[i] = spreadsheetSafe(row[i])
		}
		out.Write(row)
	}
	out.Flush()
}
