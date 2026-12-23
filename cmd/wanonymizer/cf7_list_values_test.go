package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q008Latin1DayDump returns a latin1 dump with a checkbox tag your-day,
// whose choices are Bar and q008Latin1Choice, and one message with the
// stored value given.
func q008Latin1DayDump(t *testing.T, value string) []byte {
	t.Helper()
	return q008Latin1Dump(t, [][2]string{
		{"wp_postmeta", "(1,300,'_form'," + sqlStr("[checkbox your-day \"Bar\" \""+q008Latin1Choice+"\"]") + ")," +
			"(2,400,'_field_your-day'," + sqlStr(value) + ")"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
	})
}

// Q-008.AC-03 (F-01; risk: a rewritten value breaks the dump, P×I 6):
// under SET NAMES latin1, a typed value in a Contact Form 7 list whose s:
// counts UTF-8 bytes becomes filler of the length that its s: counts, and
// the choice beside it keeps its bytes and its s:.
func TestALatin1ContactForm7ListWithUTF8LengthsFillsOnlyTheTypedValue(t *testing.T) {
	const kept = "a:2:{i:0;s:5:\"" + q008Latin1Choice + "\";i:1;s:7:\""
	dump := q008Latin1DayDump(t, kept+q008Latin1Typed+"\";}")
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 latin1 utf8 typed")
	mustExit(t, r, 0)
	got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-day"]
	filler, ok := strings.CutPrefix(got, kept)
	if ok {
		filler, ok = strings.CutSuffix(filler, "\";}")
	}
	if !ok || !isFillerOf(filler, "Müller") {
		t.Errorf("the list: %q, want %q, 7 bytes of filler, and the end of the list", got, kept)
	}
	assertNoLatin1Typed(t, r, raw)
}

// Q-008.AC-01 (D-05, F-01; constitution: never silent): a Contact Form 7
// list that cannot be read, with an s: that counts neither the bytes of
// the dump nor their UTF-8 form, is emptied, and the report counts it as
// unreadable.
func TestAnUnreadableContactForm7ListIsEmptiedAndCounted(t *testing.T) {
	dump := q008Latin1DayDump(t, "a:1:{i:0;s:9:\""+q008Latin1Typed+"\";}")
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 unreadable")
	mustExit(t, r, 0)
	if got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-day"]; got != "" {
		t.Errorf("the list: %q, want it emptied", got)
	}
	n := 0
	for _, u := range decodeReport(t, raw).UnreadableValues {
		if u.Table == "wp_postmeta" && u.Key == "_field_your-day" {
			n += u.Values
		}
	}
	if n != 1 {
		t.Errorf("the report counts %d unreadable values of the key, want 1", n)
	}
	assertNoLatin1Typed(t, r, raw)
}

// Q-008.AC-01 (D-05, F-06; risk: personal data stays in the output, P×I
// 9): a serialized Contact Form 7 value that is no list of strings
// becomes filler whole, as the rewrite of its strings would keep its
// numbers and names.
func TestASerializedContactForm7ValueThatIsNoListOfStringsBecomesFillerWhole(t *testing.T) {
	for _, value := range []string{
		`a:1:{i:0;i:5550100;}`,
		`a:1:{s:9:"Rcnry-key";s:3:"Bar";}`,
		`i:5550100;`,
	} {
		r, _ := wooRun(t, q008Latin1DayDump(t, value), testutil.Realistic, testutil.FileInput, "q008 cf7 no list")
		mustExit(t, r, 0)
		checkQ008Value(t, "_field_your-day", wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-day"], value, false)
	}
}
