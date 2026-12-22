package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01: a Flamingo value that is a quoted value of the tags of its
// name in two contact forms is a choice, and is kept, also when the two
// tags have two choice types or two autocomplete: options.
func TestAContactForm7ChoiceOfTwoTagsOfOneNameIsKept(t *testing.T) {
	const choice = "Kcnry small"
	for _, c := range []struct{ name, first, second string }{
		{"one type (control)", `[radio your-size "Kcnry small"]`, `[radio your-size "Kcnry small"]`},
		{"checkbox and radio", `[checkbox your-size "Kcnry small"]`, `[radio your-size "Kcnry small"]`},
		{"two autocomplete options", `[radio your-size autocomplete:name "Kcnry small"]`, `[radio your-size "Kcnry small"]`},
	} {
		for _, mode := range q008Modes {
			t.Run(c.name+"/"+mode.name, func(t *testing.T) {
				dump := formsDumpOf(t, [][2]string{
					{"wp_postmeta", "(1,300,'_form'," + sqlStr(c.first) + ")," +
						"(2,301,'_form'," + sqlStr(c.second) + ")," +
						"(3,400,'_field_your-size'," + sqlStr(q008PHPList(choice)) + ")"},
					{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," +
						formPostRow("301", "wpcf7_contact_form") + "," +
						formPostRow("400", "flamingo_inbound")},
				})
				r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 mixed "+mode.name, mode.extra...)
				mustExit(t, r, 0)
				got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-size"]
				checkQ008PHPList(t, "_field_your-size", got, []string{choice}, []bool{true})
			})
		}
	}
}
