package pseudo_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// F-02 reproduction (M-005 D-09, D-12, D-36, AC-04, AC-05): a postcode
// that no postcode rule matches is drawn again and never kept, also when
// its country pattern needs literal letters or a narrow fixed prefix.
// Each country runs 50 valid postcodes, once with nil rules (a site with
// no location rows, D-02) and once in a shop whose tax rate and zone
// name only the country.
func TestPostcodeWithNoRuleIsDrawnAgainInEveryCountry(t *testing.T) {
	g := newGenerator(t, "postcode fixed prefix repro", pseudo.Realistic)
	cases := []struct {
		country, format string
		n               int
	}{
		{"LV", "LV-10%02d", 50},
		{"SE", "SE-123 %02d", 50},
		{"FI", "AX-221%02d", 50},
		{"GB", "BFPO 12%02d", 50},
		{"IE", "D6W 12%02d", 50},
		{"JE", "JE%02d 3AB", 50},
		{"GG", "GY%02d 3AB", 50},
		{"IM", "IM%02d 3AB", 50},
		{"MC", "980%02d", 50},
		{"PR", "009%02d", 50},
		{"RE", "974%02d", 50},
		{"DE", "101%02d", 50},    // control: digits only
		{"GB", "SW%02d 1AA", 50}, // control: no literal letter
	}
	for _, c := range cases {
		var shop wcloc.Rules
		shop.AddTaxRate("1", c.country, "")
		shop.AddZoneLocation("1", c.country, "country")
		for _, rules := range []*wcloc.Rules{nil, &shop} {
			kept := 0
			var sample string
			for i := range c.n {
				p := c.format
				if c.n > 1 {
					p = fmt.Sprintf(c.format, i)
				}
				if !wcloc.ValidPostcode(c.country, p) {
					t.Fatalf("%s %q: not a valid postcode of its country", c.country, p)
				}
				a := wcloc.Address{Country: c.country, Postcode: p}
				if rules != nil && !rules.Match(a).Empty() {
					t.Fatalf("%s %q: a postcode rule matches it", c.country, p)
				}
				got, isKept := g.Postcode(a, rules)
				if isKept || got == p {
					kept++
					sample = p
				}
			}
			if kept > 0 {
				t.Errorf("%s (nil rules %v): %d of %d postcodes kept (e.g. %q), want 0: no postcode rule matches them (D-09)", c.country, rules == nil, kept, c.n, sample)
			}
		}
	}
}

// F-02 (D-36): a postcode whose country pattern allows no other value of
// its shape stays and is counted as kept; a DK, CZ, or SK postcode stored
// with its country prefix keeps the prefix, and the rest passes the
// country's pattern, as WooCommerce's check reads it (R-009).
func TestPostcodeOfOneValueStaysAndAPrefixStays(t *testing.T) {
	g := newGenerator(t, "postcode fixed prefix repro", pseudo.Realistic)
	for _, c := range []struct{ country, postcode string }{{"SH", "STHL 1ZZ"}, {"GB", "GIR 0AA"}} {
		got, kept := g.Postcode(wcloc.Address{Country: c.country, Postcode: c.postcode}, nil)
		if got != c.postcode || !kept {
			t.Errorf("Postcode(%s, %q) = %q, kept %v; want it kept and counted", c.country, c.postcode, got, kept)
		}
	}
	for _, c := range []struct{ country, format string }{{"DK", "DK-10%02d"}, {"CZ", "CZ-110 %02d"}, {"SK", "SK-811 %02d"}} {
		for i := range 50 {
			p := fmt.Sprintf(c.format, i)
			got, kept := g.Postcode(wcloc.Address{Country: c.country, Postcode: p}, nil)
			rest, ok := strings.CutPrefix(got, c.country+"-")
			if kept || !ok || got == p || !wcloc.ValidPostcode(c.country, rest) {
				t.Errorf("Postcode(%s, %q) = %q, kept %v; want the %s- prefix and a valid rest drawn again", c.country, p, got, kept, c.country)
			}
		}
	}
}
