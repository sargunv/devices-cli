package process

import (
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for a device process: as "parent" it
// starts a child in its group, and both run until they are stopped.
func TestMain(m *testing.M) {
	switch os.Getenv("DEVICES_CLI_TEST_PROCESS") {
	case "parent":
		child := exec.Command(os.Args[0], "child")
		child.Env = append(os.Environ(), "DEVICES_CLI_TEST_PROCESS=child")
		_ = child.Start()
		fallthrough
	case "child":
		time.Sleep(10 * time.Minute)
		return
	}
	os.Exit(m.Run())
}

func TestBindable(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if port := l.Addr().(*net.TCPAddr).Port; Bindable(port) {
		t.Errorf("port %d is bound but bindable", port)
	}
}

func TestRunningAndStopGroup(t *testing.T) {
	cmd := exec.Command(os.Args[0], "marker", "-port", "4242")
	cmd.Env = append(os.Environ(), "DEVICES_CLI_TEST_PROCESS=parent")
	Detach(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = cmd.Wait() }()
	pid := cmd.Process.Pid
	defer func() { _ = StopGroup(pid, 5*time.Second) }()

	if !Running(pid, "marker", "-port 4242") {
		t.Error("Running does not match the process's command line")
	}
	if Running(pid, "-port 4243") {
		t.Error("Running matches another port")
	}
	for deadline := time.Now().Add(10 * time.Second); !GroupRunning(pid, " child$"); {
		if time.Now().After(deadline) {
			t.Fatal("GroupRunning does not match the child's command line")
		}
	}
	if GroupRunning(pid, " grandchild$") {
		t.Error("GroupRunning matches a process that the group lacks")
	}
	if err := StopGroup(pid, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if Running(pid) || !WaitGone(pid, 0) || GroupRunning(pid, " child$") {
		t.Errorf("process group %d survived StopGroup", pid)
	}
}
