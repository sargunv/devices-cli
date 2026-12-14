//go:build unix

package state

import (
	"errors"
	"os"
	"syscall"
)

// Flock blocks until it holds an exclusive lock on f. Closing f releases it.
func Flock(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
