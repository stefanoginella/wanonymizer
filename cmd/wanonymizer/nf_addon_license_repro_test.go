package main

import (
	"fmt"
	"strings"
	"testing"
)

// M-008 F-07 repro (M-008 Scope: ninja_forms_settings add-on licenses
// emptied): each add-on license under <product>_license leaves the output,
// by default and with --strict. A license other than the Mailchimp one
// used to stay.
func TestNinjaFormsAddOnLicensesAreEmptied(t *testing.T) {
	q := "\x27"
	bt := "\x60"
	ser := func(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }
	esc := strings.NewReplacer("\\", "\\\\", q, "\\"+q, "\"", "\\\"").Replace
	// A 32-character hex key, the shape of an EDD license key, built
	// from parts; and a marked one.
	hexKey := strings.Repeat("7e3f", 4) + strings.Repeat("c09a", 4)
	mailchimp := ruledCanary + "-nf-mailchimp-license"
	uploads := ruledCanary + "-nf-uploads-license"
	kv := []string{
		"ninja-forms-mail-chimp_license", mailchimp,
		"ninja-forms-stripe_license", hexKey,
		"ninja-forms-uploads_license", uploads,
		"date_format", "m/d/Y",
	}
	var v strings.Builder
	fmt.Fprintf(&v, "a:%d:{", len(kv)/2)
	for _, s := range kv {
		v.WriteString(ser(s))
	}
	v.WriteString("}")
	dump := stopHeader + stopUsersTable + stopUsersRow + optionsTable +
		"INSERT INTO " + bt + "wp_options" + bt + " VALUES (1," + q + "ninja_forms_settings" + q + "," +
		q + esc(v.String()) + q + "," + q + "yes" + q + ");\n"
	for _, mode := range [][]string{nil, {"--strict"}} {
		r, _, _ := anonymizeDump(t, dump, mode...)
		out := string(r.stdout)
		got := wooOptions(t, r.stdout)["ninja_forms_settings"]
		t.Logf("%v: ninja_forms_settings = %s", mode, got)
		if strings.Contains(out, mailchimp) {
			t.Errorf("%v: control failed: the Mailchimp license stays", mode)
		}
		for _, c := range []struct{ key, value string }{
			{"ninja-forms-stripe_license", hexKey},
			{"ninja-forms-uploads_license", uploads},
		} {
			if strings.Contains(out, c.value) {
				t.Errorf("%v: %s keeps its license value in the output", mode, c.key)
			}
		}
	}
}
