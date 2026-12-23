package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-011.AC-03 (supersedes M-008.AC-06; M-008 Scope; plan: the packs line
// built through Pack.Names): the
// text report and the --report JSON of a run of the forms fixture hold
// one not-checked line that names the packs with rules, between the
// words of M-005's line: the core and WooCommerce packs, the five
// extension packs of M-007, and the five form packs (Gravity Forms,
// WPForms, Contact Form 7, Fluent Forms, and Ninja Forms). Edge: a run of
// the M-005 WooCommerce fixture, which holds no form entry, names the
// same packs, and neither report holds a count of form values, so the
// base compares of M-007.AC-06 meet their base as before.
func TestTheReportsNameTheFormPacksAmongThePacksWithRules(t *testing.T) {
	for _, c := range []struct {
		name  string
		dump  []byte
		forms bool
	}{
		{"forms fixture", readTestdata(t, formsFixture+".sql"), true},
		{"WooCommerce fixture, no form entry", readTestdata(t, wooFixture+".sql"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, c.dump, testutil.Realistic, testutil.FileInput, "forms report "+c.name)
			mustExit(t, r, 0)
			rep := decodeReport(t, raw)
			var packs []string
			for _, l := range rep.NotChecked {
				if isPacksLine(l) {
					packs = append(packs, l)
				}
			}
			if len(packs) != 1 {
				t.Fatalf("not_checked holds %d lines on the packs with rules, want 1: %q", len(packs), packs)
			}
			if why := packsLineError(packs[0], false); why != "" {
				t.Errorf("the not_checked line %q does not name every pack with rules: %s", packs[0], why)
			}
			if !strings.Contains(string(r.stderr), "  - "+packs[0]+"\n") {
				t.Errorf("the text report does not hold the not_checked line %q:\n%s", packs[0], r.stderr)
			}
			if c.forms {
				return
			}
			if rep.FormValuesFilledBeforeDefinition != nil || rep.FormValuesWithoutType != nil {
				t.Errorf("the --report JSON of a dump with no form entry counts form values: %v, %v",
					rep.FormValuesFilledBeforeDefinition, rep.FormValuesWithoutType)
			}
			if n := len(formCountLines(r.stderr, formLineBefore)) + len(formCountLines(r.stderr, formLineUntyped)); n != 0 {
				t.Errorf("the text report of a dump with no form entry holds %d lines that count form values:\n%s", n, r.stderr)
			}
		})
	}
}
