package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-05 (D-04; risk: personal data stays in the output, P×I 9): a
// typed prefix or suffix that reads as JSON or as serialized data becomes
// filler whole, in an entry and in both copies of a draft, so that no
// number and no property name that a visitor typed stays.
func TestATypedGravityFormsPrefixOrSuffixThatReadsAsDataBecomesFillerWhole(t *testing.T) {
	cases := []q008GFCase{
		{"1", "1.2", `{"Rcnry-key":2015550142}`, false},
		{"1", "1.8", `["Rcnry-json",2015550142]`, false},
		{"4", "4.8", `a:1:{s:10:"Rcnry-list";i:2015550142;}`, false},
	}
	dump := gfCasesDump(t, gfPrefixForm, cases)
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf prefix data")
	mustExit(t, r, 0)
	checkGFCases(t, cases, gfCaseValues(t, r.stdout, cases))
	assertNoQ008Canary(t, dump, r, raw)
}

// Q-022.AC-05 (Q-008 D-04): a project config whose types map does not name
// the input other for name keeps a typed prefix and a typed suffix, as its
// rules of their own inputs say.
func TestAConfigWithoutTheInputOtherKeepsATypedPrefixAndSuffix(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: gf_entry_meta
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          name: {"2": keep, "8": keep, "*": name}
`))
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'1.2','Kcnry typed',''),(2,1,1,'1.8','Jr.','')"},
		{"wp_gf_form_meta", q008GFFormRow(gfPrefixForm)},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config prefix suffix", "--config", cfg)
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	for key, want := range map[string]string{"1.2": "Kcnry typed", "1.8": "Jr."} {
		if got := meta["1"][key]; got != want {
			t.Errorf("%s: %q, want %q kept by the config's rule", key, got, want)
		}
	}
}
