package entrypoints

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/corrector"
	"github.com/leafevans/go-fuck/v4/internal/logs"
)

func TestUnknownRuleSettings(t *testing.T) {
	if got := unknownRuleSettings(nil); got != nil {
		t.Fatalf("unknownRuleSettings(nil) = %q, want nil", got)
	}

	valid := conf.Default()
	valid.Rules = []string{consts.AllEnabled, "git_push"}
	valid.ExcludeRules = []string{"git_push"}
	valid.Priority = map[string]int{"git_push": 1}
	if got := unknownRuleSettings(valid); len(got) != 0 {
		t.Fatalf("unknownRuleSettings(valid) = %q, want none", got)
	}

	settings := conf.Default()
	settings.Rules = []string{consts.AllEnabled, "git_pushh", " "}
	settings.ExcludeRules = []string{"nope", ""}
	settings.Priority = map[string]int{"priority-typo": 10}
	want := []string{
		`exclude_rules "nope"`,
		`priority "priority-typo"`,
		`rules "git_pushh"`,
	}
	if diff := cmp.Diff(want, unknownRuleSettings(settings)); diff != "" {
		t.Fatalf("unknownRuleSettings() mismatch (-want +got):\n%s", diff)
	}
}

func TestWarnUnknownRuleSettings(t *testing.T) {
	settings := conf.Default()
	settings.ExcludeRules = []string{"git_pushh"}
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	t.Cleanup(func() {
		logs.SetOutput(os.Stderr)
	})

	warnUnknownRuleSettings(settings)
	output := buffer.String()
	if !strings.Contains(output, "Unknown rule names") || !strings.Contains(output, "git_pushh") {
		t.Fatalf("warnUnknownRuleSettings() output = %q, want the unknown rule name", output)
	}

	buffer.Reset()
	warnUnknownRuleSettings(conf.Default())
	if buffer.Len() != 0 {
		t.Fatalf("warnUnknownRuleSettings() warned for the default settings: %q", buffer.String())
	}
}

func TestConflictingRuleSettings(t *testing.T) {
	if got := conflictingRuleSettings(nil); got != nil {
		t.Fatalf("conflictingRuleSettings(nil) = %q, want nil", got)
	}
	if got := conflictingRuleSettings(conf.Default()); len(got) != 0 {
		t.Fatalf("conflictingRuleSettings(default) = %q, want none", got)
	}

	excludedSettings := conf.Default()
	excludedSettings.ExcludeRules = []string{"git_push", "unknown"}
	excludedSettings.Rules = []string{consts.AllEnabled, "git_push"}
	got := conflictingRuleSettings(excludedSettings)
	want := []string{`rules "git_push" also appears in exclude_rules`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("conflictingRuleSettings() mismatch (-want +got):\n%s", diff)
	}

	prioritySettings := conf.Default()
	prioritySettings.ExcludeRules = []string{"git_push"}
	prioritySettings.Priority = map[string]int{"git_push": 10}
	got = conflictingRuleSettings(prioritySettings)
	want = []string{`priority "git_push" is ignored because the rule is excluded`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("conflictingRuleSettings() mismatch (-want +got):\n%s", diff)
	}

	disabledSettings := conf.Default()
	disabledSettings.Rules = []string{"git_add"}
	disabledSettings.Priority = map[string]int{"git_push": 10}
	got = conflictingRuleSettings(disabledSettings)
	want = []string{`priority "git_push" is ignored because the rule is not enabled`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("conflictingRuleSettings() mismatch (-want +got):\n%s", diff)
	}

	enabledSettings := conf.Default()
	enabledSettings.Rules = []string{consts.AllEnabled}
	enabledSettings.Priority = map[string]int{"git_push": 10}
	if got := conflictingRuleSettings(enabledSettings); len(got) != 0 {
		t.Fatalf("conflictingRuleSettings(enabled) = %q, want none", got)
	}
}

func TestPriorityConflictsSortedAndDeduplicated(t *testing.T) {
	settings := conf.Default()
	settings.Rules = []string{"git_add"}
	settings.Priority = map[string]int{"git_push": 1, " git_push ": 2, "git_commit_add": 3, "unknown": 4}
	want := []string{
		`priority "git_commit_add" is ignored because the rule is not enabled`,
		`priority "git_push" is ignored because the rule is not enabled`,
	}
	for range 20 {
		if diff := cmp.Diff(want, conflictingRuleSettings(settings)); diff != "" {
			t.Fatalf("conflictingRuleSettings() mismatch (-want +got):\n%s", diff)
		}
	}
}

func TestConflictingRuleSettingsMixedEntries(t *testing.T) {
	settings := conf.Default()
	settings.Rules = []string{"git_push", " " + consts.AllEnabled + " ", " git_push ", "git_commit_add", " unknown ", " "}
	settings.ExcludeRules = []string{" git_commit_add ", "git_push", " git_push ", "unknown", " "}
	settings.Priority = map[string]int{"git_push": 1, " git_push ": 2, "git_add": 3, "unknown": 4}
	want := []string{
		`priority "git_push" is ignored because the rule is excluded`,
		`rules "git_commit_add" also appears in exclude_rules`,
		`rules "git_push" also appears in exclude_rules`,
	}
	if diff := cmp.Diff(want, conflictingRuleSettings(settings)); diff != "" {
		t.Fatalf("conflictingRuleSettings() mismatch (-want +got):\n%s", diff)
	}
}

func TestPriorityDiagnosticsAgreeWithRuleSelection(t *testing.T) {
	resetEntrypointsState(t)
	settings := conf.Current()
	settings.Priority = map[string]int{"git_add": 10, "git_commit_add": 20, "git_push": 30}
	for _, tc := range []struct {
		name             string
		listed, excluded []string
		want             []string
	}{
		{"explicit order", []string{"git_commit_add", "git_add"}, nil, []string{"git_add", "git_commit_add"}},
		{"exclusion wins", []string{"git_add", "git_push"}, []string{"git_push"}, []string{"git_add"}},
		{"defaults", []string{consts.AllEnabled, "git_add"}, []string{"git_push"}, []string{"git_add", "git_commit_add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings.Rules, settings.ExcludeRules = tc.listed, tc.excluded
			var selected []string
			for _, rule := range corrector.GetRules() {
				if _, ok := settings.Priority[rule.Name]; ok {
					selected = append(selected, rule.Name)
				}
			}
			if diff := cmp.Diff(tc.want, selected); diff != "" {
				t.Fatalf("selected priority rules mismatch (-want +got):\n%s", diff)
			}
			warnings := conflictingRuleSettings(settings)
			for name := range settings.Priority {
				prefix := "priority \"" + name + "\" is ignored"
				ignored := false
				for _, warning := range warnings {
					ignored = ignored || strings.HasPrefix(warning, prefix)
				}
				if ignored == slices.Contains(selected, name) {
					t.Errorf("priority warning for %q disagrees with selection: selected %q, warnings %q", name, selected, warnings)
				}
			}
		})
	}
}

func TestWarnConflictingRuleSettings(t *testing.T) {
	settings := conf.Default()
	settings.ExcludeRules = []string{"git_push"}
	settings.Priority = map[string]int{"git_push": 10}
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	t.Cleanup(func() {
		logs.SetOutput(os.Stderr)
	})

	warnConflictingRuleSettings(settings)
	if !strings.Contains(buffer.String(), "Conflicting rule settings") {
		t.Fatalf("warnConflictingRuleSettings() output = %q", buffer.String())
	}

	buffer.Reset()
	warnConflictingRuleSettings(conf.Default())
	if buffer.Len() != 0 {
		t.Fatalf("warnConflictingRuleSettings() warned for the default settings: %q", buffer.String())
	}
}

func TestDoctorWarnsAboutConflictingRuleSettings(t *testing.T) {
	resetEntrypointsState(t)
	settingsDir := conf.UserDir()
	writeTestFile(t, filepath.Join(settingsDir, "settings.json"),
		`{"exclude_rules": ["git_push"], "priority": {"git_push": 10}}`)

	code, stdout, _ := runMain(t, "go-fuck", "--doctor")
	if code != 0 {
		t.Fatalf("Main(--doctor) = %d, want 0", code)
	}
	for _, want := range []string{"inconsistent rule settings", "git_push"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("doctor output %q does not contain %q", stdout, want)
		}
	}
}

func TestDoctorWarnsAboutUnknownRuleNames(t *testing.T) {
	resetEntrypointsState(t)
	settingsDir := conf.UserDir()
	writeTestFile(t, filepath.Join(settingsDir, "settings.json"), `{"exclude_rules": ["git_pushh"]}`)

	code, stdout, _ := runMain(t, "go-fuck", "--doctor")
	if code != 0 {
		t.Fatalf("Main(--doctor) = %d, want 0", code)
	}
	for _, want := range []string{"unknown rule names", "git_pushh"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("doctor output %q does not contain %q", stdout, want)
		}
	}
}

func TestWarnInvalidSettings(t *testing.T) {
	settings := conf.Default()
	settings.InvalidValues = []string{"wait_command 0"}
	buffer := &bytes.Buffer{}
	logs.SetOutput(buffer)
	t.Cleanup(func() {
		logs.SetOutput(os.Stderr)
	})

	warnInvalidSettings(settings)
	if !strings.Contains(buffer.String(), "Invalid settings values") ||
		!strings.Contains(buffer.String(), "wait_command 0") {
		t.Fatalf("warnInvalidSettings() output = %q", buffer.String())
	}

	buffer.Reset()
	warnInvalidSettings(conf.Default())
	if buffer.Len() != 0 {
		t.Fatalf("warnInvalidSettings() warned for the default settings: %q", buffer.String())
	}
}

func TestDoctorWarnsAboutInvalidSettingsValues(t *testing.T) {
	resetEntrypointsState(t)
	settingsDir := conf.UserDir()
	writeTestFile(t, filepath.Join(settingsDir, "settings.json"), `{"wait_command": 0}`)

	code, stdout, _ := runMain(t, "go-fuck", "--doctor")
	if code != 0 {
		t.Fatalf("Main(--doctor) = %d, want 0", code)
	}
	for _, want := range []string{"invalid values", "wait_command 0"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("doctor output %q does not contain %q", stdout, want)
		}
	}
}
