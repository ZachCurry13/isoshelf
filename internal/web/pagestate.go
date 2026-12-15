package web

import (
	"time"

	"github.com/ZachCurry13/isoshelf/internal/appupdate"
	"github.com/ZachCurry13/isoshelf/internal/check"
	"github.com/ZachCurry13/isoshelf/internal/settings"
	"github.com/ZachCurry13/isoshelf/internal/space"
	"github.com/ZachCurry13/isoshelf/internal/state"
)

// stateJSON is everything the page shows.
type stateJSON struct {
	Version string `json:"version"`
	// ReleaseNotes is where to read what this version changed: its release
	// notes, which are its changelog section, or the whole changelog for a
	// build that isn't a release (v0.8.8).
	ReleaseNotes string `json:"release_notes"`
	// System is where this isoshelf runs, for the Version row in Settings.
	System   systemJSON `json:"system"`
	Portable bool       `json:"portable"`
	// Server is true when isoshelf answers to more than localhost - a NAS,
	// a container, anything somebody opens from another machine. The page
	// uses it to name the browser tab, because somebody running one on their
	// desktop and one on their NAS has two tabs called the same thing.
	Server bool `json:"server"`
	// TestBoot says whether an image can be tried in QEMU from here, and
	// which one is running.
	TestBoot testBootJSON `json:"test_boot"`
	Target   string       `json:"target"`
	// Pinned lists the folder's pinned files, by path.
	Pinned    []string               `json:"pinned"`
	Profile   string                 `json:"profile"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
	Run       *runJSON               `json:"run,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Warnings  []string               `json:"warnings"`
	Report    *check.ReportJSON      `json:"report,omitempty"`
	Tracks    map[string]state.Track `json:"tracks"`
	UsualSet  []string               `json:"usual_set"`
	Recent    []rememberedJSON       `json:"recent_targets"`
	Bookmarks []string               `json:"bookmarks"`
	// OldFiles is what happens to the copy an update replaces. A pinned
	// file is kept whatever it says.
	OldFiles string `json:"old_files,omitempty"`
	// AutoCheck is whether isoshelf checks for updates by itself, and
	// AppUpdateCheck whether it looks for a newer isoshelf.
	AutoCheck      bool `json:"auto_check"`
	AppUpdateCheck bool `json:"app_update_check"`
	// AllowDownloads is whether each row has a Download button.
	AllowDownloads bool `json:"allow_downloads"`
	// AutoUpdate is whether isoshelf updates the images by itself, and
	// AutoUpdateEvery how often.
	AutoUpdate      bool   `json:"auto_update"`
	AutoUpdateEvery string `json:"auto_update_every"`
	// AutoUpdateWindow, NoticeURL and AutoRename are what Settings shows for
	// the hours, the notice and renaming by itself.
	AutoUpdateWindow string `json:"auto_update_window"`
	NoticeURL        string `json:"notice_url"`
	// NoticeError is why the last notice wasn't delivered, when it wasn't.
	NoticeError string `json:"notice_error,omitempty"`
	// TestBootOnServer is the switch that lets a server run Test boot.
	TestBootOnServer bool `json:"test_boot_on_server"`
	// Torrent is the hand-off to qBittorrent: its settings and what is going.
	Torrent torrentStateJSON `json:"torrent"`
	// Sets are the named groups of images that can fill a folder.
	Sets       []setJSON `json:"sets"`
	AutoRename bool      `json:"auto_rename"`
	// AskAutoUpdate is set in a container until somebody has said whether
	// the images should update by themselves (v0.7.0): an app on a NAS is
	// left running for months, and nobody finds a switch they weren't told
	// about. Until then it is off, like everywhere else.
	AskAutoUpdate bool `json:"ask_auto_update,omitempty"`

	// ArchiveAfter is how many days a file waits in the archive before
	// isoshelf deletes it, 0 for never, and ArchiveDue is what the next
	// sweep would take at that setting - so Settings can say what will
	// happen before it happens.
	ArchiveAfter int `json:"archive_after"`
	// DownloadLimit is the most to download at in megabits a second, or 0 for
	// no limit.
	DownloadLimit   int   `json:"download_limit"`
	ArchiveDue      int   `json:"archive_due"`
	ArchiveDueBytes int64 `json:"archive_due_bytes"`
	// CheckedAt is when the oldest answer the report rests on was given, so
	// the page can say how fresh it really is rather than when it last drew.
	CheckedAt *time.Time `json:"checked_at,omitempty"`
	// Appearance is how the page should look: the answers in Settings.
	Appearance settings.Appearance `json:"appearance"`
	// ConfigDir is where isoshelf keeps its own files. Settings shows it so
	// nobody has to hunt for it.
	ConfigDir string `json:"config_dir,omitempty"`
	// Records is where this folder's records are kept.
	Records recordsJSON `json:"records"`
	// SelfUpdate is isoshelf updating its own program.
	SelfUpdate selfUpdateJSON `json:"self_update"`
	// Peer is the other isoshelf this one looks at before the internet, and
	// whether this one shares its own images.
	Peer peerJSON `json:"peer"`
	// Login is the username and password, for Settings to show and change.
	Login     loginJSON         `json:"login"`
	Removed   removedJSON       `json:"removed"`
	Catalog   catalogStatusJSON `json:"catalog"`
	AppUpdate *appupdate.Notice `json:"app_update,omitempty"`
	// ReportURL is where a missing image can be reported.
	ReportURL string `json:"report_url,omitempty"`
	// Space is the room left in the folder, when the disk says.
	Space *spaceJSON `json:"space,omitempty"`
	// FolderChanged is set when the folder has been written to since the last
	// scan, so the page can offer to look again.
	FolderChanged bool `json:"folder_changed,omitempty"`
	// Downloads is the download queue: the one running, the ones waiting and
	// the ones that ended.
	Downloads downloadsJSON `json:"downloads"`
}

// spaceJSON is the room left where images are kept.
type spaceJSON struct {
	Free  int64 `json:"free"`
	Total int64 `json:"total"`
}

// removedJSON describes what waits in .isoshelf/removed.
type removedJSON struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
}

type runJSON struct {
	Kind  string `json:"kind"`
	Stage string `json:"stage"`
	File  string `json:"file,omitempty"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Item  int    `json:"item,omitempty"`
	Items int    `json:"items,omitempty"`
}

// rememberedJSON is one folder isoshelf remembers: where it is, when it was last
// looked at, and what it held then. The numbers are what the last scan saw,
// not what is there now - the drive may not even be plugged in.
type rememberedJSON struct {
	Path     string    `json:"path"`
	ID       string    `json:"id"`
	LastUsed time.Time `json:"last_used,omitzero"`
	Files    int       `json:"files,omitempty"`
	Bytes    int64     `json:"bytes,omitempty"`
}

// warningsLocked is what the page should say, including the one line about a
// download isoshelf started by itself. s.mu must be held.
func (s *Server) warningsLocked() []string {
	out := s.warnings
	if s.autoNote != "" {
		out = append([]string{s.autoNote}, out...)
	}
	// Said every time the page loads, not once at startup: somebody being
	// signed out repeatedly needs the reason in front of them, and this one
	// stays true until the folder's permissions are fixed.
	if note := s.sessionKeyNote(); note != "" {
		out = append([]string{note}, out...)
	}
	return out
}

// stateLocked builds the page state; s.mu must be held.
func (s *Server) stateLocked(recent []rememberedJSON, room space.Usage) stateJSON {
	saved := s.loadSettings()
	out := stateJSON{
		Version:          s.cfg.Version,
		ReleaseNotes:     releaseNotes(s.cfg.Version),
		System:           s.systemLocked(),
		Portable:         s.cfg.Dirs.Portable,
		Server:           s.cfg.AnyHost,
		TestBoot:         s.testBootLocked(),
		Target:           s.target,
		Error:            s.lastErr,
		Warnings:         nonNil(s.warningsLocked()),
		Tracks:           map[string]state.Track{},
		UsualSet:         []string{},
		Pinned:           []string{},
		Recent:           recent,
		Bookmarks:        nonNil(saved.Bookmarks),
		OldFiles:         saved.OldFiles,
		AutoCheck:        settings.On(saved.AutoCheck),
		AppUpdateCheck:   settings.On(saved.AppUpdateCheck),
		AllowDownloads:   saved.AllowDownloads != nil && *saved.AllowDownloads,
		AutoUpdate:       saved.AutoUpdate != nil && *saved.AutoUpdate,
		AutoUpdateEvery:  settings.CleanEvery(saved.AutoUpdateEvery),
		AutoUpdateWindow: settings.CleanWindow(saved.AutoUpdateWindow),
		NoticeURL:        settings.CleanNoticeURL(saved.NoticeURL),
		NoticeError:      s.noticeErr,
		Sets:             s.setsJSON(saved),
		TestBootOnServer: saved.TestBootOnServer,
		Torrent:          s.torrentStateLocked(saved),
		AutoRename:       saved.AutoRename,
		AskAutoUpdate:    s.cfg.SelfUpdate.Container && saved.AutoUpdate == nil,
		ArchiveAfter:     cleanArchiveAfter(saved.ArchiveAfter),
		DownloadLimit:    settings.CleanDownloadLimit(saved.DownloadLimit),
		Appearance:       saved.Appearance,
		ConfigDir:        s.cfg.Dirs.Config,
		Records:          s.recordsLocked(saved),
		SelfUpdate:       s.selfUpdateLocked(),
		Peer:             s.peerInfo(saved),
		Removed:          s.removedInfo(s.target),
		Catalog:          s.catalogStatusLocked(),
		ReportURL:        "https://github.com/" + appupdate.Repo + "/issues/new",
		AppUpdate:        s.notice,
		Downloads:        s.downloadsLocked(),
	}
	if room.Known() {
		out.Space = &spaceJSON{Free: room.Free, Total: room.Total}
	}
	if s.st != nil {
		out.Profile = string(s.st.Profile)
		out.Tracks = s.st.Tracks
		out.UsualSet = nonNil(s.st.UsualSet())
		out.Pinned = nonNil(s.st.Pinned())
	}
	if s.report != nil {
		j := s.report.JSON()
		out.Report = &j
		if !s.report.CheckedAt.IsZero() {
			at := s.report.CheckedAt
			out.CheckedAt = &at
		}
		t := s.updatedAt
		out.UpdatedAt = &t
	}
	// Run is the scan's own progress card. A download's progress rides with
	// the download itself, in downloadsJSON.Current.
	if s.scanning != nil {
		out.Run = &runJSON{
			Kind:  s.scanning.kind,
			Stage: string(s.scanning.progress.Stage),
			File:  s.scanning.progress.File,
			Done:  s.scanning.progress.Done,
			Total: s.scanning.progress.Total,
			Item:  s.scanning.progress.Item,
			Items: s.scanning.progress.Items,
		}
	}
	// What the archive timer would take on its next sweep, so Settings can
	// say what will happen before it happens rather than afterwards.
	if out.ArchiveAfter > 0 {
		names, bytes := staleArchived(s.target, s.st, out.ArchiveAfter, s.cfg.Now())
		out.ArchiveDue, out.ArchiveDueBytes = len(names), bytes
	}
	return out
}
