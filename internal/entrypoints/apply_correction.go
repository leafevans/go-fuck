package entrypoints

import (
	"fmt"
	"io"

	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/logs"
	"github.com/leafevans/go-fuck/v4/internal/shells"
	"github.com/leafevans/go-fuck/v4/internal/types"
)

// runnableScript returns the script that is executed in the shell.
//
// When the repeat setting is enabled, the script is followed by a second
// go-fuck call that fixes the command again if it fails.
func runnableScript(c *types.CorrectedCommand) string {
	if !conf.Current().Repeat {
		return c.Script
	}
	debug := ""
	if conf.Current().Debug {
		debug = "--debug "
	}
	repeat := fmt.Sprintf("%s --repeat %s--force-command %s",
		conf.Alias(), debug, shells.Current().Quote(c.Script))
	return shells.Current().Or(c.Script, repeat)
}

// applyCorrection applies the side effect, updates the shell history and prints the
// corrected command to standard output.
func applyCorrection(w io.Writer, oldCommand *types.Command, c *types.CorrectedCommand) {
	if c.SideEffect != nil {
		if err := c.SideEffect(oldCommand, c.Script); err != nil {
			logs.RuleFailed(c.Script, err)
		}
	}
	if conf.Current().AlterHistory {
		if err := shells.Current().PutToHistory(c.Script); err != nil {
			logs.Exception("Can't update history", err)
		}
	}
	fmt.Fprint(w, runnableScript(c))
}
