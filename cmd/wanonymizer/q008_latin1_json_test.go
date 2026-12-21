package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-03 (F-09; risk: personal data stays in the output, P×I 9):
// under SET NAMES latin1, a non-ASCII choice is kept and a non-ASCII
// value that is no choice becomes filler where Gravity Forms stores JSON,
// which writes é as \u00e9 and is read as UTF-8: both copies of a draft's
// submission, and a multiselect with JSON storage in an entry. The same
// holds for a choice with a price after it, in latin1 bytes.
func TestALatin1DumpComparesJSONAndPricedValuesWithTheirChoices(t *testing.T) {
	form := q008GFFormRow(`{"title":"Kcnry","id":1,"fields":[{"type":"select","id":3,` + q008Latin1List +
		`},{"type":"multiselect","id":4,"storageType":"json",` + q008Latin1List +
		`},{"type":"option","inputType":"select","id":5,` + q008Latin1List + `}]}`)
	const submission = `{"submitted_values":{"3":"%[1]s","4":["Bar","%[1]s"]},` +
		`"partial_entry":{"form_id":1,"3":"%[1]s","4":"[\"Bar\",\"%[2]s\"]"}}`
	const cafe, typed = `Caf\u00e9`, `M\u00fcller`
	draft := func(n int, v string) string {
		return fmt.Sprintf("('rcnrydraft%022d','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10',"+
			"'https://kcnry-forms.test/contact/',%s)", n, sqlStr(fmt.Sprintf(submission, v, strings.ReplaceAll(v, `\`, `\\`))))
	}
	dump := q008Latin1Dump(t, [][2]string{
		{"wp_gf_draft_submissions", draft(1, cafe) + "," + draft(2, typed)},
		{"wp_gf_entry_meta", "(1,1,1,'4'," + sqlStr(`["Bar","`+cafe+`"]`) + ",''),(2,1,2,'4'," + sqlStr(`["Bar","`+typed+`"]`) + ",'')," +
			"(3,1,1,'5','" + q008Latin1Choice + "|10',''),(4,1,2,'5','" + q008Latin1Typed + "|10','')"},
		{"wp_gf_form_meta", form},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 json")
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	drafts := wooRows(t, r.stdout, "wp_gf_draft_submissions")
	if len(drafts) != 2 {
		t.Fatalf("the output holds %d drafts, want 2", len(drafts))
	}
	for i, c := range []struct {
		value, priced string
		kept          bool
	}{{"Café", q008Latin1Choice + "|10", true}, {"Müller", q008Latin1Typed + "|10", false}} {
		entry := meta[fmt.Sprint(i+1)]
		checkQ008Value(t, "entry, multiselect", jsonStrings(t, entry["4"])["1"], c.value, c.kept)
		checkQ008Value(t, "entry, option", entry["5"], c.priced, c.kept)
		sub := jsonStrings(t, drafts[i][gfDraftSubmission])
		checkQ008Value(t, "submitted_values, select", sub["submitted_values/3"], c.value, c.kept)
		checkQ008Value(t, "submitted_values, multiselect", sub["submitted_values/4/1"], c.value, c.kept)
		checkQ008Value(t, "partial_entry, select", sub["partial_entry/3"], c.value, c.kept)
		checkQ008Value(t, "partial_entry, multiselect", jsonStrings(t, sub["partial_entry/4"])["1"], c.value, c.kept)
	}
	assertNoLatin1Typed(t, r, raw)
}
