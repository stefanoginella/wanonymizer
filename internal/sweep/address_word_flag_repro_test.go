package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-86: the word address in email_address and ip_address names
// makes no address hint of them (the email or IP kind wins), so lead
// words and the endings override, force, only still mark them as settings
// (D-37): their flag values are kept.
func TestReproF86AddressWordKeepsLeadWordsForEmailAndIP(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f86")
	for _, c := range []struct{ name, value string }{
		{"hide_email_address", "yes"},
		{"use_email_address", "on"},
		{"email_address_override", "on"},
		{"disable_ip_address_logging", "1"},
		{"show_ip_address", "yes"},
		{"require_email_address", "1"},
		{"force_from_email_address", "yes"},
	} {
		if got, cnt := s.Value(c.value, c.name, 0); got != c.value {
			t.Errorf("%s = %q gave %q, %+v; want it kept", c.name, c.value, got, cnt)
		}
	}
}
