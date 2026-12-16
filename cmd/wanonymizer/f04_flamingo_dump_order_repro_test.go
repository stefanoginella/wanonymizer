package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-04 reproduction (M-008 D-12, D-32, AC-04), in mysqldump order:
// postmeta before posts, so on stdin the run does not know yet that post
// 400 is a Flamingo message. A _field_<name> whose tag no contact form
// has (a deleted tag) fails closed: filler, counted as having no known
// type, on stdin as from a FILE, where the posts row gives the type.
func TestF04FlamingoDeletedTagIsFillerInDumpOrder(t *testing.T) {
	const orig = "Rcnry Ann Byrne lives at 12 Elm Row"
	const msg = "Rcnry typed message text"
	rows := "(1,300,\x27_form\x27,\x27[text* your-name autocomplete:name] [textarea your-message]\x27)," +
		"(2,400,\x27_field_your-message\x27,\x27" + msg + "\x27)," +
		"(3,400,\x27_field_old-question\x27,\x27" + orig + "\x27)"
	dump := formsDumpOf(t, [][2]string{
		{"wp_postmeta", rows},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")}})
	for _, in := range []string{testutil.FileInput, testutil.StdinInput} {
		r, raw := wooRun(t, dump, testutil.Realistic, in, "f04 flamingo dump order")
		mustExit(t, r, 0)
		meta := wooMeta(t, r.stdout, "wp_postmeta")["400"]
		if v := meta["_field_your-message"]; !isFillerOf(v, msg) {
			t.Errorf("%s: control _field_your-message (a textarea tag): %q, want filler", in, v)
		}
		if v := meta["_field_old-question"]; !isFillerOf(v, orig) {
			t.Errorf("%s: _field_old-question (a deleted tag): %q, want filler of %d bytes (D-12, D-32)", in, v, len(orig))
		}
		checkFormCounts(t, in, r.stderr, raw, 0, 1)
	}
}
