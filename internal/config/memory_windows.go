package config

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func totalMemory() uint64 {
	// MEMORYSTATUSEX, of which only the total is read.
	var status struct {
		length       uint32
		memoryLoad   uint32
		totalPhys    uint64
		availability [6]uint64
	}
	status.length = uint32(unsafe.Sizeof(status))
	ok, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&status)))
	if ok == 0 {
		return 0
	}
	return status.totalPhys
}
