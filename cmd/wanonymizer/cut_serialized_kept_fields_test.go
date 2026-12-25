package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-021.AC-06 (D-10, Q-021 F-23): both reports count each cut serialized string
// inside a serialized string whose field is ruled keep, not the field: two
// in one kept field and one in another are 3 unreadable values.
func TestAnonymizeCountsEachCutStringInsideAKeptField(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(strings.Join([]string{
		"format: 1",
		"tables:",
		"  - suffix: options",
		"    keys:",
		"      rules:",
		"        acme_ruled:",
		"          serialized:",
		"            inner: keep",
		"            note: keep",
		"",
	}, "\n")))
	cut := func(name string) string {
		whole := phpArr([]phpElem{{"name", phpStr(name)}})
		return whole[:len(whole)-1]
	}
	value := func(first, second, note string) string {
		inner := phpArr([]phpElem{{"first", phpStr(first)}, {"next", phpStr("Kcnry next")}, {"second", phpStr(second)}})
		return phpArr([]phpElem{{"inner", phpStr(inner)}, {"note", phpStr(note)}, {"after", phpStr("Kcnry after")}})
	}
	in := value(cut("Scnry Mario"), cut("Scnry Bob"), cut("Scnry Ada"))
	r, rep, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options",
		"(1,"+sqlStr("acme_ruled")+","+sqlStr(in)+","+sqlStr("no")+")"), "--config", cfg)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	if got, want := keyValues(t, r.stdout, "wp_options", 1, 2)["acme_ruled"], value("", "", ""); got != want {
		t.Errorf("acme_ruled = %q, want %q", got, want)
	}
	assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_options", Key: "acme_ruled", Values: 3})
}

// Q-021.AC-06 (Q-021 F-22): two kept fields that hold the same cut string
// count as two emptied strings, also when a value that its new email
// addresses take past its column is written a second time.
func TestAnonymizeCountsEqualCutStringsOfKeptFieldsEach(t *testing.T) {
	const cut = "a:2:{s:4:\"name\";s:11:\"Scnry Mario\";"
	const cut2 = "a:2:{s:4:\"name\";s:11:\"Scnry Luigi\";"
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: options
    keys:
      rules:
        acme_same:
          serialized:
            a: keep
            b: keep
        acme_diff:
          serialized:
            a: keep
            b: keep
        acme_long:
          serialized:
            a: keep
            b: keep
  - suffix: acme_seen
    match: [kept_log]
    columns:
      kept_log:
        serialized:
          a: keep
          b: keep
`))
	value := func(a, b string) string { return phpArr([]phpElem{{"a", phpStr(a)}, {"b", phpStr(b)}}) }
	mails := make([]string, 8)
	for i := range mails {
		mails[i] = phpStr(fmt.Sprintf("s%d@scnry.it", i))
	}
	long := phpArr([]phpElem{{"mails", phpList(mails...)}, {"a", phpStr(cut)}, {"b", phpStr(cut)}})
	r, rep, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options",
		"(4,'acme_long',"+sqlStr(long)+",'no')")+
		ddl("wp_acme_seen", []string{"`id` int NOT NULL", fmt.Sprintf("`kept_log` varchar(%d) NOT NULL", len(long))})+
		insert("wp_acme_seen", "(1,"+sqlStr(long)+")")+insert("wp_options",
		"(1,'acme_same',"+sqlStr(value(cut, cut))+",'no')",
		"(2,'acme_diff',"+sqlStr(value(cut, cut2))+",'no')",
		"(3,'acme_free',"+sqlStr(value(cut, cut))+",'no')"), "--config", cfg)
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for _, k := range []string{"acme_same", "acme_diff", "acme_free"} {
		if opts[k] != value("", "") {
			t.Errorf("%s = %q, want both strings empty", k, opts[k])
		}
	}
	assertUnreadableReports(t, r, rep,
		jsonUnreadable{Table: "wp_options", Key: "acme_same", Values: 2},
		jsonUnreadable{Table: "wp_options", Key: "acme_diff", Values: 2},
		jsonUnreadable{Table: "wp_options", Key: "acme_free", Values: 2},
		jsonUnreadable{Table: "wp_options", Key: "acme_long", Values: 2},
		jsonUnreadable{Table: "wp_acme_seen", Column: "kept_log", Values: 2})
	if got := rowCells(t, r.stdout, "wp_acme_seen")[0][1].val; len(got) > len(long) || !strings.HasSuffix(got, `s:1:"a";s:0:"";s:1:"b";s:0:"";}`) {
		t.Errorf("kept_log = %q, want at most %d characters and both cut strings empty", got, len(long))
	}
}
