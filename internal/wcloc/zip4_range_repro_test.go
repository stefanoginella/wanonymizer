package wcloc_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// F-41 (M-005.AC-04, R-009): WooCommerce 11.3.1 compares a US, PR, or MN
// ZIP+4 by its 5-digit ZIP only against a range of digits whose high end
// is below 100000; a range of 9-digit ZIP+4 codes compares the whole
// postcode, and a range with letters the numeric form of the whole
// postcode.
func TestZIPPlus4ComparesByItsZIPOnlyAgainstAFiveDigitRange(t *testing.T) {
	for _, c := range []struct {
		code, postcode string
		match          bool
	}{
		{"902100000...902109999", "90210-1234", true},
		{"902100000...902109999", "90211-1234", false},
		{"90200...90299", "90210-1234", true},
		{"90200...99999", "90210-1234", true},
		{"90200...100000", "90210-1234", false},
		{"A0000...90210", "90210-1234", false},
	} {
		var r wcloc.Rules
		r.AddZoneLocation("1", "US", "country")
		r.AddZoneLocation("1", c.code, "postcode")
		a := wcloc.Address{Country: "US", Postcode: c.postcode}
		if got := !r.Match(a).Empty(); got != c.match {
			t.Errorf("range %s, postcode %s: match %v, want %v", c.code, c.postcode, got, c.match)
		}
	}
}
