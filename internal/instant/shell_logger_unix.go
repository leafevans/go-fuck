//go:build linux || darwin

package instant

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// Supported reports whether the shell logger can be started on this platform.
func Supported() bool {
	return true
}

// RunShellLogger runs the user shell under a pseudo terminal and copies
// everything it prints into logPath. It returns the exit code of the shell.
func RunShellLogger(logPath string) (int, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return 1, errors.New("SHELL is not set")
	}

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o600)
	if err != nil {
		return 1, err
	}
	defer logFile.Close()

	return runLoggedShell(shell, os.Stdin, os.Stdout, NewRingWriter(logFile))
}

// runLoggedShell spawns shell on a pseudo terminal and mirrors its terminal
// input and output. It is separated from RunShellLogger so that tests can
// supply the input and output streams.
func runLoggedShell(shell string, stdin io.Reader, stdout io.Writer, logWriter io.Writer) (int, error) {
	master, slave, err := pty.Open()
	if err != nil {
		return 1, err
	}
	defer master.Close()

	restore := makeRawTerminal(stdin)
	if restore != nil {
		defer restore()
	}

	_ = pty.InheritSize(os.Stdin, master)

	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	stop := make(chan struct{})
	resizeDone := make(chan struct{})
	defer func() {
		signal.Stop(resize)
		close(stop)
		// Finish any in-flight resize before closing the master terminal.
		<-resizeDone
	}()
	go func() {
		defer close(resizeDone)
		for {
			select {
			case <-resize:
				_ = pty.InheritSize(os.Stdin, master)
			case <-stop:
				return
			}
		}
	}()

	command := exec.Command(shell)
	command.Stdin = slave
	command.Stdout = slave
	command.Stderr = slave
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := command.Start(); err != nil {
		slave.Close()
		return 1, err
	}
	slave.Close()

	go func() {
		_, _ = io.Copy(master, stdin)
	}()

	buffer := make([]byte, 4096)
	for {
		count, readErr := master.Read(buffer)
		if count > 0 {
			if _, err := stdout.Write(buffer[:count]); err != nil {
				break
			}
			if _, err := logWriter.Write(buffer[:count]); err != nil {
				break
			}
		}
		if readErr != nil {
			break
		}
	}

	waitErr := command.Wait()
	code := 1
	if command.ProcessState != nil {
		code = command.ProcessState.ExitCode()
	}
	if waitErr == nil {
		code = 0
	}
	if code < 0 {
		code = 1
	}
	return code, nil
}

// makeRawTerminal puts stdin into raw mode and returns a restore function.
// It returns nil when stdin is not a terminal.
func makeRawTerminal(stdin io.Reader) func() {
	file, ok := stdin.(*os.File)
	if !ok {
		return nil
	}
	fd := int(file.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil
	}
	return func() {
		_ = term.Restore(fd, state)
	}
}
