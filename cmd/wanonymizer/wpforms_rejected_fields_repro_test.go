package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-40 (M-008.AC-01, D-05 fails closed): a WPForms fields value that the
// reader rejects, a cut JSON or a PHP-serialized array, is emptied and
// counted as unreadable without --strict, as a value of another forms
// block that its rules cannot read is: in an entry's fields column and
// in a payment's fields key. Entry 3, a fields JSON that reads, is the
// control.
func TestWPFormsFieldsThatTheReaderRejectsAreEmptied(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	const good = `{\"1\":{\"name\":\"Message\",\"value\":\"Rcnry kept message\",\"id\":1,\"type\":\"textarea\"}}`
	row := func(id, f string) string {
		return "(" + id + ",100,12,0,'','',1,0,'" + f + "',''," + d + "," + d + ",'192.0.2.1','UA','uuid',0)"
	}
	cut := `{\"1\":{\"name\":\"Name\",\"value\":\"Rcnry-Ann Rcnry-Lee\",\"id\":1,\"type\":\"name\"`
	ser := `a:1:{i:1;a:2:{s:5:\"value\";s:19:\"Rcnry-Ann Rcnry-Lee\";s:4:\"type\";s:4:\"name\";}}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_wpforms_entries", row("1", cut) + "," + row("2", ser) + "," + row("3", good)},
		{"wp_wpforms_payment_meta", "(1,1,'fields','" + cut + "')"},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f40 rejected fields")
	mustExit(t, r, 0)
	for _, id := range []string{"1", "2"} {
		if v := wooRowByID(t, r.stdout, "wp_wpforms_entries", id)[8]; v != "" {
			t.Errorf("entry %s: fields that the reader rejects: %q, want them emptied", id, v)
		}
	}
	if v := wooRowByID(t, r.stdout, "wp_wpforms_entries", "3")[8]; v == "" || strings.Contains(v, "Rcnry") {
		t.Errorf("entry 3 (control): fields %q, want the JSON with its message filled", v)
	}
	if v := wooMeta(t, r.stdout, "wp_wpforms_payment_meta")["1"]["fields"]; v != "" {
		t.Errorf("payment meta fields that the reader rejects: %q, want it emptied", v)
	}
	counts := map[string]int{}
	for _, u := range decodeReport(t, raw).UnreadableValues {
		counts[u.Table] += u.Values
	}
	if counts["wp_wpforms_entries"] != 2 || counts["wp_wpforms_payment_meta"] != 1 {
		t.Errorf("the report counts %d unreadable values of wp_wpforms_entries and %d of wp_wpforms_payment_meta, want 2 and 1",
			counts["wp_wpforms_entries"], counts["wp_wpforms_payment_meta"])
	}
}
