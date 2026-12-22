package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-122: keys outside settings.notifications in a WPForms form
// JSON: PayPal Standard receiver email, Form Locker password (add-ons),
// and the legacy notification_email of forms before 1.4.3 (core).
func TestWPFormsKeysOutsideNotificationsAreReplaced(t *testing.T) {
	for _, strict := range []bool{false, true} {
		in := readTestdata(t, formsFixture+".sql")
		old := []byte("\\\"settings\\\":{\\\"form_title\\\":\\\"Kcnry contact\\\",")
		add := []byte("\\\"payments\\\":{\\\"paypal_standard\\\":{\\\"enable\\\":\\\"1\\\",\\\"email\\\":\\\"rcnry.ppstd@mail.test\\\"}},\\\"settings\\\":{\\\"form_locker_password\\\":\\\"rcnry-locker-pw\\\",\\\"notification_email\\\":\\\"rcnry.legacy@mail.test\\\",\\\"notification_fromname\\\":\\\"Rcnry Legacyname\\\",\\\"form_title\\\":\\\"Kcnry contact\\\",")
		if !bytes.Contains(in, old) {
			t.Fatal("fixture: no WPForms settings to extend")
		}
		in = bytes.Replace(in, old, add, 1)
		var extra []string
		if strict {
			extra = []string{"--strict"}
		}
		r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "f122", extra...)
		mustExit(t, r, 0)
		got := jsonStrings(t, wooRowByID(t, r.stdout, "wp_posts", "100")[postContent])
		orig := map[string]string{ //nolint:gosec // G101: synthetic canaries, not credentials
			"payments/paypal_standard/email": "rcnry.ppstd@mail.test",
			"settings/form_locker_password":  "rcnry-locker-pw",
			"settings/notification_email":    "rcnry.legacy@mail.test",
			"settings/notification_fromname": "Rcnry Legacyname",
		}
		for p, o := range orig {
			if got[p] == o {
				t.Errorf("strict=%v: wpforms form post 100 %s kept byte for byte: %q", strict, p, o)
			} else {
				t.Logf("strict=%v: %s -> %q", strict, p, got[p])
			}
		}
	}
}
