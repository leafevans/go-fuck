package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRuleReferenceContainsAllRules ensures that every bundled rule is documented in
// the rule reference, mirroring the reference implementation's test suite.
func TestRuleReferenceContainsAllRules(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "rules.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read docs/rules.md: %v", err)
	}
	reference := string(data)

	missing := []string{}
	for _, rule := range All() {
		if !strings.Contains(reference, "- `"+rule.Name+"`\n") {
			missing = append(missing, rule.Name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("rules missing from docs/rules.md: %s", strings.Join(missing, ", "))
	}
}
