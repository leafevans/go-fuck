package rules

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/specific"
	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/utils"
)

// Dependencies of the rule. They are variables so that tests do not depend on
// the installed executables or on the real shell history.
var (
	noCommandWhich             = utils.Which
	noCommandGetAllExecutables = utils.GetAllExecutables
	noCommandGetValidHistory   = utils.GetValidHistoryWithoutCurrent
)

// noCommandMatch reports whether the command executable does not exist but a
// similar executable does.
func noCommandMatch(command *types.Command) bool {
	parts := command.ScriptParts()
	if len(parts) == 0 {
		return false
	}
	// The output check is cheap; the executable lookup touches the file system,
	// so it only runs for output that names a missing command.
	if !strings.Contains(command.Output, "not found") &&
		!strings.Contains(command.Output, "is not recognized as") &&
		!powerShellChineseCommandNotFound(command.Output, parts[0]) {
		return false
	}
	if noCommandWhich(parts[0]) != "" {
		return false
	}
	return len(utils.GetCloseMatches(parts[0], noCommandCandidates(command, parts[0]), 0, 0.6)) > 0
}

// powerShellChineseCommandNotFound checks the missing term, not the optional
// feedback suggestions PowerShell attaches to its diagnostic.
func powerShellChineseCommandNotFound(output, executable string) bool {
	const marker = "术语 '"
	if !strings.Contains(output, marker) {
		return false
	}
	for line := range strings.SplitSeq(output, "\n") {
		_, term, ok := strings.Cut(line, marker)
		if !ok {
			continue
		}
		name, _, ok := strings.Cut(term, "' 不会被识别为 cmdlet、函数、脚本文件或可执行程序的名称")
		if ok && strings.EqualFold(name, executable) {
			return true
		}
	}
	return false
}

var noCommandBareName = newRegexp(`^[a-z0-9_][a-z0-9_.-]*$`)

// noCommandCandidates compares bare command names for localized PowerShell errors.
func noCommandCandidates(command *types.Command, executable string) []string {
	names := noCommandGetAllExecutables()
	if runtime.GOOS != "windows" || !powerShellChineseCommandNotFound(command.Output, executable) {
		return names
	}
	return noCommandWindowsCandidates(names, os.Getenv("PATHEXT"))
}

func noCommandWindowsCandidates(names []string, pathExt string) []string {
	extensions := strings.Split(strings.ToLower(pathExt), ";")
	if pathExt == "" {
		extensions = []string{".com", ".exe", ".bat", ".cmd"}
	}
	var candidates []string
	seen := make(map[string]bool)
	for _, name := range names {
		ext := filepath.Ext(name)
		if ext != "" && !slices.Contains(extensions, strings.ToLower(ext)) {
			continue
		}
		name = strings.ToLower(strings.TrimSuffix(name, ext))
		if !noCommandBareName.MatchString(name) || seen[name] {
			continue
		}
		seen[name] = true
		candidates = append(candidates, name)
	}
	return candidates
}

// noCommandUsedExecutables returns the executables used in the history.
func noCommandUsedExecutables(command *types.Command) []string {
	executables := []string{}
	for _, script := range noCommandGetValidHistory(command) {
		executables = append(executables, strings.SplitN(script, " ", 2)[0])
	}
	return executables
}

// noCommandNewCommand replaces the missing executable with similar ones.
func noCommandNewCommand(command *types.Command) ([]string, error) {
	parts := command.ScriptParts()
	if len(parts) == 0 {
		return nil, nil
	}
	oldCommand := parts[0]

	// First try the executables that were already used in the history, then
	// all executables that are installed.
	newCommands := []string{}
	if alreadyUsed := utils.GetClosest(oldCommand, noCommandUsedExecutables(command), 0.6, false); alreadyUsed != "" {
		newCommands = append(newCommands, alreadyUsed)
	}
	for _, cmd := range utils.GetCloseMatches(oldCommand, noCommandCandidates(command, oldCommand), 0, 0.6) {
		if !utils.Contains(newCommands, cmd) {
			newCommands = append(newCommands, cmd)
		}
	}

	results := make([]string, 0, len(newCommands))
	for _, cmd := range newCommands {
		results = append(results, strings.Replace(command.Script, oldCommand, cmd, 1))
	}
	return results, nil
}

func init() {
	rule := types.NewRule("no_command",
		specific.SudoSupportMatch(noCommandMatch),
		specific.SudoSupportNew(noCommandNewCommand))
	rule.Priority = 3000
	register(rule)
}
