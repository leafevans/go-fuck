package corrector

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/conf"
	"github.com/leafevans/go-fuck/v4/internal/shells"
	"github.com/leafevans/go-fuck/v4/internal/types"
	"github.com/leafevans/go-fuck/v4/internal/utils"
)

func BenchmarkOrganizeCommands(b *testing.B) {
	for _, size := range []int{10, 100, 1000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			conf.Reset()
			b.Cleanup(conf.Reset)
			commands := make([]*types.CorrectedCommand, size)
			for i := range commands {
				commands[i] = &types.CorrectedCommand{Script: "command " + strconv.Itoa(i), Priority: size - i}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				OrganizeCommands(commands)
			}
		})
	}
}

func BenchmarkOrganizeCommandsSideEffects(b *testing.B) {
	for _, size := range []int{100, 1000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			conf.Reset()
			b.Cleanup(conf.Reset)
			commands := make([]*types.CorrectedCommand, 0, 4*size)
			for _, effect := range []types.SideEffectFunc{nil, organizeEffectOne, organizeEffectTwo, organizeEffectOne} {
				for i := range size {
					commands = append(commands, &types.CorrectedCommand{
						Script: "command " + strconv.Itoa(i), SideEffect: effect, Priority: 100,
					})
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				OrganizeCommands(commands)
			}
		})
	}
}

// benchmarkCorrectorSetup resets the process wide state so that benchmarks do
// not depend on the user configuration, on the shell or on the installed
// tools.
//
// PATH is empty so that executable lookups fail before touching the file
// system: the benchmarks must not depend on which executables are installed,
// must not start external processes and must not use the network. This keeps
// the measurements deterministic on CI machines and on developer machines.
func benchmarkCorrectorSetup(b *testing.B) {
	b.Helper()
	conf.Reset()
	shells.Set(shells.NewGeneric())
	b.Setenv("PATH", "")
	// On Windows os/exec.LookPath also probes the current directory. Setting
	// this variable disables the probe, so executable lookups in the benchmark
	// fail without touching the file system. It is ignored on other platforms.
	b.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	utils.ResetCaches()
	b.Cleanup(func() {
		conf.Reset()
		shells.Set(shells.NewGeneric())
		utils.ResetCaches()
	})
}

// benchmarkGitPushOutput is a realistic output of a failed "git push".
func benchmarkGitPushOutput() string {
	return "fatal: The current branch master has no upstream branch.\n" +
		"To push the current branch and set the remote as upstream, use\n\n" +
		"    git push --set-upstream origin master\n\n"
}

// BenchmarkGetRules benchmarks collecting and ordering the enabled rules with
// the default settings.
func BenchmarkGetRules(b *testing.B) {
	benchmarkCorrectorSetup(b)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		GetRules()
	}
}

// BenchmarkGetCorrectedCommands benchmarks the complete correction hot path:
// selecting the enabled rules, matching them against the failed command and
// organizing the corrections.
func BenchmarkGetCorrectedCommands(b *testing.B) {
	benchmarkCorrectorSetup(b)
	command := types.NewCommand("git push", benchmarkGitPushOutput())

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		GetCorrectedCommands(command)
	}
}

// BenchmarkWalkExplicitRules isolates selection from rule matching and PATH probes.
func BenchmarkWalkExplicitRules(b *testing.B) {
	all := make([]*types.Rule, 258)
	for i := range all {
		all[i] = &types.Rule{Name: fmt.Sprintf("rule_%03d", i)}
	}
	for _, n := range []int{1, 8, 16, 32, 64, 128, 258} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			settings := &conf.Settings{Rules: make([]string, n)}
			for i := range n {
				settings.Rules[i] = all[len(all)-1-i].Name
			}
			noop := func(*types.Rule) {}
			b.ReportAllocs()
			for b.Loop() {
				walkEnabledRules(settings, all, noop)
			}
		})
	}
}

func BenchmarkScopedCobraHit(b *testing.B) {
	benchmarkCorrectorSetup(b)
	conf.Current().Rules = []string{"gh_unknown_command"}
	command := types.NewCommand("gh prr", "unknown command \"prr\" for \"gh\"\n\nDid you mean this?\n\torg\n\tpr\n")
	if got := GetCorrectedCommands(command); len(got) != 2 {
		b.Fatalf("GetCorrectedCommands() = %v, want two suggestions", got)
	}
	b.ReportAllocs()
	for b.Loop() {
		GetCorrectedCommands(command)
	}
}
