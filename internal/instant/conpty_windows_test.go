//go:build windows

package instant

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func conPTYTestCommand(t *testing.T, script string) string {
	t.Helper()
	if !Supported() {
		t.Skip("ConPTY unavailable")
	}
	shell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Fatal(err)
	}
	return quoteWindowsCommandLineArg(shell) + " -NoLogo -NoProfile -Command " + syscall.EscapeArg(script)
}

// GetCommandLineW is authoritative: the library must not decompose/recompose
// the shell's command syntax, including quotes, backslashes and empty strings.
func TestConPTYLiteralCommandLine(t *testing.T) {
	if os.Getenv("GO_FUCK_CONPTY_HELPER") == "1" {
		err := os.WriteFile(os.Getenv("GO_FUCK_CONPTY_RESULT"), []byte(windows.UTF16PtrToString(windows.GetCommandLine())), 0600)
		if err != nil {
			os.Exit(91)
		}
		os.Exit(37)
	}
	if !Supported() {
		t.Skip("ConPTY unavailable")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(t.TempDir(), "command.txt")
	t.Setenv("GO_FUCK_CONPTY_HELPER", "1")
	t.Setenv("GO_FUCK_CONPTY_RESULT", result)
	command := syscall.EscapeArg(executable) + ` -test.run=^TestConPTYLiteralCommandLine$ --  "" "space value" tail\ \"literal`
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	code, err := runLoggedShellContext(ctx, command, strings.NewReader(""), io.Discard, io.Discard, false)
	if err != nil || code != 37 {
		t.Fatalf("exit = %d, %v", code, err)
	}
	got, err := os.ReadFile(result)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != command {
		t.Fatalf("command line changed: got %q, want %q", got, command)
	}
}

func TestConPTYOwnedOutputSurvivesConsoleClose(t *testing.T) {
	command := conPTYTestCommand(t, "Write-Output 'independent-final-frame'; exit 23")
	pty, err := startConPTY(command, coordinate{X: 120, Y: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer closeHandles(pty.process)
	defer pty.in.Close()
	defer pty.out.Close()
	// A short frame fits in the pipe. Read only after library Close returns,
	// proving our independently owned master lifetime.
	finished := make(chan shellExit, 1)
	go func() { exit := pty.wait(); pty.closeConsole(); finished <- exit }()
	select {
	case exit := <-finished:
		if exit.err != nil || exit.code != 23 {
			t.Fatalf("exit = %+v", exit)
		}
	case <-time.After(15 * time.Second):
		_ = windows.TerminateProcess(pty.process, 1)
		t.Fatal("short-output console close blocked")
	}
	type readResult struct {
		data []byte
		err  error
	}
	read := make(chan readResult, 1)
	go func() { data, err := io.ReadAll(pty.out); read <- readResult{data, err} }()
	var data []byte
	select {
	case result := <-read:
		if result.err != nil {
			t.Fatal(result.err)
		}
		data = result.data
	case <-time.After(15 * time.Second):
		t.Fatal("output did not reach EOF after console close")
	}
	if !bytes.Contains(data, []byte("independent-final-frame")) {
		t.Fatalf("lost final output: %q", data)
	}
	pty.closeConsole() // idempotent after library console closure
	if err := pty.resize(coordinate{X: 80, Y: 25}); err == nil {
		t.Fatal("resize after close succeeded")
	}
	if err := pty.in.Close(); err != nil {
		t.Fatal(err)
	}
	// Allocate a new pipe to exercise handle recycling, then issue the late write.
	input, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	if _, err := pty.in.Write([]byte("late keys")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("late write = %v, want closed file", err)
	}
}

func TestConPTYConcurrentResizeClose(t *testing.T) {
	command := conPTYTestCommand(t, "Write-Output 'resize-close'; exit 0")
	pty, err := startConPTY(command, coordinate{X: 120, Y: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer closeHandles(pty.process)
	defer pty.in.Close()
	defer pty.out.Close()
	drained := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, pty.out); close(drained) }()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 20 {
				_ = pty.resize(coordinate{X: 100, Y: 30})
			}
		})
	}
	exited := make(chan shellExit, 1)
	go func() { exit := pty.wait(); pty.closeConsole(); exited <- exit }()
	resized := make(chan struct{})
	go func() { wg.Wait(); close(resized) }()
	select {
	case <-resized:
	case <-time.After(15 * time.Second):
		_ = windows.TerminateProcess(pty.process, 1)
		t.Fatal("resize workers did not finish")
	}
	select {
	case exit := <-exited:
		if exit.err != nil || exit.code != 0 {
			t.Fatalf("exit = %+v", exit)
		}
	case <-time.After(15 * time.Second):
		_ = windows.TerminateProcess(pty.process, 1)
		t.Fatal("resize/close did not finish")
	}
	select {
	case <-drained:
	case <-time.After(15 * time.Second):
		t.Fatal("output did not drain after resize/close")
	}
}

func TestLoggedShellCancellation(t *testing.T) {
	command := conPTYTestCommand(t, "Start-Sleep -Seconds 45")
	ctx, cancel := context.WithCancel(t.Context())
	timer := time.AfterFunc(250*time.Millisecond, cancel)
	defer timer.Stop()
	code, err := runLoggedShellContext(ctx, command, strings.NewReader(""), io.Discard, io.Discard, false)
	if !errors.Is(err, context.Canceled) || code == 0 {
		t.Fatalf("cancel exit = %d, %v", code, err)
	}
}

func TestConPTYInvalidCommands(t *testing.T) {
	for _, command := range []string{"", "\x00", "missing-go-fuck-conpty-command.exe"} {
		if pty, err := startConPTY(command, coordinate{X: 120, Y: 30}); err == nil || pty != nil {
			t.Fatalf("start(%q) = %v, %v", command, pty, err)
		}
	}
	// Exercise failure after console construction (executable exists but is not a
	// valid executable image); all library and adapter-owned pipe handles must close.
	file := filepath.Join(t.TempDir(), "invalid.exe")
	if err := os.WriteFile(file, []byte("not an executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if !Supported() {
		t.Skip("ConPTY unavailable")
	}
	for range 3 {
		if pty, err := startConPTY(syscall.EscapeArg(file), coordinate{X: 120, Y: 30}); err == nil || pty != nil {
			t.Fatalf("invalid image start = %v, %v", pty, err)
		}
	}
}

// A failed read must not leave a hidden library reader keeping ConPTY blocked.
func TestConPTYClosedReaderDoesNotBlockShutdown(t *testing.T) {
	command := conPTYTestCommand(t, "for ($i=0; $i -lt 512; $i++) { Write-Output ('x' * 4096) }")
	pty, err := startConPTY(command, coordinate{X: 120, Y: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer closeHandles(pty.process)
	defer pty.in.Close()
	defer pty.out.Close()
	if pty.console.OutPipeReadFd() != 0 || pty.console.InPipeWriteFd() != 0 {
		t.Fatal("library retained an adapter-owned master")
	}
	if err := pty.out.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := pty.out.Read(make([]byte, 1)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("read = %v, want closed file", err)
	}
	finished := make(chan shellExit, 1)
	go func() {
		_ = windows.TerminateProcess(pty.process, 1)
		exit := pty.wait()
		pty.closeConsole()
		finished <- exit
	}()
	select {
	case exit := <-finished:
		if exit.err != nil {
			t.Fatal(exit.err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("console shutdown blocked after output reader failure")
	}
}
