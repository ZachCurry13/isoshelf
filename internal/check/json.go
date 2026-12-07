package check

import (
	"strings"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/state"
)

// ReportJSON is a report as the CLI's --json output and the web UI show it.
// The field names are an interface for scripts, so change them with care.
type ReportJSON struct {
	Target   string        `json:"target"`
	Profile  string        `json:"profile"`
	Checked  bool          `json:"checked"`
	Items    []ItemJSON    `json:"items"`
	Trash    []TrashJSON   `json:"trash"`
	Problems []ProblemJSON `json:"problems"`
}

// ItemJSON is one row of a ReportJSON.
type ItemJSON struct {
	Path    string `json:"path,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Entry   string `json:"entry,omitempty"`
	Name    string `json:"name"`
	Arch    string `json:"arch,omitempty"`
	Page    string `json:"page,omitempty"`
	Updates string `json:"updates,omitempty"` // "download", "check-only" or "manual"
	Version string `json:"version,omitempty"`
	Status  string `json:"status"`
	// Assigned marks a file the user identified by hand.
	Assigned bool `json:"assigned,omitempty"`
	// Older marks a file the folder holds a newer copy of.
	Older  bool   `json:"older,omitempty"`
	EOL    bool   `json:"eol,omitempty"`
	Latest string `json:"latest,omitempty"`
	// LatestFile is the newest file's name, when it can be downloaded.
	LatestFile string `json:"latest_file,omitempty"`
	Note       string `json:"note,omitempty"`
	// Modified is when the file last changed.
	Modified time.Time `json:"modified,omitzero"`
	// Added is when the file arrived in the folder, when that can be known.
	Added time.Time `json:"added,omitzero"`
	// Placed is true when isoshelf downloaded and placed this file, rather
	// than the file just turning up in the folder.
	Placed bool `json:"placed,omitempty"`
	// BootCheck is why the file looks unlikely to boot, when it does.
	BootCheck string `json:"boot_check,omitempty"`
	// Credentials is the login the project documents for the image.
	Credentials *catalog.Credentials `json:"credentials,omitempty"`
	// Caution is something worth knowing before using the image.
	Caution string `json:"caution,omitempty"`
	// Find says where to find the file on the download page, with the newest
	// version filled in when it is known (v0.8.3).
	Find string `json:"find,omitempty"`
	// Torrent is true when the catalog names the project's own torrent for it.
	Torrent bool `json:"torrent,omitempty"`
	// Fixable marks a file that won't boot from here but that Make bootable
	// can fix (#3): the catalog names a fix-up isoshelf knows how to do.
	Fixable bool `json:"fixable,omitempty"`
	// Category and Family group the image; the rest are for showing it.
	Category  string `json:"category,omitempty"`
	Family    string `json:"family,omitempty"`
	Icon      string `json:"icon,omitempty"`
	IconColor string `json:"icon_color,omitempty"`
	Site      string `json:"site,omitempty"`
	Forum     string `json:"forum,omitempty"`
	// Release is a page about the newest release.
	Release string `json:"release,omitempty"`
	// Origin is where the file came from and what proved it; Before is what
	// the isoshelf it was copied from said about its copy (v0.8.0).
	Origin state.Origin `json:"origin,omitzero"`
	Before state.Origin `json:"before,omitzero"`
	// Hashed says the file has a hash; Matched is the address of the
	// published checksum that hash equals, when this check found one.
	Hashed  bool   `json:"hashed,omitempty"`
	Matched string `json:"matched,omitempty"`
	// SHA256 is the file's hash when it has one, which is how the page tells
	// two copies are one file (v0.8.4).
	SHA256 string `json:"sha256,omitempty"`
	// WeakChecksum says the project publishes only an MD5 or SHA-1, so no
	// file can be proven to be its own (v0.8.10).
	WeakChecksum bool `json:"weak_checksum,omitempty"`
}

// TrashJSON is a trash folder and the space it uses.
type TrashJSON struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// ProblemJSON is a path that couldn't be read.
type ProblemJSON struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// JSON converts the report. Slices are never nil, so they encode as [].
func (r *Report) JSON() ReportJSON {
	out := ReportJSON{
		Target:   r.Target,
		Profile:  string(r.Profile),
		Checked:  r.Checked,
		Items:    []ItemJSON{},
		Trash:    []TrashJSON{},
		Problems: []ProblemJSON{},
	}
	for _, it := range r.Items {
		j := ItemJSON{
			Path: it.Path, Size: it.Size, Kind: string(it.Kind), Name: it.Name(),
			Version: it.Version, Status: string(it.Status), EOL: it.EOL,
			Assigned: it.Assigned, Older: it.Older,
			Latest: it.Latest, LatestFile: it.LatestFile, Note: it.Note,
			Modified: it.ModTime, Added: it.Added, Placed: it.Placed, Release: it.Release,
			Origin: it.Origin, Before: it.Before, Hashed: it.Hashed, Matched: it.Matched, SHA256: it.SHA256,
			WeakChecksum: it.WeakChecksum, BootCheck: bootCheck(it),
		}
		if e := it.Entry; e != nil {
			j.Entry, j.Arch, j.Page, j.Updates = e.ID, e.Arch, e.Page, e.Updates()
			j.Category, j.Family, j.Caution, j.Credentials = e.Category, e.Family, e.Caution, e.Credentials
			j.Torrent = e.Artifact != nil && e.Artifact.Torrent != ""
			j.Fixable = it.Status == NotBootable && it.Path != "" && (e.Fixup == "extract" || strings.HasPrefix(e.Fixup, "rename:"))
			if e.Find != "" {
				newest := it.Latest
				if newest == "" {
					// A placeholder a person reads as one, rather than a phrase
					// spliced into a file name.
					newest = "VERSION"
				}
				j.Find = strings.ReplaceAll(e.Find, "{version}", newest)
			}
			j.Icon, j.IconColor, j.Site, j.Forum = e.Icon, e.IconColor, e.Site, e.Forum
			if j.Updates != catalog.UpdatesDownload {
				j.LatestFile = ""
			}
		}
		out.Items = append(out.Items, j)
	}
	for _, t := range r.Trash {
		out.Trash = append(out.Trash, TrashJSON{Path: t.Path, Bytes: t.Bytes})
	}
	for _, p := range r.Problems {
		out.Problems = append(out.Problems, ProblemJSON{Path: p.Path, Error: p.Err.Error()})
	}
	return out
}
