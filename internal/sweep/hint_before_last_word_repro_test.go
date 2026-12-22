package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-66: a name whose hint word is not its last word still gets the
// hint (D-32), so a secret or an address part is emptied and a digit-only
// phone is replaced. Such a name used to get no hint, and its value stayed.
func TestHintWordBeforeTheLastWordStillGivesAHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f66")
	cases := []struct{ name, value, want string }{
		{"secret_key", "RcnryProbeSecretValue0000000000000000000", "empty"},
		{"secretKey", "RcnryProbeSecretValue0000000000000000001", "empty"},
		{"recaptcha-secret-key", "6LdRcnryProbeRecaptchaSecret000000000002", "empty"},
		{"recaptcha_secret_key", "6LdRcnryProbeRecaptchaSecret000000000003", "empty"},
		{"password_confirm", "rcnry-probe-pass-4", "empty"},
		{"address_line_1", "Via Rcnry 12", "empty"},
		{"street_name", "Via Rcnry", "empty"},
		{"phone_mobile", "3471234567", "changed"},
		{"client_secret", "RcnryProbeControlSecret00000000000000009", "empty"},
	}
	for _, c := range cases {
		got, cnt := s.Value(c.value, c.name, 0)
		t.Logf("%s: %q -> %q %+v", c.name, c.value, got, cnt)
		if c.want == "empty" && got != "" || got == c.value {
			t.Errorf("%s = %q gives %q, want %s", c.name, c.value, got, c.want)
		}
	}
}
