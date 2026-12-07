package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/ZachCurry13/isoshelf/internal/settings"
	"github.com/ZachCurry13/isoshelf/internal/state"
)

// recheck reads every image isoshelf has a hash for and says which ones no
// longer match it. It only reads: nothing in the folder or in isoshelf's
// records changes. A file whose size or date moved since it was hashed is
// skipped, because somebody changed it on purpose and the next scan hashes it
// again; one whose size and date are the same but whose bytes differ is the
// kind of damage nobody did on purpose (a failing stick, a bad copy).
func recheck(ctx context.Context, e *env, opts options) error {
	dirs, err := findDirs(e)
	if err != nil {
		return err
	}
	target := opts.folder
	if target == "" {
		if !dirs.Portable {
			return fmt.Errorf(`which folder? For example: isoshelf recheck E:\`)
		}
		target = dirs.DefaultTarget
	}
	st, err := state.Home(settings.Load(dirs.Config).RecordsHome(target, dirs.Config)).Load(target)
	if err != nil {
		return err
	}
	var names []string
	for name, rec := range st.Files {
		if rec.SHA256 != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		fmt.Fprintln(e.stdout, "No image in this folder has a hash yet. Scan it first (isoshelf scan).")
		return nil
	}
	bad, skipped := 0, 0
	for _, name := range names {
		rec, full := st.Files[name], filepath.Join(target, filepath.FromSlash(name))
		info, err := os.Stat(full)
		switch {
		case err != nil:
			fmt.Fprintf(e.stdout, "MISSING  %s\n", name)
			bad++
			continue
		case info.Size() != rec.Size || !info.ModTime().Equal(rec.ModTime):
			skipped++
			continue
		}
		sum, err := state.HashFile(ctx, full, nil)
		if err != nil {
			return fmt.Errorf("reading %s: %w", name, err)
		}
		if sum != rec.SHA256 {
			fmt.Fprintf(e.stdout, "CHANGED  %s (same size and date as when it was hashed, but different content)\n", name)
			bad++
		} else {
			fmt.Fprintf(e.stdout, "ok       %s\n", name)
		}
	}
	fmt.Fprintf(e.stdout, "\n%d checked, %d changed or missing, %d skipped because the file was changed on purpose since.\n", len(names)-skipped, bad, skipped)
	if bad > 0 {
		return fmt.Errorf("%d file(s) don't match what isoshelf recorded", bad)
	}
	return nil
}
