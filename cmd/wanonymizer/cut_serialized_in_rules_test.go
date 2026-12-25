package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-021.AC-06 (D-10): in a value whose fields have rules, a cut
// serialized string is emptied alone and counted when no rule names it,
// when its field is ruled keep, and when it sits inside a serialized
// string whose field is ruled keep. The field with a replacing rule
// still gets its new value. A value that is cut itself is emptied whole
// and counted, as its rules cannot read it.
func TestAnonymizeEmptiesACutStringInsideAValueWithFieldRules(t *testing.T) {
	const cut = `a:2:{s:4:"name";s:11:"Scnry Mario";`
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: options
    keys:
      rules:
        acme_ruled:
          serialized:
            mail: email
            note: keep
            inner: keep
        acme_cut:
          serialized:
            mail: email
`))
	inner := func(s string) string {
		return phpStr(phpArr([]phpElem{{"cut", phpStr(s)}, {"next", phpStr("Kcnry next")}}))
	}
	value := phpArr([]phpElem{
		{"mail", phpStr("scnry@scnry-shop.com")}, {"note", phpStr(cut)}, {"inner", inner(cut)}, {"other", phpStr(cut)}, {"after", phpStr("Kcnry after")},
	})
	r, rep, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options",
		"(1,'acme_ruled',"+sqlStr(value)+",'no')", "(2,'acme_cut',"+sqlStr(value[:len(value)-1])+",'no')"), "--config", cfg)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	got := phpStrings(t, opts["acme_ruled"])
	if !strings.HasSuffix(got["mail"], "@example.com") {
		t.Errorf("mail = %q, want a new address", got["mail"])
	}
	want := phpArr([]phpElem{
		{"mail", phpStr(got["mail"])}, {"note", phpStr("")}, {"inner", inner("")}, {"other", phpStr("")}, {"after", phpStr("Kcnry after")},
	})
	if opts["acme_ruled"] != want {
		t.Errorf("acme_ruled = %q, want %q", opts["acme_ruled"], want)
	}
	if opts["acme_cut"] != "" {
		t.Errorf("acme_cut = %q, want it empty", opts["acme_cut"])
	}
	assertUnreadableReports(t, r, rep,
		jsonUnreadable{Table: "wp_options", Key: "acme_ruled", Values: 3},
		jsonUnreadable{Table: "wp_options", Key: "acme_cut", Values: 1})
}

// Q-021.AC-06 (D-10): a value that its new email addresses take past the
// length of its column is swept a second time, and the cut string in it
// is still counted once.
func TestAnonymizeCountsACutStringOnceInAValueSweptTwice(t *testing.T) {
	mails := make([]string, 8)
	for i := range mails {
		mails[i] = phpStr(fmt.Sprintf("s%d@scnry.it", i))
	}
	value := func(cut string) string {
		return phpArr([]phpElem{{"mails", phpList(mails...)}, {"cut", phpStr(cut)}})
	}
	in := value(`a:1:{i:0;N;`)
	r, rep, _ := anonymizeDump(t, stopHeader+
		ddl("wp_acme_cache", []string{"`id` int NOT NULL", fmt.Sprintf("`payload` varchar(%d) NOT NULL", len(in))})+
		insert("wp_acme_cache", "(1,"+sqlStr(in)+")"))
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	got := rowCells(t, r.stdout, "wp_acme_cache")[0][1].val
	if len(got) > len(in) || !strings.HasSuffix(got, `s:3:"cut";s:0:"";}`) {
		t.Errorf("payload = %q, want at most %d characters and only the string cut empty", got, len(in))
	}
	assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_acme_cache", Column: "payload", Values: 1})
}

// Q-021.AC-06 (D-07), Q-008 D-05: a Contact Form 7 list that is cut in
// the middle of a string is emptied and counted as unreadable, as one
// that ends in a ; or a } is.
func TestACutContactForm7ListIsEmptiedAndCounted(t *testing.T) {
	r, rep, _ := anonymizeDump(t, string(q008Latin1DayDump(t, `a:2:{i:0;s:3:"Bar";i:1;s:11:"Scnry Ma`)))
	if got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-day"]; got != "" {
		t.Errorf("the list: %q, want it emptied", got)
	}
	assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_postmeta", Key: "_field_your-day", Values: 1})
}
