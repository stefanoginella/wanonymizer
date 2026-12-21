package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-03: under SET NAMES latin1, a serialized Contact Form 7
// checkbox list made only of choices of its tag is kept, also when the
// s: of a choice with a non-ASCII character counts its UTF-8 bytes, as a
// WordPress that reads latin1 tables over a UTF-8 connection writes it.
func TestALatin1ContactForm7ListWithUTF8LengthsKeepsItsChoices(t *testing.T) {
	const form = "[checkbox your-day \"Bar\" \"Caf\xe9\"]"
	cases := []struct{ post, name, value string }{
		{"400", "s: counts the bytes of the dump", "a:2:{i:0;s:3:\"Bar\";i:1;s:4:\"Caf\xe9\";}"},
		{"401", "s: counts UTF-8 bytes", "a:2:{i:0;s:3:\"Bar\";i:1;s:5:\"Caf\xe9\";}"},
		{"402", "ASCII choices only", "a:1:{i:0;s:3:\"Bar\";}"},
	}
	meta := "(1,300,'_form'," + sqlStr(form) + ")"
	posts := formPostRow("300", "wpcf7_contact_form")
	for i, c := range cases {
		meta += ",(" + string(rune('2'+i)) + "," + c.post + ",'_field_your-day'," + sqlStr(c.value) + ")"
		posts += "," + formPostRow(c.post, "flamingo_inbound")
	}
	golden := readTestdata(t, formsFixture+".sql")
	dump := []byte("SET NAMES latin1;\n")
	dump = append(dump, createTableOf(t, golden, "wp_postmeta")+"INSERT INTO `wp_postmeta` VALUES "+meta+";\n"...)
	dump = append(dump, createTableOf(t, golden, "wp_posts")+"INSERT INTO `wp_posts` VALUES "+posts+";\n"...)

	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 utf8 length")
	mustExit(t, r, 0)
	got := wooMeta(t, r.stdout, "wp_postmeta")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := got[c.post]["_field_your-day"]; v != c.value {
				t.Errorf("a list of choices: %q, want it kept as %q", v, c.value)
			}
		})
	}
}
