package entrypoints

import (
	"bytes"
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/logs"
)

func instantLogFor(t *testing.T, command, commandOutput string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "instant.log")
	content := consts.UserCommandMark + "$ " + command + "\n" + commandOutput + "\n" +
		consts.UserCommandMark + "$ "
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExplainUsesInstantCaptureWithoutExecuting(t *testing.T) {
	resetEntrypointsState(t)
	t.Setenv(consts.OutputLogEnv, instantLogFor(t,
		"git brnch", "git: 'brnch' is not a git command. See 'git --help'.\n\n"+
			"The most similar command is\nbranch"))
	var diagnostics bytes.Buffer
	logs.SetOutput(&diagnostics)

	code, stdout, _ := runMain(t, "go-fuck", "--explain",
		"--capture-mode", "instant", "--force-command", "git brnch")
	if code != 0 {
		t.Fatalf("Main(--explain) = %d, stdout=%q diagnostics=%q", code, stdout, diagnostics.String())
	}
	if stdout != "" {
		t.Fatalf("explain wrote executable output to stdout: %q", stdout)
	}
	for _, want := range []string{
		"go-fuck explain", "Capture", "instant_log", "Suggestions",
		"git branch", "Rule:", "git_not_command", "Execute:",
	} {
		if !strings.Contains(diagnostics.String(), want) {
			t.Fatalf("explain output %q does not contain %q", diagnostics.String(), want)
		}
	}
}

func TestExplainDistinguishesMissingAndEmptyOutput(t *testing.T) {
	for _, tc := range []struct {
		name, source, message string
		provideOutput         bool
	}{
		{"unavailable", "none", "Original output unavailable; the command was not re-run.", false},
		{"provided empty", "provided", "No enabled rule produced a suggestion", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetEntrypointsState(t)
			t.Chdir(t.TempDir())
			var diagnostics bytes.Buffer
			logs.SetOutput(&diagnostics)
			args := []string{"go-fuck", "--explain", "--capture-mode", "rerun", "--force-command", "echo original > ran"}
			if tc.provideOutput {
				if err := os.WriteFile("empty.log", nil, 0o600); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--output-from", "empty.log")
			}
			code, stdout, _ := runMain(t, args...)
			got := diagnostics.String()
			if code != 1 || stdout != "" || !strings.Contains(got, "Capture   "+tc.source) || !strings.Contains(got, tc.message) {
				t.Fatalf("explain = (%d, %q, %q)", code, stdout, got)
			}
			if strings.Contains(got, "--output-from") == tc.provideOutput {
				t.Fatalf("unexpected saved-output hint: %q", got)
			}
			if _, err := os.Stat("ran"); !os.IsNotExist(err) {
				t.Fatalf("explain created the rerun marker: %v", err)
			}
		})
	}
}

func TestExplainJSONIncludesCaptureSource(t *testing.T) {
	resetEntrypointsState(t)
	t.Setenv(consts.OutputLogEnv, instantLogFor(t,
		"git brnch", "git: 'brnch' is not a git command. See 'git --help'.\n\n"+
			"The most similar command is\nbranch"))

	code, stdout, stderr := runMain(t, "go-fuck", "--json", "--explain",
		"--capture-mode", "instant", "--force-command", "git brnch")
	if code != 0 || stderr != "" {
		t.Fatalf("Main(--json --explain) = %d, stdout=%q stderr=%q", code, stdout, stderr)
	}
	var result jsonResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatal(err)
	}
	if result.CaptureSource != "instant_log" {
		t.Fatalf("CaptureSource = %q, want instant_log", result.CaptureSource)
	}
}
