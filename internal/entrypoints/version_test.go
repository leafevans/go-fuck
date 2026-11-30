package entrypoints

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/rules"
	"github.com/leafevans/go-fuck/v4/internal/shells"
)

func TestVersionInfo(t *testing.T) {
	resetEntrypointsState(t)
	shells.Set(shells.NewBash())

	info := versionInfo()
	if info.Version != consts.Version {
		t.Fatalf("version = %q, want %q", info.Version, consts.Version)
	}
	if info.GoVersion != runtime.Version() {
		t.Fatalf("Go version = %q, want %q", info.GoVersion, runtime.Version())
	}
	if want := runtime.GOOS + "/" + runtime.GOARCH; info.Platform != want {
		t.Fatalf("platform = %q, want %q", info.Platform, want)
	}
	if info.Rules != rules.Count() || info.Rules == 0 {
		t.Fatalf("rules = %d, want %d", info.Rules, rules.Count())
	}
	if !strings.Contains(info.Shell, "Bash") {
		t.Fatalf("shell = %q, want Bash", info.Shell)
	}
	if info.ConfigPath == "" {
		t.Fatal("config path is empty")
	}
	if info.InstantMode == "" {
		t.Fatal("instant mode state is empty")
	}
	if info.Alias != "fuck" {
		t.Fatalf("alias = %q, want fuck", info.Alias)
	}
	if info.Executable == "" {
		t.Fatal("executable path is empty")
	}
	if !strings.Contains(info.Module, "go-fuck") {
		t.Fatalf("module = %q, want the go-fuck module", info.Module)
	}
}

func TestVersionInfoReportsLoggedShell(t *testing.T) {
	resetEntrypointsState(t)
	switch runtime.GOOS {
	case "linux", "darwin", "windows":
	default:
		t.Skip("instant mode is unavailable")
	}
	t.Setenv(consts.OutputLogEnv, "session.log")
	if got := versionInfo().InstantMode; got != "enabled (logged shell)" {
		t.Fatalf("instant mode = %q, want enabled (logged shell)", got)
	}
}

func TestPrintVersionRedirected(t *testing.T) {
	resetEntrypointsState(t)
	var output bytes.Buffer
	printVersionTo(&output, false)
	if got, want := output.String(), consts.AppName+" "+consts.Version+"\n"; got != want {
		t.Fatalf("version = %q, want %q", got, want)
	}
	output.Reset()
	printVersionTo(&output, true)
	if !strings.Contains(output.String(), "Built with "+runtime.Version()) {
		t.Fatalf("missing build version: %q", output.String())
	}
}
