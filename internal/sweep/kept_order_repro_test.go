package sweep_test

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-010.AC-05: a UNIQUE column counts a kept pool address as taken,
// whatever the row order: an original that comes first and draws the
// address must not leave a later row holding it too.
func TestReproKeptAddressAfterTheOriginalThatDrewIt(t *testing.T) {
	const seed = "m010 taken pool address"
	for _, orig := range []string{"93.184.216.34", "151.101.1.69", "8.8.4.4"} {
		probe, _ := newSweeper(t, pseudo.Realistic, seed)
		taken, _ := probe.Sweep(orig, uniqueEntry())

		s, _ := newSweeper(t, pseudo.Realistic, seed)
		row1, _ := s.Sweep(orig, uniqueEntry())
		row2, _ := s.Sweep(taken, uniqueEntry())
		if row1 == row2 {
			t.Errorf("rows %q then %q in one UNIQUE column came out %q and %q: duplicate key", orig, taken, row1, row2)
		}
	}
}

// M-010 D-21: the kept address that an earlier replacement holds is
// drawn again inside the pool and counted, under an IP hint and inside
// a longer value too, and a kept address that no original holds stays.
func TestReproKeptAddressHeldByAnEarlierReplacementIsDrawnAgain(t *testing.T) {
	const seed = "m010 taken pool address"
	pool := netip.MustParsePrefix("240.0.0.0/4")
	for _, f := range []sweep.Field{
		uniqueEntry(),
		{Path: []string{"ip"}, Limit: 45, Unique: true},
		{Path: []string{"remote_addr"}, Limit: 45, Unique: true},
	} {
		for _, orig := range []string{"93.184.216.34", "151.101.1.69", "8.8.4.4"} {
			probe, _ := newSweeper(t, pseudo.Realistic, seed)
			taken, _ := probe.Sweep(orig, f)

			s, _ := newSweeper(t, pseudo.Realistic, seed)
			if got, c := s.Sweep("192.0.2.7", f); got != "192.0.2.7" || c != (sweep.Counts{}) {
				t.Errorf("Sweep(192.0.2.7 at %v) = %q, %+v; want it kept", f.Path, got, c)
			}
			row1, _ := s.Sweep(orig, f)
			row2, c := s.Sweep(taken, f)
			a, err := netip.ParseAddr(row2)
			if row2 == row1 || err != nil || !pool.Contains(a) || c == (sweep.Counts{}) {
				t.Errorf("at %v, rows %q then %q came out %q and %q, %+v; want a counted redraw in 240.0.0.0/4", f.Path, orig, taken, row1, row2, c)
			}
			if f.Path[0] != "entry" {
				continue
			}
			text := "seen from " + taken + " today"
			got, c := s.Sweep(text, f)
			mid, ok := strings.CutPrefix(got, "seen from ")
			mid, ok2 := strings.CutSuffix(mid, " today")
			a, err = netip.ParseAddr(mid)
			if !ok || !ok2 || err != nil || !pool.Contains(a) || mid == row1 || c != (sweep.Counts{IP: 1}) {
				t.Errorf("Sweep(%q) after %q = %q, %+v; want %s drawn again, 1 IP", text, orig, got, c, taken)
			}
		}
	}
}
