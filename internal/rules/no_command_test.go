package rules

import (
	"runtime"
	"strings"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/types"
)

// noCommandFakeExecutables returns the installed executables used by the tests.
func noCommandFakeExecutables() []string {
	return []string{"vim", "fsck", "git", "go", "python"}
}

// noCommandFakeHistory returns a fixed history for the no_command tests.
func noCommandFakeHistory(*types.Command) []string {
	return []string{"git commit"}
}

// noCommandSetup installs the fake dependencies and restores them afterwards.
func noCommandSetup(t *testing.T) {
	t.Helper()
	originalWhich := noCommandWhich
	originalExecutables := noCommandGetAllExecutables
	originalHistory := noCommandGetValidHistory
	noCommandWhich = func(string) string { return "" }
	noCommandGetAllExecutables = noCommandFakeExecutables
	noCommandGetValidHistory = noCommandFakeHistory
	t.Cleanup(func() {
		noCommandWhich = originalWhich
		noCommandGetAllExecutables = originalExecutables
		noCommandGetValidHistory = originalHistory
	})
}

func TestRuleNoCommand(t *testing.T) {
	resetTestState(t)
	rule := Get("no_command")
	if rule == nil {
		t.Fatal("no_command rule is not registered")
	}
	noCommandSetup(t)

	for _, testCase := range []struct {
		script string
		output string
	}{
		{"vom file.py", "vom: not found"},
		{"fucck", "fucck: not found"},
		{"puthon", "'puthon' is not recognized as an internal or external command"},
		{"got commit", "got: command not found"},
		{"gti commit -m \"new commit\"", "gti: command not found"},
	} {
		assertMatch(t, rule, testCase.script, testCase.output)
	}

	for _, testCase := range []struct {
		script string
		output string
		which  string
	}{
		{"qweqwe", "qweqwe: not found", ""},
		{"vom file.py", "some text", ""},
		{"vim file.py", "vim: not found", "/usr/bin/vim"},
	} {
		noCommandWhich = func(string) string { return "" }
		if testCase.which != "" {
			noCommandWhich = func(name string) string {
				if name == "vim" {
					return testCase.which
				}
				return ""
			}
		}
		assertNotMatch(t, rule, testCase.script, testCase.output)
	}
}

func TestNoCommandWindowsCandidates(t *testing.T) {
	names := []string{"go.mod", "go.exe", "GO.CMD", "git.EXE", "goo;foo.exe", "tool.VBS", "tool.CPL"}
	for _, tc := range []struct{ pathExt, want string }{{"", "go,git"}, {".EXE;.VBS", "go,git,tool"}} {
		if got := strings.Join(noCommandWindowsCandidates(names, tc.pathExt), ","); got != tc.want {
			t.Errorf("PATHEXT %q: got %q, want %q", tc.pathExt, got, tc.want)
		}
	}
}

func TestRuleNoCommandChinesePowerShell(t *testing.T) {
	resetTestState(t)
	noCommandSetup(t)
	rule := Get("no_command")
	const diagnostic = "' 不会被识别为 cmdlet、函数、脚本文件或可执行程序的名称。"
	gotOutput := "got: 术语 'got" + diagnostic
	assertMatch(t, rule, "got branch", gotOutput)
	assertNewCommands(t, rule, "got branch", gotOutput, []string{"git branch", "go branch"})
	gooOutput := "goo: 术语 'goo" + diagnostic + "\n\n[General Feedback]\n  最相似的命令是:\n    ➤ gmo\n"
	assertMatch(t, rule, "goo version", gooOutput)
	assertNewCommands(t, rule, "goo version", gooOutput, []string{"go version"})
	if runtime.GOOS == "windows" {
		t.Setenv("PATHEXT", ".EXE;.CMD")
		noCommandGetAllExecutables = func() []string { return []string{"go.mod", "go.exe", "goo;foo.exe", "git.EXE", "GIT.cmd"} }
		assertNewCommands(t, rule, "goo version", gooOutput, []string{"go version"})
		assertNewCommands(t, rule, "got branch", gotOutput, []string{"git branch", "go branch"})
	}
	assertNotMatch(t, rule, "got branch", gooOutput)
	assertNotMatch(t, rule, "goo version", "[General Feedback]\n  最相似的命令是: gmo")
}

func TestRuleNoCommandNewCommand(t *testing.T) {
	resetTestState(t)
	rule := Get("no_command")
	if rule == nil {
		t.Fatal("no_command rule is not registered")
	}
	noCommandSetup(t)

	for _, testCase := range []struct {
		script string
		want   []string
	}{
		{"vom file.py", []string{"vim file.py"}},
		{"fucck", []string{"fsck"}},
		{"got commit", []string{"git commit", "go commit"}},
		{"gti commit -m \"new commit\"", []string{"git commit -m \"new commit\""}},
	} {
		assertNewCommands(t, rule, testCase.script, "", testCase.want)
	}
}
