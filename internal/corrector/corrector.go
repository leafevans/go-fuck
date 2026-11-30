// Package corrector collects the enabled rules and produces the corrected
// commands for a failed command.
package corrector

import (
	"cmp"
	"slices"
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/consts"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/rules"
	"github.com/leafevans/go-fuck/v4/internal/types"
)

// GetRules returns the enabled rules ordered by priority.
//
// Rules listed in the exclude_rules setting are skipped and the priority
// setting overrides a rule priority.
func GetRules() []*types.Rule {
	return configuredRules(conf.Current())
}

// configuredRules returns the enabled rules ordered by effective priority.
func configuredRules(settings *conf.Settings) []*types.Rule {
	all := rules.All()
	enabled := make([]*types.Rule, 0, len(all))
	walkEnabledRules(settings, all, func(rule *types.Rule) {
		enabled = append(enabled, rule)
	})
	if len(settings.Priority) == 0 {
		return enabled
	}
	for i, rule := range enabled {
		if priority, overridden := settings.Priority[rule.Name]; overridden {
			configured := *rule
			configured.Priority = priority
			enabled[i] = &configured
		}
	}
	slices.SortStableFunc(enabled, func(left, right *types.Rule) int {
		return cmp.Compare(left.Priority, right.Priority)
	})
	return enabled
}

// walkEnabledRules calls visit for each rule enabled by settings.
func walkEnabledRules(settings *conf.Settings, all []*types.Rule, visit func(*types.Rule)) {
	if len(settings.ExcludeRules) == 0 && len(settings.Rules) == 1 && settings.Rules[0] == consts.AllEnabled {
		for _, rule := range all {
			if rule.DefaultEnabled() {
				visit(rule)
			}
		}
		return
	}
	excluded := make(map[string]struct{}, len(settings.ExcludeRules))
	for _, name := range settings.ExcludeRules {
		excluded[name] = struct{}{}
	}
	// Small lists are cheaper to scan and avoid allocating a lookup table.
	const indexedRuleThreshold = 16
	var listedNames map[string]struct{}
	defaults := false
	if len(settings.Rules) > indexedRuleThreshold {
		listedNames = make(map[string]struct{}, len(settings.Rules))
		for _, name := range settings.Rules {
			listedNames[name] = struct{}{}
		}
		_, defaults = listedNames[consts.AllEnabled]
	} else {
		defaults = slices.Contains(settings.Rules, consts.AllEnabled)
	}
	for _, rule := range all {
		_, skip := excluded[rule.Name]
		var listed bool
		if !skip {
			if listedNames != nil {
				_, listed = listedNames[rule.Name]
			} else {
				listed = slices.Contains(settings.Rules, rule.Name)
			}
		}
		switch rules.ConfiguredEnablement(rule, skip, listed, defaults) {
		case rules.Excluded:
			logs.Debug("Ignoring excluded rule: %s", rule.Name)
		case rules.Enabled:
			visit(rule)
		}
	}
}

// OrganizeCommands sorts the corrected commands and removes duplicates.
//
// The first command of the input is always returned first, because it is the
// primary suggestion of the highest priority rule.
func OrganizeCommands(commands []*types.CorrectedCommand) []*types.CorrectedCommand {
	return organizeCommands(slices.Clone(commands), conf.Current().Debug)
}

// organizeCommands may reorder and compact its caller-owned slice.
func organizeCommands(ordered []*types.CorrectedCommand, debug bool) []*types.CorrectedCommand {
	if len(ordered) == 0 {
		return nil
	}
	slices.SortStableFunc(ordered[1:], func(left, right *types.CorrectedCommand) int {
		return cmp.Compare(left.Priority, right.Priority)
	})

	organized := ordered[:0]
	const linearDedupLimit = 16
	if len(ordered) <= linearDedupLimit {
		// Most corrections have only a few candidates; skip building a hash index.
		for _, command := range ordered {
			if !slices.ContainsFunc(organized, command.Equal) {
				organized = append(organized, command)
			}
		}
	} else {
		seen := types.NewCorrectedCommandSet(len(ordered))
		for _, command := range ordered {
			if seen.Add(command) {
				organized = append(organized, command)
			}
		}
	}
	clear(ordered[len(organized):])

	if debug {
		descriptions := make([]string, len(organized))
		for i, command := range organized {
			descriptions[i] = command.String()
		}
		logs.Debug("Corrected commands: %s", strings.Join(descriptions, ", "))
	}
	return organized
}

// GetCorrectedCommands returns the sorted and deduplicated corrected commands
// for a failed command.
func GetCorrectedCommands(command *types.Command) []*types.CorrectedCommand {
	settings := conf.Current()
	var corrected []*types.CorrectedCommand
	collect := func(rule *types.Rule) {
		corrected = appendCorrections(corrected, command.Script, rule.Name, rule.Corrections(command))
	}
	if len(settings.Priority) == 0 {
		walkEnabledRules(settings, rules.All(), collect)
	} else {
		for _, rule := range configuredRules(settings) {
			collect(rule)
		}
	}
	return organizeCommands(corrected, settings.Debug)
}

// appendCorrections adds suggestions directly, skipping no-ops without a side effect.
func appendCorrections(dst []*types.CorrectedCommand, original, ruleName string, candidates []*types.CorrectedCommand) []*types.CorrectedCommand {
	for _, candidate := range candidates {
		if candidate.SideEffect == nil && candidate.Script == original {
			continue
		}
		candidate.RuleName = ruleName
		dst = append(dst, candidate)
	}
	return dst
}
