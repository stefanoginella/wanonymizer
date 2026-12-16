package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-15 (D-05; M-003 D-05): a Fluent Forms response that reads
// whole as JSON but not with the rules of its column's fields (a
// billing address that is a string where the rules read an object) is
// emptied and counted as unreadable, as a value that its rules cannot
// read: no part of it stays.
func TestAFormResponseThatItsFieldRulesCannotReadIsEmptied(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	dump := formsDumpOf(t, [][2]string{
		{"wp_fluentform_forms", "(2,'Kcnry','published',NULL," +
			`'{\"fields\":[{\"index\":0,\"element\":\"input_email\",\"attributes\":{\"name\":\"email\"}}]}',0,'form',NULL,1,` + d + "," + d + ")"},
		{"wp_fluentform_submissions", `(1,2,1,'{\"email\":\"rcnry.shape@mail.test\",` +
			`\"__checkout_billing_address_details\":\"Rcnry 12 Elm Row\"}','https://kcnry-forms.test/',0,` +
			"'unread',0,'Chrome','desktop','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL," + d + "," + d + ")"},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms unreadable fields")
	mustExit(t, r, 0)
	if v := wooRowByID(t, r.stdout, "wp_fluentform_submissions", "1")[ffResponse]; v != "" {
		t.Errorf("response %q, want it emptied", v)
	}
	n := 0
	for _, u := range decodeReport(t, raw).UnreadableValues {
		if u.Table == "wp_fluentform_submissions" && u.Column == "response" {
			n += u.Values
		}
	}
	if n != 1 {
		t.Errorf("the report counts %d unreadable responses, want 1", n)
	}
}
