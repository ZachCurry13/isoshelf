package scan

import (
	"path"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/sniff"
)

// Result is what a scan found.
type Result struct {
	Root    string // absolute path of the scanned folder
	Profile Profile
	// Files are the images, sorted by path.
	Files []File
	// Trash lists trash folders and how much space they use.
	Trash []Trash
	// Problems are files or folders that couldn't be read. The scan skipped
	// them and went on.
	Problems []Problem
}

// File is an image file, or a file the catalog recognizes by name.
type File struct {
	Path    string // relative to Result.Root, with / separators
	Size    int64
	ModTime time.Time
	Kind    sniff.Kind
	// Created is when the file arrived in this folder, where the system
	// says; zero where it doesn't.
	Created time.Time
	// Volume is what an optical image says about itself, when it says
	// anything: its label, who made it, and when it was built.
	Volume sniff.Volume
	// Bootable reports whether the profile lists the file's extension.
	Bootable bool
	// Matches are the catalog entries whose pattern matches the filename.
	// None means unrecognized; more than one means the catalog is ambiguous.
	Matches []catalog.Match
}

// Name returns the file's base name.
func (f File) Name() string {
	return path.Base(f.Path)
}

// Trash is a trash folder left behind by a desktop or by Windows.
type Trash struct {
	Path  string // relative to Result.Root, with / separators
	Bytes int64
}

// Problem is a file or folder that couldn't be read.
type Problem struct {
	Path string // relative to Result.Root, with / separators
	Err  error
}

func (p Problem) Error() string {
	return p.Path + ": " + p.Err.Error()
}
