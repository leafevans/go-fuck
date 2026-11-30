//go:build windows

package system

import "testing"

func TestConsoleModeHelpers(t *testing.T) {
	if _, ok := getConsoleMode(0); ok {
		t.Fatal("getConsoleMode(0) succeeded")
	}
	if setConsoleMode(0, 0) {
		t.Fatal("setConsoleMode(0) succeeded")
	}
	_ = stdHandle(stdinHandle)
	InitOutput()
	RestoreInput()
	initInput()
	RestoreInput()
}

// Correction output is captured from stdout; the interactive UI uses stderr.
func TestOutputHandleTargetsDiagnosticStream(t *testing.T) {
	if stderrHandle != 0xfffffff4 { // Windows STD_ERROR_HANDLE is DWORD(-12).
		t.Fatal("output initialization must target stderr (-12), even when stdout is captured")
	}
}

func TestRestoreInputClearsSavedState(t *testing.T) {
	previousSaved := inputModeSaved
	previousMode := savedInputMode
	t.Cleanup(func() {
		inputModeSaved = previousSaved
		savedInputMode = previousMode
	})

	inputModeSaved = true
	savedInputMode = enableProcessedInput | enableLineInput | enableEchoInput
	RestoreInput()
	if inputModeSaved {
		t.Fatal("RestoreInput() left inputModeSaved set")
	}
}
