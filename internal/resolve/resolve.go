// Package resolve turns an entry's latest release into the exact file: its
// name, where to download it, and its published checksum.
package resolve

import (
	"context"
	"errors"
	"fmt"
	"html"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ZachCurry13/isoshelf/internal/catalog"
	"github.com/ZachCurry13/isoshelf/internal/remote"
	"github.com/ZachCurry13/isoshelf/internal/source"
	"github.com/ZachCurry13/isoshelf/internal/verify"
	"github.com/ZachCurry13/isoshelf/internal/version"
)

// ErrNoArtifact means the entry has nothing to download: it's manual or
// check-only.
var ErrNoArtifact = errors.New("entry has nothing to download")

// Artifact is a resolved file.
type Artifact struct {
	Filename string
	// URLs are download locations: the official one first, then mirrors.
	URLs []string
	// Size is the size in bytes, if the source says (GitHub does).
	Size int64
	// Checksum is the published checksum, or nil if none is published, in
	// which case a download is "unverified".
	Checksum *verify.Checksum
	// ChecksumURL is where the checksum came from.
	ChecksumURL string
	// Signed is the address of the signature that proved the checksum file,
	// or (with ImageSignature) the one the image itself must carry; empty
	// when the project signs neither.
	Signed string
	// TorrentURL is the project's own .torrent for Filename, when the catalog
	// names one.
	TorrentURL string
	// ImageSignature is a detached signature over the image, checked once it
	// has downloaded and before it is placed (signature = "image").
	ImageSignature []byte
}

// Resolve finds the file for rel, the latest release of entry e.
func Resolve(ctx context.Context, client *remote.Client, e *catalog.Entry, rel *source.Release) (*Artifact, error) {
	if rel.Asset != nil {
		a := &Artifact{Filename: rel.Asset.Name, URLs: []string{rel.Asset.URL}, Size: rel.Asset.Size}
		if rel.Asset.SHA256 != "" {
			a.Checksum = &verify.Checksum{Name: rel.Asset.Name, Algorithm: verify.SHA256, Hex: rel.Asset.SHA256}
			a.ChecksumURL = "https://api.github.com/repos/" + e.Source.Repo + "/releases"
		}
		return a, nil
	}
	spec := e.Artifact
	if spec == nil || e.Source.Type == catalog.SourceManual {
		return nil, ErrNoArtifact
	}

	vars := map[string]string{"version": rel.Version, "cycle": rel.Cycle, "tag": rel.Tag}
	base, err := expandURL(nil, spec.Base, vars)
	if err != nil {
		return nil, fmt.Errorf("artifact.base: %w", err)
	}
	fileRE, err := catalog.ExpandRegexp(spec.File, vars)
	if err != nil {
		return nil, fmt.Errorf("artifact.file: %w", err)
	}

	a := &Artifact{}
	// The file is found first when the checksum's name depends on it: its
	// whole name ({file}), or a named group in artifact.file (v0.8.9, #6 -
	// Fedora's checksum is named after a compose only the file name has).
	groups := fileRE.SubexpNames()
	needFile := spec.Manifest == ""
	for _, p := range catalog.Placeholders(spec.Manifest) {
		needFile = needFile || p == "file" || slices.Contains(groups, p)
	}
	if needFile {
		// A listing that matched the whole filename has already said which
		// file it is, which matters where the download folder can't be
		// listed. Otherwise the folder is read to find it.
		if name := path.Base(rel.Matched); rel.Matched != "" && fileRE.MatchString(name) {
			a.Filename = name
		} else if a.Filename, err = findInIndex(ctx, client, base, fileRE); err != nil {
			return nil, err
		}
		vars["file"] = a.Filename
		if m := fileRE.FindStringSubmatch(a.Filename); m != nil {
			for i, name := range groups {
				if name != "" {
					vars[name] = m[i]
				}
			}
		}
	}

	if spec.Manifest != "" {
		manifestURL, err := expandURL(base, spec.Manifest, vars)
		if err != nil {
			return nil, fmt.Errorf("artifact.manifest: %w", err)
		}
		resp, err := client.Get(ctx, manifestURL.String())
		if err != nil {
			return nil, err
		}
		if resp.URL.Host != manifestURL.Host {
			return nil, fmt.Errorf("checksum file %s redirected to %s; checksums must come from the official site", manifestURL, resp.URL.Host)
		}
		body, err := checkSigned(ctx, client, spec, base, manifestURL, vars, resp.Body, a)
		if err != nil {
			return nil, err
		}
		checksums := verify.ParseManifest(body)
		if a.Filename == "" {
			var names []string
			for _, c := range checksums {
				names = append(names, c.Name)
			}
			a.Filename = newest(names, fileRE)
			// A checksum file that names no file (v0.8.10) leaves the name to
			// what the listing matched, when that was the image itself.
			if name := path.Base(rel.Matched); a.Filename == "" && rel.Matched != "" && fileRE.MatchString(name) {
				a.Filename = name
			}
			// Or, when the listing only matched the checksum file, to the name the
			// pattern itself spells out once the version is filled in. Only for a
			// checksum file that names no file at all: one that names others and
			// leaves this one out has told us something.
			if a.Filename == "" && !anyNamed(checksums) {
				if name, ok := catalog.LiteralFile(spec.File, vars); ok {
					a.Filename = name
				}
			}
			if a.Filename == "" {
				return nil, fmt.Errorf("no file matching %q in %s", fileRE, manifestURL)
			}
		}
		c, ok := verify.Strongest(checksums, a.Filename)
		if !ok {
			return nil, fmt.Errorf("%s has no checksum for %s", manifestURL, a.Filename)
		}
		a.Checksum, a.ChecksumURL = &c, manifestURL.String()
	}

	if spec.Signature == catalog.SignatureImage {
		if err := fetchImageSignature(ctx, client, spec, base, vars, a); err != nil {
			return nil, err
		}
	}

	if spec.Torrent != "" {
		tv := maps.Clone(vars)
		tv["file"] = a.Filename
		if m := fileRE.FindStringSubmatch(a.Filename); m != nil {
			for i, name := range groups {
				if name != "" {
					tv[name] = m[i]
				}
			}
		}
		// An address that can't be built just means no torrent for this one.
		if u, err := expandURL(base, spec.Torrent, tv); err == nil {
			a.TorrentURL = u.String()
		}
	}

	fileRef := &url.URL{Path: a.Filename}
	a.URLs = append(a.URLs, base.ResolveReference(fileRef).String())
	for _, m := range spec.Mirrors {
		mirror, err := expandURL(nil, m, vars)
		if err != nil {
			return nil, fmt.Errorf("artifact.mirrors: %w", err)
		}
		a.URLs = append(a.URLs, mirror.ResolveReference(fileRef).String())
	}
	return a, nil
}

// expandURL expands a URL template and resolves it against base, if given.
func expandURL(base *url.URL, tmpl string, vars map[string]string) (*url.URL, error) {
	s, err := catalog.Expand(tmpl, vars)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, err
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	return u, nil
}

var hrefPattern = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+)["']`)

// findInIndex reads the directory index at dir and returns the newest file
// whose name matches fileRE.
func findInIndex(ctx context.Context, client *remote.Client, dir *url.URL, fileRE *regexp.Regexp) (string, error) {
	resp, err := client.Get(ctx, dir.String())
	if err != nil {
		return "", err
	}
	var names []string
	for _, m := range hrefPattern.FindAllStringSubmatch(string(resp.Body), -1) {
		ref, err := url.Parse(html.UnescapeString(m[1]))
		if err != nil || strings.HasSuffix(ref.Path, "/") {
			continue // not a URL, or a folder
		}
		names = append(names, path.Base(ref.Path))
	}
	name := newest(names, fileRE)
	if name == "" {
		return "", fmt.Errorf("no file matching %q in %s", fileRE, dir)
	}
	return name, nil
}

// newest returns the name matching re that sorts last as a version, or "".
func newest(names []string, re *regexp.Regexp) string {
	var best string
	for _, n := range names {
		if re.MatchString(n) && (best == "" || version.Compare(n, best) > 0) {
			best = n
		}
	}
	return best
}

// anyNamed reports whether any line of a checksum file says which file it is for.
func anyNamed(checksums []verify.Checksum) bool {
	for _, c := range checksums {
		if c.Name != "" {
			return true
		}
	}
	return false
}
