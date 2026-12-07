package check

import (
	"path"
	"strings"

	"github.com/ZachCurry13/isoshelf/internal/sniff"
)

// bootCheck says in words why a file is unlikely to boot, or "" when nothing
// looks wrong. It reads nothing new: the scan already looked at the start of
// every file. It can't prove an image boots (Test boot is for that); it
// catches the common ways a download goes wrong - an empty file, or an .iso
// whose content isn't a CD image because the download stopped early or saved
// an error page.
func bootCheck(it Item) string {
	if it.Path == "" || it.Status == NotBootable {
		return ""
	}
	switch {
	case it.Size == 0:
		return "This file is empty, so it can't boot. Download it again."
	case strings.EqualFold(path.Ext(it.Path), ".iso") && it.Kind == sniff.Unknown:
		return "This .iso doesn't start like a CD image, so it may be incomplete or damaged. Check it against its checksum, or download it again."
	}
	return ""
}
