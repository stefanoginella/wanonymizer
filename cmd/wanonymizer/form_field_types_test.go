package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-32 (D-08) and F-30 (D-10): field types of the plugins that the
// packs map like their kin. A Gravity Forms Stripe card field
// (stripe_creditcard, Stripe add-on 5.7.0) stores the masked number (.1)
// and the brand (.4) as a card field does: the masked number is emptied,
// the brand kept (from a FILE; on stdin the entry comes before its form).
// A WPForms consent (gdpr-checkbox) is kept and swept as a choice.
// Neither counts as a value with no known type.
func TestFormsRuleTheStripeCardAndTheConsentByTheirKin(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry", "(1,1,NULL," + d + ",NULL,0,0,'','https://kcnry-forms.test/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL)"},
		{"wp_gf_entry_meta", "(1,1,1,'7.1','XXXXXXXXXXXX4242',''),(2,1,1,'7.4','Visa','')"},
		{"wp_gf_form_meta", `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[{\"type\":\"stripe_creditcard\",\"id\":7}]}',NULL,'{}','{}')`},
		{"wp_wpforms_entries", "(1,100,12,0,'','',1,0,'" +
			`{\"5\":{\"name\":\"Consent\",\"value\":\"Kcnry I agree\",\"id\":5,\"type\":\"gdpr-checkbox\"}}` +
			"',''," + d + "," + d + ",'192.0.2.1','UA','uuid',0)"},
	})
	for _, in := range []string{testutil.FileInput, testutil.StdinInput} {
		r, raw := wooRun(t, dump, testutil.Realistic, in, "forms kin types "+in)
		mustExit(t, r, 0)
		if gf := gfMeta(t, r.stdout, "wp_gf_entry_meta")["1"]; in == testutil.FileInput {
			// On stdin the entry comes before its form: filler (D-06).
			if gf["7.1"] != "" {
				t.Errorf("%s: gf stripe_creditcard 7.1 (masked number): %q, want it emptied", in, gf["7.1"])
			}
			if gf["7.4"] != "Visa" {
				t.Errorf("%s: gf stripe_creditcard 7.4 (brand): %q, want it kept", in, gf["7.4"])
			}
		}
		wp := jsonStrings(t, wooRowByID(t, r.stdout, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
		if wp["5/value"] != "Kcnry I agree" {
			t.Errorf("%s: wpforms gdpr-checkbox value: %q, want it kept", in, wp["5/value"])
		}
		before := 0
		if in == testutil.StdinInput {
			before = 2 // the Gravity Forms entry comes before its form
		}
		checkFormCounts(t, in, r.stderr, raw, before, 0)
	}
}

// M-008 F-43 (D-04): a modern WPForms file upload keeps each file's
// object in value_raw, whose name is the uploader's original file name:
// it gets a new file name, the one the same file name gets elsewhere.
func TestWPFormsFileObjectsGiveTheirOriginalNameANewName(t *testing.T) {
	const d = "'2026-12-01 10:00:00'"
	const orig = "Rcnry-Ann-Lee-passport.pdf"
	fields := `{\"6\":{\"name\":\"CV\",\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/` + orig + `\",` +
		`\"value_raw\":[{\"name\":\"` + orig + `\",\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/` + orig + `\",` +
		`\"file_original\":\"` + orig + `\",\"ext\":\"pdf\"}],\"id\":6,\"type\":\"file-upload\"}}`
	dump := formsDumpOf(t, [][2]string{{"wp_wpforms_entries",
		"(1,100,12,0,'','',1,0,'" + fields + "',''," + d + "," + d + ",'192.0.2.1','UA','uuid',0)"}})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "wpforms value_raw name")
	mustExit(t, r, 0)
	if strings.Contains(string(r.stdout), "Rcnry-Ann") {
		t.Errorf("the output keeps the original file name %q", orig)
	}
	wp := jsonStrings(t, wooRowByID(t, r.stdout, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	if why := testutil.FileRedrawError(orig, wp["6/value_raw/0/name"]); why != "" {
		t.Errorf("value_raw/0/name: %q is not a file drawn again from %q: %s", wp["6/value_raw/0/name"], orig, why)
	}
	if a, b := testutil.FileName(wp["6/value_raw/0/name"]), testutil.FileName(wp["6/value_raw/0/file_original"]); a != b {
		t.Errorf("value_raw/0 name and file_original hold one original file name, but the new names %q and %q differ", a, b)
	}
}
