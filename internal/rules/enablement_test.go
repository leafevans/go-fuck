package rules

import (
	"testing"

	"github.com/leafevans/go-fuck/v4/internal/types"
)

func TestConfiguredEnablement(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		excluded, listed, defaults, available bool
		want                                  Enablement
		probes                                int
	}{
		{"exclusion wins", true, true, true, true, Excluded, 0},
		{"explicit opt-in", false, true, true, false, Enabled, 0},
		{"explicit list without match", false, false, false, true, NotEnabled, 0},
		{"available default", false, false, true, true, Enabled, 1},
		{"unavailable default", false, false, true, false, NotEnabled, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probes := 0
			rule := &types.Rule{DefaultProbe: func() bool { probes++; return tc.available }}
			if got := ConfiguredEnablement(rule, tc.excluded, tc.listed, tc.defaults); got != tc.want || probes != tc.probes {
				t.Fatalf("enablement = %v, probes = %d; want %v, %d", got, probes, tc.want, tc.probes)
			}
		})
	}
}
