//go:build linux || darwin

package instant

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// openTestTerminal opens a pseudo terminal pair for the terminal tests.
func openTestTerminal(t *testing.T) (*os.File, *os.File) {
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

// TestMakeRawTerminalOnTerminal verifies raw input without a terminating newline
// and exact restoration of the original terminal state.
func TestMakeRawTerminalOnTerminal(t *testing.T) {
	master, slave := openTestTerminal(t)
	fd := int(slave.Fd())
	before, err := term.GetState(fd)
	if err != nil {
		t.Fatalf("read terminal state: %v", err)
	}
	restore := makeRawTerminal(slave)
	if restore == nil {
		t.Fatal("makeRawTerminal() = nil for a pseudo terminal")
	}
	t.Cleanup(restore)
	raw, err := term.GetState(fd)
	if err != nil {
		t.Fatalf("read raw terminal state: %v", err)
	}
	if reflect.DeepEqual(raw, before) {
		t.Fatal("makeRawTerminal() left the terminal state unchanged")
	}

	want := []byte("raw\r\x03input")
	input := make(chan []byte, 1)
	go func() {
		data := make([]byte, len(want))
		n, _ := io.ReadFull(slave, data)
		input <- data[:n]
	}()
	if _, err := master.Write(want); err != nil {
		t.Fatalf("write raw input: %v", err)
	}
	select {
	case got := <-input:
		if !bytes.Equal(got, want) {
			t.Fatalf("raw input = %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("raw input was not delivered without a newline")
	}

	restore()
	after, err := term.GetState(fd)
	if err != nil {
		t.Fatalf("read restored terminal state: %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("restored terminal state = %+v, want %+v", after, before)
	}
}

// TestRunLoggedShellRestoresTerminal covers both normal and early error returns.
func TestRunLoggedShellRestoresTerminal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		shell    string
		wantCode int
		wantErr  bool
	}{
		{name: "success", shell: lookupTool(t, "true")},
		{name: "nonzero", shell: lookupTool(t, "false"), wantCode: 1},
		{name: "start failure", shell: filepath.Join(t.TempDir(), "missing-shell"), wantCode: 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, slave := openTestTerminal(t)
			before, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatalf("read terminal state: %v", err)
			}
			code, err := runLoggedShell(tc.shell, slave, io.Discard, io.Discard)
			if (err != nil) != tc.wantErr || code != tc.wantCode {
				t.Fatalf("runLoggedShell() = %d, %v; want %d, error %t", code, err, tc.wantCode, tc.wantErr)
			}
			after, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatalf("read restored terminal state: %v", err)
			}
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("restored terminal state = %+v, want %+v", after, before)
			}
		})
	}
}

// TestRunLoggedShellWindowSize checks the size inherited by the actual child
// terminal initially and after forwarding SIGWINCH.
func TestRunLoggedShellWindowSize(t *testing.T) {
	_, slave := openTestTerminal(t)
	if err := pty.Setsize(slave, &pty.Winsize{Rows: 32, Cols: 100}); err != nil {
		t.Fatalf("set terminal size: %v", err)
	}
	previous := os.Stdin
	os.Stdin = slave
	t.Cleanup(func() { os.Stdin = previous })

	stty := lookupTool(t, "stty")
	script := filepath.Join(t.TempDir(), "shell")
	// Query the child terminal directly: shells differ in whether a WINCH trap
	// runs while their read builtin is blocked (notably macOS /bin/sh).
	contents := "#!/bin/sh\n" + stty + " -echo\n" + stty + " size\nwhile IFS= read -r line; do\ncase \"$line\" in\nsize) " + stty + " size ;;\nquit) exit 0 ;;\nesac\ndone\n"
	if err := os.WriteFile(script, []byte(contents), 0o755); err != nil {
		t.Fatalf("write shell script: %v", err)
	}
	input, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("open child input pipe: %v", err)
	}
	output, outputWriter := io.Pipe()
	defer input.Close()
	defer inputWriter.Close()
	defer output.Close()
	lines := make(chan string, 16)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			lines <- strings.TrimSpace(scanner.Text())
		}
	}()
	type result struct {
		code int
		err  error
	}
	finished := make(chan result, 1)
	go func() {
		code, err := runLoggedShell(script, input, outputWriter, io.Discard)
		_ = outputWriter.Close()
		finished <- result{code, err}
	}()
	defer func() { _, _ = io.WriteString(inputWriter, "quit\n") }()
	awaitSize := func(want string) {
		t.Helper()
		timeout := time.NewTimer(5 * time.Second)
		defer timeout.Stop()
		query := time.NewTicker(20 * time.Millisecond)
		defer query.Stop()
		var transcript []string
		for {
			select {
			case got, ok := <-lines:
				if !ok {
					t.Fatalf("child output ended before reporting size %s; output: %q", want, transcript)
				}
				transcript = append(transcript, got)
				if got == want {
					return
				}
			case <-query.C:
				if _, err := io.WriteString(inputWriter, "size\n"); err != nil {
					t.Fatalf("query child terminal size: %v; output: %q", err, transcript)
				}
			case got := <-finished:
				t.Fatalf("child exited before reporting size %s: %d, %v; output: %q", want, got.code, got.err, transcript)
			case <-timeout.C:
				t.Fatalf("child terminal did not report size %s; output: %q", want, transcript)
			}
		}
	}
	awaitSize("32 100")
	if err := pty.Setsize(slave, &pty.Winsize{Rows: 42, Cols: 120}); err != nil {
		t.Fatalf("resize terminal: %v", err)
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
		t.Fatalf("notify terminal resize: %v", err)
	}
	awaitSize("42 120")
	if _, err := io.WriteString(inputWriter, "quit\n"); err != nil {
		t.Fatalf("stop child: %v", err)
	}
	select {
	case got := <-finished:
		if got.err != nil || got.code != 0 {
			t.Fatalf("runLoggedShell() = %d, %v; want 0, nil", got.code, got.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runLoggedShell() did not finish")
	}
}
