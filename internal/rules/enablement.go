package rules

import "github.com/leafevans/go-fuck/v4/internal/types"

// Enablement is the configured status of a rule.
type Enablement uint8

const (
	NotEnabled Enablement = iota
	Enabled
	Excluded
)

// ConfiguredEnablement applies exclusions before explicit and default enablement.
func ConfiguredEnablement(rule *types.Rule, excluded, listed, defaults bool) Enablement {
	if excluded {
		return Excluded
	}
	if listed || (defaults && rule.DefaultEnabled()) {
		return Enabled
	}
	return NotEnabled
}
