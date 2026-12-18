package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-23 (D-25): Ninja Forms keeps a submission's values under
// _field_<id> of its nf_sub post; the same key on another post is
// another plugin's: it keeps no rule (kept and swept), is not counted,
// and holds no submitter, from a FILE.
// M-011.AC-04: neither report counts values filled before their
// definition.
func TestNinjaFieldKeysOfAnotherPostKeepNoRule(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	dump := formsDumpOf(t, [][2]string{
		{"wp_nf3_fields", "(7,'Text','text_7','textbox',1," + d + "," + d + ",'Text','text_7',0,0,'','above',0)"},
		{"wp_postmeta", "(1,40,'_field_7','Rcnry Ninja answer'),(2,50,'_field_7','Kcnry other answer')"},
		{"wp_posts", formPostRow("40", "nf_sub") + "," + formPostRow("50", "page")},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "ninja post type")
	mustExit(t, r, 0)
	pm := wooMeta(t, r.stdout, "wp_postmeta")
	if v := pm["40"]["_field_7"]; !isFillerOf(v, "Rcnry Ninja answer") {
		t.Errorf("nf_sub 40 _field_7 (a textbox): %q, want filler", v)
	}
	if v := pm["50"]["_field_7"]; v != "Kcnry other answer" {
		t.Errorf("page 50 _field_7: %q, want it kept (another plugin's key)", v)
	}
	checkFormCounts(t, "FILE", r.stderr, raw, 0)
}
