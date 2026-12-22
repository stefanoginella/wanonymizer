package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-02 (D-01; risk: personal data stays in the output, P×I 9): in
// a default and a --strict run, a value that is no choice of its option,
// product, shipping, or quantity field becomes filler of its byte length
// also when the field has a list of choices and its inputType is missing
// or empty, as an imported or API-built form can have it; a choice stays.
func TestAGravityFormsProductFieldWithChoicesAndNoInputTypeIsChecked(t *testing.T) {
	const form = `{"title":"Kcnry","id":1,"fields":[` +
		`{"type":"option","id":7,"label":"Wrap","choices":[{"text":"Wrap","value":"kcnry-wrap","price":"$10.00"}]},` +
		`{"type":"option","inputType":"select","id":8,"label":"Wrap","choices":[{"text":"Wrap","value":"kcnry-wrap","price":"$10.00"}]},` +
		`{"type":"shipping","inputType":"","id":10,"label":"Delivery","choices":[{"text":"Post","value":"kcnry-post","price":"$4.25"}]},` +
		`{"type":"product","id":12,"label":"Ticket","choices":[{"text":"Ticket","value":"kcnry-ticket","price":"$5.00"}]},` +
		`{"type":"quantity","id":13,"label":"How many","choices":[{"text":"One","value":"1"}]}]}`
	cases := []q008GFCase{
		{"7", "7", "kcnry-wrap|10", true},
		{"7", "7", "Rcnry-option old answer|10", false},
		{"8", "8", "Rcnry-control old answer|10", false},
		{"10", "10", "Rcnry-shipping old answer|4.25", false},
		{"12", "12", "Rcnry-product old answer|5", false},
		{"13", "13", "Rcnry-quantity old answer", false},
	}
	var meta []string
	for i, c := range cases {
		n := string(rune('1' + i))
		meta = append(meta, "("+n+",1,"+n+",'"+c.key+"',"+sqlStr(c.value)+",'')")
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(meta, ",")},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf no inputType "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				checkQ008Value(t, "field "+c.key, got[string(rune('1'+i))][c.key], c.value, c.kept)
			}
		})
	}
}
