package testboot

import (
	"os"
	"strconv"
	"strings"
)

// freeMemory is what could be used without swapping, in bytes: the computer's
// own figure, or less when a container has been given a limit of its own.
func freeMemory() int64 {
	free := field("/proc/meminfo", "MemAvailable:") * 1024
	limit := number("/sys/fs/cgroup/memory.max") // "max" reads as 0
	if limit > 0 {
		used := number("/sys/fs/cgroup/memory.current") - field("/sys/fs/cgroup/memory.stat", "inactive_file")
		free = min(free, limit-used)
	}
	return max(free, 0)
}

func number(path string) int64 {
	b, _ := os.ReadFile(path)
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return n
}

func field(path, name string) int64 {
	b, _ := os.ReadFile(path)
	for line := range strings.Lines(string(b)) {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == name {
			n, _ := strconv.ParseInt(f[1], 10, 64)
			return n
		}
	}
	return 0
}
