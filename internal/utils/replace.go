package utils

import (
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/types"
)

// ReplaceArgument replaces a single command line argument.
func ReplaceArgument(script, from, to string) string {
	start := argumentStart(script, from)
	if start < 0 {
		return script
	}
	return script[:start] + to + script[start+len(from):]
}

// argumentStart prefers a trailing match over the first space-delimited match.
func argumentStart(script, from string) int {
	if strings.HasSuffix(script, " "+from) {
		return len(script) - len(from)
	}
	if index := strings.Index(script, " "+from+" "); index >= 0 {
		return index + 1
	}
	return -1
}

// ReplaceArguments replaces from with every target and returns the commands
// that actually changed.
func ReplaceArguments(script, from string, targets []string) []string {
	if len(targets) == 0 {
		return []string{}
	}
	start := argumentStart(script, from)
	if start < 0 {
		return []string{}
	}
	before, after := script[:start], script[start+len(from):]
	corrected := make([]string, 0, len(targets))
	for _, target := range targets {
		if target != from {
			corrected = append(corrected, before+target+after)
		}
	}
	return corrected
}

// ReplaceArgumentsSorted replaces from with every candidate, ordered by its
// similarity to from, and returns the commands that actually changed.
//
// Rules that print several suggestions should use it so that the closest
// candidate is offered first, independently of the order the tool prints.
func ReplaceArgumentsSorted(script, from string, candidates []string) []string {
	return ReplaceArguments(script, from, SortBySimilarity(from, candidates))
}

// ReplaceCommand replaces a misspelled command with its closest matches.
func ReplaceCommand(command *types.Command, broken string, matched []string) []string {
	closeMatches := GetCloseMatches(broken, matched, 0, 0.1)
	results := make([]string, 0, len(closeMatches))
	seen := make(map[string]bool, len(closeMatches))
	for _, match := range closeMatches {
		suggestion := ReplaceArgument(command.Script, broken, strings.TrimSpace(match))
		// A correction that does not change the command is useless and makes
		// --repeat run the failing command again.
		if suggestion == command.Script || seen[suggestion] {
			continue
		}
		seen[suggestion] = true
		results = append(results, suggestion)
	}
	return results
}

// FindLineByPrefix returns the first line of output whose trimmed text starts
// with prefix, together with a boolean that reports whether such a line was
// found.
//
// Rules that parse a suggested command should look it up by its prefix instead
// of by its position: the captured output may carry extra empty lines, for
// example when the command was re-run by PowerShell.
func FindLineByPrefix(output, prefix string) (string, bool) {
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line, true
		}
	}
	return "", false
}

// GetAllMatchedCommands extracts the suggested commands from a command output
// that lists suggestions after one of the given separators.
func GetAllMatchedCommands(commandOutput string, separators ...string) []string {
	results := []string{}
	shouldYield := false
	for line := range strings.SplitSeq(commandOutput, "\n") {
		matched := false
		for _, separator := range separators {
			if strings.Contains(line, separator) {
				shouldYield = true
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if shouldYield && line != "" {
			results = append(results, strings.TrimSpace(line))
		}
	}
	return results
}
