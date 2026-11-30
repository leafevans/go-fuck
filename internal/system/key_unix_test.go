//go:build !windows

package system

import (
	"errors"
	"io"
	"os"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

// TestGetKeyFromPipe covers GetKey and the failure branch of disableEcho when
// standard input is not a terminal.
func TestGetKeyFromPipe(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		want  consts.Key
		err   error
	}{
		{name: "letter", input: "x", want: "x"},
		{name: "up", input: "\x1b[A", want: consts.KeyUp},
		{name: "down", input: "\x1b[B", want: consts.KeyDown},
		{name: "control", input: "\x03", want: consts.KeyCtrlC},
		{name: "partial escape", input: "\x1b[", want: "\x1b["},
		{name: "EOF", err: io.EOF},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe() error = %v", err)
			}
			t.Cleanup(func() { _ = reader.Close() })
			if _, err := writer.Write([]byte(tt.input)); err != nil {
				_ = writer.Close()
				t.Fatalf("write to the pipe: %v", err)
			}
			if err := writer.Close(); err != nil {
				t.Fatalf("close the pipe writer: %v", err)
			}

			previous := os.Stdin
			os.Stdin = reader
			t.Cleanup(func() { os.Stdin = previous })

			key, err := GetKey()
			if key != tt.want || !errors.Is(err, tt.err) {
				t.Fatalf("GetKey() = %q, %v, want %q, %v", key, err, tt.want, tt.err)
			}
		})
	}
}

func TestGetKeyFromClosedInput(t *testing.T) {
	input, err := os.CreateTemp(t.TempDir(), "closed-input")
	if err != nil {
		t.Fatal(err)
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	previous := os.Stdin
	os.Stdin = input
	t.Cleanup(func() { os.Stdin = previous })

	key, err := GetKey()
	if key != "" || !errors.Is(err, os.ErrClosed) {
		t.Fatalf("GetKey() = %q, %v, want empty key and os.ErrClosed", key, err)
	}
}
