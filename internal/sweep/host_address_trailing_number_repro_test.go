package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-05 (Q-021 F-18, D-06): the public address of a host name is
// replaced when a dot and a number, or a label with another letter, follow
// it, in UTF-8 and in the bytes of a latin1 dump.
func TestSweepFindsTheAddressOfAHostNameBeforeADotAndANumber(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name number")
	new4 := hostForm(t, gen, "81.2.69.142")
	for _, c := range []struct{ before, after string }{
		{"host-", ".example.net."},
		{"seen host-", ".example.net.2 times"},
		{"host-", ".example.net.51234"},
		{"", ".example.net.2026-11-30"},
		{"", ".example.net.1764547200"},
		{"", ".bücher.example.de"},
		{"", ".b\xfccher.example.de"},
		{"", ".пример.рф"},
		{"", ".example.net_access.log"},
		{"host-", ".my_isp.example.net"},
	} {
		v, want := c.before+"81-2-69-142"+c.after, c.before+new4+c.after
		if got, n := s.Value(v, "", 0); got != want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", v, got, n, want)
		}
	}
}
