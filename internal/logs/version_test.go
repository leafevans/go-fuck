package logs

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// bannerInfo returns the fixture used by the banner tests.
func bannerInfo() VersionInfo {
	return VersionInfo{
		Version:     "1.2.3",
		GoVersion:   "go1.22",
		Shell:       "Bash 5.2",
		Platform:    "linux/amd64",
		Rules:       182,
		ConfigPath:  "/tmp/go-fuck/settings.json",
		InstantMode: "available (bash/zsh on Linux and macOS)",
		Fzf:         true,
		Alias:       "fuck",
		Executable:  "/usr/local/bin/go-fuck",
		Module:      "github.com/leafevans/go-fuck/v4",
	}
}

func TestPrintVersion(t *testing.T) {
	var buffer bytes.Buffer
	PrintVersion(&buffer, bannerInfo(), false)
	if got := buffer.String(); got != "go-fuck 1.2.3\n" {
		t.Fatalf("version = %q", got)
	}
	buffer.Reset()
	PrintVersion(&buffer, bannerInfo(), true)
	for _, want := range []string{"Built with go1.22", "linux/amd64", "Bash 5.2", "182", "installed", "github.com/leafevans/go-fuck/v4"} {
		if !strings.Contains(buffer.String(), want) {
			t.Errorf("verbose version missing %q: %s", want, buffer.String())
		}
	}
	if strings.Contains(buffer.String(), "\x1b[") {
		t.Fatal("redirected output contains terminal escapes")
	}
}

func TestPrintVersionOmitsUnavailableDetails(t *testing.T) {
	var output bytes.Buffer
	PrintVersion(&output, VersionInfo{Version: "1.2.3"}, true)
	const want = "go-fuck 1.2.3\n\nRules      0\nfzf        not installed\n"
	if got := output.String(); got != want {
		t.Fatalf("version = %q, want %q", got, want)
	}
}

func TestIsTerminalRejectsClosedFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	if IsTerminal(f) {
		t.Error("regular file reported as a terminal")
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if IsTerminal(f) {
		t.Fatal("closed file reported as a terminal")
	}
}

// setBannerEnvironment isolates the environment variables that influence the
// color profile detection.
func setBannerEnvironment(t *testing.T, term, colorTerm, wtSession, noColor string) {
	t.Helper()
	t.Setenv("TERM", term)
	t.Setenv("COLORTERM", colorTerm)
	t.Setenv("WT_SESSION", wtSession)
	t.Setenv("NO_COLOR", noColor)
}
