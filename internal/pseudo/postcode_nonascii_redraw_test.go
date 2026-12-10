package pseudo_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// D-40 (F-45): a postcode of non-ASCII digits is redrawn, never kept.
// Green at ccf9c27; red on a mutant of internal/pseudo/digits.go that drops
// non-ASCII digits. Replaces the weaker check of postcode_nonascii_repro_test.go.
func TestPostcodeNonASCIIDigitsRedrawn(t *testing.T) {
	g := newGenerator(t, "postcode non-ascii", pseudo.Realistic)
	for _, p := range []string{"١٢٣٤٥", "１２３４５", "۱۲۳۴۵۶۷۸۹۰"} {
		got, kept := g.Postcode(wcloc.Address{Country: "DE", Postcode: p}, &wcloc.Rules{})
		if got == p || kept {
			t.Errorf("Postcode(DE, %q) = %q, kept=%v: want a redraw", p, got, kept)
		}
	}
}
