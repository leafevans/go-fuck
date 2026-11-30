package entrypoints

import (
	"io"
	"os"
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/argumentparser"
	"github.com/leafevans/go-fuck/v4/internal/capture"
	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/corrector"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/ui"
)

// fixCommand fixes the previous command and prints the corrected command on
// standard output.
func fixCommand(args *argumentparser.Args) int {
	settings, err := conf.Load(&conf.Args{
		Yes: args.Yes, Debug: args.Debug, Repeat: args.Repeat,
		CaptureMode: args.CaptureMode,
	})
	if err != nil {
		logs.Exception("Can't load settings", err)
	} else {
		warnUnknownSettings(settings)
		warnInvalidSettings(settings)
		warnUnknownRuleSettings(settings)
		warnConflictingRuleSettings(settings)
	}
	loadCustomRules()
	warnOutdatedAlias()

	stopTimer := logs.DebugTime("Total")
	defer stopTimer()
	logs.Debug("Run with settings: %+v", conf.Current())

	rawCommand := getRawCommand(args)
	script := strings.TrimLeft(strings.Join(rawCommand, " "), " ")
	if strings.TrimSpace(script) == "" {
		return reportMissingCommand(args.JSON)
	}
	if hint := entryPointHint(rawCommand); hint != "" && !args.JSON {
		// The words are not corrections: report the flag instead of running
		// the word as a command, which would fail without an explanation.
		logs.Failed(hint)
		return 1
	}

	var result capture.Result
	if args.OutputFrom != "" {
		commandOutput, err := readCommandOutput(args.OutputFrom)
		if err != nil {
			logs.Exception("Can't read the command output", err)
			return 1
		}
		result = capture.Result{Output: commandOutput, Source: capture.SourceProvided}
	}

	expanded := shells.Current().FromShell(script)
	if args.OutputFrom == "" {
		result = capture.Capture(capture.Request{
			Script:     script,
			Expanded:   expanded,
			AllowRerun: !args.NoRerun && !args.Preview && !args.Explain,
			Mode:       capture.Mode(conf.Current().CaptureMode),
		})
	}
	command := types.NewCapturedCommand(expanded, result)
	return handleCorrections(args, command, corrector.GetCorrectedCommands(command))
}

// handleCorrections presents or applies suggestions without fetching output again.
func handleCorrections(args *argumentparser.Args, command *types.Command, corrected []*types.CorrectedCommand) int {
	switch {
	case args.JSON:
		return printJSON(command, corrected)
	case args.Explain:
		ui.ExplainCommands(command, corrected)
		if len(corrected) == 0 {
			return 1
		}
		return 0
	case len(corrected) == 0:
		if command.HasOutput() {
			logs.Failed("No matching correction rule found.")
		} else {
			logs.Failed("No suggestion without the original command output. Provide it with --force-command and --output-from.")
		}
		return 1
	case args.Preview:
		ui.PreviewCommands(corrected)
		return 0
	}
	selected := ui.SelectCommand(corrected)
	if selected == nil {
		return 1
	}
	applyCorrection(os.Stdout, command, selected)
	return 0
}

// entryPointHint explains a word that names an information command but was
// passed as the command to fix, such as "go-fuck doctor" instead of
// "go-fuck --doctor".
//
// The shell alias passes its arguments as the command to fix, so "fuck doctor"
// stays a correction. Only a direct call outside the alias is answered with the
// flag, because the words never name a shell command that go-fuck should run.
func entryPointHint(rawCommand []string) string {
	if os.Getenv(consts.AliasEnv) != "" || len(rawCommand) != 1 {
		return ""
	}
	name := consts.ExecutableName()
	switch strings.TrimSpace(rawCommand[0]) {
	case "setup":
		return name + " setup is not a shell command to fix: run " + name + " --setup to add the alias to your shell configuration."
	case "doctor":
		return name + " doctor is not a shell command to fix: run " + name + " --doctor to print the shell integration report."
	}
	return ""
}

// reportMissingCommand writes the empty-command result in JSON or text mode.
func reportMissingCommand(json bool) int {
	if json {
		return printJSON(nil, nil)
	}
	logs.Failed("No usable command in shell history. Specify one with --force-command.")
	return 0
}

// readCommandOutput returns the output of the failed command from a file, or
// from standard input when the file is "-".
//
// Strip the UTF-8 byte order mark and carriage returns so rules can match
// the text consistently across platforms.
func readCommandOutput(path string) (string, error) {
	var output []byte
	var err error
	if path == "-" {
		output, err = io.ReadAll(os.Stdin)
	} else {
		output, err = os.ReadFile(path)
	}
	if err != nil {
		return "", err
	}
	text := strings.TrimPrefix(string(output), "\uFEFF")
	return strings.ReplaceAll(text, "\r", ""), nil
}

// warnUnknownSettings reports top level settings file keys that go-fuck
// ignores, so a typo such as "rule" instead of "rules" does not go unnoticed.
func warnUnknownSettings(settings *conf.Settings) {
	if settings == nil || len(settings.UnknownKeys) == 0 {
		return
	}
	logs.Warn("Unknown settings in settings.json (ignored): " + strings.Join(settings.UnknownKeys, ", "))
}

// warnInvalidSettings reports settings values that were out of range and
// replaced with the built-in defaults.
func warnInvalidSettings(settings *conf.Settings) {
	if settings == nil || len(settings.InvalidValues) == 0 {
		return
	}
	logs.Warn("Invalid settings values (using the defaults): " + strings.Join(settings.InvalidValues, ", "))
}
