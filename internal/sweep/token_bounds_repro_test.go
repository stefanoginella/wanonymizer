package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// F-72: a token rule's secret is its capture group, not the URL or
// address around it (D-08: the token is cut out, every other byte stays).
func TestSweepCutsOnlyTheSecretOfAURLOrAddressRule(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "tokens")
	cred := "deadbeef" + ":" + "cafebabe"
	tok := "abcdefghij" + "klmnop"
	for _, c := range []struct{ in, want string }{
		{"source https://" + cred + "@gems.contribsys.com/ done", "source https://@gems.contribsys.com/ done"},
		{"mail incoming+grp-proj-42-" + tok + "-issue@gitlab.example.com ok", "mail incoming+grp-proj-42--issue@gitlab.example.com ok"},
	} {
		if got, n := s.Value(c.in, "", 0); got != c.want || n != (sweep.Counts{Token: 1}) {
			t.Errorf("in %q: got %q, %+v; want %q, 1 token", c.in, got, n, c.want)
		}
	}
}
