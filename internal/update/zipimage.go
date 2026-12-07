package update

import (
	"archive/zip"
	"errors"
	"fmt"
	"path"
	"strings"
)

// zipMember is the one image a zip file holds. A zip is a folder of files,
// so unpacking it blindly could write anything anywhere; isoshelf unpacks only
// an archive with exactly one image file in it, and writes only that file,
// under its own plain name (never a path from inside the archive).
func zipMember(full string) (*zip.File, error) {
	zr, err := zip.OpenReader(full)
	if err != nil {
		return nil, fmt.Errorf("the zip file can't be read (%v)", err)
	}
	defer zr.Close()
	var images []*zip.File
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() && isImageName(path.Base(strings.ReplaceAll(f.Name, `\`, "/"))) {
			images = append(images, f)
		}
	}
	switch len(images) {
	case 1:
		m := *images[0]
		return &m, nil
	case 0:
		return nil, errors.New("there is no image file inside it")
	}
	return nil, fmt.Errorf("it holds %d image files, and isoshelf unpacks only one that holds a single image", len(images))
}
