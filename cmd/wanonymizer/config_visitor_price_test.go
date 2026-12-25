package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-04 (Q-008 D-04): a project config whose types map does not name
// the input other for product keeps its rule for a visitor's price: the
// typed text stays, and each value is swept, a plain amount too.
func TestAConfigWithoutTheInputOtherKeepsAndSweepsAVisitorsPrice(t *testing.T) {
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
          product: keep
`))
	const phoneLike = "R$ 912.345.678"
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'3','Kcnry 5',''),(2,1,2,'3','" + phoneLike + "','')"},
		{"wp_gf_form_meta", q008GFFormRow(gfPriceForm)},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config visitor price", "--config", cfg)
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	if got := meta["1"]["3"]; got != "Kcnry 5" {
		t.Errorf("a typed text: %q, want it kept by the config's rule", got)
	}
	if got := meta["2"]["3"]; got == phoneLike || got == "" {
		t.Errorf("an amount in the form of a phone number: %q, want it swept", got)
	}
}
