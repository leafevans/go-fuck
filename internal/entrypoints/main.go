// Package entrypoints implements the go-fuck command line entry points.
package entrypoints

import (
	"fmt"
	"os"

	"github.com/leafevans/go-fuck/v4/internal/argumentparser"
	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
	"github.com/leafevans/go-fuck/v4/internal/system"
)

// Main is the entry point of the go-fuck command. It returns the process exit
// code.
func Main() int {
	return recoverEntrypoints(dispatch)
}

// dispatch parses the command line and runs the requested entry point.
func dispatch() int {
	consts.SetExecutableName(os.Args[0])
	system.InitOutput()

	args, err := argumentparser.Parse(os.Args)
	if err != nil {
		renderer := logs.NewRenderer(os.Stderr)
		fmt.Fprintln(os.Stderr, renderer.Diagnostic(logs.StatusFail,
			consts.ExecutableName()+": "+err.Error()))
		fmt.Fprintln(os.Stderr, argumentparser.UsageFor(os.Stderr))
		return 2
	}

	switch {
	case args.Help:
		fmt.Fprint(os.Stdout, argumentparser.HelpFor(os.Stdout))
		return 0
	case args.Version:
		ensureShell()
		printVersion(args.Verbose || args.Debug)
		return 0
	case args.ListRules:
		return listRules(args)
	case args.Doctor:
		ensureShell()
		return doctor(args)
	case args.ShellLogger != "":
		return shellLogger(args.ShellLogger)
	case args.AliasRequested:
		ensureShell()
		return printAlias(args)
	case args.Setup:
		ensureShell()
		return setup(args)
	case args.JSON || args.Preview || args.Explain || args.NoRerun || len(args.Command) > 0 || args.ForceCommand != "" || os.Getenv("TF_HISTORY") != "":
		ensureShell()
		return fixCommand(args)
	default:
		fmt.Fprintln(os.Stderr, argumentparser.UsageFor(os.Stderr))
		return 0
	}
}

// ensureShell detects the invoking shell and installs it as the current shell.
//
// Only commands that inspect or run the shell call it: detecting the shell walks
// the process tree, which takes a few milliseconds on Unix and tens of
// milliseconds on Windows. Information commands such as --help and
// --list-rules do not need it, so they stay fast.
func ensureShell() {
	shells.Set(shells.Detect())
}

// recoverEntrypoints runs fn and converts a panic into a friendly error so
// that an internal error does not print a raw stack trace in the shell.
func recoverEntrypoints(fn func() int) (code int) {
	defer func() {
		if recovered := recover(); recovered != nil {
			renderer := logs.NewRenderer(os.Stderr)
			fmt.Fprintln(os.Stderr, renderer.Diagnostic(logs.StatusFail,
				consts.ExecutableName()+": internal error: "+fmt.Sprint(recovered)))
			fmt.Fprintln(os.Stderr, renderer.Muted("Please report this at https://github.com/leafevans/go-fuck/issues"))
			code = 1
		}
	}()
	return fn()
}
