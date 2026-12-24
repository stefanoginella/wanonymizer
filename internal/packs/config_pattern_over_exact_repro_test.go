package packs_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-006.AC-04, D-02 (review finding F-04): a config key pattern applies
// in place of a built-in rule of a key named exactly that it matches
// (core's secure_auth_key: remove), and the report lists the replaced
// rule; a key that no config rule matches keeps its built-in rule.
func TestAConfigKeyPatternReplacesABuiltInExactKeyRule(t *testing.T) {
	cfg := "format: 1\ntables:\n  - suffix: options\n    keys:\n      rules:\n        \"secure_auth_*\": keep\n"
	p, over, err := packs.BuiltinWithConfig([]byte(cfg))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	options, m := p.Match("wp_options", "", []string{"option_id", "option_name", "option_value", "autoload"})
	if m != packs.Matched {
		t.Fatalf("wp_options: %v", m)
	}
	if r, _ := options.Keys().Rule("wp_options", "secure_auth_key"); r.Rule != packs.Keep {
		t.Errorf("secure_auth_key: rule %q, want the config pattern's keep", r.Rule)
	}
	if r, _ := options.Keys().Rule("wp_options", "auth_key"); r.Rule != packs.Remove {
		t.Errorf("auth_key: rule %q, want the built-in remove", r.Rule)
	}
	if !slices.Contains(over, packs.Override{Suffix: "options", What: "key secure_auth_key for secure_auth_*"}) {
		t.Errorf("overrides %v do not list the built-in rule of secure_auth_key", over)
	}
}
