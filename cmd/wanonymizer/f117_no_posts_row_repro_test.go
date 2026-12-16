package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-117: a Ninja Forms _field_7 of a post with no wp_posts row in the
// dump: filler on stdin, kept on a FILE.
func TestF117NinjaFieldWithNoPostsRow(t *testing.T) {
	const d = "\x272026-12-01 10:00:00\x27"
	dump := formsDumpOf(t, [][2]string{
		{"wp_nf3_fields", "(7,\x27Text\x27,\x27text_7\x27,\x27textbox\x27,1," + d + "," + d + ",\x27Text\x27,\x27text_7\x27,0,0,\x27\x27,\x27above\x27,0)"},
		{"wp_postmeta", "(1,40,\x27_field_7\x27,\x27Rcnry Ninja answer\x27)"},
	})
	for _, input := range []string{testutil.StdinInput, testutil.FileInput} {
		r, _ := wooRun(t, dump, testutil.Realistic, input, "f117 "+input)
		mustExit(t, r, 0)
		v := wooMeta(t, r.stdout, "wp_postmeta")["40"]["_field_7"]
		if !isFillerOf(v, "Rcnry Ninja answer") {
			t.Errorf("%s: post 40 _field_7: %q, want filler", input, v)
		}
	}
}
