package rules

import (
	"strings"

	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/utils"
)

// azCLIInvalidChoice matches the invalid az command and captures it.
//
// Deviation: Go regular expressions (RE2) do not support lookaheads. The
// leading ".*" reproduces the greedy search that the Python rule anchors with
// the "(?=az)" lookahead.
var azCLIInvalidChoice = newRegexp(`.*: '(.*)' is not in the '.*' command group.`)

// azCLIOptions matches the choices suggested by the az CLI.
var azCLIOptions = newRegexp(`(?m)^The most similar choice to '.*' is:\n\s*(.*)$`)

// azCLIMatch reports whether the az CLI reported an invalid command that is not
// in a command group.
func azCLIMatch(command *types.Command) bool {
	return strings.Contains(command.Output, "is not in the") &&
		strings.Contains(command.Output, "command group")
}

// azCLINewCommand replaces the invalid az command with the suggested choices.
func azCLINewCommand(command *types.Command) ([]string, error) {
	return cliChoiceCorrections(command, azCLIInvalidChoice, azCLIOptions), nil
}

func init() {
	register(types.NewRule("az_cli",
		utils.ForApp([]string{"az"}, 0, azCLIMatch),
		azCLINewCommand))
}
