package types

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"errors"

	"github.com/leafevans/go-fuck/v4/internal/capture"
	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
)

func TestCommandCaptureMetadata(t *testing.T) {
	for _, tc := range []struct {
		name      string
		command   *Command
		source    capture.Source
		available bool
	}{
		{"zero", &Command{}, capture.SourceNone, false},
		{"unavailable", NewCommandWithoutOutput("git branch"), capture.SourceNone, false},
		{"provided empty", NewCommand("git branch", ""), capture.SourceProvided, true},
		{"instant log", &Command{captureSource: capture.SourceInstantLog}, capture.SourceInstantLog, true},
		{"rerun", &Command{captureSource: capture.SourceRerun}, capture.SourceRerun, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, command := range []*Command{tc.command, tc.command.WithScript("git status"), tc.command.WithOutput("replacement")} {
				if command.CaptureSource() != tc.source || command.HasOutput() != tc.available {
					t.Fatalf("capture = (%q, %t), want (%q, %t)", command.CaptureSource(), command.HasOutput(), tc.source, tc.available)
				}
			}
		})
	}
}

// resetTypesState resets the state shared by the tests in this package.
func resetTypesState(t *testing.T) {
	t.Helper()
	conf.Reset()
	// Command fixtures are executed by the output reader, so give it a generous
	// timeout to keep the test stable on a heavily loaded machine.
	conf.Current().WaitCommand = 30
	shells.Set(shells.NewGeneric())
	logs.SetOutput(io.Discard)
	t.Cleanup(func() {
		conf.Reset()
		shells.Set(shells.NewGeneric())
		logs.SetOutput(io.Discard)
	})
}

func TestCommandFields(t *testing.T) {
	resetTypesState(t)

	command := NewCommand("ls -la", "output")
	if command.Script != "ls -la" || command.Output != "output" || !command.HasOutput() {
		t.Fatalf("unexpected command: %+v", command)
	}

	withoutOutput := NewCommandWithoutOutput("ls")
	if withoutOutput.HasOutput() {
		t.Fatal("command without output reports an output")
	}
}

func TestCommandScriptParts(t *testing.T) {
	resetTypesState(t)

	command := NewCommand(`git commit -m "hello world"`, "")
	parts := command.ScriptParts()
	want := []string{"git", "commit", "-m", "hello world"}
	if strings.Join(parts, "|") != strings.Join(want, "|") {
		t.Fatalf("ScriptParts() = %q, want %q", parts, want)
	}

	// The parts are cached between calls; callers that need to mutate the
	// result have to copy it first.
	if second := command.ScriptParts(); len(second) != len(want) || second[0] != "git" {
		t.Fatalf("ScriptParts() is not cached correctly: %q", second)
	}
}

func TestCommandUpdate(t *testing.T) {
	resetTypesState(t)

	command := NewCommand("git brnch", "output")
	updated := command.WithScript("git branch")
	if command.Script != "git brnch" {
		t.Fatal("WithScript mutated the original command")
	}
	if updated.Script != "git branch" || updated.Output != "output" || !updated.HasOutput() {
		t.Fatalf("unexpected updated command: %+v", updated)
	}

	withOutput := command.WithOutput("new output")
	if withOutput.Script != "git brnch" || withOutput.Output != "new output" {
		t.Fatalf("unexpected command: %+v", withOutput)
	}

	both := command.Update("next", "next output")
	if both.Script != "next" || both.Output != "next output" {
		t.Fatalf("unexpected command: %+v", both)
	}
}

func TestFromRawScriptEmpty(t *testing.T) {
	resetTypesState(t)

	for _, raw := range [][]string{{}, {""}, {"", ""}, {"   "}} {
		if _, err := FromRawScript(raw, true); err != ErrEmptyCommand {
			t.Errorf("FromRawScript(%q) error = %v, want ErrEmptyCommand", raw, err)
		}
	}
}

func TestFromRawScript(t *testing.T) {
	resetTypesState(t)

	command, err := FromRawScript([]string{"echo", "hello"}, true)
	if err != nil {
		t.Fatalf("FromRawScript() error = %v", err)
	}
	if command.Script != "echo hello" {
		t.Fatalf("Script = %q, want %q", command.Script, "echo hello")
	}
	if !command.HasOutput() {
		t.Fatal("echo output was not captured")
	}
	if !strings.Contains(command.Output, "hello") {
		t.Fatalf("Output = %q, want it to contain %q", command.Output, "hello")
	}
}

func TestFormatRawScript(t *testing.T) {
	if got := FormatRawScript([]string{" ls", "-la"}); got != "ls -la" {
		t.Fatalf("FormatRawScript() = %q, want %q", got, "ls -la")
	}
}

func TestRuleDefaults(t *testing.T) {
	resetTypesState(t)

	rule := NewRule("test", func(*Command) bool { return true }, func(*Command) ([]string, error) { return nil, nil })
	if !rule.EnabledByDefault || !rule.RequiresOutput || rule.Priority != 1000 {
		t.Fatalf("unexpected defaults: %+v", rule)
	}
}

func TestSuggestionRuleCorrections(t *testing.T) {
	resetTypesState(t)

	calls := 0
	rule := NewSuggestionRule("test", func(command *Command) []string {
		calls++
		if command.Script != "gh prr" {
			return nil
		}
		return []string{"gh pr", "gh org"}
	})
	rule.Priority = 10
	if got := rule.Corrections(NewCommandWithoutOutput("gh prr")); len(got) != 0 || calls != 0 {
		t.Fatalf("without output: got %v from %d generator calls, want none", got, calls)
	}
	got := rule.Corrections(NewCommand("gh prr", "diagnostic"))
	if len(got) != 2 || calls != 1 {
		t.Fatalf("hit: got %v from %d generator calls, want two suggestions from one call", got, calls)
	}
	if got[0].Script != "gh pr" || got[0].Priority != 10 || got[1].Script != "gh org" || got[1].Priority != 20 {
		t.Fatalf("unexpected ordered suggestions: %v", got)
	}
	if got := rule.Corrections(NewCommand("gh pr", "diagnostic")); len(got) != 0 || calls != 2 {
		t.Fatalf("miss: got %v after %d total generator calls, want no suggestions and two calls", got, calls)
	}
}

func TestRuleIsMatch(t *testing.T) {
	resetTypesState(t)

	rule := NewRule("test", func(command *Command) bool {
		return command.Script == "cd .."
	}, nil)
	if !rule.IsMatch(NewCommand("cd ..", "")) {
		t.Fatal("rule should match")
	}
	if rule.IsMatch(NewCommand("cd /", "")) {
		t.Fatal("rule should not match")
	}
}

func TestRuleRequiresOutput(t *testing.T) {
	resetTypesState(t)

	rule := NewRule("test", func(*Command) bool { return true }, nil)
	if rule.IsMatch(NewCommandWithoutOutput("ls")) {
		t.Fatal("rule requiring output matched a command without output")
	}
	rule.RequiresOutput = false
	if !rule.IsMatch(NewCommandWithoutOutput("ls")) {
		t.Fatal("rule not requiring output did not match")
	}
}

func TestRuleFailureIsReported(t *testing.T) {
	resetTypesState(t)

	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	rule := NewRule("test", func(*Command) bool { panic("denied") }, nil)
	rule.RequiresOutput = false
	if rule.IsMatch(NewCommand("ls", "")) {
		t.Fatal("panicking rule reported a match")
	}
	firstLine, _, _ := strings.Cut(buffer.String(), string(rune(10)))
	// The warning prefix is colored, so the label and the title are checked
	// separately instead of relying on one contiguous string.
	if !strings.Contains(firstLine, "WARN") || !strings.Contains(firstLine, "Rule test:") {
		t.Fatalf("unexpected log output: %q", buffer.String())
	}
}

func TestGetCorrectedCommands(t *testing.T) {
	resetTypesState(t)

	rule := NewRule("test", nil, func(command *Command) ([]string, error) {
		return []string{command.Script + "!", command.Script + "@"}, nil
	})
	rule.Priority = 100
	corrected := rule.GetCorrectedCommands(NewCommand("ls", ""))
	if len(corrected) != 2 {
		t.Fatalf("got %d corrected commands, want 2", len(corrected))
	}
	if corrected[0].Script != "ls!" || corrected[0].Priority != 100 {
		t.Fatalf("unexpected first command: %+v", corrected[0])
	}
	if corrected[1].Script != "ls@" || corrected[1].Priority != 200 {
		t.Fatalf("unexpected second command: %+v", corrected[1])
	}
}

func TestCorrectedCommandEqual(t *testing.T) {
	if !(&CorrectedCommand{Script: "ls", Priority: 100}).Equal(&CorrectedCommand{Script: "ls", Priority: 200}) {
		t.Fatal("priority should be ignored")
	}
	if (&CorrectedCommand{Script: "ls"}).Equal(&CorrectedCommand{Script: "ls -la"}) {
		t.Fatal("different scripts are equal")
	}
	sideEffect := func(*Command, string) error { return nil }
	if (&CorrectedCommand{Script: "ls"}).Equal(&CorrectedCommand{Script: "ls", SideEffect: sideEffect}) {
		t.Fatal("different side effects are equal")
	}
	if !(&CorrectedCommand{Script: "ls", SideEffect: sideEffect}).Equal(
		&CorrectedCommand{Script: "ls", SideEffect: sideEffect}) {
		t.Fatal("same side effects are not equal")
	}
}

// TestFromScriptAndOutput checks that a caller supplied output is used as is
// instead of re-running the command.
func TestFromScriptAndOutput(t *testing.T) {
	resetTypesState(t)

	command, err := FromScriptAndOutput([]string{"git", "push"}, "fatal: no upstream branch\n")
	if err != nil {
		t.Fatalf("FromScriptAndOutput() error = %v", err)
	}
	if command.Script != "git push" || command.Output != "fatal: no upstream branch\n" || !command.HasOutput() {
		t.Fatalf("unexpected command: %+v", command)
	}

	for _, raw := range [][]string{{}, {""}, {"", ""}, {"   "}} {
		if _, err := FromScriptAndOutput(raw, "output"); err != ErrEmptyCommand {
			t.Errorf("FromScriptAndOutput(%q) error = %v, want ErrEmptyCommand", raw, err)
		}
	}
}

// TestRuleIsMatchDebugTimer covers the debug timer branch of Rule.IsMatch.
func TestRuleIsMatchDebugTimer(t *testing.T) {
	resetTypesState(t)
	conf.Current().Debug = true
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)

	rule := NewRule("debug_rule", func(*Command) bool { return true }, nil)
	if !rule.IsMatch(NewCommand("ls", "")) {
		t.Fatal("IsMatch() = false, want true")
	}
	if !strings.Contains(buffer.String(), "Trying rule: debug_rule;") {
		t.Fatalf("debug output = %q, want the rule timer", buffer.String())
	}
}

// TestGetCorrectedCommandsRecoversFromPanic covers the panic recovery of
// Rule.GetCorrectedCommands.
func TestGetCorrectedCommandsRecoversFromPanic(t *testing.T) {
	resetTypesState(t)
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)

	rule := NewRule("panic_rule", nil, func(*Command) ([]string, error) {
		panic("denied")
	})
	if corrected := rule.GetCorrectedCommands(NewCommand("ls", "")); corrected != nil {
		t.Fatalf("GetCorrectedCommands() = %v, want nil", corrected)
	}
	if !strings.Contains(buffer.String(), "Rule panic_rule:") {
		t.Fatalf("log output = %q, want the rule failure", buffer.String())
	}
}

// TestGetCorrectedCommandsReportsError covers the error branch of
// Rule.GetCorrectedCommands.
func TestGetCorrectedCommandsReportsError(t *testing.T) {
	resetTypesState(t)
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)

	failure := errors.New("cannot correct")
	rule := NewRule("error_rule", nil, func(*Command) ([]string, error) {
		return []string{"ignored"}, failure
	})
	if corrected := rule.GetCorrectedCommands(NewCommand("ls", "")); corrected != nil {
		t.Fatalf("GetCorrectedCommands() = %v, want nil", corrected)
	}
	if !strings.Contains(buffer.String(), "cannot correct") {
		t.Fatalf("log output = %q, want the rule error", buffer.String())
	}
}

// TestCorrectedCommandEqualNil covers the nil comparisons of
// CorrectedCommand.Equal.
func TestCorrectedCommandEqualNil(t *testing.T) {
	var missing *CorrectedCommand
	if !missing.Equal(nil) {
		t.Fatal("Equal(nil) = false for two nil commands")
	}
	if missing.Equal(&CorrectedCommand{Script: "ls"}) {
		t.Fatal("a nil command is equal to a non nil command")
	}
	if (&CorrectedCommand{Script: "ls"}).Equal(nil) {
		t.Fatal("a non nil command is equal to a nil command")
	}
}
