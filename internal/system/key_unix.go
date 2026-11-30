//go:build !windows

package system

import (
	"os"

	"golang.org/x/term"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

// terminalState stores a saved terminal state and the descriptor it belongs to.
type terminalState struct {
	fd    int
	saved *term.State
}

// disableEcho switches the terminal to a mode that delivers key presses
// immediately. Non-terminal input is left unchanged so pipes still work.
func disableEcho() terminalState {
	// #nosec G115 -- Unix file descriptors fit in int; an invalid descriptor converts to -1.
	fd := int(os.Stdin.Fd())
	saved, err := term.MakeRaw(fd)
	if err != nil {
		return terminalState{}
	}
	return terminalState{fd: fd, saved: saved}
}

// restore undoes disableEcho on the original descriptor, not the current stdin.
func (s terminalState) restore() {
	if s.saved != nil {
		_ = term.Restore(s.fd, s.saved)
	}
}

// GetKey waits for and returns the next key press.
func GetKey() (consts.Key, error) {
	state := disableEcho()
	defer state.restore()
	return parseKey(stdinByteReader)
}
