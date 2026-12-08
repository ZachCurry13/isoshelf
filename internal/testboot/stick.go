package testboot

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
)

// A disk image is the stick itself, so the test gives it a stick of a usual
// size: some systems (Tails) refuse to run from one as small as their file.
// The stick is a qcow2 file laid over the image: reads come from the image,
// writes stay in the file, and the image is never opened for writing. It is
// written here because the container image and many installs have QEMU
// without its qemu-img tool.

const (
	// StickSize is how big the pretend stick is, unless the image is bigger.
	StickSize   = 16 << 30
	clusterBits = 16
	cluster     = 1 << clusterBits
	stickPrefix = "teststick-"
)

// newStick makes the overlay in dir ("" for the system's temporary folder) and
// returns its path. Ones a stopped isoshelf left behind are removed first.
func newStick(image, dir string) (string, error) {
	info, err := os.Stat(image)
	if err != nil {
		return "", err
	}
	if len(image) > 1023 {
		return "", errors.New("the image's path is too long to test")
	}
	size := max(int64(StickSize), (info.Size()+cluster-1)/cluster*cluster)
	if dir == "" {
		dir = os.TempDir()
	}
	return throwaway(dir, stickPrefix, image, size)
}

// throwaway writes a qcow2 in dir for one test, after removing any with the
// same prefix that a stopped isoshelf left behind.
func throwaway(dir, prefix, backing string, size int64) (string, error) {
	// shortcut: one test at a time per isoshelf; two sharing a folder would
	// remove each other's file, which only matters on Windows.
	old, _ := filepath.Glob(filepath.Join(dir, prefix+"*.qcow2"))
	for _, p := range old {
		os.Remove(p)
	}
	f, err := os.CreateTemp(dir, prefix+"*.qcow2")
	if err != nil {
		return "", err
	}
	_, err = f.Write(overlay(backing, size))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// overlay is an empty qcow2 (version 3) of size bytes, laid over the raw file
// at backing unless that is "": four clusters holding the header, the reference table, one
// reference block and the first-level table.
func overlay(backing string, size int64) []byte {
	b := make([]byte, 4*cluster)
	be := binary.BigEndian
	const header, nameAt = 104, 104 + 16 + 8
	perEntry := int64(cluster) * (cluster / 8)

	copy(b, "QFI\xfb")
	be.PutUint32(b[4:], 3)
	be.PutUint32(b[20:], clusterBits)
	be.PutUint64(b[24:], uint64(size))
	be.PutUint32(b[36:], uint32((size+perEntry-1)/perEntry))
	be.PutUint64(b[40:], 3*cluster)
	be.PutUint64(b[48:], cluster)
	be.PutUint32(b[56:], 1)
	be.PutUint32(b[96:], 4) // 16-bit reference counts
	be.PutUint32(b[100:], header)
	if backing != "" {
		be.PutUint64(b[8:], nameAt)
		be.PutUint32(b[16:], uint32(len(backing)))
		// Says the file underneath is raw, so QEMU never guesses from its bytes.
		be.PutUint32(b[header:], 0xE2792ACA)
		be.PutUint32(b[header+4:], 3)
		copy(b[header+8:], "raw")
		copy(b[nameAt:], backing)
	}

	be.PutUint64(b[cluster:], 2*cluster)
	for i := range 4 {
		be.PutUint16(b[2*cluster+2*i:], 1)
	}
	return b
}
