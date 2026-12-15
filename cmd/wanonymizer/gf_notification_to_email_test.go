package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-01, AC-03 (security review of T-04): Gravity Forms 3.2.3.1
// saves every field of its notification settings into the stored
// notification (notification.php:589 through
// GFFormSettings::save_changed_form_settings_fields, form_settings.php:1784),
// so beside to it keeps toEmail, the literal recipient, and toField, the
// recipient field's ID. toEmail gets the run's email replacement, the one
// that to gets, its merge tag kept; toField and every other byte stay.
func TestGravityFormsNotificationToEmailGetsTheEmailRule(t *testing.T) {
	const n = `{\"5a1\":{\"id\":\"5a1\",\"to\":\"rcnry.gfto@mail.test, {admin_email}\",\"toType\":\"email\",` +
		`\"toEmail\":\"rcnry.gfto@mail.test, {admin_email}\",\"toField\":\"3\",\"subject\":\"Kcnry\"}}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[]}',NULL,'{}','` + n + `')`},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf toEmail")
	mustExit(t, r, 0)
	in, out := wooRowByID(t, dump, "wp_gf_form_meta", "1")[4], wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")[4]
	checkSetting(t, "gf_form_meta 1 notifications", in, out, true, map[string]settingCheck{
		"5a1/to": emailIn("", ", {admin_email}"), "5a1/toEmail": emailIn("", ", {admin_email}"),
	})
	got := jsonStrings(t, out)
	if got["5a1/to"] != got["5a1/toEmail"] {
		t.Errorf("toEmail %q and to %q hold one address, want one replacement", got["5a1/toEmail"], got["5a1/to"])
	}
}
