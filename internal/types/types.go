// Package types defines the data structures shared by rules, the corrector and
// the user interface.
package types

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/leafevans/go-fuck/v4/internal/capture"
	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
)

// ErrEmptyCommand is returned when an empty command is passed to go-fuck.
var ErrEmptyCommand = errors.New("empty command")

// stdout is the writer used by CorrectedCommand.Run. It is replaceable in
// tests.
var stdout io.Writer = os.Stdout

// SetStdout replaces the writer used for corrected commands. It is intended for
// tests.
func SetStdout(writer io.Writer) {
	stdout = writer
}

// Stdout returns the writer used for corrected commands. It is intended for
// tests.
func Stdout() io.Writer {
	return stdout
}

// Command is a command that should be fixed.
type Command struct {
	// Script is the command line, with shell aliases already expanded.
	Script string
	// Output is the combined standard output and standard error of the
	// command. It is only meaningful when HasOutput reports true.
	Output string

	captureSource  capture.Source
	captureElapsed time.Duration

	partsOnce sync.Once
	parts     []string
}

// NewCommand returns a command with a known output.
func NewCommand(script, output string) *Command {
	return &Command{
		Script: script, Output: output,
		captureSource: capture.SourceProvided,
	}
}

// NewCommandWithoutOutput returns a command whose output could not be
// obtained, for example because re-running it timed out.
func NewCommandWithoutOutput(script string) *Command {
	return &Command{Script: script, captureSource: capture.SourceNone}
}

// FromRawScript creates a command from the command line arguments that were
// passed to go-fuck.
func FromRawScript(raw []string, allowRerun bool) (*Command, error) {
	script := FormatRawScript(raw)
	if script == "" {
		return nil, ErrEmptyCommand
	}

	expanded := shells.Current().FromShell(script)
	result := capture.Capture(capture.Request{
		Script:     script,
		Expanded:   expanded,
		AllowRerun: allowRerun,
		Mode:       capture.Mode(conf.Current().CaptureMode),
	})
	return &Command{
		Script:         expanded,
		Output:         result.Output,
		captureSource:  result.Source,
		captureElapsed: result.Duration,
	}, nil
}

// FromScriptAndOutput creates a command from the command line arguments of
// go-fuck and the output that the caller captured. It does not re-run the
// command, so it is used when the output is already available.
func FromScriptAndOutput(raw []string, commandOutput string) (*Command, error) {
	script := FormatRawScript(raw)
	if script == "" {
		return nil, ErrEmptyCommand
	}
	return NewCommand(shells.Current().FromShell(script), commandOutput), nil
}

// FormatRawScript joins the raw command line parts into a single command.
func FormatRawScript(raw []string) string {
	return strings.TrimLeft(strings.Join(raw, " "), " ")
}

// HasOutput reports whether the command output was captured.
func (c *Command) HasOutput() bool {
	return c.CaptureSource() != capture.SourceNone
}

// CaptureSource reports how the command output was obtained.
func (c *Command) CaptureSource() capture.Source {
	if c.captureSource == "" {
		return capture.SourceNone
	}
	return c.captureSource
}

// CaptureDuration reports how long output capture took.
func (c *Command) CaptureDuration() time.Duration {
	return c.captureElapsed
}

// ScriptParts returns the command split into arguments using shell rules.
// Unparsable commands are split on whitespace.
//
// The slice is cached and shared between calls; callers that need to modify it
// must copy it first.
func (c *Command) ScriptParts() []string {
	c.partsOnce.Do(func() {
		c.parts = shells.Current().SplitCommand(c.Script)
	})
	return c.parts
}

// Update returns a copy of the command with the script and output replaced.
func (c *Command) Update(script, commandOutput string) *Command {
	return &Command{
		Script: script, Output: commandOutput,
		captureSource: c.captureSource, captureElapsed: c.captureElapsed,
	}
}

// WithScript returns a copy of the command with the script replaced.
func (c *Command) WithScript(script string) *Command {
	return c.Update(script, c.Output)
}

// WithOutput returns a copy of the command with the output replaced.
func (c *Command) WithOutput(commandOutput string) *Command {
	return c.Update(c.Script, commandOutput)
}

// String implements fmt.Stringer.
func (c *Command) String() string {
	return fmt.Sprintf("Command(script=%s, output=%s)", c.Script, c.Output)
}

// MatchFunc reports whether a rule matches a command.
type MatchFunc func(*Command) bool

// NewCommandFunc returns the corrected commands for a matched command.
type NewCommandFunc func(*Command) ([]string, error)

// SideEffectFunc performs a side effect before a corrected command runs.
type SideEffectFunc func(oldCommand *Command, script string) error

// Rule fixes commands.
type Rule struct {
	// Name is the rule name, derived from its file name.
	Name string
	// Match reports whether the rule applies to a command.
	Match MatchFunc
	// GetNewCommand returns one or more corrected commands.
	GetNewCommand NewCommandFunc
	// EnabledByDefault reports whether the rule is enabled unless it is listed
	// in the rules setting.
	EnabledByDefault bool
	// DefaultProbe optionally determines the default state instead of the static flag.
	// It must be safe to call concurrently.
	DefaultProbe func() bool
	// SideEffect is applied before the corrected command runs.
	SideEffect SideEffectFunc
	// Reason explains what the rule changes or why it applies.
	Reason string
	// SideEffectDescription describes the action performed before execution.
	SideEffectDescription string
	// Priority orders the rules. Lower values are tried first.
	Priority int
	// RequiresOutput reports whether the rule needs the command output.
	RequiresOutput bool
	// matchBySuggestion marks rules whose matching work is candidate generation.
	matchBySuggestion bool
}

// NewRule returns a rule with the default flags.
func NewRule(name string, match MatchFunc, getNewCommand NewCommandFunc) *Rule {
	return &Rule{
		Name:             name,
		Match:            match,
		GetNewCommand:    getNewCommand,
		EnabledByDefault: true,
		Priority:         1000,
		RequiresOutput:   true,
	}
}

// NewSuggestionRule returns a rule whose generator also determines applicability.
// An empty result means no match. The generator must not apply corrections.
func NewSuggestionRule(name string, suggest func(*Command) []string) *Rule {
	rule := NewRule(name, func(command *Command) bool { return len(suggest(command)) != 0 },
		func(command *Command) ([]string, error) { return suggest(command), nil })
	rule.matchBySuggestion = true
	return rule
}

// Corrections checks applicability and returns the rule's candidates. For rules
// that match by generating candidates, it calls the generator only once.
func (r *Rule) Corrections(command *Command) []*CorrectedCommand {
	if !r.matchBySuggestion {
		if !r.IsMatch(command) {
			return nil
		}
	} else {
		if !command.HasOutput() && r.RequiresOutput {
			return nil
		}
		if conf.Current().Debug {
			defer logs.DebugTime("Trying rule: " + r.Name + ";")()
		}
	}
	return r.GetCorrectedCommands(command)
}

// DefaultEnabled reports whether the rule participates in the default rule set.
func (r *Rule) DefaultEnabled() bool {
	if r.DefaultProbe != nil {
		return r.DefaultProbe()
	}
	return r.EnabledByDefault
}

// IsMatch reports whether the rule matches the command. A panicking or
// erroring rule is reported and treated as a non-match.
func (r *Rule) IsMatch(command *Command) (matched bool) {
	if !command.HasOutput() && r.RequiresOutput {
		return false
	}

	if conf.Current().Debug {
		stopTimer := logs.DebugTime("Trying rule: " + r.Name + ";")
		defer stopTimer()
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			logs.RuleFailed(r.Name, fmt.Errorf("%v", recovered))
			matched = false
		}
	}()

	return r.Match(command)
}

// GetCorrectedCommands returns corrected commands for a matched command.
//
// Priorities of multiple corrections are spread so that the first suggestion
// has the rule priority, the second one twice the rule priority and so on.
func (r *Rule) GetCorrectedCommands(command *Command) (corrected []*CorrectedCommand) {
	defer func() {
		if recovered := recover(); recovered != nil {
			logs.RuleFailed(r.Name, fmt.Errorf("%v", recovered))
			corrected = nil
		}
	}()

	newCommands, err := r.GetNewCommand(command)
	if err != nil {
		logs.RuleFailed(r.Name, err)
		return nil
	}

	if len(newCommands) == 0 {
		return nil
	}
	corrected = make([]*CorrectedCommand, 0, len(newCommands))
	for index, script := range newCommands {
		corrected = append(corrected, &CorrectedCommand{
			Script:                script,
			SideEffect:            r.SideEffect,
			Reason:                r.Reason,
			SideEffectDescription: r.SideEffectDescription,
			Priority:              (index + 1) * r.Priority,
		})
	}
	return corrected
}

// String implements fmt.Stringer.
func (r *Rule) String() string {
	return fmt.Sprintf("Rule(name=%s, priority=%d, enabled_by_default=%t, requires_output=%t)",
		r.Name, r.Priority, r.DefaultEnabled(), r.RequiresOutput)
}

// CorrectedCommand is a command fixed by a rule.
type CorrectedCommand struct {
	// Script is the corrected command line.
	Script string
	// RuleName is the name of the rule that produced the suggestion. It is set
	// by the corrector and is reported by the machine readable output.
	RuleName string
	// SideEffect is executed before the corrected command runs.
	SideEffect SideEffectFunc
	// Reason and SideEffectDescription are display metadata from the rule.
	Reason                string
	SideEffectDescription string
	// Priority orders the corrected commands. Lower values are suggested
	// first.
	Priority int
}

// Explanation falls back to the rule identity when it has no custom reason.
func (c *CorrectedCommand) Explanation() string {
	if c.Reason != "" {
		return c.Reason
	}
	if c.RuleName != "" {
		return "Matched rule: " + c.RuleName
	}
	return ""
}

// BeforeRun describes the extra action, rather than the command's own effects.
func (c *CorrectedCommand) BeforeRun() string {
	if c.SideEffect == nil {
		return ""
	}
	if c.SideEffectDescription != "" {
		return c.SideEffectDescription
	}
	return "Run an additional rule action"
}

// Equal reports whether two corrected commands are equal. The priority is
// ignored, mirroring the original implementation.
func (c *CorrectedCommand) Equal(other *CorrectedCommand) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.Script == other.Script && sameSideEffect(c.SideEffect, other.SideEffect)
}

// sameSideEffect reports whether two side effect functions are the same.
func sameSideEffect(a, b SideEffectFunc) bool {
	return sideEffectPointer(a) == sideEffectPointer(b)
}

// String implements fmt.Stringer.
func (c *CorrectedCommand) String() string {
	return fmt.Sprintf("CorrectedCommand(script=%s, rule=%s, side_effect=%t, priority=%d)",
		c.Script, c.RuleName, c.SideEffect != nil, c.Priority)
}

// runnableScript returns the script that is executed in the shell.
//
// When the repeat setting is enabled, the script is followed by a second
// go-fuck call that fixes the command again if it fails.
func (c *CorrectedCommand) runnableScript() string {
	if !conf.Current().Repeat {
		return c.Script
	}
	debug := ""
	if conf.Current().Debug {
		debug = "--debug "
	}
	repeat := fmt.Sprintf("%s --repeat %s--force-command %s",
		conf.Alias(), debug, shells.Current().Quote(c.Script))
	return shells.Current().Or(c.Script, repeat)
}

// Run applies the side effect, updates the shell history and prints the
// corrected command to standard output.
func (c *CorrectedCommand) Run(oldCommand *Command) {
	if c.SideEffect != nil {
		if err := c.SideEffect(oldCommand, c.Script); err != nil {
			logs.RuleFailed(c.Script, err)
		}
	}
	if conf.Current().AlterHistory {
		if err := shells.Current().PutToHistory(c.Script); err != nil {
			logs.Exception("Can't update history", err)
		}
	}
	fmt.Fprint(stdout, c.runnableScript())
}
