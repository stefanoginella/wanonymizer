package pseudo_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// F-43: the Match memo of wcloc.Rules keeps the whole postcode of each
// draw, so one long postcode inside a range rule leaves memory resident
// that grows with its length. (Red at ccf9c27: 97 MB for n=6400, in
// ~23 s because of F-42; after F-42's bound of the draws, still 16 MB
// for n=16384.) The retained heap is the heap after the call minus
// before, with the Rules kept alive.
func TestPostcodeMemoGrowsWithPostcodeLength(t *testing.T) {
	g := newGenerator(t, "postcode memo length repro", pseudo.Realistic)
	for _, n := range []int{2048, 6400, 16384} {
		var shop wcloc.Rules
		shop.AddZoneLocation("1", "DE", "country")
		shop.AddZoneLocation("1", "10000...19999", "postcode")
		p := strings.Repeat("0", n-5) + "12345"
		a := wcloc.Address{Country: "DE", Postcode: p}
		if shop.Match(a).Empty() {
			t.Fatalf("n=%d: the range does not hold the postcode", n)
		}
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		before := m.HeapAlloc
		g.Postcode(a, &shop)
		runtime.GC()
		runtime.ReadMemStats(&m)
		after := m.HeapAlloc
		runtime.KeepAlive(&shop)
		if after > before && after-before > 8<<20 {
			retained := after - before
			t.Errorf("n=%d: %d MB stay resident after one postcode of %d bytes, want memory independent of one field's length", n, retained>>20, n)
		}
	}
}
