// Package process holds the helpers that kinds share for the device processes
// they launch: each runs in its own process group and is recognized by its
// command line. Windows has no process groups, so a group there is a process
// and its descendants.
package process

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Running reports whether pid runs a command line that contains every one of
// the substrings, so a reused process ID does not count. A process that is
// replacing its program, as the Android emulator does, briefly shows no
// command line, so a mismatch is checked once more.
func Running(pid int, substrings ...string) bool {
	if pid <= 0 {
		return false
	}
	for attempt := 0; ; attempt++ {
		line, ok := commandLine(pid)
		if !ok {
			return false
		}
		if containsAll(" "+line+" ", substrings) {
			return true
		}
		if attempt == 1 {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// GroupRunning reports whether the process group pgid has a process whose
// command line matches the regular expression pattern. As in Running, a miss
// is checked once more unless the group is gone.
func GroupRunning(pgid int, pattern string) bool {
	if pgid <= 0 {
		return false
	}
	for attempt := 0; ; attempt++ {
		if groupMatches(pgid, pattern) {
			return true
		}
		if attempt == 1 || WaitGone(pgid, 0) {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func containsAll(s string, substrings []string) bool {
	for _, sub := range substrings {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// Bindable reports whether a TCP port on 127.0.0.1 is free.
func Bindable(port int) bool {
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

// LogTail returns the last lines of a log, introduced for an error message,
// or nothing when the log cannot be read.
func LogTail(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	lines = lines[max(0, len(lines)-20):]
	return fmt.Sprintf("; the end of %s:\n%s", path, strings.Join(lines, "\n"))
}
