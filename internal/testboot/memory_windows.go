package testboot

import (
	"syscall"
	"unsafe"
)

var globalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

// freeMemory is the physical memory Windows says is available, in bytes.
func freeMemory() int64 {
	status := struct {
		length, load                                  uint32
		total, available                              uint64
		pageTotal, pageFree, virtTotal, virtFree, ext uint64
	}{}
	status.length = uint32(unsafe.Sizeof(status))
	if ret, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status))); ret == 0 {
		return 0
	}
	return int64(status.available)
}
