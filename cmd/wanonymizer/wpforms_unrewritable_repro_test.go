package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-40: a WPForms entry's fields JSON that the reader reads but the
// rewriter rejects (a lone \ud800 escape) must not keep its name and
// message: entry 2 is the same JSON without the lone surrogate.
func TestF40WPFormsFieldsWithALoneSurrogateKeepNoName(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	fields := func(tail string) string {
		return `{\"1\":{\"name\":\"Name\",\"value\":\"Rcnry-Ann Rcnry-Lee\",\"id\":1,\"type\":\"name\"},` +
			`\"2\":{\"name\":\"Message\",\"value\":\"Rcnry secret message` + tail + `\",\"id\":2,\"type\":\"textarea\"}}`
	}
	row := func(id, f string) string {
		return "(" + id + ",100,12,0,'','',1,0,'" + f + "',''," + d + "," + d + ",'192.0.2.1','UA','uuid',0)"
	}
	dump := formsDumpOf(t, [][2]string{{"wp_wpforms_entries", row("1", fields(`\\ud800`)) + "," + row("2", fields(""))}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f40")
	mustExit(t, r, 0)
	for _, id := range []string{"2", "1"} {
		out := wooRowByID(t, r.stdout, "wp_wpforms_entries", id)[8]
		t.Logf("entry %s fields out: %s", id, out)
		if strings.Contains(out, "Rcnry-Ann") || strings.Contains(out, "Rcnry secret") {
			t.Errorf("entry %s: the fields JSON keeps the name or message: %s", id, out)
		}
	}
	if v := wooRowByID(t, r.stdout, "wp_wpforms_entries", "1")[8]; v != "" {
		t.Errorf("entry 1: the fields JSON that the rewrite cannot read is %q, want it emptied", v)
	}
	n := 0
	for _, u := range decodeReport(t, raw).UnreadableValues {
		if u.Table == "wp_wpforms_entries" {
			n += u.Values
		}
	}
	if n != 1 {
		t.Errorf("the report counts %d unreadable values of wp_wpforms_entries, want 1", n)
	}
}
