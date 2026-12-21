package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-02 (D-01; risk: personal data stays in the output, P×I 9): the
// choices of a Gravity Forms field can be a JSON object, as PHP's
// json_encode() writes a list with a gap in its keys. In a default and a
// --strict run, a value that is no choice of such a field becomes filler
// of its byte length, with or without an inputType, and a choice stays.
func TestAGravityFormsFieldWithChoicesInAJSONObjectIsChecked(t *testing.T) {
	const wrap = `"choices":{"0":{"text":"Wrap","value":"kcnry-wrap","price":"$10.00"},"2":{"text":"Card","value":"kcnry-card","price":"$2.00"}}`
	const form = `{"title":"Kcnry","id":1,"fields":[` +
		`{"type":"option","id":7,"label":"Wrap",` + wrap + `},` +
		`{"type":"option","inputType":"select","id":8,"label":"Wrap",` + wrap + `},` +
		`{"type":"select","id":9,"label":"Wrap",` + wrap + `}]}`
	cases := []struct {
		name string
		c    q008GFCase
	}{
		{"no inputType, no choice", q008GFCase{"7", "7", "Rcnry-option old answer|10", false}},
		{"no inputType, a choice", q008GFCase{"7", "7", "kcnry-card|2", true}},
		{"inputType select, no choice", q008GFCase{"8", "8", "Rcnry-control old answer|10", false}},
		{"inputType select, a choice", q008GFCase{"8", "8", "kcnry-card|2", true}},
		{"type select, no choice", q008GFCase{"9", "9", "Rcnry-select old answer", false}},
		{"type select, a choice", q008GFCase{"9", "9", "kcnry-card", true}},
	}
	var meta []string
	for i, c := range cases {
		n := string(rune('1' + i))
		meta = append(meta, "("+n+",1,"+n+",'"+c.c.key+"',"+sqlStr(c.c.value)+",'')")
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(meta, ",")},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf choices object "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				checkQ008Value(t, c.name, got[string(rune('1'+i))][c.c.key], c.c.value, c.c.kept)
			}
		})
	}
}
