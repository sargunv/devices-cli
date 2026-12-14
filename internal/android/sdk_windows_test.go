package android

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindToolFindsBatchLaunchers(t *testing.T) {
	root := t.TempDir()
	launcher := filepath.Join(root, "cmdline-tools", "latest", "bin", "sdkmanager.bat")
	if err := os.MkdirAll(filepath.Dir(launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(launcher, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := (SDK{Root: root}).findTool("sdkmanager"); got != launcher {
		t.Errorf("findTool = %q, want %q", got, launcher)
	}
}
