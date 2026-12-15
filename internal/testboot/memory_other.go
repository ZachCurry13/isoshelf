//go:build !linux && !windows

package testboot

// freeMemory is unknown here, so a test gets the smallest computer.
func freeMemory() int64 { return 0 }
