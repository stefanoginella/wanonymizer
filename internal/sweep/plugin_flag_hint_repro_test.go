package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// F-77: plugin settings whose name ends with a hint word (or holds one
// before a last word that is no setting word) keep their values.
func TestPluginFlagsUnderHintWordsKeepTheirValues(t *testing.T) {
	cases := []struct{ plugin, name, value string }{
		{"FluentSMTP", "force_from_email", "yes"},
		{"Post SMTP", "prevent_sender_email_override", "on"},
		{"WooCommerce", "woocommerce_registration_generate_password", "yes"},
		{"WooCommerce", "woocommerce_default_customer_address", "geolocation"},
		{"WPForms", "validation-email", "Please enter a valid email address."},
	}
	s, _ := newSweeper(t, pseudo.Realistic, "plugin flags")
	for _, c := range cases {
		if got, cnt := s.Value(c.value, c.name, 0); got != c.value {
			t.Errorf("%s %s = %q gave %q, %+v; want it kept", c.plugin, c.name, c.value, got, cnt)
		}
	}
}
