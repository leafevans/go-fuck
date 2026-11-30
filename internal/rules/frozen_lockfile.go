package rules

import (
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/utils"
)

// registerFrozenLockfileRule handles stale lockfiles in pnpm and Yarn Classic.
func registerFrozenLockfileRule(app, diagnostic string) {
	match := func(command *types.Command) bool {
		return strings.Contains(command.Output, diagnostic) && utils.Contains(command.ScriptParts(), app)
	}
	correct := func(command *types.Command) ([]string, error) {
		const frozen = "--frozen-lockfile"
		const unfrozen = "--no-frozen-lockfile"
		before, after, found := strings.Cut(command.Script, frozen)
		if found {
			return []string{before + unfrozen + after}, nil
		}
		return []string{command.Script + " " + unfrozen}, nil
	}
	register(types.NewRule(app+"_frozen_lockfile", match, correct))
}
