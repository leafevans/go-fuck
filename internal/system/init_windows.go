//go:build windows

package system

import (
	"sync"

	"golang.org/x/sys/windows"
)

// Windows console mode flags.
const (
	stdinHandle                     = windows.STD_INPUT_HANDLE
	stderrHandle                    = windows.STD_ERROR_HANDLE
	enableProcessedInput            = windows.ENABLE_PROCESSED_INPUT
	enableLineInput                 = windows.ENABLE_LINE_INPUT
	enableEchoInput                 = windows.ENABLE_ECHO_INPUT
	enableProcessedOutput           = windows.ENABLE_PROCESSED_OUTPUT
	enableVirtualTerminalProcessing = windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	enableVirtualTerminalInput      = windows.ENABLE_VIRTUAL_TERMINAL_INPUT
)

var (
	initOutputOnce sync.Once
	initInputOnce  sync.Once

	inputModeSaved bool
	savedInputMode uint32
)

// getConsoleMode returns the mode of the given standard handle.
func getConsoleMode(handle windows.Handle) (uint32, bool) {
	var mode uint32
	err := windows.GetConsoleMode(handle, &mode)
	return mode, err == nil
}

// setConsoleMode sets the mode of the given standard handle.
func setConsoleMode(handle windows.Handle, mode uint32) bool {
	return windows.SetConsoleMode(handle, mode) == nil
}

// stdHandle returns one of the standard device handles.
func stdHandle(which uint32) windows.Handle {
	handle, _ := windows.GetStdHandle(which)
	return handle
}

// InitOutput enables virtual terminal processing on Windows so that ANSI escape
// sequences written by the interactive UI to stderr are interpreted by the console.
func InitOutput() {
	initOutputOnce.Do(func() {
		handle := stdHandle(stderrHandle)
		if mode, ok := getConsoleMode(handle); ok {
			setConsoleMode(handle, mode|enableProcessedOutput|enableVirtualTerminalProcessing)
		}
	})
}

// initInput switches the console input into a mode that delivers single key
// presses: line input and echo are disabled and virtual terminal input is
// enabled, so that cursor keys arrive as ANSI escape sequences (the same
// behavior as msvcrt.getch in the original implementation).
func initInput() {
	initInputOnce.Do(func() {
		handle := stdHandle(stdinHandle)
		mode, ok := getConsoleMode(handle)
		if !ok {
			return
		}
		inputModeSaved = true
		savedInputMode = mode
		raw := mode &^ uint32(enableProcessedInput|enableLineInput|enableEchoInput)
		raw |= uint32(enableVirtualTerminalInput)
		setConsoleMode(handle, raw)
	})
}

// RestoreInput restores the console input mode saved by initInput.
//
// It must be called after the interactive prompt is done, otherwise the parent
// shell keeps running without line input and echo.
func RestoreInput() {
	if !inputModeSaved {
		return
	}
	setConsoleMode(stdHandle(stdinHandle), savedInputMode)
	inputModeSaved = false
	initInputOnce = sync.Once{}
}
