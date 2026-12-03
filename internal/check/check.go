// Package check turns a scan into a status report: which images are up to
// date, which have updates, which are end of life, and which need attention.
// The CLI and the web UI both show these reports.
package check

import (
	"cmp"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/scan"
	"github.com/ZachCurry13/isoshelf/internal/sniff"
	"github.com/ZachCurry13/isoshelf/internal/state"
)

// Status is the state of one image.
type Status string

const (
	UpToDate         Status = "up to date"
	UpdateAvailable  Status = "update available"
	EOL              Status = "EOL"
	Missing          Status = "missing"
	Manual           Status = "manual"
	ChecksumMismatch Status = "checksum mismatch"
	NotBootable      Status = "not bootable"
	Unrecognized     Status = "unrecognized"
	CheckFailed      Status = "check failed"
	// Unknown means the check ran but couldn't decide, for example because
	// a fixed-name image hasn't been hashed yet.
	Unknown Status = "unknown"
	// NotChecked is the status of recognized images before an online check.
	NotChecked Status = "not checked"
)

// order sorts statuses so the ones that need attention come first.
var order = []Status{
	ChecksumMismatch, UpdateAvailable, EOL, NotBootable, Missing, Unrecognized,
	CheckFailed, Unknown, NotChecked, Manual, UpToDate,
}

// Item is one row of a report: a file, or a usual-set entry that's missing.
type Item struct {
	// Path is relative to the target, with / separators. Empty for missing
	// entries.
	Path string
	Size int64
	Kind sniff.Kind
	// Entry is the catalog entry the file belongs to, or nil.
	Entry *catalog.Entry
	// Version is the version of the file on the target.
	Version string
	Status  Status
	// EOL is set when the file's own release cycle has reached end of life,
	// whatever the status.
	EOL bool
	// Latest is the newest version, and LatestFile its filename, when known.
	Latest     string
	LatestFile string
	// Assigned marks a file the user identified by hand, rather than one the
	// catalog matched by name.
	Assigned bool
	// Older marks a file of an image the folder holds a newer copy of.
	Older bool
	// Note explains the status: an error, or "older copy" and so on.
	Note string
	// Release is a page about the newest release, when the source has one.
	Release string
	// ModTime is when the file last changed.
	ModTime time.Time
	// Added is when the file arrived in the folder, as well as that can be
	// known; zero when it can't.
	Added time.Time
	// Placed is true when isoshelf downloaded and placed this file, rather
	// than the file just turning up in the folder.
	Placed bool
	// Origin is where the file came from and what proved it, from the
	// records; Before is what the isoshelf it was copied from said about
	// its copy. Hashed says whether the file has a hash to compare.
	Origin, Before state.Origin
	Hashed         bool
	// SHA256 is the file's hash when it has one: how two copies are known to
	// be the same file (#57).
	SHA256 string
	// Matched is the address of the published checksum the file's hash
	// equals, found by this check. It is how a file becomes proven.
	Matched string
	// WeakChecksum says the project publishes only an MD5 or SHA-1, which
	// can't prove a file is the project's (v0.8.10).
	WeakChecksum bool
}

// Report is the state of every image on a target.
type Report struct {
	Target   string
	Profile  scan.Profile
	Items    []Item
	Trash    []scan.Trash
	Problems []scan.Problem
	// Checked is set once the online check has run.
	Checked bool
	// CheckedAt is when the oldest answer the report rests on was given.
	// A check that reused yesterday's answers says yesterday.
	CheckedAt time.Time
}

// Offline builds a report from a scan and the target's state, without the
// network. Call it after st.RecordScan.
func Offline(res *scan.Result, st *state.State, cat *catalog.Catalog) *Report {
	r := &Report{Target: res.Root, Profile: res.Profile, Trash: res.Trash, Problems: res.Problems}
	found := map[string]bool{}
	for _, f := range res.Files {
		it := Item{Path: f.Path, Size: f.Size, Kind: f.Kind, ModTime: f.ModTime}
		rec := st.Files[f.Path]
		it.Added = addedAt(f, rec)
		it.Placed = !rec.PlacedAt.IsZero()
		it.Origin, it.Before, it.Hashed, it.SHA256 = rec.Origin, rec.Before, rec.SHA256 != "", rec.SHA256
		if e := cat.Entry(rec.Entry); e != nil {
			it.Entry, it.Version, it.Assigned = e, rec.Version, rec.Assigned
			found[e.ID] = true
		}
		switch {
		case it.Entry == nil:
			it.Status = Unrecognized
			if len(f.Matches) > 1 {
				var ids []string
				for _, m := range f.Matches {
					ids = append(ids, m.Entry.ID)
				}
				it.Note = "matches several catalog entries: " + strings.Join(ids, ", ")
			}
		case !f.Bootable && res.Profile.Boots():
			it.Status = NotBootable
			it.Note = notBootableNote(it.Entry, res.Profile)
		case it.Entry.Source.Type == catalog.SourceManual:
			it.Status = Manual
			if rec.SHA256 != "" && slices.Contains(it.Entry.KnownHashes, rec.SHA256) {
				it.Note = "matches a known-good hash"
			}
		default:
			it.Status = NotChecked
		}
		r.Items = append(r.Items, it)
	}
	for _, id := range st.Missing() {
		if e := cat.Entry(id); e != nil && !found[id] {
			r.Items = append(r.Items, Item{Entry: e, Status: Missing})
		}
	}
	markOlderCopies(r.Items)
	r.sort()
	return r
}

func (r *Report) sort() {
	slices.SortStableFunc(r.Items, func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(slices.Index(order, a.Status), slices.Index(order, b.Status)),
			strings.Compare(a.Name(), b.Name()),
			strings.Compare(a.Path, b.Path),
		)
	})
}

// Name is the item's track name, or its filename when unrecognized.
func (it Item) Name() string {
	if it.Entry != nil {
		return it.Entry.Name
	}
	return path.Base(it.Path)
}

// Counts returns how many items have each status.
func (r *Report) Counts() map[Status]int {
	counts := map[Status]int{}
	for _, it := range r.Items {
		counts[it.Status]++
	}
	return counts
}

// Order returns statuses in the order reports list them.
func Order() []Status {
	return slices.Clone(order)
}

// addedAt works out when a file arrived in the folder: the system's own
// record where it keeps one (Windows, and network shares), else when
// isoshelf put it there, else when a scan first found it. A file copied in
// keeps its old modification time, so that is never used.
func addedAt(f scan.File, rec state.FileRecord) time.Time {
	for _, t := range []time.Time{f.Created, rec.PlacedAt, rec.FirstSeen} {
		if !t.IsZero() {
			return t
		}
	}
	return time.Time{}
}
