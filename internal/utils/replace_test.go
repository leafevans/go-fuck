package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestReplaceArgumentsBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, script, from string
		targets, want      []string
	}{
		{"suffix wins", "git brnch brnch", "brnch", []string{"show", "brnch", "list", "show"}, []string{"git brnch show", "git brnch list", "git brnch show"}},
		{"first interior match", "git brnch brnch --all", "brnch", []string{"", "branch"}, []string{"git  brnch --all", "git branch brnch --all"}},
		{"part of another argument", "git brnches --all", "brnch", []string{"branch"}, nil},
		{"command name is not an argument", "git status", "git", []string{"gh"}, nil},
		{"tab is not a boundary", "git\tbrnch", "brnch", []string{"branch"}, nil},
		{"empty argument", "git  status", "", []string{"--help"}, []string{"git --help status"}},
		{"multi-word argument", "git foo bar baz", "foo bar", []string{"qux"}, []string{"git qux baz"}},
		{"no targets", "git brnch", "brnch", nil, nil},
		{"only unchanged target", "git brnch", "brnch", []string{"brnch"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReplaceArguments(tc.script, tc.from, tc.targets); got == nil || !slices.Equal(got, tc.want) {
				t.Fatalf("ReplaceArguments() = %#v, want non-nil slice with %q", got, tc.want)
			}
		})
	}
}

var benchmarkReplacements []string

func BenchmarkReplaceArguments(b *testing.B) {
	longPrefix := "git " + strings.Repeat("--config-option=value ", 100)
	targets := []string{"branch", "show", "checkout", "list", "status", "push", "fetch", "pull"}
	for _, tc := range []struct {
		name, script string
		targets      []string
	}{
		{"short_single", "git brnch --all", targets[:1]},
		{"short_batch", "git brnch --all", targets},
		{"long_batch", longPrefix + "brnch --all", targets},
		{"long_miss", longPrefix + "branch --all", targets},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkReplacements = ReplaceArguments(tc.script, "brnch", tc.targets)
			}
		})
	}
}
