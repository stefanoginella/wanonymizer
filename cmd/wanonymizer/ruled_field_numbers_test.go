package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-01, Q-022.AC-03 (D-11; constitution: never silent; risk:
// personal data stays in the output, P×I 9): outside display_meta, a
// number in a ruled field still empties the value, and both reports count
// it, in a default and a --strict run: a number in the name of a
// submission_data item, and an id that is a number but no field ID.
func TestANumberInARuledFieldOfAnotherColumnEmptiesTheValue(t *testing.T) {
	item := func(id, name string) string {
		return phpArr([]phpElem{{"id", id}, {"name", name}, {"description", phpStr("Rcnry-note")}})
	}
	values := []string{
		gfSubmissionItems(gfPHPList(item("i:3;", "i:2015550142;")), "a:0:{}"),
		gfSubmissionItems(gfPHPList(item("i:-3;", phpStr("Rcnry-mug"))), "a:0:{}"),
		gfSubmissionItems("a:0:{}", gfPHPList(item("d:3.5;", phpStr("Rcnry-mug")))),
	}
	var rows []string
	for i, v := range values {
		rows = append(rows, fmt.Sprintf("(%d,1,%d,'submission_data',%s,'')", i+1, i+1, sqlStr(v)))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", q008GFFormRow(q008GFForm)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "ruled field numbers "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, v := range values {
				if got, ok := meta[fmt.Sprint(i+1)]["submission_data"]; !ok || got != "" {
					t.Errorf("submission_data %q: %q, want it emptied", v, got)
				}
			}
			want := []jsonUnreadable{{Table: "wp_gf_entry_meta", Key: "submission_data", Values: len(values)}}
			if got := decodeReport(t, raw).UnreadableValues; !sameUnreadable(got, want) {
				t.Errorf("unreadable_values = %+v, want %+v", got, want)
			}
			if lines := reportLines(r.stderr, "unreadable values", "wp_gf_entry_meta", "submission_data: 3 "); len(lines) != 1 {
				t.Errorf("the text report has %d lines on the 3 unreadable values, want 1", len(lines))
			}
			assertNoCopiedValue(t, r, raw)
		})
	}
}
