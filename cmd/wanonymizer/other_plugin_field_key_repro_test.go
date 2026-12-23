package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-37, D-32: from a FILE, a _field_<letters> postmeta key of
// another plugin on a post that the dump's wp_posts holds as a page
// (after postmeta, in mysqldump order) keeps its bytes and is not
// counted, with or without a Contact Form 7 _form; on post 50, which has
// no wp_posts row, the run does not know the post's type, so the key
// fails closed: filler, counted as having no known type.
// M-011.AC-04: neither report counts values filled before their
// definition.
func TestOtherPluginFieldKeyIsKeptOnAPageAndFillerOnAnUnknownPost(t *testing.T) {
	for _, c := range []struct {
		name string
		form string
	}{
		{"with a cf7 _form", "(1,300,\x27_form\x27,\x27[text* your-name]\x27),"},
		{"with no cf7 _form", ""},
	} {
		dump := formsDumpOf(t, [][2]string{
			{"wp_postmeta", c.form + "(2,50,\x27_field_color\x27,\x27kcnry blue\x27),(3,51,\x27_field_color\x27,\x27kcnry blue\x27)"},
			{"wp_posts", formPostRow("51", "page")}})
		r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f37 "+c.name)
		mustExit(t, r, 0)
		meta := wooMeta(t, r.stdout, "wp_postmeta")
		if v := meta["51"]["_field_color"]; v != "kcnry blue" {
			t.Errorf("%s: page 51 _field_color: %q, want kept \"kcnry blue\"", c.name, v)
		}
		if v := meta["50"]["_field_color"]; !isFillerOf(v, "kcnry blue") {
			t.Errorf("%s: post 50 (no posts row) _field_color: %q, want filler (D-32)", c.name, v)
		}
		checkFormCounts(t, c.name, r.stderr, raw, 1)
	}
}
