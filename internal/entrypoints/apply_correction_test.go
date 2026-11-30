package entrypoints

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
	"github.com/leafevans/go-fuck/v4/internal/types"
)

func TestApplyCorrection(t *testing.T) {
	resetEntrypointsState(t)

	cases := []struct {
		name     string
		repeat   bool
		debug    bool
		expected string
	}{
		{"plain", false, false, "git brunch"},
		{"repeat", true, false, "git brunch || fuck --repeat --force-command 'git brunch'"},
		{"repeat debug", true, true, "git brunch || fuck --repeat --debug --force-command 'git brunch'"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			resetEntrypointsState(t)
			conf.Current().Repeat = testCase.repeat
			conf.Current().Debug = testCase.debug
			conf.Current().AlterHistory = false
			buffer := new(bytes.Buffer)

			applyCorrection(buffer, types.NewCommand("git brunch", ""), &types.CorrectedCommand{Script: "git brunch", Priority: 1000})
			if buffer.String() != testCase.expected {
				t.Fatalf("applyCorrection wrote %q, want %q", buffer.String(), testCase.expected)
			}
		})
	}
}

// recordingShell records history entries.
type recordingShell struct {
	*shells.Generic
	recorded []string
}

func (r *recordingShell) PutToHistory(command string) error {
	r.recorded = append(r.recorded, command)
	return nil
}

func TestApplyCorrectionSideEffectAndHistory(t *testing.T) {
	resetEntrypointsState(t)
	shell := &recordingShell{Generic: shells.NewGeneric()}
	shells.Set(shell)
	conf.Current().AlterHistory = true
	output := new(bytes.Buffer)

	var sideEffectArguments []string
	command := types.NewCommand("ls", "")
	corrected := &types.CorrectedCommand{
		Script: "ls -la",
		SideEffect: func(oldCommand *types.Command, script string) error {
			sideEffectArguments = []string{oldCommand.Script, script}
			return nil
		},
	}
	applyCorrection(output, command, corrected)

	if len(sideEffectArguments) != 2 || sideEffectArguments[0] != "ls" || sideEffectArguments[1] != "ls -la" {
		t.Fatalf("unexpected side effect arguments: %q", sideEffectArguments)
	}
	if len(shell.recorded) != 1 || shell.recorded[0] != "ls -la" {
		t.Fatalf("unexpected history: %q", shell.recorded)
	}
}

// TestApplyCorrectionReportsSideEffectFailure covers the side effect error
// branch of applyCorrection.
func TestApplyCorrectionReportsSideEffectFailure(t *testing.T) {
	resetEntrypointsState(t)
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	output := new(bytes.Buffer)

	sideEffect := func(*types.Command, string) error { return errors.New("side effect failed") }
	corrected := &types.CorrectedCommand{Script: "ls -la", SideEffect: sideEffect}
	applyCorrection(output, types.NewCommand("ls", ""), corrected)

	if got := output.String(); got != "ls -la" {
		t.Fatalf("Run() wrote %q, want %q", got, "ls -la")
	}
	if !strings.Contains(buffer.String(), "side effect failed") {
		t.Fatalf("log output = %q, want the side effect error", buffer.String())
	}
}

// failingHistoryShell fails to record history entries.
type failingHistoryShell struct {
	*shells.Generic
}

// PutToHistory always returns an error.
func (f *failingHistoryShell) PutToHistory(string) error {
	return errors.New("history is not writable")
}

// TestApplyCorrectionReportsHistoryFailure covers the history error branch
// of applyCorrection.
func TestApplyCorrectionReportsHistoryFailure(t *testing.T) {
	resetEntrypointsState(t)
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	output := new(bytes.Buffer)

	shells.Set(&failingHistoryShell{Generic: shells.NewGeneric()})
	conf.Current().AlterHistory = true

	applyCorrection(output, types.NewCommand("ls", ""), &types.CorrectedCommand{Script: "ls -la"})
	if !strings.Contains(buffer.String(), "history is not writable") {
		t.Fatalf("log output = %q, want the history error", buffer.String())
	}
}
