package web

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// cssFiles returns every stylesheet in static/css, by file name.
func cssFiles(t *testing.T) map[string]string {
	t.Helper()
	entries, err := fs.ReadDir(staticFiles, "static/css")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".css") {
			out[e.Name()] = readStatic(t, "css/"+e.Name())
		}
	}
	return out
}

// allCSS is every stylesheet in one string, for a check that only needs to
// find a rule and doesn't care which file it lives in.
func allCSS(t *testing.T) string {
	t.Helper()
	var all strings.Builder
	for _, css := range cssFiles(t) {
		all.WriteString(css)
		all.WriteString("\n")
	}
	return all.String()
}

// read returns one of the embedded static files.
func readStatic(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(staticFiles, "static/"+name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// scripts are the page's own JavaScript files, in the order index.html loads
// them. Everything below checks all of them: a mistake in the newer file
// leaves just as blank a page as one in the older.
var scripts = []string{
	"icons.js", "jumpnav.js", "app.js", "format.js", "render.js", "images.js", "filters.js", "logotile.js", "menus.js", "imagerow.js", "summary.js", "details.js", "checklist.js", "downloads.js", "dockitems.js", "dockkeys.js", "dockprogress.js", "notices.js", "blankslate.js", "actions.js", "catalog.js", "identify.js", "missing.js", "origin.js", "fromserver.js", "dismiss.js", "older.js", "bootable.js", "rfb.js", "screenwindow.js", "testboot.js", "duplicates.js", "folders.js", "drivelist.js", "sets.js", "thisfolder.js", "archive.js", "settings.js",
	"settinglist.js", "updatesettings.js", "access.js", "torrents.js", "records.js", "upload.js", "report.js", "selfupdate.js", "history.js", "system.js",
}

// There is no JavaScript engine in these tests, so the page scripts can't be
// run. These checks catch the mistakes that would otherwise only show up as a
// blank page in front of someone: a script that lost its first line to a bad
// edit, or code reaching for an element that isn't there.
func TestPageScriptsAreWellFormed(t *testing.T) {
	for _, name := range scripts {
		js := readStatic(t, name)
		if !strings.HasPrefix(js, `"use strict";`) {
			first, _, _ := strings.Cut(js, "\n")
			t.Errorf("%s should start with \"use strict\"; it starts with %q", name, first)
		}
		if n := strings.Count(js, "{") - strings.Count(js, "}"); n != 0 {
			t.Errorf("%s has %d unclosed braces", name, n)
		}
		if n := strings.Count(js, "(") - strings.Count(js, ")"); n != 0 {
			t.Errorf("%s has %d unclosed brackets", name, n)
		}
	}
}

// Every script the page loads has to be one isoshelf actually ships, and
// every script it ships has to be one the page loads.
func TestPageLoadsEveryScript(t *testing.T) {
	html := readStatic(t, "index.html")
	for _, name := range scripts {
		if !strings.Contains(html, `src="/static/`+name+`"`) {
			t.Errorf("index.html doesn't load %s", name)
		}
		if _, err := fs.ReadFile(staticFiles, "static/"+name); err != nil {
			t.Errorf("%s isn't there: %v", name, err)
		}
	}
	found, err := fs.Glob(staticFiles, "static/*.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range found {
		name := strings.TrimPrefix(path, "static/")
		// The style guide is its own page, with its own script (see css_test.go).
		if !slices.Contains(scripts, name) && name != "styleguide.js" {
			t.Errorf("static/%s is shipped but this test doesn't know about it", name)
		}
	}
}

var (
	idPattern  = regexp.MustCompile(`\bid="([^"]+)"`)
	getPattern = regexp.MustCompile(`\$\("([^"]+)"\)`)
)

func TestScriptsOnlyReachForElementsThatExist(t *testing.T) {
	html := readStatic(t, "index.html")

	var ids []string
	for _, m := range idPattern.FindAllStringSubmatch(html, -1) {
		ids = append(ids, m[1])
	}
	if len(ids) < 20 {
		t.Fatalf("only %d ids found in index.html; the check is looking in the wrong place", len(ids))
	}

	seen := map[string]bool{}
	for _, name := range scripts {
		for _, m := range getPattern.FindAllStringSubmatch(readStatic(t, name), -1) {
			id := m[1]
			if seen[id] {
				continue
			}
			seen[id] = true
			if !slices.Contains(ids, id) {
				t.Errorf("%s asks for #%s, which index.html doesn't have", name, id)
			}
		}
	}
}

// Every link opens in a new tab, and every new tab is opened safely: a page
// opened with target="_blank" can reach back through window.opener without
// rel="noopener".
func TestLinksOpenSafely(t *testing.T) {
	for _, name := range append(slices.Clone(scripts), "index.html") {
		body := readStatic(t, name)
		blanks := strings.Count(body, `target: "_blank"`) + strings.Count(body, `target="_blank"`)
		safe := strings.Count(body, `rel: "noopener noreferrer"`) + strings.Count(body, `rel="noopener noreferrer"`)
		if blanks != safe {
			t.Errorf("%s: %d links open in a new tab but %d say noopener noreferrer", name, blanks, safe)
		}
	}
}

// A grid column with a fixed minimum wider than the screen makes the whole
// page scroll sideways on a phone, which is how this was found: a catalog
// column with a 280px minimum on a 296px page. min() lets the last column
// give way instead. Cheap to write, easy to forget, so the test remembers.
func TestGridMinimumsCanGiveWayOnNarrowScreens(t *testing.T) {
	bare := regexp.MustCompile(`minmax\(\s*\d+px`)
	for name, css := range cssFiles(t) {
		for i, line := range strings.Split(css, "\n") {
			if bare.MatchString(line) {
				t.Errorf("css/%s:%d has a grid minimum that can't shrink below its own width.\n  %s\n"+
					"Write minmax(min(280px, 100%%), 1fr) so a narrower screen gets one column that fits.",
					name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// A setting that saves itself the moment it changes looks, to the person who
// changed it, like nothing happened. Every switch and list in Settings has to
// name the answer it owns, or the "Saved" mark has nothing to land on and
// that silence comes back.
func TestEverySavingSettingSaysWhichAnswerItOwns(t *testing.T) {
	// The panel is settings.js and the table it is drawn from settinglist.js;
	// the answers are named in the one and the mark drawn by the other.
	js := readStatic(t, "settings.js") + readStatic(t, "settinglist.js")
	// Each entry that saves through /api/settings does it by sending one
	// named answer; the same name has to appear in that entry's fields.
	sending := regexp.MustCompile(`\(\w+\) => \(\{ (\w+)`)
	for _, m := range sending.FindAllStringSubmatch(js, -1) {
		field := m[1]
		if !strings.Contains(js, `"`+field+`"`) {
			t.Errorf("a setting saves %q but no entry lists it in fields, so it will "+
				"save without saying so", field)
		}
	}
	// And the mark itself has to be drawn from those fields.
	for _, want := range []string{"justSaved(setting)", "saved-mark", "savedFields"} {
		if !strings.Contains(js, want) {
			t.Errorf("Settings no longer has %q, so nothing says a setting saved", want)
		}
	}
}

// Settings is read by people who don't do this for a living, and a wall of
// words is skipped rather than read. Anything that needs more than a couple
// of sentences belongs in the note under the control, where it is read at the
// moment it matters.
func TestSettingHintsStayShort(t *testing.T) {
	js := readStatic(t, "settinglist.js") + readStatic(t, "updatesettings.js")
	hints := regexp.MustCompile(`hint: ((?:"(?:[^"\\]|\\.)*"(?:\s*\+\s*)?\s*)+),`)
	joined := regexp.MustCompile(`"\s*\+\s*"`)
	const longest = 210
	found := 0
	for _, m := range hints.FindAllStringSubmatch(js, -1) {
		text := strings.Trim(joined.ReplaceAllString(m[1], ""), `"`)
		found++
		if len(text) > longest {
			t.Errorf("a setting's hint is %d characters, over %d:\n  %s\n"+
				"Say what it does in a sentence and move the rest to its note.",
				len(text), longest, text)
		}
	}
	if found < 10 {
		t.Fatalf("only found %d hints; this test has lost track of how they are written", found)
	}
}

// The look redone in v0.5.0 shows most statuses as a colored dot beside plain
// words rather than as a filled chip, which is right for somebody reading a
// long list and wrong for somebody who turned Higher contrast on. That setting
// exists for people who need the difference to shout, so under it every status
// goes back to being a filled chip.
//
// This is the kind of promise a later restyle breaks without noticing: the
// dots are a default, not the only way the page can say what a status is.
func TestHigherContrastStillFillsEveryStatusChip(t *testing.T) {
	css := allCSS(t)

	rule := regexp.MustCompile(`:root\[data-contrast="high"\] \.pill \{([^}]*)\}`)
	m := rule.FindStringSubmatch(css)
	if m == nil {
		t.Fatal(`nothing styles .pill under [data-contrast="high"]. ` +
			"Higher contrast has to put the filled chips back; see the note beside .pill.")
	}
	if !strings.Contains(m[1], "background:") {
		t.Errorf("higher contrast doesn't give a status its background back:\n %s", m[1])
	}
	if !strings.Contains(m[1], "color: var(--fg)") {
		t.Errorf("higher contrast doesn't give a status its own color back:\n %s", m[1])
	}
}

// Larger text raises one number on :root and everything else is measured in
// rem, so a width in pixels is a width that setting can't reach. The sort
// control had one, and it cut "Needs attention first" off for exactly the
// people who had asked for bigger words.
func TestTheSortControlCanGrowWithLargerText(t *testing.T) {
	css := allCSS(t)
	rule := regexp.MustCompile(`\.toolbar select \{([^}]*)\}`)
	m := rule.FindStringSubmatch(css)
	if m == nil {
		t.Skip("the sort control no longer has a width of its own")
	}
	if regexp.MustCompile(`max-width:\s*\d+px`).MatchString(m[1]) {
		t.Errorf("the sort control is capped in pixels, so Larger text clips it:\n %s\n"+
			"Measure it in em instead.", m[1])
	}
}

// The badge on each row used to show the catalog's own word for an
// architecture, which for 32-bit images is "x86" - and "x86" reads to most
// people as the ordinary kind, which is to say 64-bit. Reported by the
// maintainer as the catalog needing cleaning up; the catalog was right (all
// ten x86 entries say "(32-bit)" in their names) and the badge was wrong.
func TestTheArchitectureBadgeSaysTheBitWidth(t *testing.T) {
	js := readStatic(t, "filters.js")

	for _, want := range []string{`"x86": "32-bit"`, `"x86_64": "64-bit"`} {
		if !strings.Contains(js, want) {
			t.Errorf("ARCH_BADGE doesn't map %s; a badge reading \"x86\" is read as 64-bit", want)
		}
	}
	// Nothing may draw the raw catalog value as a badge again.
	raw := regexp.MustCompile(`class: "arch" \}, [a-z]+\.arch`)
	for _, name := range scripts {
		if m := raw.FindString(readStatic(t, name)); m != "" {
			t.Errorf("%s draws the raw architecture as a badge (%s); use archBadge()", name, m)
		}
	}
}
