package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-79, F-80: a lead word before the first hint, or an ending
// override, force, or only, marks a setting only for the email, phone,
// IP, and name kinds; a name that holds a secret or an address hint keeps
// it (AC-04, D-31), as an outer name of a path does.
func TestReproF79F80SecretAndAddressHintsOutrankLeadWordsAndEndings(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f79 f80")
	for _, c := range []struct {
		path  []string
		value string
	}{
		{[]string{"hide_my_site_password"}, "Hunter2Plain"},
		{[]string{"default_password"}, "Kcnry-pass-9"},
		{[]string{"use_smtp_password"}, "Kcnry-pass-10"},
		{[]string{"default_api_key"}, "Kcnry-key-9"},
		{[]string{"validation_token"}, "Kcnry-token-9"},
		{[]string{"default_address"}, "Via Roma 1"},
		{[]string{"api_key_override"}, "Kcnry-key-10"},
		{[]string{"smtp_password_override"}, "Kcnry-pass-11"},
		{[]string{"secret_key_only"}, "Kcnry-secret-9"},
		{[]string{"license_key_force"}, "Kcnry-key-11"},
		{[]string{"default_api_keys", "live"}, "Kcnry-key-12"},
	} {
		got, cnt := s.Sweep(c.value, sweep.Field{Path: c.path})
		if got != "" {
			t.Errorf("%v = %q gave %q, %+v; want it emptied", c.path, c.value, got, cnt)
		}
	}
	// The email, phone, IP, and name kinds keep the lead words (D-35).
	for _, c := range []struct{ name, value string }{
		{"force_from_email", "yes"},
		{"prevent_sender_email_override", "on"},
		{"validation-email", "Please enter a valid email address."},
	} {
		if got, cnt := s.Value(c.value, c.name, 0); got != c.value {
			t.Errorf("%s = %q gave %q, %+v; want it kept", c.name, c.value, got, cnt)
		}
	}
}
