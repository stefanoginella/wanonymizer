package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01 (D-01; risk: personal data stays in the output, P×I 9): a
// Contact Form 7 value that reads as JSON or serialized data and is no
// choice of either of two tags of its name, of two choice types or two
// autocomplete: options, becomes filler whole and is counted as a value
// with no known type.
func TestAContactForm7ValueThatReadsAsJSONAndIsNoChoiceOfTwoTagsBecomesFillerWhole(t *testing.T) {
	cases := []struct {
		value string
		kept  bool
	}{
		{"Kcnry north", true},
		{"Rcnry-plain answer", false},
		{"{\"Rcnry-areakey\":5550100}", false},
		{"[5550100]", false},
		{"a:1:{s:13:\"Rcnry-areakey\";i:5550100;}", false},
	}
	for _, tags := range []struct{ name, first, second string }{
		{"two types", `[checkbox your-area "Kcnry north"]`, `[radio your-area "Kcnry south"]`},
		{"two autocomplete options", `[radio your-area autocomplete:name "Kcnry north"]`, `[radio your-area "Kcnry north"]`},
	} {
		meta := []string{"(1,300,'_form'," + sqlStr(tags.first) + "),(2,301,'_form'," + sqlStr(tags.second) + ")"}
		posts := []string{formPostRow("300", "wpcf7_contact_form"), formPostRow("301", "wpcf7_contact_form")}
		for i, c := range cases {
			post := strconv.Itoa(400 + i)
			meta = append(meta, fmt.Sprintf("(%d,%s,'_field_your-area',%s)", i+3, post, sqlStr(c.value)))
			posts = append(posts, formPostRow(post, "flamingo_inbound"))
		}
		dump := formsDumpOf(t, [][2]string{
			{"wp_postmeta", strings.Join(meta, ",")},
			{"wp_posts", strings.Join(posts, ",")},
		})
		for _, mode := range q008Modes {
			t.Run(tags.name+"/"+mode.name, func(t *testing.T) {
				r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 structured "+mode.name, mode.extra...)
				mustExit(t, r, 0)
				checkFormCounts(t, "FILE", r.stderr, raw, 4)
				got := wooMeta(t, r.stdout, "wp_postmeta")
				for i, c := range cases {
					checkQ008Value(t, "_field_your-area", got[strconv.Itoa(400+i)]["_field_your-area"], c.value, c.kept)
				}
				assertNoQ008Canary(t, dump, r, raw)
			})
		}
	}
}
