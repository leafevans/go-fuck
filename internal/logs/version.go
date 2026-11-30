package logs

import (
	"fmt"
	"io"
	"os"

	"github.com/leafevans/go-fuck/v4/internal/consts"
)

// VersionInfo describes the build and environment printed by --version --verbose.
type VersionInfo struct {
	// Version is the go-fuck version.
	Version string
	// GoVersion is the Go toolchain version that built the binary.
	GoVersion string
	// Shell is the detected shell, for example "ZSH 5.9".
	Shell string
	// Platform is the operating system and architecture.
	Platform string
	// Rules is the number of compiled in rules.
	Rules int
	// ConfigPath is the user settings file directory.
	ConfigPath string
	// InstantMode describes the instant mode state.
	InstantMode string
	// Fzf reports whether the fzf executable is available.
	Fzf bool
	// Alias is the configured shell alias name.
	Alias string
	// Executable is the path of the running binary.
	Executable string
	// Module is the module path and version that produced the binary.
	Module string
}

// PrintVersion prints a compact version line, with details only on request.
func PrintVersion(w io.Writer, info VersionInfo, verbose bool) {
	printVersion(w, NewRenderer(w), info, verbose)
}

func printVersion(w io.Writer, renderer Renderer, info VersionInfo, verbose bool) {
	fmt.Fprintln(w, renderer.Strong(consts.AppName)+" "+renderer.Accent(info.Version))
	if !verbose {
		return
	}
	fmt.Fprintln(w)
	fzf := "not installed"
	if info.Fzf {
		fzf = "installed"
	}
	for _, field := range []struct{ label, value string }{
		{"Built with", info.GoVersion},
		{"Platform", info.Platform},
		{"Shell", info.Shell},
		{"Rules", fmt.Sprint(info.Rules)},
		{"Config", info.ConfigPath},
		{"Instant", info.InstantMode},
		{"fzf", fzf},
		{"Alias", info.Alias},
		{"Binary", info.Executable},
		{"Module", info.Module},
	} {
		if field.value != "" {
			fmt.Fprintln(w, renderer.Field(field.label, " "+field.value))
		}
	}
}

// IsTerminal reports whether w is a character device such as a terminal.
func IsTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
