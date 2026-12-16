package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-18 repro: a config key rule (remove) on a postmeta key that the
// built-in Ninja Forms entries block reads (_field_*) applies in place
// of the built-in rule (M-006 D-02), and the report names the forms
// block that it takes the key from (M-006 AC-04).
func TestAConfigKeyRuleOnABuiltinFormKeyApplies(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(
		"format: 1\ntables:\n  - suffix: postmeta\n    keys:\n      rules:\n        _field_7: remove\n"))
	dump := formsDumpOf(t, [][2]string{{"wp_postmeta", "(1,40,'_field_7','Rcnry Ninja answer'),(2,40,'_other_key','x')"}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f18", "--config", cfg)
	mustExit(t, r, 0)
	v, present := wooMeta(t, r.stdout, "wp_postmeta")["40"]["_field_7"]
	t.Logf("_field_7 present: %v, value %q", present, v)
	j := decodeReport(t, raw)
	t.Logf("config_overrides: %+v", j.ConfigOverrides)
	named := false
	for _, o := range j.ConfigOverrides {
		if o.Suffix == "postmeta" && strings.Contains(o.What, "forms") {
			named = true
		}
	}
	if present {
		t.Errorf("config _field_7: remove ignored: row kept (value %q)", v)
	}
	if !named {
		t.Errorf("no config_overrides line names the built-in forms block that the config's key rule takes")
	}
}
