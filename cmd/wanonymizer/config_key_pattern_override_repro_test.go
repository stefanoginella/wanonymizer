package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-04, D-02 (repro of review finding F-04): a config key rule for
// a key that a built-in key pattern rules (core's options
// recovery_mode_auth_*: remove) replaces that rule at run time, so the
// report must name the replaced built-in rule.
func TestAConfigKeyRuleOverAPatternNamesTheReplacedRule(t *testing.T) {
	const secret = "rcnrysecretauthkeyvalue" //nolint:gosec // G101: a synthetic canary, no credential
	in := readTestdata(t, configFixture)
	in = bytes.Replace(in, []byte("(7,'acme_banner',"),
		[]byte("(30,'recovery_mode_auth_key','"+secret+"','off'),(7,'acme_banner',"), 1)
	if !bytes.Contains(in, []byte(secret)) {
		t.Fatal("the extra options row is not in the input")
	}

	base, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "pattern base")
	mustExit(t, base, 0)
	if bytes.Contains(base.stdout, []byte(secret)) {
		t.Fatal("without --config the recovery mode key stays: core's pattern does not rule it")
	}

	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(
		"format: 1\ntables:\n  - suffix: options\n    keys:\n      rules:\n        recovery_mode_auth_key: keep\n"))
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "pattern override", "--config", cfg)
	mustExit(t, r, 0)
	kept := bytes.Contains(r.stdout, []byte(secret))
	t.Logf("with the config keep: value in the output: %v", kept)
	if !kept {
		t.Fatal("the config's keep did not replace core's pattern: no override to report")
	}
	j := decodeReport(t, rep)
	t.Logf("config_overrides: %+v", j.ConfigOverrides)
	named := false
	for _, o := range j.ConfigOverrides {
		if o.Suffix == "options" && strings.Contains(o.What, "recovery_mode_auth") {
			named = true
		}
	}
	if !named {
		t.Errorf("config_overrides %+v names no replaced built-in rule for options recovery_mode_auth_key", j.ConfigOverrides)
	}
	if len(reportLines(r.stderr, "options", "recovery_mode_auth")) == 0 {
		t.Errorf("no line of the text report names the replaced rule options recovery_mode_auth_*:\n%s", r.stderr)
	}
}
