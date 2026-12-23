package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01, AC-02 (F-25; risk: personal data stays in the output, P×I
// 9): a value that is a choice of its field stays, but it is swept as
// every kept value is: an email address in it is replaced, in a plain
// value, in a list, in a choice that reads as JSON, and in both copies of
// a draft.
func TestAKeptChoiceIsStillSwept(t *testing.T) {
	const before, email, after = "Kcnry desk ", "scnry.desk@scnry-mail.it", " Kcnry end"
	const choice, jsonChoice = before + email + after, `{"Kcnry":"` + email + `"}`
	form := q008JSON(t, map[string]any{"title": "Kcnry", "id": 1, "fields": []any{
		map[string]any{"type": "select", "id": 3, "choices": []any{map[string]string{"text": "Desk", "value": choice}}},
		map[string]any{"type": "select", "id": 4, "choices": []any{map[string]string{"text": "Desk", "value": jsonChoice}}},
	}})
	submission := q008GFSubmission(t, map[string]any{"3": choice}, map[string]string{"3": choice})
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", "('rcnrydraft0000000000000000000001','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10'," +
			"'https://kcnry-forms.test/contact/'," + sqlStr(submission) + ")"},
		{"wp_gf_entry_meta", "(1,1,1,'3'," + sqlStr(choice) + ",''),(2,1,1,'4'," + sqlStr(jsonChoice) + ",'')"},
		{"wp_gf_form_meta", q008GFFormRow(form)},
		{"wp_postmeta", "(1,300,'_form'," + sqlStr(`[select your-desk "`+choice+`"]`) + ")," +
			"(2,400,'_field_your-desk'," + sqlStr(choice) + ")," +
			"(3,401,'_field_your-desk'," + sqlStr(q008PHPList(choice)) + ")"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound") + "," +
			formPostRow("401", "flamingo_inbound")},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 kept choice sweep")
	mustExit(t, r, 0)
	entry := gfMeta(t, r.stdout, "wp_gf_entry_meta")["1"]
	messages := wooMeta(t, r.stdout, "wp_postmeta")
	draft := jsonStrings(t, wooRows(t, r.stdout, "wp_gf_draft_submissions")[0][gfDraftSubmission])
	list, err := readPHP(messages["401"]["_field_your-desk"])
	if err != nil || len(list.vals) != 1 {
		t.Fatalf("the Contact Form 7 list %q does not read as a list of one string (%v)", messages["401"]["_field_your-desk"], err)
	}
	for _, c := range []struct{ what, got, before, after string }{
		{"Gravity Forms entry", entry["3"], before, after},
		{"Gravity Forms entry, a JSON choice", entry["4"], `{"Kcnry":"`, `"}`},
		{"submitted_values", draft["submitted_values/3"], before, after},
		{"partial_entry", draft["partial_entry/3"], before, after},
		{"Contact Form 7 value", messages["400"]["_field_your-desk"], before, after},
		{"Contact Form 7 list", list.vals[0].str, before, after},
	} {
		if !strings.HasPrefix(c.got, c.before) || !strings.HasSuffix(c.got, "@example.com"+c.after) {
			t.Errorf("%s: %q, want %q with a new address between", c.what, c.got, c.before+c.after)
		}
	}
}
