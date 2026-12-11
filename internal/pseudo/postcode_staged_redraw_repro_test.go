package pseudo_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// F-42 (D-36 staged redraw): an AU postcode of n leading zeros and "2500"
// sits in a zone range 2000...2999 only through its leading zeros; its
// redraw must stay about linear in n. (Red at ccf9c27: 1.30 s at n=1600.)
// The bound is on the bytes that the redraw allocates, which grow with
// the work done and not with the machine's speed or the race detector:
// a draw copies the postcode a few times, so a quadratic redraw
// allocates about 1 GB at n=1600, a linear one a few MB.
func TestPostcodeLongLeadingZerosRedrawIsBounded(t *testing.T) {
	g := newGenerator(t, "postcode quadratic repro", pseudo.Realistic)
	var shop wcloc.Rules
	shop.AddZoneLocation("1", "AU", "country")
	shop.AddZoneLocation("1", "2000...2999", "postcode")
	run := func(n int) uint64 {
		a := wcloc.Address{Country: "AU", Postcode: strings.Repeat("0", n) + "2500"}
		if shop.Match(a).Empty() {
			t.Fatalf("n=%d: range does not hold the postcode", n)
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		before := m.TotalAlloc
		start := time.Now()
		got, kept := g.Postcode(a, &shop)
		d := time.Since(start)
		runtime.ReadMemStats(&m)
		alloc := m.TotalAlloc - before
		t.Logf("n=%d: %v, %d MB allocated (kept=%v, len=%d)", n, d, alloc>>20, kept, len(got))
		return alloc
	}
	run(400)
	run(800)
	if alloc := run(1600); alloc > 64<<20 {
		t.Fatalf("redraw of a 1604-character postcode allocated %d MB, want under 64 MB", alloc>>20)
	}
}
