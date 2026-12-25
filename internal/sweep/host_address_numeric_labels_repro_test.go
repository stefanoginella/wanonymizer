package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-05 (Q-021 F-03, F-61): the whole address with hyphens of a host
// name is replaced, also when its last number and the next labels read as an
// address with dots. That plain address then gets its replacement, and the
// numbers before it are the first ones of the replacement of the address
// with hyphens. The first two host names are controls without that form.
func TestSweepReplacesAHostNameAddressBeforeNumericLabels(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name numeric labels")
	addr := hostForm(t, gen, "81.2.69.142")
	first := addr[:strings.LastIndexByte(addr, '-')+1]
	for _, c := range []struct{ rest, want string }{
		{".example.net", addr + ".example.net"},
		{".2.69.example.net", addr + ".2.69.example.net"},
		{".2.69.81.example.net", first + plainForm(t, gen, "142.2.69.81") + ".example.net"},
		{".81.2.69.example.net", first + plainForm(t, gen, "142.81.2.69") + ".example.net"},
	} {
		v := "81-2-69-142" + c.rest
		if got, n := s.Value(v, "", 0); got != c.want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", v, got, n, c.want)
		}
	}
}
