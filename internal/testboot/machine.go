package testboot

import (
	"os"
	"runtime"

	"github.com/ZachCurry13/isoshelf/internal/space"
)

// How big the pretend computer is: as near an ordinary PC as this one can
// spare, so a live system feels the way it would, and its installer has a
// drive to go on.

const (
	// DiskSize is the empty drive, when there is room for what it could write.
	DiskSize   = 32 << 30
	smallest   = 8 << 30 // a smaller drive is no use to an installer
	keepFree   = 4 << 30 // left alone in the folder the drive is kept in
	diskPrefix = "testdisk-"
)

// memoryFor is the test computer's memory in megabytes, given how many bytes
// this computer has to spare (0 when it can't tell).
func memoryFor(free int64) int {
	switch {
	case free >= 16<<30:
		return 8192
	case free >= 6<<30:
		return 4096
	}
	return 2048
}

func cpus() int { return max(2, min(4, runtime.NumCPU())) }

// diskFor is how big an empty drive fits in a folder with left bytes of room,
// 0 for none. The drive only takes room as it is written, so this is the most
// a test could ever use.
func diskFor(left int64) int64 {
	size := min(int64(DiskSize), left-keepFree) / cluster * cluster
	if size < smallest {
		return 0
	}
	return size
}

// newDisk makes the empty drive in dir, or returns "" when there isn't room.
func newDisk(dir string) (string, error) {
	if dir == "" {
		dir = os.TempDir()
	}
	size := int64(DiskSize)
	if u, err := space.Of(dir); err == nil && u.Known() {
		size = diskFor(u.Left())
	}
	if size == 0 {
		return "", nil
	}
	return throwaway(dir, diskPrefix, "", size)
}
