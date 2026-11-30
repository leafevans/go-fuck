//go:build windows

package system

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processSnapshot maps process ids to their name and parent pid.
func processSnapshot() map[uint32]windows.ProcessEntry32 {
	entries := map[uint32]windows.ProcessEntry32{}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return entries
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		entries[entry.ProcessID] = entry
	}
	return entries
}

// AncestorNames returns the executable names of the calling process ancestors,
// nearest first.
func AncestorNames() []string {
	names := []string{}
	entries := processSnapshot()
	// os.Getppid takes another process snapshot on Windows.
	// #nosec G115 -- Windows process IDs are unsigned 32-bit values returned by os.Getpid.
	pid := entries[uint32(os.Getpid())].ParentProcessID
	for depth := 0; depth < 10 && pid != 0; depth++ {
		entry, ok := entries[pid]
		if !ok {
			break
		}
		names = append(names, windows.UTF16ToString(entry.ExeFile[:]))
		pid = entry.ParentProcessID
	}
	return names
}
