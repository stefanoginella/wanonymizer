package packs_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// Review finding (M-006 AC-04, D-02): a config rule that changes the
// country of a built-in address replaces the built-in rule and is listed,
// instead of failing the load.
func TestReproCountryRuleLeavesAddress(t *testing.T) {
	for _, rule := range []string{"empty", "filler"} {
		cfg := "format: 1\ntables:\n  - suffix: wc_customer_lookup\n    columns: {country: " + rule + "}\n"
		_, over, err := packs.BuiltinWithConfig([]byte(cfg))
		if err != nil {
			t.Errorf("country: %s: load failed: %v", rule, err)
			continue
		}
		if !slices.Contains(over, packs.Override{Suffix: "wc_customer_lookup", What: "column country"}) {
			t.Errorf("country: %s: overrides %v do not name column country", rule, over)
		}
	}
}
