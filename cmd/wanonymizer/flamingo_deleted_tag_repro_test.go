package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-04 reproduction (M-008 D-12, AC-04): a Flamingo message's
// _field_<name> whose tag no contact form of the site has any more (a
// deleted or renamed tag) is an entry value with no known type: filler,
// counted in both reports, from a FILE; M-011.AC-04: no count of values
// filled before their definition.
func TestFlamingoDeletedTagValueIsFillerAndCounted(t *testing.T) {
	const orig = "Rcnry Ann Byrne lives at 12 Elm Row"
	const msg = "Rcnry typed message text"
	rows := "(1,300,\x27_form\x27,\x27[text* your-name autocomplete:name] [textarea your-message]\x27)," +
		"(2,400,\x27_field_your-message\x27,\x27" + msg + "\x27)," +
		"(3,400,\x27_field_old-question\x27,\x27" + orig + "\x27)"
	// The posts come first (D-25).
	dump := formsDumpOf(t, [][2]string{
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
		{"wp_postmeta", rows}})
	in := "FILE"
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f04 flamingo deleted tag")
	mustExit(t, r, 0)
	meta := wooMeta(t, r.stdout, "wp_postmeta")["400"]
	if v := meta["_field_your-message"]; !isFillerOf(v, msg) {
		t.Errorf("%s: control _field_your-message (a textarea tag): %q, want filler", in, v)
	}
	if v := meta["_field_old-question"]; !isFillerOf(v, orig) {
		t.Errorf("%s: _field_old-question (a deleted tag): %q, want filler of %d bytes (D-12)", in, v, len(orig))
	}
	checkFormCounts(t, in, r.stderr, raw, 1)
}

// M-008 F-04 (X1) reproduction (M-008 D-06, AC-04), M-011.AC-04 (supersedes
// M-008.AC-04): from a FILE, a Flamingo message's _field_<name> whose tag
// is in a contact form whose _form comes later, after another contact
// form's _form, takes the rule of its tag, a textarea's filler, and
// neither report counts it as filled before its definition or as having
// no known type.
func TestFlamingoValueBeforeItsOwnFormIsFillerByItsTag(t *testing.T) {
	const orig = "Rcnry Ann Byrne lives at 12 Elm Row"
	rows := "(1,300,\x27_form\x27,\x27[text* your-name autocomplete:name]\x27)," +
		"(2,400,\x27_field_your-question\x27,\x27" + orig + "\x27)," +
		"(3,301,\x27_form\x27,\x27[textarea your-question]\x27)"
	dump := formsDumpOf(t, [][2]string{
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("301", "wpcf7_contact_form") + "," +
			formPostRow("400", "flamingo_inbound")},
		{"wp_postmeta", rows}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f04 flamingo before its form")
	mustExit(t, r, 0)
	if v := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-question"]; !isFillerOf(v, orig) {
		t.Errorf("FILE: _field_your-question before its _form: %q, want filler of %d bytes (a textarea)", v, len(orig))
	}
	checkFormCounts(t, "FILE", r.stderr, raw, 0)
}
