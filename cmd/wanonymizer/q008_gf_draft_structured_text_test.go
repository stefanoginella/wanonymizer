package main

import (
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-02 (D-01; risk: personal data stays in the output, P×I 9): in
// both copies of a draft's submission JSON, a value of a Gravity Forms
// choice field that is no choice becomes filler whole also when its text
// reads as a JSON or a serialized value. A draft holds it as a string
// inside JSON, so another branch decides it than in an entry.
func TestAGravityFormsDraftValueThatReadsAsJSONAndIsNoChoiceBecomesFillerWhole(t *testing.T) {
	cases := []struct{ field, key, value string }{
		{"3", "3", `{"Rcnry-selectkey":1}`},
		{"3", "3", `["Rcnry-selectlist"]`},
		{"4", "4.1", `a:1:{s:14:"Rcnry-phpkey 1";i:5550100;}`},
		{"6", "6", `[5550100]`},
		{"6", "6", `["kcnry-red",{"Rcnry-multikey":1}]`},
		{"19", "19", `{"Rcnry-radiokey":1}`},
		{"19", "19", `[5550100]`},
	}
	form := q008GFForm[:len(q008GFForm)-len("]}")] +
		`,{"type":"radio","id":19,"enableOtherChoice":true,"choices":[{"text":"A","value":"kcnry-a"}]}]}`
	rows := ""
	for i, c := range cases {
		var submitted any = c.value
		if c.key != c.field {
			submitted = map[string]string{c.key: c.value}
		}
		sub := q008GFSubmission(t, map[string]any{c.field: submitted}, map[string]string{c.key: c.value})
		rows += fmt.Sprintf(",('rcnrydraft%022d','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10',"+
			"'https://kcnry-forms.test/contact/',%s)", i+1, sqlStr(sub))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", rows[1:]},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf draft structured "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			drafts := wooRows(t, r.stdout, "wp_gf_draft_submissions")
			if len(drafts) != len(cases) {
				t.Fatalf("the output holds %d drafts, want %d", len(drafts), len(cases))
			}
			for i, c := range cases {
				draft := jsonStrings(t, drafts[i][gfDraftSubmission])
				submitted := "submitted_values/" + c.key
				if c.key != c.field {
					submitted = "submitted_values/" + c.field + "/" + c.key
				}
				checkQ008Value(t, submitted, draft[submitted], c.value, false)
				checkQ008Value(t, "partial_entry/"+c.key, draft["partial_entry/"+c.key], c.value, false)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
