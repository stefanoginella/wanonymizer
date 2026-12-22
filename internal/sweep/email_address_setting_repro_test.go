package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-71: an email setting whose name ends with "address"
// (WooCommerce's woocommerce_email_from_address) must get the email
// replacement, as email_address and admin_email do, not be emptied as an
// address part.
func TestReproF71EmailSettingEndingInAddressGetsAnEmail(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f71")
	for _, name := range []string{"woocommerce_email_from_address", "email_to_address", "email_reply_to_address", "email_address", "admin_email"} {
		got, c := s.Value("orders@acmeprobe.io", name, 0)
		t.Logf("%s: %q %+v", name, got, c)
		if got == "" {
			t.Errorf("%s emptied, want the email replacement", name)
		}
	}
}
