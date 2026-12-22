package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01 (D-01; risk: personal data stays in the output, P×I 9): a
// Contact Form 7 value stored as a plain string that is no choice of its
// tag becomes filler whole also when its text reads as JSON, whose
// numbers and property names the rewrite of the strings inside it would
// keep. A choice stays.
func TestAContactForm7ValueThatReadsAsJSONAndIsNoChoiceBecomesFillerWhole(t *testing.T) {
	cases := []struct {
		value string
		kept  bool
	}{
		{"Kcnry north", true},
		{"Rcnry-plain answer", false},
		{"{\"Rcnry-areakey\":5550100}", false},
		{"[5550100]", false},
	}
	meta := []string{"(1,300,'_form'," + sqlStr("[select your-area \"Kcnry north\"]") + ")"}
	posts := []string{formPostRow("300", "wpcf7_contact_form")}
	for i, c := range cases {
		post := strconv.Itoa(400 + i)
		meta = append(meta, fmt.Sprintf("(%d,%s,'_field_your-area',%s)", i+2, post, sqlStr(c.value)))
		posts = append(posts, formPostRow(post, "flamingo_inbound"))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_postmeta", strings.Join(meta, ",")},
		{"wp_posts", strings.Join(posts, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 structured "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := wooMeta(t, r.stdout, "wp_postmeta")
			for i, c := range cases {
				checkQ008Value(t, "_field_your-area", got[strconv.Itoa(400+i)]["_field_your-area"], c.value, c.kept)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
