package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-04 reproduction (M-008 D-12, AC-04): a Flamingo message's
// _field_<name> whose tag no contact form of the site has any more (a
// deleted or renamed tag) is an entry value with no known type: filler,
// counted in both reports, from a FILE and on stdin.
func TestF04FlamingoDeletedTagValueIsFillerAndCounted(t *testing.T) {
	const orig = "Rcnry Ann Byrne lives at 12 Elm Row"
	const msg = "Rcnry typed message text"
	rows := "(1,300,\x27_form\x27,\x27[text* your-name autocomplete:name] [textarea your-message]\x27)," +
		"(2,400,\x27_field_your-message\x27,\x27" + msg + "\x27)," +
		"(3,400,\x27_field_old-question\x27,\x27" + orig + "\x27)"
	// The posts come first, so that on stdin the run knows the types of
	// the contact form and the message (D-25).
	dump := formsDumpOf(t, [][2]string{
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
		{"wp_postmeta", rows}})
	for _, in := range []string{testutil.FileInput, testutil.StdinInput} {
		r, raw := wooRun(t, dump, testutil.Realistic, in, "f04 flamingo deleted tag")
		mustExit(t, r, 0)
		meta := wooMeta(t, r.stdout, "wp_postmeta")["400"]
		if v := meta["_field_your-message"]; !isFillerOf(v, msg) {
			t.Errorf("%s: control _field_your-message (a textarea tag): %q, want filler", in, v)
		}
		if v := meta["_field_old-question"]; !isFillerOf(v, orig) {
			t.Errorf("%s: _field_old-question (a deleted tag): %q, want filler of %d bytes (D-12)", in, v, len(orig))
		}
		checkFormCounts(t, in, r.stderr, raw, 0, 1)
	}
}

// F-04 (X1) reproduction (M-008 D-06, AC-04): on stdin, a Flamingo
// message's _field_<name> whose tag is in a contact form whose _form comes
// later, after another contact form's _form, is filler, counted as filled
// before its definition.
func TestF04FlamingoValueBeforeItsOwnFormOnStdinIsFiller(t *testing.T) {
	const orig = "Rcnry Ann Byrne lives at 12 Elm Row"
	rows := "(1,300,\x27_form\x27,\x27[text* your-name autocomplete:name]\x27)," +
		"(2,400,\x27_field_your-question\x27,\x27" + orig + "\x27)," +
		"(3,301,\x27_form\x27,\x27[textarea your-question]\x27)"
	dump := formsDumpOf(t, [][2]string{
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("301", "wpcf7_contact_form") + "," +
			formPostRow("400", "flamingo_inbound")},
		{"wp_postmeta", rows}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.StdinInput, "f04 flamingo before its form")
	mustExit(t, r, 0)
	if v := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-question"]; !isFillerOf(v, orig) {
		t.Errorf("stdin: _field_your-question before its _form: %q, want filler of %d bytes (D-06)", v, len(orig))
	}
	checkFormCounts(t, "stdin", r.stderr, raw, 1, 0)
}
