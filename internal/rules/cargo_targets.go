package rules

import (
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/utils"
)

// registerCargoMissingTargetRule registers a rule for a misspelled Cargo target.
// A nonempty subcommand restricts the rule to that Cargo subcommand.
func registerCargoMissingTargetRule(kind, subcommand string) {
	diagnostic := newRegexp("no " + kind + " target named `([^`]+)`")
	marker := "available " + kind + " targets:"
	option := "--" + kind
	match := func(command *types.Command) bool {
		if subcommand != "" {
			words := simpleCommandWords(command.Script)
			if index := cargoSubcommandIndex(words); index < 0 || words[index].text != subcommand {
				return false
			}
		}
		return diagnostic.MatchString(command.Output) && len(cargoAvailableTargets(command.Output, marker)) > 0
	}
	correct := func(command *types.Command) ([]string, error) {
		groups := diagnostic.FindStringSubmatch(command.Output)
		if groups == nil {
			return nil, nil
		}
		missing := groups[1]
		target := cargoClosestTarget(missing, cargoAvailableTargets(command.Output, marker))
		if target == "" {
			return nil, nil
		}
		return cargoReplaceTarget(command.Script, option, missing, target), nil
	}
	register(types.NewRule("cargo_missing_"+kind+"_target", utils.ForApp([]string{"cargo"}, 0, match), correct))
}

// cargoAvailableTargets returns the target names that cargo lists after the
// given section marker.
func cargoAvailableTargets(output, marker string) []string {
	_, after, ok := strings.Cut(output, marker)
	if !ok {
		return nil
	}
	var targets []string
	for line := range strings.SplitSeq(after, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(line, "    ") {
			break
		}
		targets = append(targets, trimmed)
	}
	return targets
}

// cargoClosestTarget returns the closest target to missing, or the only
// target when there is exactly one.
func cargoClosestTarget(missing string, targets []string) string {
	target := utils.GetClosest(missing, targets, 0.6, false)
	if target == "" && len(targets) == 1 {
		target = targets[0]
	}
	return target
}

func cargoGlobalOption(name string) commandOption {
	switch name {
	case "--config", "--color", "--directory", "-C", "-Z":
		return valueOption
	case "-v", "-vv", "--verbose", "-q", "--quiet", "--frozen", "--locked", "--offline":
		return flagOption
	default:
		return unknownOption
	}
}

func cargoSubcommandIndex(words []commandWord) int {
	index := 1
	if len(words) > index && strings.HasPrefix(words[index].text, "+") {
		index++
	}
	return subcommandIndex(words, index, cargoGlobalOption)
}

func cargoTargetOption(name string) commandOption {
	switch name {
	case "--bin", "--bench", "--example", "--test", "--features", "-F", "--package", "-p", "--exclude",
		"--manifest-path", "--target", "--target-dir", "--profile", "--jobs", "-j", "--message-format":
		return valueOption
	case "--release", "-r", "--workspace", "--all", "--all-features", "--no-default-features", "--no-run",
		"--all-targets", "--lib", "--bins", "--benches", "--examples", "--tests", "--doc", "--no-fail-fast":
		return flagOption
	default:
		return cargoGlobalOption(name)
	}
}

// cargoReplaceTarget edits a unique value of the specified Cargo selector,
// ignoring other option values and arguments passed to the test or binary.
func cargoReplaceTarget(script, option, missing, replacement string) []string {
	words := simpleCommandWords(script)
	index := cargoSubcommandIndex(words)
	if index < 0 {
		return nil
	}
	var target commandWord
	var prefix string
	for index++; index < len(words); {
		word := words[index]
		if word.text == "--" {
			break
		}
		if !strings.HasPrefix(word.text, "-") {
			index++
			continue
		}
		end, ok := optionEnd(words, index, cargoTargetOption)
		if !ok {
			return nil
		}
		name, value, inline := strings.Cut(word.text, "=")
		if name == option {
			candidate, candidatePrefix := word, name+"="
			if !inline {
				candidate, candidatePrefix = words[index+1], ""
				value = candidate.text
			}
			if value == missing {
				if target.end != 0 {
					return nil
				}
				target, prefix = candidate, candidatePrefix
			}
		}
		index = end
	}
	if target.end == 0 {
		return nil
	}
	return replaceCommandWord(script, target, prefix, replacement)
}
