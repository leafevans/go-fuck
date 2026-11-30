//go:build linux || darwin

package system

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

func openTestTerminal(t testing.TB) (*os.File, *os.File) {
	t.Helper()
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatalf("pty.Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = master.Close()
		_ = slave.Close()
	})
	return master, slave
}

func useTestStdin(t testing.TB, input *os.File) {
	t.Helper()
	previous := os.Stdin
	os.Stdin = input
	t.Cleanup(func() { os.Stdin = previous })
}

func testTerminalState(t testing.TB, terminal *os.File) *term.State {
	t.Helper()
	state, err := term.GetState(int(terminal.Fd()))
	if err != nil {
		t.Fatalf("read terminal state: %v", err)
	}
	return state
}

func assertTerminalState(t testing.TB, terminal *os.File, want *term.State) {
	t.Helper()
	if got := testTerminalState(t, terminal); !reflect.DeepEqual(got, want) {
		t.Errorf("terminal state was not restored: got %+v, want %+v", got, want)
	}
}

func TestDisableEchoRestoresOriginalTerminal(t *testing.T) {
	_, slave := openTestTerminal(t)
	_, other := openTestTerminal(t)
	before := testTerminalState(t, slave)
	otherBefore := testTerminalState(t, other)
	useTestStdin(t, slave)

	state := disableEcho()
	t.Cleanup(state.restore)
	if state.saved == nil {
		t.Fatal("disableEcho did not save terminal state")
	}
	if got := testTerminalState(t, slave); reflect.DeepEqual(got, before) {
		t.Fatal("disableEcho did not change terminal state")
	}

	// Restoration must target the descriptor saved by disableEcho, even if the
	// caller replaced stdin in the meantime. Calling restore again is harmless.
	os.Stdin = other
	state.restore()
	assertTerminalState(t, slave, before)
	assertTerminalState(t, other, otherBefore)
	state.restore()
	assertTerminalState(t, slave, before)
}

func TestGetKeyOnTerminal(t *testing.T) {
	// An empty PATH makes this a regression test for the former stty dependency.
	t.Setenv("PATH", t.TempDir())
	for _, tt := range []struct {
		name  string
		input string
		want  consts.Key
	}{
		{name: "letter", input: "j", want: "j"},
		{name: "up", input: "\x1b[A", want: consts.KeyUp},
		{name: "down", input: "\x1b[B", want: consts.KeyDown},
		{name: "CtrlC", input: "\x03", want: consts.KeyCtrlC},
		{name: "CtrlN", input: "\x0e", want: consts.KeyCtrlN},
		{name: "CtrlP", input: "\x10", want: consts.KeyCtrlP},
		{name: "carriage return", input: "\r", want: "\r"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			master, slave := openTestTerminal(t)
			before := testTerminalState(t, slave)
			useTestStdin(t, slave)
			fd := int(slave.Fd())
			written := make(chan error, 1)
			go func() {
				// Wait until GetKey has changed the real terminal state before
				// sending control bytes, which canonical mode may otherwise eat.
				ticker := time.NewTicker(time.Millisecond)
				defer ticker.Stop()
				timeout := time.NewTimer(2 * time.Second)
				defer timeout.Stop()
				for {
					current, err := term.GetState(fd)
					if err != nil {
						_ = master.Close()
						written <- fmt.Errorf("read terminal state while waiting for raw mode: %w", err)
						return
					}
					if !reflect.DeepEqual(current, before) {
						_, err := master.Write([]byte(tt.input))
						if err != nil {
							_ = master.Close()
						}
						written <- err
						return
					}
					select {
					case <-ticker.C:
					case <-timeout.C:
						// Closing the master also unblocks GetKey on regressions,
						// instead of leaving the whole test process stuck in Read.
						_ = master.Close()
						written <- errors.New("GetKey did not put the terminal into raw mode")
						return
					}
				}
			}()

			key, err := GetKey()
			if writeErr := <-written; writeErr != nil {
				t.Fatalf("write terminal key: %v", writeErr)
			}
			if key != tt.want || err != nil {
				t.Fatalf("GetKey() = %q, %v, want %q, nil", key, err, tt.want)
			}
			assertTerminalState(t, slave, before)
		})
	}
}

func TestGetKeyRestoresTerminalAfterReadError(t *testing.T) {
	_, slave := openTestTerminal(t)
	// A write-only terminal still supports terminal ioctls, but Read fails.
	// Unlike closing the PTY master, this leaves the terminal available so its
	// complete state can be checked after the deferred restoration runs.
	input, err := os.OpenFile(slave.Name(), os.O_WRONLY|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = input.Close() })
	useTestStdin(t, input)
	before := testTerminalState(t, slave)
	state := disableEcho()
	if state.saved == nil {
		t.Fatal("write-only terminal does not support raw mode")
	}
	state.restore()

	key, err := GetKey()
	if key != "" || !errors.Is(err, syscall.EBADF) {
		t.Fatalf("GetKey() = %q, %v, want empty key and EBADF", key, err)
	}
	assertTerminalState(t, slave, before)
}

// BenchmarkGetKeyOnTerminal includes the full terminal mode/read/restore path.
func BenchmarkGetKeyOnTerminal(b *testing.B) {
	master, slave := openTestTerminal(b)
	useTestStdin(b, slave)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := master.Write([]byte("j")); err != nil {
			b.Fatalf("write the key to the terminal: %v", err)
		}
		key, err := GetKey()
		if err != nil || string(key) != "j" {
			b.Fatalf("GetKey() = %q, %v, want j, nil", key, err)
		}
	}
}
