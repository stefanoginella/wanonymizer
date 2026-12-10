package pseudo_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// F-23: a postcode of non-ASCII digits is redrawn, or kept and reported (D-09).
func TestPostcodeNonASCIIDigitsRedrawnOrReported(t *testing.T) {
	g := newGenerator(t, "postcode non-ascii", pseudo.Realistic)
	for _, p := range []string{"١٢٣٤٥", "１２３４５", "۱۲۳۴۵۶۷۸۹۰", "1٢3٤5"} {
		a := wcloc.Address{Country: "DE", Postcode: p}
		got, kept := g.Postcode(a, &wcloc.Rules{})
		if got == p && !kept {
			t.Errorf("Postcode(DE, %q) = %q, kept=false: the original stays, not reported", p, got)
		}
	}
}
