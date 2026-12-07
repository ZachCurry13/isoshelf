package web

import (
	"context"
	"strings"

	"github.com/ZachCurry13/isoshelf/internal/check"
	"github.com/ZachCurry13/isoshelf/internal/update"
)

// autoRenameLocked makes bootable, by itself, the files in the last scan that
// only need renaming (FydeOS's .bin to .img), when Settings says so. It never
// unpacks anything: that is minutes of writing and stays a button. The same
// checks apply as for the button: the file's content must agree with the
// catalog before the name changes. It reports whether it renamed anything, so
// the caller scans again. s.mu must be held.
func (s *Server) autoRenameLocked() bool {
	if s.report == nil || s.st == nil || s.target == "" || !s.loadSettings().AutoRename {
		return false
	}
	base := s.st.Clone()
	renamed := false
	for _, it := range s.report.Items {
		if it.Status != check.NotBootable || it.Path == "" || it.Entry == nil || !strings.HasPrefix(it.Entry.Fixup, "rename:") {
			continue
		}
		entry := s.cat.Entry(it.Entry.ID)
		if entry == nil || s.queuedLocked(entry.ID) {
			continue
		}
		fix, err := update.PlanFix(s.target, it.Path, entry)
		if err != nil || fix.Kind != "rename" {
			continue
		}
		if update.ApplyFix(context.Background(), s.target, fix, "", s.st, s.cfg.Now(), nil) == nil {
			renamed = true
		}
	}
	if renamed {
		s.saveStateLocked(base) // best effort: the next scan rebuilds what's missing
	}
	return renamed
}
