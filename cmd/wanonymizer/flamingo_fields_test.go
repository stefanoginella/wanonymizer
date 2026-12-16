package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-41 (D-01, D-12): every string of an older Flamingo message's
// _fields value is ruled by the tag of its posted name: a checkbox's
// list element by its tag, a name that no tag of the site has filler,
// counted, from a FILE. On stdin, where postmeta comes before the
// message's posts row, a name with a tag still takes its tag's rule; a
// name with no tag is kept and swept, as a _field_ key of such a name
// there (D-25 keeps the behavior of a post whose type the run has not
// read).
func TestFlamingoFieldsValuesTakeTheirTagsRulesAtEveryDepth(t *testing.T) {
	ser := func(s string) string { return fmt.Sprintf(`s:%d:\"%s\";`, len(s), s) }
	const msg, gone = "Rcnry: please ring me at Elm Cottage", "Rcnry Ann Byrne, 12 Elm Row"
	fields := "a:3:{" + ser("your-message") + ser(msg) + ser("your-topic") + "a:1:{i:0;" + ser("Kcnry billing") + "}" +
		ser("old-question") + ser(gone) + "}"
	dump := formsDumpOf(t, [][2]string{
		{"wp_postmeta", "(1,300,'_form','[textarea your-message] [checkbox your-topic \"Kcnry billing\"]')," +
			"(2,400,'_fields','" + fields + "')"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
	})
	for _, in := range []string{testutil.FileInput, testutil.StdinInput} {
		r, raw := wooRun(t, dump, testutil.Realistic, in, "flamingo _fields "+in)
		mustExit(t, r, 0)
		got := plainLeaves(t, "_fields", wooMeta(t, r.stdout, "wp_postmeta")["400"]["_fields"])
		if !isFillerOf(got["your-message"], msg) {
			t.Errorf("%s: your-message (a textarea): %q, want filler", in, got["your-message"])
		}
		if got["your-topic/0"] != "Kcnry billing" {
			t.Errorf("%s: your-topic/0 (a checkbox's choice): %q, want it kept", in, got["your-topic/0"])
		}
		untyped := 1
		if in == testutil.FileInput {
			if !isFillerOf(got["old-question"], gone) {
				t.Errorf("%s: old-question (no tag): %q, want filler (D-12)", in, got["old-question"])
			}
		} else {
			untyped = 0
			if got["old-question"] != gone {
				t.Errorf("%s: old-question (no tag, the post's type not read yet): %q, want it kept", in, got["old-question"])
			}
		}
		checkFormCounts(t, in, r.stderr, raw, 0, untyped)
	}
}

// M-008 D-25: a forms block may name many post types; the run reads the
// posts of each, the last of 300 too, never a cut list.
func TestAFormsBlockReadsThePostsOfEachOfManyTypes(t *testing.T) {
	var types []string
	for i := range 300 {
		types = append(types, fmt.Sprintf("kcnry_type_%d", i))
	}
	list := "[" + strings.Join(types, ", ") + "]"
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n"+
		"  - suffix: postmeta\n    forms:\n      - {role: entries, reader: ninja-forms, entry: post_id, keys: [\"_field_*\"], post_types: "+
		list+", types: {textbox: filler}}\n"+
		"  - suffix: posts\n    forms:\n      - {role: entries, reader: ninja-forms, entry: ID, user: post_author, post_types: "+list+"}\n"))
	const d = "'2026-12-01 10:00:00'"
	dump := formsDumpOf(t, [][2]string{
		{"wp_nf3_fields", "(7,'Text','text_7','textbox',1," + d + "," + d + ",'Text','text_7',0,0,'','above',0)"},
		{"wp_postmeta", "(1,40,'_field_7','Rcnry Ninja answer')"},
		{"wp_posts", formPostRow("40", "kcnry_type_299")},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "many post types", "--config", cfg)
	mustExit(t, r, 0)
	if v := wooMeta(t, r.stdout, "wp_postmeta")["40"]["_field_7"]; !isFillerOf(v, "Rcnry Ninja answer") {
		t.Errorf("_field_7 of a post of the 300th type: %q, want filler", v)
	}
}
