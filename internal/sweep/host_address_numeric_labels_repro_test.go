package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-05 (Q-021 F-03): the whole address with hyphens of a host name is replaced,
// also when its last number and the next labels read as an address with
// dots. The first two host names are controls without that form.
func TestSweepReplacesAHostNameAddressBeforeNumericLabels(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name numeric labels")
	addr := hostForm(t, gen, "81.2.69.142")
	for _, rest := range []string{".example.net", ".2.69.example.net", ".2.69.81.example.net", ".81.2.69.example.net"} {
		v := "81-2-69-142" + rest
		got, n := s.Value(v, "", 0)
		if want := addr + rest; got != want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", v, got, n, want)
		}
	}
}
