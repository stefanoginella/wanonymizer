package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-75: the names of real plugin settings that hold a hint word,
// such as an endpoint or a from_name, take no hint, so their values stay.
// They used to take one, as their last word was not on the list of setting
// words.
func TestSettingNamesKeepTheirValues(t *testing.T) {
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
