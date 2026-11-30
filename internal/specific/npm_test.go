package specific

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// npm6ScriptOutput is the script list of npm 6.
const npm6ScriptOutput = "Scripts available in audit@1.0.0 via `npm run-script`:\n" +
	"  build\n" +
	"    echo build\n" +
	"  test\n" +
	"    echo test\n"

// npm11ScriptOutput is the script list of npm 7 and newer, which splits the
// lifecycle scripts from the scripts available via npm run.
const npm11ScriptOutput = "Lifecycle scripts included in audit@1.0.0:\n" +
	"  test\n" +
	"    echo test\n" +
	"available via `npm run`:\n" +
	"  build\n" +
	"    echo build\n"

func TestParseNpmScripts(t *testing.T) {
	testCases := []struct {
		name   string
		output string
		want   []string
	}{
		{"npm 6", npm6ScriptOutput, []string{"build", "test"}},
		{"npm 7 and newer", npm11ScriptOutput, []string{"test", "build"}},
		{"whitespace-only row", npm6ScriptOutput + "  \t\r\n  lint\tmetadata\r\n    not-a-script\r\n", []string{"build", "test", "lint"}},
		{"empty", "", nil},
		{"unrelated", "added 3 packages\n", nil},
		{"footer ends the listing", npm6ScriptOutput + "npm notice done\n  not-a-script\n", []string{"build", "test"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if diff := cmp.Diff(testCase.want, parseNpmScripts(testCase.output)); diff != "" {
				t.Fatalf("parseNpmScripts() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// stubNpmRunScript replaces the npm invocation of the package.
func stubNpmRunScript(t *testing.T, output string, err error) {
	t.Helper()
	original := npmRunScriptOutput
	npmRunScriptOutput = func() ([]byte, error) { return []byte(output), err }
	t.Cleanup(func() { npmRunScriptOutput = original })
}

// stubPackageScripts replaces the package.json script reader of the package.
func stubPackageScripts(t *testing.T, scripts []string) {
	t.Helper()
	original := PackageScripts
	PackageScripts = func() []string { return scripts }
	t.Cleanup(func() { PackageScripts = original })
}

func TestNpmScripts(t *testing.T) {
	t.Run("reads the npm list", func(t *testing.T) {
		stubNpmRunScript(t, npm11ScriptOutput, nil)
		stubPackageScripts(t, []string{"from-package-json"})
		if diff := cmp.Diff([]string{"test", "build"}, npmScripts()); diff != "" {
			t.Fatalf("npmScripts() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("falls back for a failing npm", func(t *testing.T) {
		stubNpmRunScript(t, "", errors.New("npm is missing"))
		stubPackageScripts(t, []string{"build", "test"})
		if diff := cmp.Diff([]string{"build", "test"}, npmScripts()); diff != "" {
			t.Fatalf("npmScripts() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("falls back for an unknown output format", func(t *testing.T) {
		stubNpmRunScript(t, "something new\n", nil)
		stubPackageScripts(t, []string{"lint"})
		if diff := cmp.Diff([]string{"lint"}, npmScripts()); diff != "" {
			t.Fatalf("npmScripts() mismatch (-want +got):\n%s", diff)
		}
	})
}
