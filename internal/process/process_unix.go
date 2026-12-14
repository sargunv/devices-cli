//go:build unix

package process

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Detach makes cmd start in its own session, which keeps it running after
// devices-cli exits and out of the terminal's signals, and makes it a process
// group to stop.
func Detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// commandLine returns the command line of pid, or false when no process has
// the ID.
func commandLine(pid int) (string, bool) {
	out, err := exec.Command("ps", "-ww", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	return strings.TrimSpace(string(out)), err == nil
}

func groupMatches(pgid int, pattern string) bool {
	return exec.Command("pgrep", "-g", strconv.Itoa(pgid), "-f", pattern).Run() == nil
}

// StopGroup sends SIGTERM to the process group pgid, then SIGKILL if it
// outlives timeout, and waits until the group is gone.
func StopGroup(pgid int, timeout time.Duration) error {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		if err := syscall.Kill(-pgid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		if WaitGone(pgid, timeout) {
			return nil
		}
	}
	return fmt.Errorf("process group %d survived SIGKILL", pgid)
}

// WaitGone waits up to timeout for the process group pgid to end.
func WaitGone(pgid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}
