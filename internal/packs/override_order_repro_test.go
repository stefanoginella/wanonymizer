package packs_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// F-36, M-006.AC-04, D-02: the built-in rules that a config replaced
// come in one stable order, by suffix, then by what they rule (its kind,
// then its name), also when a config key pattern takes the place of a
// built-in key rule of another name (key admin_email for admin_*) beside
// a built-in key rule of its own name (key blogdescription), and when the
// config's tables are not in suffix order.
func TestTheReplacedBuiltInRulesComeSortedBySuffixThenRule(t *testing.T) {
	cfg := "format: 1\ntables:\n" +
		"  - suffix: users\n    columns:\n      user_activation_key: keep\n" +
		"  - suffix: options\n    keys:\n      rules:\n        blogdescription: remove\n        \"admin_*\": keep\n"
	_, over, err := packs.BuiltinWithConfig([]byte(cfg))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	if len(over) < 3 {
		t.Fatalf("the replaced rules %+v, want those of both tables and of the pattern", over)
	}
	sorted := slices.IsSortedFunc(over, func(a, b packs.Override) int {
		if c := strings.Compare(a.Suffix, b.Suffix); c != 0 {
			return c
		}
		return strings.Compare(a.What, b.What)
	})
	if !sorted {
		t.Errorf("the replaced rules are not sorted by suffix, then rule: %+v", over)
	}
}
