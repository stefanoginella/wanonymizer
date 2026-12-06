package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// F-16: an email in a phone-hinted field must not stay (AC-02: in every
// swept value an email at a non-D-10 domain holds its replacement).
func TestReproPhoneHintedFieldReplacesAnEmail(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f16")
	for _, v := range []string{"jo@acmeprobe.io", "+39 347 123 4567 / jo@acmeprobe.io"} {
		got, c := s.Value(v, "phone", 0)
		t.Logf("%q -> %q %+v", v, got, c)
		if strings.Contains(got, "jo@acmeprobe.io") {
			t.Errorf("phone = %q: %q keeps the email", v, got)
		}
	}
}
