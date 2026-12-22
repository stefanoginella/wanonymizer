package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-75: setting names whose last word is not a setting word take a
// hint.
func TestReproF75SettingNamesKeepTheirValues(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f75")
	for _, c := range []struct{ name, value string }{
		{"woocommerce_myaccount_lost_password_endpoint", "lost-password"},
		{"woocommerce_myaccount_edit_address_endpoint", "edit-address"},
		{"woocommerce_email_from_name", "Acme Probe Shop"},
		{"limit_login_trusted_ip_origins", "REMOTE_ADDR"},
	} {
		got, cnt := s.Value(c.value, c.name, 0)
		t.Logf("%s: %q -> %q %+v", c.name, c.value, got, cnt)
		if got != c.value {
			t.Errorf("%s: %q became %q, want the setting kept", c.name, c.value, got)
		}
	}
}
