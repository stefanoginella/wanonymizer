package main

import (
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-02 (D-01; risk: personal data stays in the output, P×I 9): a
// value of a Gravity Forms choice field that is no choice becomes filler
// whole also when its text reads as a JSON or a serialized value, whose
// numbers and property names the rewrite of the strings inside it would
// keep: a visitor can type such an answer in a radio field's Other
// choice. Only a multiselect's JSON list of strings is read string by
// string.
func TestAGravityFormsValueThatReadsAsJSONAndIsNoChoiceBecomesFillerWhole(t *testing.T) {
	cases := []struct{ key, value string }{
		{"3", `{"Rcnry-selectkey":1}`},
		{"3", `["Rcnry-selectlist"]`},
		{"4.1", `a:1:{s:14:"Rcnry-phpkey 1";i:5550100;}`},
		{"6", `[5550100]`},
		{"6", `["kcnry-red",{"Rcnry-multikey":1}]`},
		{"19", `{"Rcnry-radiokey":1}`},
		{"19", `[5550100]`},
	}
	form := q008GFForm[:len(q008GFForm)-len("]}")] +
		`,{"type":"radio","id":19,"enableOtherChoice":true,"choices":[{"text":"A","value":"kcnry-a"}]}]}`
	rows := ""
	for i, c := range cases {
		rows += fmt.Sprintf(",(%d,1,%d,'%s',%s,'')", i+1, i+1, c.key, sqlStr(c.value))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", rows[1:]},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf structured "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				checkQ008Value(t, "field "+c.key, meta[fmt.Sprint(i+1)][c.key], c.value, false)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
