package state

import (
	"os"

	"golang.org/x/sys/windows"
)

// Flock blocks until it holds an exclusive lock on f. Closing f releases it.
func Flock(f *os.File) error {
	// The lock covers the first byte, which need not exist.
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, new(windows.Overlapped))
}
