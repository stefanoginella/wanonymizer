package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A choice and a typed answer with a character that latin1 holds in one
// byte, as a dump with SET NAMES latin1 writes them. The Gravity Forms
// choices of the tests come from display_meta JSON, which writes é as
// \u00e9; the Contact Form 7 ones from the _form text of the same dump,
// in latin1.
const (
	q008Latin1Choice = "Caf\xe9"
	q008Latin1Typed  = "M\xfcller"
	q008Latin1List   = `"choices":[{"text":"Caf\u00e9","value":"Caf\u00e9"},{"text":"Bar","value":"Bar"}]`
)

// assertNoLatin1Typed fails when q008Latin1Typed, in latin1 or in UTF-8,
// is in the output, stderr, or the --report JSON.
func assertNoLatin1Typed(t *testing.T, r result, raw []byte) {
	t.Helper()
	for _, out := range []struct {
		what string
		b    []byte
	}{{"the output", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", raw}} {
		for _, typed := range []string{q008Latin1Typed, "Müller"} {
			if bytes.Contains(out.b, []byte(typed)) {
				t.Errorf("%s holds the typed answer %q", out.what, typed)
			}
		}
	}
}

// Q-008.AC-03 (B-076; risk: personal data stays in the output, P×I 9):
// under SET NAMES latin1, an answer with a non-ASCII character that the
// visitor typed in a Gravity Forms radio field becomes filler of its
// byte length, and a choice with a non-ASCII character is kept. The test
// protects the second reading of a value, its bytes as they are.
func TestATypedLatin1AnswerOfAGravityFormsRadioFieldBecomesFiller(t *testing.T) {
	dump := q008Latin1Dump(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'3','" + q008Latin1Choice + "',''),(2,1,2,'3','" + q008Latin1Typed + "','')"},
		{"wp_gf_form_meta", q008GFFormRow(`{"title":"Kcnry","id":1,"fields":[{"type":"radio","id":3,` + q008Latin1List + `}]}`)},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 radio")
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	checkQ008Value(t, "radio", meta["1"]["3"], q008Latin1Choice, true)
	checkQ008Value(t, "radio", meta["2"]["3"], q008Latin1Typed, false)
	assertNoLatin1Typed(t, r, raw)
}

// Q-008.AC-03 (D-01, D-02; risk: personal data stays in the output, P×I
// 9): under SET NAMES latin1, a value with a non-ASCII character that is
// no choice of its Gravity Forms select field, or a part of a
// comma-joined multiselect value, becomes filler of its byte length (the
// multiselect value whole), and a choice with one is kept.
func TestALatin1ValueThatIsNoChoiceOfAGravityFormsSelectBecomesFiller(t *testing.T) {
	cases := []struct {
		entry, key, value string
		kept              bool
	}{
		{"1", "3", q008Latin1Choice, true},
		{"2", "3", q008Latin1Typed, false},
		{"1", "4", "Bar," + q008Latin1Choice, true},
		{"2", "4", "Bar," + q008Latin1Typed, false},
	}
	var rows []string
	for i, c := range cases {
		rows = append(rows, "("+string(rune('1'+i))+",1,"+c.entry+",'"+c.key+"','"+c.value+"','')")
	}
	dump := q008Latin1Dump(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", q008GFFormRow(`{"title":"Kcnry","id":1,"fields":[{"type":"select","id":3,` + q008Latin1List +
			`},{"type":"multiselect","id":4,"storageType":"",` + q008Latin1List + `}]}`)},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 select")
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	for _, c := range cases {
		checkQ008Value(t, "entry "+c.entry+" field "+c.key, meta[c.entry][c.key], c.value, c.kept)
	}
	assertNoLatin1Typed(t, r, raw)
}

// Q-008.AC-03 (D-01; risk: personal data stays in the output, P×I 9):
// under SET NAMES latin1, a value with a non-ASCII character that is no
// choice of its Contact Form 7 checkbox or select tag becomes filler of
// its byte length, and a choice with one, which the _form text of the
// same dump holds in latin1, is kept.
func TestALatin1ValueThatIsNoChoiceOfAContactForm7TagBecomesFiller(t *testing.T) {
	const form = "[checkbox your-place \"" + q008Latin1Choice + "\" \"Bar\"] [select your-stop \"" + q008Latin1Choice + "\" \"Bar\"]"
	dump := q008Latin1Dump(t, [][2]string{
		{"wp_postmeta", "(1,300,'_form'," + sqlStr(form) + ")," +
			"(2,400,'_field_your-place'," + sqlStr(q008PHPList("Bar", q008Latin1Choice)) + ")," +
			"(3,400,'_field_your-stop'," + sqlStr(q008Latin1Choice) + ")," +
			"(4,401,'_field_your-place'," + sqlStr(q008PHPList("Bar", q008Latin1Typed)) + ")," +
			"(5,401,'_field_your-stop'," + sqlStr(q008Latin1Typed) + ")"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound") + "," +
			formPostRow("401", "flamingo_inbound")},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 cf7")
	mustExit(t, r, 0)
	meta := wooMeta(t, r.stdout, "wp_postmeta")
	checkQ008PHPList(t, "message 400 checkbox", meta["400"]["_field_your-place"], []string{"Bar", q008Latin1Choice}, []bool{true, true})
	checkQ008Value(t, "message 400 select", meta["400"]["_field_your-stop"], q008Latin1Choice, true)
	checkQ008PHPList(t, "message 401 checkbox", meta["401"]["_field_your-place"], []string{"Bar", q008Latin1Typed}, []bool{true, false})
	checkQ008Value(t, "message 401 select", meta["401"]["_field_your-stop"], q008Latin1Typed, false)
	assertNoLatin1Typed(t, r, raw)
}
