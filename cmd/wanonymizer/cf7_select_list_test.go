package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01 (D-01; risk: personal data stays in the output, P×I 9):
// Contact Form 7 6.2.6 gives a select tag selectable-values
// (modules/select.php), so Flamingo stores its value as a serialized
// list, with one element, or with more for a select with multiple. Each
// element that is a choice is kept, and each other one becomes filler.
func TestAContactForm7SelectStoredAsAListKeepsOnlyChoices(t *testing.T) {
	const form = "[select your-area \"Kcnry north\" \"Kcnry south\"]\n" +
		"[select your-areas multiple \"Kcnry east\" \"Kcnry west\"]"
	cases := []q008CF7Case{
		{"your-area", false, []string{"Kcnry north"}, []bool{true}},
		{"your-area", false, []string{"Rcnry-area old answer"}, []bool{false}},
		{"your-area", false, []string{"Kcnry east"}, []bool{false}},
		{"your-areas", false, []string{"Kcnry east", "Kcnry west"}, []bool{true, true}},
		{"your-areas", false, []string{"Kcnry west", "Rcnry-areas old answer"}, []bool{true, false}},
	}
	meta := []string{"(1,300,'_form'," + sqlStr(form) + ")"}
	posts := []string{formPostRow("300", "wpcf7_contact_form")}
	for i, c := range cases {
		meta = append(meta, fmt.Sprintf("(%d,%d,'_field_%s',%s)", i+2, 400+i, c.tag, sqlStr(c.stored())))
		posts = append(posts, formPostRow(fmt.Sprint(400+i), "flamingo_inbound"))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_postmeta", strings.Join(meta, ",")},
		{"wp_posts", strings.Join(posts, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 select list "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := wooMeta(t, r.stdout, "wp_postmeta")
			for i, c := range cases {
				checkQ008PHPList(t, fmt.Sprintf("_field_%s of %q", c.tag, c.values),
					got[fmt.Sprint(400+i)]["_field_"+c.tag], c.values, c.kept)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
