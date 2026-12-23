package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// onePassPhrases are the stable phrases of the report lines of a
// one-pass read that M-011.AC-04 removes, each held by no other line:
// the names drawn on their own, the users that the sweep knew so far,
// the addresses replaced before the tax and shipping rules, and the
// form entry values filled before their form definition, with the
// advice to give a FILE that ends each of them.
var onePassPhrases = []string{
	"read once",
	"drawn on their own",
	"knew only the users",
	"replaced before the tax and shipping rules",
	"filled before their form definition",
	"Give the dump as a FILE",
}

// assertNoOnePassLine fails for each line of report, a text report or
// the not-checked lines of a JSON report, that holds a phrase of
// onePassPhrases.
func assertNoOnePassLine(t *testing.T, what string, report []byte) {
	t.Helper()
	for _, line := range strings.Split(string(report), "\n") {
		for _, p := range onePassPhrases {
			if strings.Contains(line, p) {
				t.Errorf("%s holds a line of a one-pass read (%q): %q", what, p, line)
			}
		}
	}
}

// assertNoOnePassReport fails unless the text report on stderr and the
// --report JSON raw of a FILE run hold no line of a one-pass read, the
// JSON has no key of m011OnePassKeys, and its format is 1
// (M-011.AC-04). It returns the JSON's top-level keys.
func assertNoOnePassReport(t *testing.T, stderr, raw []byte) map[string]json.RawMessage {
	t.Helper()
	assertNoOnePassLine(t, "the text report", stderr)
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range m011OnePassKeys {
		if v, ok := keys[k]; ok {
			t.Errorf("the --report JSON has %s: %s, want no such key", k, v)
		}
	}
	if f := string(keys["format"]); f != "1" {
		t.Errorf("the --report JSON's format is %s, want 1", f)
	}
	assertNoOnePassLine(t, "the --report JSON's not_checked", []byte(strings.Join(decodeReport(t, raw).NotChecked, "\n")))
	return keys
}

// M-011.AC-04 (I-002 D-02, D-03; supersedes M-003.AC-07, M-005.AC-07,
// M-008.AC-04; risk: a report line or key that tells the user nothing):
// a FILE run of the WooCommerce, forms, and wp-single-7.1 fixtures (the
// small M-008 count dump: forms_untyped_counts_test.go), which
// meet users, shop addresses, and form entry values, prints no line of a
// one-pass read in the text report or among the JSON report's
// not-checked lines, and its JSON report has no
// addresses_replaced_before_rules and no
// form_values_filled_before_definition and stays at format 1; the
// addresses_kept_by_rule and form_values_without_type keys and their text
// lines hold the values of the D-02 base (the M-011 base archive): there
// in the WooCommerce and forms runs, not there in wp-single-7.1's. Edge:
// the forms fixture's Gravity Forms and Fluent Forms definitions come
// after their entries, and still give no such key and no such line.
func TestAFileRunReportsNoLineOrKeyOfAOnePassRead(t *testing.T) {
	base := readM011Base(t)
	for _, c := range []struct {
		name string
		kept []string // the keys of addresses_kept_by_rule and form_values_without_type in the base
	}{
		{wooFixture, []string{"addresses_kept_by_rule"}},
		{formsFixture, []string{"addresses_kept_by_rule", "form_values_without_type"}},
		{"wp-single-7.1", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, readTestdata(t, c.name+".sql"), testutil.Realistic, testutil.FileInput, "m011 one pass "+c.name)
			mustExit(t, r, 0)
			keys := assertNoOnePassReport(t, r.stderr, raw)
			baseText := base[c.name+"/"+defaultMode+"/stderr.txt"]
			var baseKeys map[string]json.RawMessage
			if err := json.Unmarshal(base[c.name+"/"+defaultMode+"/report.json"], &baseKeys); err != nil {
				t.Fatalf("the base report of %s: %v", c.name, err)
			}
			for _, kept := range []struct{ key, line string }{
				{"addresses_kept_by_rule", wooLineAddrKept},
				{"form_values_without_type", formLineUntyped},
			} {
				if _, ok := baseKeys[kept.key]; ok != slices.Contains(c.kept, kept.key) {
					t.Fatalf("the base report of %s has %s: %v, want %v", c.name, kept.key, ok, !ok)
				}
				if string(keys[kept.key]) != string(baseKeys[kept.key]) {
					t.Errorf("the --report JSON's %s is %q, want the base's %q", kept.key, keys[kept.key], baseKeys[kept.key])
				}
				if got, want := reportLines(r.stderr, kept.line), reportLines(baseText, kept.line); !slices.Equal(got, want) {
					t.Errorf("the text report's lines %q… are %q, want the base's %q", kept.line, got, want)
				}
			}
		})
	}
}
