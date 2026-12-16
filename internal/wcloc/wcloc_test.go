package wcloc_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// shopRules are tax and zone rows like those of the WooCommerce fixture:
// the location rows come first, as mysqldump writes the tables.
func shopRules() *wcloc.Rules {
	var r wcloc.Rules
	for _, l := range [][3]string{
		{"2", "CB1*", "postcode"}, {"3", "SW1A1AA", "postcode"}, {"4", "90001...90099", "postcode"},
		{"5", "LOS ANGELES", "city"}, {"6", "K1A0A0…K1A0M9", "postcode"}, {"7", "1012*", "postcode"},
		{"7", "AMSTERDAM", "city"}, {"8", "d02x285", "postcode"}, {"9", " 10115...10179 ", "postcode"},
		{"10", "80331*", "postcode"}, {"11", "60601", "postcode"},
	} {
		r.AddTaxRateLocation(l[0], l[1], l[2])
	}
	for _, t := range [][3]string{
		{"2", "GB", ""}, {"3", "GB", ""}, {"4", "US", "CA"}, {"5", "US", "CA"}, {"6", "CA", "ON"},
		{"7", "NL", ""}, {"8", "IE", ""}, {"9", "DE", ""}, {"10", "DE", ""}, {"11", "US", ""},
	} {
		r.AddTaxRate(t[0], t[1], t[2])
	}
	for _, l := range [][3]string{
		{"1", "GB", "country"}, {"1", "CB*", "postcode"}, {"2", "DE", "country"}, {"2", "10115...10179", "postcode"},
		{"3", "CA", "country"}, {"3", "K1A *", "postcode"}, {"5", "US:CA", "state"}, {"6", "NA", "continent"},
	} {
		r.AddZoneLocation(l[0], l[1], l[2])
	}
	return &r
}

// describe returns each rule of s as kind, code, and keep or range.
func describe(s wcloc.RuleSet) []string {
	var out []string
	for _, m := range s.Rules {
		switch m.Kind {
		case wcloc.Exact:
			out = append(out, fmt.Sprintf("exact %s keep %d", m.Code, m.Keep))
		case wcloc.Wildcard:
			out = append(out, fmt.Sprintf("wildcard %s keep %d", m.Code, m.Keep))
		case wcloc.Range:
			out = append(out, fmt.Sprintf("range %s from %s to %s", m.Code, m.Low, m.High))
		}
	}
	return out
}

// M-005.AC-04 (R-009): a postcode matches the exact, PREFIX*, and range
// locations of the rates and zones that fit its address, normalized (any
// case, spaces, and hyphens) and in its country's formatted form; a ZIP+4
// matches a 5-digit range and a 5-digit exact value by its ZIP; letter
// ranges compare letters as 2 digits; each rule says how many leading
// letters and digits it needs.
func TestMatchReadsExactWildcardAndRangeLocations(t *testing.T) {
	r := shopRules()
	for _, c := range []struct {
		a    wcloc.Address
		want []string
	}{
		{wcloc.Address{"GB", "", "CB1 2AB", ""}, []string{"wildcard CB1* keep 3", "wildcard CB* keep 2"}},
		{wcloc.Address{"gb", "", " cb1-2ab", ""}, []string{"wildcard CB1* keep 3", "wildcard CB* keep 2"}},
		{wcloc.Address{"GB", "", "CB2 1TN", ""}, []string{"wildcard CB* keep 2"}},
		{wcloc.Address{"GB", "", "sw1a 1aa", ""}, []string{"exact SW1A1AA keep 7"}},
		{wcloc.Address{"GB", "", "SW1A 1AB", ""}, nil},
		{wcloc.Address{"US", "CA", "90012-3456", ""}, []string{"range 90001...90099 from 90001 to 90099"}},
		{wcloc.Address{"US", "CA", "90100", ""}, nil},
		{wcloc.Address{"US", "IL", "60601-1234", ""}, []string{"exact 60601 keep 5"}},
		{wcloc.Address{"CA", "ON", "K1A 0B1", ""}, []string{"range K1A0A0...K1A0M9 from K1A0A0 to K1A0M9", "wildcard K1A * keep 3"}},
		{wcloc.Address{"CA", "ON", "K1A 0N1", ""}, []string{"wildcard K1A * keep 3"}},
		{wcloc.Address{"NL", "", "1012 AB", ""}, []string{"wildcard 1012* keep 4"}},
		{wcloc.Address{"IE", "D", "D02 X285", ""}, []string{"exact D02X285 keep 7"}},
		{wcloc.Address{"DE", "", "10117", ""}, []string{"range 10115...10179 from 10115 to 10179", "range 10115...10179 from 10115 to 10179"}},
		{wcloc.Address{"DE", "", "10180", ""}, nil},
		{wcloc.Address{"DE", "", "80331", ""}, []string{"wildcard 80331* keep 5"}},
		{wcloc.Address{"GH", "", "GA-183-8164", ""}, nil},
		{wcloc.Address{"GB", "", "", ""}, nil},
	} {
		got := r.Match(c.a)
		if d := describe(got); !slices.Equal(d, c.want) {
			t.Errorf("%+v matches %q, want %q", c.a, d, c.want)
		}
		if got.Empty() != (len(c.want) == 0) {
			t.Errorf("%+v: Empty() is %v with %d rules", c.a, got.Empty(), len(c.want))
		}
	}
}

// M-005.AC-04 (R-009): only the rates whose country and state are the
// address's or empty (any) count, and only the zones with no country, state,
// or continent location or one that is the address's country,
// COUNTRY:STATE, or its continent; a location row added before its rate
// counts by the rate's country and state.
func TestMatchCountsTheRatesAndZonesThatFitTheAddress(t *testing.T) {
	var r wcloc.Rules
	r.AddTaxRateLocation("4", "9000*", "postcode") // before its rate, as mysqldump writes it
	for _, t := range [][4]string{{"1", "US", "CA", "9*"}, {"2", "", "", "90*"}, {"3", "US", "", "900*"}} {
		r.AddTaxRate(t[0], t[1], t[2])
		r.AddTaxRateLocation(t[0], t[3], "postcode")
	}
	r.AddTaxRate("4", "US", "NY")
	for _, z := range [][3]string{
		{"1", "EU", "continent"}, {"2", "US:CA", "state"}, {"4", "DE", "country"}, {"5", "NA", "continent"},
	} {
		r.AddZoneLocation(z[0], z[1], z[2])
	}
	for _, z := range [][2]string{{"1", "1*"}, {"2", "10*"}, {"3", "100*"}, {"4", "1001*"}, {"5", "10011"}} {
		r.AddZoneLocation(z[0], z[1], "postcode")
	}
	for _, c := range []struct {
		a    wcloc.Address
		want []string
	}{
		{wcloc.Address{"US", "CA", "90001", ""}, []string{"9*", "90*", "900*"}},
		{wcloc.Address{"US", "NY", "90001", ""}, []string{"9000*", "90*", "900*"}},
		{wcloc.Address{"DE", "", "90001", ""}, []string{"90*"}},
		{wcloc.Address{"US", "CA", "10011", ""}, []string{"10*", "100*", "10011"}},
		{wcloc.Address{"US", "TX", "10011", ""}, []string{"100*", "10011"}},
		{wcloc.Address{"DE", "", "10011", ""}, []string{"1*", "100*", "1001*"}},
		{wcloc.Address{"TR", "", "10011", ""}, []string{"1*", "100*"}},
	} {
		var got []string
		for _, m := range r.Match(c.a).Rules {
			got = append(got, m.Code)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%+v matches %q, want %q", c.a, got, c.want)
		}
	}
}

// M-005.AC-04, AC-05 (D-09, D-12): two postcodes of one address have the
// same rule set when they match the same location rows, whatever their
// forms; a postcode that leaves a wildcard or an exact value has another.
func TestRuleSetsAreEqualWhenTheSameRowsMatch(t *testing.T) {
	r := shopRules()
	gb := func(p string) wcloc.Address { return wcloc.Address{"GB", "", p, ""} }
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"CB1 2AB", "cb1 9zz", true},
		{"CB1 2AB", "CB2 2AB", false},
		{"SW1A 1AA", "SW1A 1AB", false},
		{"SW1A 1AB", "EC1A 1BB", true},
	} {
		if got := r.Match(gb(c.a)).Equal(r.Match(gb(c.b))); got != c.same {
			t.Errorf("%q and %q: same rule set %v, want %v", c.a, c.b, got, c.same)
		}
	}
}

// M-005.AC-05 (D-11): a city that a tax rate fitting the address names
// (in any case) has a city rule; another city, or the same city in a
// country or state the rate does not fit, has none; NamesCity reads the
// city rows of every rate.
func TestCityRuleNeedsAFittingRateThatNamesTheCity(t *testing.T) {
	r := shopRules()
	for _, c := range []struct {
		a    wcloc.Address
		want bool
	}{
		{wcloc.Address{"US", "CA", "", "Los Angeles"}, true},
		{wcloc.Address{"us", "ca", "", "los angeles"}, true},
		{wcloc.Address{"NL", "", "1012 AB", "Amsterdam"}, true},
		{wcloc.Address{"US", "NY", "", "Los Angeles"}, false},
		{wcloc.Address{"US", "CA", "", "Example City"}, false},
		{wcloc.Address{"US", "CA", "", ""}, false},
	} {
		if got := r.CityRule(c.a); got != c.want {
			t.Errorf("CityRule(%+v) = %v, want %v", c.a, got, c.want)
		}
	}
	if !r.NamesCity("Amsterdam") || r.NamesCity("Example City") {
		t.Errorf("NamesCity: Amsterdam %v, Example City %v; want true, false", r.NamesCity("Amsterdam"), r.NamesCity("Example City"))
	}
}

// M-005.AC-04 (D-10): a postcode passes its country's postcode-validator
// pattern as written, the i flag in any case; AT's pattern, rewritten
// for RE2, still refuses a leading 0; a country without a pattern takes
// any postcode.
func TestValidPostcodeChecksTheCountryPattern(t *testing.T) {
	for _, c := range []struct {
		country, postcode string
		want              bool
	}{
		{"GB", "CB1 2AB", true}, {"GB", "cb1 2ab", true}, {"GB", "CB1 2A", false},
		{"US", "90012-3456", true}, {"US", "90012 3456", false},
		{"CA", "k1a 0b1", true}, {"CA", "D1A 0B1", false},
		{"NL", "1012 AB", true}, {"NL", "1012 ab", false},
		{"IE", "D02 X285", true}, {"IE", "B02 X285", false},
		{"DE", "10117", true}, {"DE", "1011", false},
		{"AT", "1010", true}, {"AT", "0101", false},
		{"gh", "anything", true},
	} {
		if got := wcloc.ValidPostcode(c.country, c.postcode); got != c.want {
			t.Errorf("ValidPostcode(%q, %q) = %v, want %v", c.country, c.postcode, got, c.want)
		}
	}
	if !wcloc.HasPattern("gb") || wcloc.HasPattern("GH") {
		t.Errorf("HasPattern: gb %v, GH %v; want true, false", wcloc.HasPattern("gb"), wcloc.HasPattern("GH"))
	}
}
