package process

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Detach makes cmd start with a hidden console of its own, which keeps it
// running after devices-cli exits and out of the terminal's Ctrl+C. Unless cmd
// names a directory, it starts in the temporary directory: Windows cannot
// delete the working directory of a running process, and devices-cli usually
// runs in the owner's.
func Detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
	if cmd.Dir == "" {
		cmd.Dir = os.TempDir()
	}
}

// commandLine returns the command line of pid, or false when no process has
// the ID.
func commandLine(pid int) (string, bool) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(process)
	// The first call reports the size of the string and its header.
	var size uint32
	_ = windows.NtQueryInformationProcess(process, windows.ProcessCommandLineInformation, nil, 0, &size)
	if size == 0 {
		return "", false
	}
	buf := make([]byte, size)
	if err := windows.NtQueryInformationProcess(process, windows.ProcessCommandLineInformation, unsafe.Pointer(&buf[0]), size, &size); err != nil {
		return "", false
	}
	return (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String(), true
}

// started returns when a running process started, in a unit that only
// compares.
func started(pid uint32) (int64, bool) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(process)
	// An exited process stays open while another process holds it.
	if event, _ := windows.WaitForSingleObject(process, 0); event == windows.WAIT_OBJECT_0 {
		return 0, false
	}
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &creation, &exit, &kernel, &user); err != nil {
		return 0, false
	}
	return creation.Nanoseconds(), true
}

// group returns the running process pid and its descendants. A process keeps
// its parent's ID after the parent exits and another process takes the ID, so
// a child only counts if it started after its parent.
func group(pid int) []uint32 {
	root := uint32(pid)
	if _, ok := started(root); !ok {
		return nil
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return []uint32{root}
	}
	defer windows.CloseHandle(snapshot)
	children := map[uint32][]uint32{}
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err := windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		children[entry.ParentProcessID] = append(children[entry.ParentProcessID], entry.ProcessID)
	}
	pids := []uint32{root}
	for i := 0; i < len(pids); i++ {
		parent, _ := started(pids[i])
		for _, child := range children[pids[i]] {
			if at, ok := started(child); ok && at > parent {
				pids = append(pids, child)
			}
		}
	}
	return pids
}

func groupMatches(pgid int, pattern string) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	for _, pid := range group(pgid) {
		if line, ok := commandLine(int(pid)); ok && re.MatchString(line) {
			return true
		}
	}
	return false
}

// StopGroup terminates the process pgid and its descendants, and waits up to
// timeout until they are gone. Windows has no signal that asks a process
// without a window to exit.
func StopGroup(pgid int, timeout time.Duration) error {
	var processes []windows.Handle
	for _, pid := range group(pgid) {
		if process, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid); err == nil {
			_ = windows.TerminateProcess(process, 1)
			processes = append(processes, process)
		}
	}
	deadline := time.Now().Add(timeout)
	survived := false
	for _, process := range processes {
		wait := max(0, time.Until(deadline))
		if event, _ := windows.WaitForSingleObject(process, uint32(wait.Milliseconds())); event != windows.WAIT_OBJECT_0 {
			survived = true
		}
		windows.CloseHandle(process)
	}
	if survived {
		return fmt.Errorf("process %d or a descendant survived termination", pgid)
	}
	return nil
}

// WaitGone waits up to timeout for the process pgid to end.
func WaitGone(pgid int, timeout time.Duration) bool {
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pgid))
	if err != nil {
		return true
	}
	defer windows.CloseHandle(process)
	event, _ := windows.WaitForSingleObject(process, uint32(timeout.Milliseconds()))
	return event == windows.WAIT_OBJECT_0
}
