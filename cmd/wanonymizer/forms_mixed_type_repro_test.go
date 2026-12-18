package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-12 (M-008 D-12): a Flamingo value whose tag name two contact forms
// of the site type differently (forms.Mixed) has no known type: it is
// filler of its byte length, counted as having no known type, not kept
// and swept.
// M-011.AC-04: neither report counts values filled before their
// definition.
func TestAFlamingoValueOfATagTypedTwoWaysIsFillerCounted(t *testing.T) {
	const orig = "Rcnry Ann Lee, 12 Rcnry Road"
	dump := formsDumpOf(t, [][2]string{
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("301", "wpcf7_contact_form") + "," +
			formPostRow("400", "flamingo_inbound")},
		{"wp_postmeta",
			"(1,300,'_form','[email* your-email] [textarea your-message]')," +
				"(2,301,'_form','[text your-message]')," +
				"(3,400,'_field_your-message','" + orig + "')"}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms mixed type")
	mustExit(t, r, 0)
	checkFormCounts(t, "FILE", r.stderr, raw, 1)
	if v := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-message"]; !isFillerOf(v, orig) {
		t.Errorf("_field_your-message: %q, want filler of %d bytes", v, len(orig))
	}
}

// F-12 (M-008 D-12): a WPForms entry field row whose field two entries
// of its form type differently (an email in one, a paragraph in the
// other: forms.Mixed) has no known type: filler of its byte length,
// counted; each entry's own field takes its own type.
// M-011.AC-04: neither report counts values filled before their
// definition.
func TestAWPFormsEntryFieldOfAFieldTypedTwoWaysIsFillerCounted(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	const orig = "Rcnry Ann Lee, 12 Rcnry Road"
	entry := func(id, typ, value string) string {
		return "(" + id + ",200,0,0,'','',0,0,'" + `{\"1\":{\"name\":\"Ask\",\"value\":\"` + value + `\",\"id\":1,\"type\":\"` + typ +
			`\"}}` + "',''," + d + "," + d + ",'','','',0)"
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_wpforms_entries", entry("1", "email", "rcnry.mixed@mail.test") + "," + entry("2", "textarea", orig)},
		{"wp_wpforms_entry_fields", "(1,2,200,1,'" + orig + "'," + d + ")"},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms mixed wpforms")
	mustExit(t, r, 0)
	checkFormCounts(t, "FILE", r.stderr, raw, 1)
	if v := wpEntryFields(t, r.stdout)["1"]; !isFillerOf(v, orig) {
		t.Errorf("wpforms_entry_fields field 1: %q, want filler of %d bytes", v, len(orig))
	}
	if v := jsonStrings(t, wooRowByID(t, r.stdout, "wp_wpforms_entries", "2")[wpEntryFieldsJSON])["1/value"]; !isFillerOf(v, orig) {
		t.Errorf("wpforms entry 2 field 1 (a textarea): %q, want filler of %d bytes", v, len(orig))
	}
}
