package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-02 (D-02, D-13; F-06): Gravity Forms 3.2.3.1 saves a draft's
// submitted_values keyed by field ID, a multi-input field's value being
// an object of its inputs by input ID (forms_model.php:4282
// "$submitted_values[ $field->id ] = RGFormsModel::get_field_value(...)",
// class-gf-field.php:1273, class-gf-field-address.php:149-150), so a
// name's first name sits at submitted_values/1/1.3 and an address's
// country at submitted_values/2/2.6. Each takes the rule of its input, as
// the same value in partial_entry does: the first name the user's new
// first name, the prefix, a choice of the field's own list (Q-022.AC-05),
// kept, the street the fixed street, the country kept, the postcode drawn
// again valid for it.
// M-011.AC-04: neither report counts values filled before their
// definition.
func TestGravityFormsDraftNestedInputsTakeTheirInputRules(t *testing.T) {
	def := `{\"title\":\"Kcnry\",\"id\":1,\"fields\":[` +
		`{\"type\":\"name\",\"id\":1,\"inputs\":[{\"id\":\"1.2\",\"inputType\":\"radio\",` +
		`\"choices\":[{\"text\":\"Mr.\",\"value\":\"Mr.\"},{\"text\":\"Mrs.\",\"value\":\"Mrs.\"}]},{\"id\":\"1.3\"},{\"id\":\"1.4\"},{\"id\":\"1.6\"},{\"id\":\"1.8\"}]},` +
		`{\"type\":\"address\",\"id\":2,\"inputs\":[{\"id\":\"2.1\"},{\"id\":\"2.2\"},{\"id\":\"2.3\"},{\"id\":\"2.4\"},{\"id\":\"2.5\"},{\"id\":\"2.6\"}]},` +
		`{\"type\":\"email\",\"id\":3}]}`
	sub := `{\"submitted_values\":{` +
		`\"1\":{\"1.2\":\"Mrs.\",\"1.3\":\"Rcnry-Ann\",\"1.4\":\"\",\"1.6\":\"Rcnry-Lee\",\"1.8\":\"\"},` +
		`\"2\":{\"2.1\":\"12 Rcnry Road\",\"2.2\":\"\",\"2.3\":\"Rcnry-Town\",\"2.4\":\"\",\"2.5\":\"CB1 2AB\",\"2.6\":\"United Kingdom\",\"2_copy_values_activated\":false},` +
		`\"3\":\"rcnry.ann@mail.test\"},` +
		`\"partial_entry\":{\"id\":null,\"form_id\":1,\"created_by\":\"23\",\"1.2\":\"Mrs.\",\"1.3\":\"Rcnry-Ann\",\"1.6\":\"Rcnry-Lee\",` +
		`\"2.1\":\"12 Rcnry Road\",\"2.3\":\"Rcnry-Town\",\"2.5\":\"CB1 2AB\",\"2.6\":\"United Kingdom\",\"3\":\"rcnry.ann@mail.test\"},` +
		`\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2a\"}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", "('rcnrydraft0000000000000000000001','rcnry.ann@mail.test',1,'2026-11-30 09:00:00','192.0.2.10'," +
			"'https://kcnry-forms.test/contact/','" + sub + "')"},
		{"wp_gf_form_meta", "(1,'" + def + "',NULL,'{}','{}')"},
		{"wp_usermeta", "(1,23,'first_name','Rcnry-Ann'),(2,23,'last_name','Rcnry-Lee')"},
		{"wp_users", "(23,'rcnry_ann','$P$Brcnry','rcnry-ann','rcnry.ann@mail.test','','2026-10-15 08:00:00','',0,'Rcnry-Ann Rcnry-Lee')"},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf draft nested")
	mustExit(t, r, 0)
	user := wooRowByID(t, r.stdout, "wp_users", "23")
	first, last, _ := strings.Cut(user[9], " ")
	out := jsonStrings(t, wooRows(t, r.stdout, "wp_gf_draft_submissions")[0][gfDraftSubmission])
	for _, c := range []struct{ at, want string }{
		{"partial_entry/1.3", first},
		{"partial_entry/2.6", "United Kingdom"},
		{"submitted_values/1/1.2", "Mrs."},
		{"submitted_values/1/1.3", first},
		{"submitted_values/1/1.6", last},
		{"submitted_values/2/2.1", "1 Example Street"},
		{"submitted_values/2/2.6", "United Kingdom"},
	} {
		if out[c.at] != c.want {
			t.Errorf("draft %s: %q, want %q", c.at, out[c.at], c.want)
		}
	}
	if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", out["submitted_values/2/2.5"]); why != "" {
		t.Errorf("draft submitted_values/2/2.5: %q: %s", out["submitted_values/2/2.5"], why)
	}
	checkFormCounts(t, "FILE", r.stderr, raw, 0)
}
