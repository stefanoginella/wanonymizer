package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Q-019.AC-01 (supersedes M-004.AC-04), M-004 F-77: plugin settings
// whose name ends with a hint word (or holds one before a last word
// that is no setting word) keep their values. M-004 F-79, F-80: a
// secret or an address hint outranks a lead word, so the choice of a
// WooCommerce setting is emptied, while a flag there stays (Q-019
// D-02).
func TestPluginFlagsUnderHintWordsKeepTheirValues(t *testing.T) {
	cases := []struct {
		plugin, name, value string
		kept                bool
	}{
		{"FluentSMTP", "force_from_email", "yes", true},
		{"Post SMTP", "prevent_sender_email_override", "on", true},
		{"WooCommerce", "woocommerce_registration_generate_password", "yes", true},
		{"WooCommerce", "woocommerce_default_customer_address", "geolocation", false},
		{"WPForms", "validation-email", "Please enter a valid email address.", true},
	}
	s, _ := newSweeper(t, pseudo.Realistic, "plugin flags")
	for _, c := range cases {
		got, cnt := s.Value(c.value, c.name, 0)
		if c.kept && got != c.value {
			t.Errorf("%s %s = %q gave %q, %+v; want it kept", c.plugin, c.name, c.value, got, cnt)
		}
		if !c.kept && got != "" {
			t.Errorf("%s %s = %q gave %q, %+v; want it emptied", c.plugin, c.name, c.value, got, cnt)
		}
	}
}
