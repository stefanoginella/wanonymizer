package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022 F-02 (D-05, D-06; constitution: never silent; risk: personal data
// stays in the output, P×I 9): a rule that a project config sets on a
// field of display_meta that the pack does not rule never lets a number
// in that field through: the value is emptied, and both reports count it,
// as in every other column. A number in a place that only the pack rules
// (notifications.*.to) still stays.
func TestANumberUnderAConfigRuleOfDisplayMetaIsNotKept(t *testing.T) {
	const number = "2015550142"
	form := func(value string) string {
		return `{"title":"Kcnry","fields":[{"type":"phone","id":1,"defaultValue":` + value + `}],"notifications":{"5a1":{"to":3}}}`
	}
	for _, table := range []struct {
		name string
		col  int
		row  func(value string) string
	}{
		{"gf_form_revisions", 2, func(v string) string { return "(1,1," + sqlStr(v) + ",'2026-12-01 10:00:00')" }},
		{"gf_form_meta", 1, func(v string) string { return "(1," + sqlStr(v) + ",NULL,'{}','{}')" }},
	} {
		for _, rule := range []string{"phone", "empty", "filler"} {
			cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: "+table.name+
				"\n    columns:\n      display_meta: {json: {fields.*.defaultValue: "+rule+"}}\n"))
			for _, mode := range q008Modes {
				t.Run(table.name+" "+rule+" "+mode.name, func(t *testing.T) {
					displayMeta := func(value string) (string, result, []byte) {
						dump := formsDumpOf(t, [][2]string{{"wp_" + table.name, table.row(form(value))}})
						r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config display_meta numbers",
							append([]string{"--config", cfg}, mode.extra...)...)
						mustExit(t, r, 0)
						return wooRowByID(t, r.stdout, "wp_"+table.name, "1")[table.col], r, raw
					}
					got, r, raw := displayMeta(number)
					if strings.Contains(got, number) {
						t.Errorf("a number under the config's rule %s is in the output: %q", rule, got)
					}
					want := []jsonUnreadable{{Table: "wp_" + table.name, Column: "display_meta", Values: 1}}
					if u := decodeReport(t, raw).UnreadableValues; !sameUnreadable(u, want) {
						t.Errorf("unreadable_values = %+v, want %+v", u, want)
					}
					if lines := reportLines(r.stderr, "unreadable values", "display_meta: 1 "); len(lines) != 1 {
						t.Errorf("the text report has %d lines on the unreadable display_meta, want 1", len(lines))
					}
					got, _, _ = displayMeta(`"+1 201-555-0142"`)
					if strings.Contains(got, "201-555-0142") || !strings.Contains(got, `"to":3`) {
						t.Errorf("a text under the config's rule %s: %q, want it replaced, and the number in to kept", rule, got)
					}
				})
			}
		}
	}
}
