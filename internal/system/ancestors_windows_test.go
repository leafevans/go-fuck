//go:build windows

package system

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestProcessSnapshotIncludesCurrentProcess(t *testing.T) {
	entries := processSnapshot()
	entry, ok := entries[uint32(os.Getpid())]
	if !ok {
		t.Fatal("current process missing from Toolhelp snapshot")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := windows.UTF16ToString(entry.ExeFile[:]); !strings.EqualFold(got, filepath.Base(exe)) {
		t.Fatalf("process name = %q, want %q", got, filepath.Base(exe))
	}
	if entry.ParentProcessID == 0 {
		t.Fatal("current process has no parent in Toolhelp snapshot")
	}
}

// parentProcessVisible reports whether the parent process that started the test
// binary is still present in the process snapshot. Automation harnesses may
// launch the test through a short lived helper process, so the test can only
// check the ancestor chain while the parent is still alive.
func parentProcessVisible() bool {
	entries := processSnapshot()
	_, ok := entries[uint32(os.Getppid())]
	return ok
}
