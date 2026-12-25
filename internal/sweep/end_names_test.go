package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-01 (D-01, D-04), edges: a two-factor name counts in capitals,
// before an index, and beside or under a hint of another kind; a flag
// stays there, but not where an older secret hint covers it too.
func TestSweepReadsATwoFactorNameAtTheEndOfAName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "two-factor names")
	for _, c := range []struct {
		path        []string
		value, want string
	}{
		{[]string{"MO2F_2FA_QR"}, "Scnry-77", ""},
		{[]string{"backup_code_1"}, "Scnry-77", ""},
		{[]string{"use_email_backup_codes"}, "Scnry-77", ""},
		{[]string{"backup_codes", "phone"}, "Scnry-77", ""},
		{[]string{"acme_phone_book", "backup_codes"}, "1", "1"},
		{[]string{"acme_secret", "backup_codes"}, "1", ""},
		{[]string{"backup_codes", "acme_secret"}, "1", ""},
	} {
		want := sweep.Counts{}
		if c.want != c.value {
			want.NameHint = 1
		}
		if got, n := s.Sweep(c.value, sweep.Field{Path: c.path}); got != c.want || n != want {
			t.Errorf("%q = %q: %q, %+v; want %q, %+v", c.path, c.value, got, n, c.want, want)
		}
	}
}
