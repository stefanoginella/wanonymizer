package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfSubmissionItem is an item of the line_items or discounts of a
// submission_data value (R-021): id, quantity, price, and options are
// serialized already.
func gfSubmissionItem(id, name, description, quantity, price, options string) string {
	return phpArr([]phpElem{{"id", id}, {"name", phpStr(name)}, {"description", phpStr(description)},
		{"quantity", quantity}, {"unit_price", price}, {"options", options}})
}

// gfSubmissionItems is a submission_data value with these items.
func gfSubmissionItems(lineItems, discounts string) string {
	return phpArr([]phpElem{{"form_title", phpStr("Kcnry order")}, {"payment_amount", "d:42.5;"},
		{"line_items", lineItems}, {"discounts", discounts}})
}

// Q-022.AC-03 (D-11; B-085; risk: personal data stays in the output, P×I
// 9): in a default and a --strict run, the id of an item of line_items or
// discounts stays when it is a field ID, stored as an integer or as a
// text of digits, and any other id becomes filler of its byte length. A
// product with a negative price is a discount whose id is an integer: its
// row is not emptied, its name and option texts become filler, its
// numbers stay, and no report calls the row unreadable. A coupon that
// takes nothing off is a line item whose id ends in the coupon's code: it
// becomes filler beside the field IDs of the other items.
func TestOnlyAFieldIDStaysAsTheIDOfASubmissionDataItem(t *testing.T) {
	mug := gfSubmissionItem("i:3;", "Rcnry-mug", "", "i:2;", "d:25;", "a:0:{}")
	cases := []struct{ name, value, filled string }{
		{"a product with a negative price", gfSubmissionItems(gfPHPList(mug), gfPHPList(
			gfSubmissionItem("i:6;", "Rcnry-rebate Smith", "options: Rcnry-reason", "i:2;", "d:-7.5;", gfPHPList(phpArr([]phpElem{
				{"id", "i:7;"}, {"field_label", phpStr("Rcnry-why")}, {"option_name", phpStr("Rcnry-reason")},
				{"option_label", phpStr("Rcnry-why: Rcnry-reason")}, {"price", "d:-1.5;"}}))),
			gfSubmissionItem(phpStr("RCNRY-SMITH5"), "Rcnry-coupon", "", "i:1;", "d:-5;", "a:0:{}"))),
			"line_items/0/name discounts/0/name discounts/0/description discounts/0/options/0/field_label " +
				"discounts/0/options/0/option_name discounts/0/options/0/option_label discounts/1/id discounts/1/name"},
		{"a coupon that takes nothing off", gfSubmissionItems(gfPHPList(mug,
			gfSubmissionItem(phpStr("4"), "Rcnry-gift", "", phpStr("1"), phpStr("5.00"), "a:0:{}"),
			gfSubmissionItem(phpStr("5|RCNRY-FREE"), "Rcnry-free", "", "i:1;", "i:0;", "a:0:{}")), "a:0:{}"),
			"line_items/0/name line_items/1/name line_items/2/id line_items/2/name"},
		{"a discount whose field ID is a text", gfSubmissionItems("a:0:{}", gfPHPList(
			gfSubmissionItem(phpStr("12"), "Rcnry-rebate", "", "i:1;", "d:-2.5;", "a:0:{}"))),
			"discounts/0/name"},
	}
	var rows []string
	for i, c := range cases {
		rows = append(rows, fmt.Sprintf("(%d,1,%d,'submission_data',%s,'')", i+1, i+1, sqlStr(c.value)))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", q008GFFormRow(q008GFForm)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf submission data ids "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			if u := decodeReport(t, raw).UnreadableValues; len(u) != 0 {
				t.Errorf("the --report JSON counts unreadable values, want none: %+v", u)
			}
			if lines := reportLines(r.stderr, "unreadable values"); len(lines) != 0 {
				t.Errorf("the text report counts unreadable values, want none: %q", lines)
			}
			assertNoCopiedValue(t, r, raw)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					got := meta[fmt.Sprint(i+1)]["submission_data"]
					if got == "" {
						t.Fatal("submission_data is emptied, want its texts filled and the rest kept")
					}
					filled := strings.Fields(c.filled)
					for _, d := range comparePHP(mustPHP(t, "the input", c.value), mustPHP(t, "submission_data", got), "", pathsIn(filled...)) {
						t.Errorf("submission_data %s", d)
					}
					in, out := plainLeaves(t, "the input", c.value), plainLeaves(t, "submission_data", got)
					for _, p := range filled {
						checkQ008Value(t, "submission_data "+p, out[p], in[p], false)
					}
				})
			}
		})
	}
}
