package main

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// The reference matcher of the AC-04 tests: WooCommerce 11.3.1's matching
// of an address to its tax rates and its shipping zone, written here from
// the words of R-009 (no WooCommerce code is copied, and none of
// internal/wcloc is used, so that it checks that package).

// wooTaxRate is a row of woocommerce_tax_rates with its location rows.
type wooTaxRate struct {
	id, priority      int
	country, state    string
	class             string
	postcodes, cities []string
}

// wooZone is a shipping zone with its location rows.
type wooZone struct {
	id, order int
	locs      [][2]string // location code, location type
}

type wooRules struct {
	rates []wooTaxRate
	zones []wooZone
}

// wooRulesOf reads the tax rates and shipping zones of dump.
func wooRulesOf(t *testing.T, dump []byte) wooRules {
	t.Helper()
	atoi := func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("not a number: %q", s)
		}
		return n
	}
	var r wooRules
	byID := map[string]int{}
	for _, row := range wooRows(t, dump, "wp_woocommerce_tax_rates") {
		byID[row[0]] = len(r.rates)
		r.rates = append(r.rates, wooTaxRate{id: atoi(row[0]), country: row[1], state: row[2], priority: atoi(row[5]),
			class: row[9]})
	}
	for _, row := range wooRows(t, dump, "wp_woocommerce_tax_rate_locations") {
		i, ok := byID[row[2]]
		if !ok {
			continue
		}
		switch row[3] {
		case "postcode":
			r.rates[i].postcodes = append(r.rates[i].postcodes, row[1])
		case "city":
			r.rates[i].cities = append(r.rates[i].cities, row[1])
		}
	}
	zoneAt := map[string]int{}
	for _, row := range wooRows(t, dump, "wp_woocommerce_shipping_zones") {
		zoneAt[row[0]] = len(r.zones)
		r.zones = append(r.zones, wooZone{id: atoi(row[0]), order: atoi(row[2])})
	}
	for _, row := range wooRows(t, dump, "wp_woocommerce_shipping_zone_locations") {
		if i, ok := zoneAt[row[1]]; ok {
			r.zones[i].locs = append(r.zones[i].locs, [2]string{row[2], row[3]})
		}
	}
	return r
}

// normalizePostcode is wc_normalize_postcode: upper case, with every
// space and - removed (R-009).
func normalizePostcode(p string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return r
	}, p))
}

// formatPostcode is wc_format_postcode for the countries of the fixture
// and the property test (R-009): the normalized postcode, with a space
// before the last 3 (CA, GB), after the 3rd (IE), after the 4th (NL), a -
// after the 5th of a longer one (US).
func formatPostcode(p, cc string) string {
	n := normalizePostcode(p)
	switch cc {
	case "CA", "GB":
		if len(n) > 3 {
			n = n[:len(n)-3] + " " + n[len(n)-3:]
		}
	case "IE":
		if len(n) > 3 {
			n = n[:3] + " " + n[3:]
		}
	case "NL":
		if len(n) > 4 {
			n = n[:4] + " " + n[4:]
		}
	case "US", "PR", "MN":
		if len(n) > 5 {
			n = n[:5] + "-" + n[5:]
		}
	}
	return strings.TrimSpace(n)
}

// zipPlus4 returns the 5-digit ZIP of a US, PR, or MN ZIP+4, or "".
func zipPlus4(norm, cc string) string {
	if (cc == "US" || cc == "PR" || cc == "MN") && len(norm) == 9 && digitsOnly(norm) {
		return norm[:5]
	}
	return ""
}

func digitsOnly(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

// postcodeCandidates are the strings a stored exact or wildcard postcode
// is compared with: the normalized and the formatted postcode, the
// formatted one with *, each prefix of the formatted one with *, and the
// 5-digit ZIP of a ZIP+4 (R-009).
func postcodeCandidates(norm, cc string) []string {
	f := formatPostcode(norm, cc)
	out := []string{norm, f, f + "*"}
	for i := len(f) - 1; i >= 0; i-- {
		out = append(out, f[:i]+"*")
	}
	if z := zipPlus4(norm, cc); z != "" {
		out = append(out, z)
	}
	return out
}

// numericPostcode is wc_make_numeric_postcode: each digit and each letter
// (A=01 ... Z=26) as two digits, any other byte as 00.
func numericPostcode(p string) string {
	var b strings.Builder
	for _, c := range normalizePostcode(p) {
		switch {
		case c >= '0' && c <= '9':
			b.WriteString("0" + string(c))
		case c >= 'A' && c <= 'Z':
			b.WriteString(strconv.Itoa(int(c-'A'+1)/10) + strconv.Itoa(int(c-'A'+1)%10))
		default:
			b.WriteString("00")
		}
	}
	return b.String()
}

// numCompare compares two strings of digits as numbers.
func numCompare(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// postcodeMatches reports whether the stored postcode rule (exact,
// PREFIX*, or a...b) matches the normalized postcode of country cc
// (R-009): a range compares numbers when both ends are numbers (a ZIP+4
// by its first 5 digits), else the numeric forms of the postcode and of
// the ends padded with 0 to its length.
func postcodeMatches(rule, norm, cc string) bool {
	rule = strings.TrimSpace(rule)
	lo, hi, isRange := strings.Cut(rule, "...")
	if !isRange {
		return slices.Contains(postcodeCandidates(norm, cc), rule)
	}
	lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
	compare := norm
	if z := zipPlus4(norm, cc); z != "" {
		compare = z
	}
	if digitsOnly(lo) && digitsOnly(hi) {
		if !digitsOnly(compare) {
			return compare >= lo && compare <= hi
		}
		return numCompare(compare, lo) >= 0 && numCompare(compare, hi) <= 0
	}
	c := numericPostcode(compare)
	pad := func(s string) string {
		for len(s) < len(c) {
			s += "0"
		}
		return s
	}
	return numCompare(c, pad(numericPostcode(lo))) >= 0 && numCompare(c, pad(numericPostcode(hi))) <= 0
}

// taxRates returns the standard-class tax rates that WooCommerce applies
// to the address, as the rate ID of each priority (R-009): the rates of
// its country or any, its state or any; a rate with postcode rows needs a
// postcode match and, with city rows too, a city match; a rate with city
// rows only needs a city match; per priority, a specific country before
// any, a specific state before any, more postcode rows, more city rows,
// then the lower ID.
func (w wooRules) taxRates(a wooAddress) map[int]int {
	country, state := strings.ToUpper(strings.TrimSpace(a.Country)), strings.ToUpper(strings.TrimSpace(a.State))
	norm, city := normalizePostcode(strings.TrimSpace(a.Postcode)), strings.ToUpper(a.City)
	var found []wooTaxRate
	for _, r := range w.rates {
		if r.class != "" || r.country != "" && r.country != country || r.state != "" && r.state != state {
			continue
		}
		pcOK := slices.ContainsFunc(r.postcodes, func(p string) bool { return postcodeMatches(p, norm, country) })
		cityOK := slices.Contains(r.cities, city)
		switch {
		case len(r.postcodes) > 0 && (!pcOK || len(r.cities) > 0 && !cityOK):
			continue
		case len(r.postcodes) == 0 && len(r.cities) > 0 && !cityOK:
			continue
		}
		found = append(found, r)
	}
	sort.SliceStable(found, func(i, j int) bool {
		a, b := found[i], found[j]
		switch {
		case a.priority != b.priority:
			return a.priority < b.priority
		case (a.country == "") != (b.country == ""):
			return a.country != ""
		case (a.state == "") != (b.state == ""):
			return a.state != ""
		case len(a.postcodes) != len(b.postcodes):
			return len(a.postcodes) > len(b.postcodes)
		case len(a.cities) != len(b.cities):
			return len(a.cities) > len(b.cities)
		}
		return a.id < b.id
	})
	out := map[int]int{}
	for _, r := range found {
		if _, ok := out[r.priority]; !ok {
			out[r.priority] = r.id
		}
	}
	return out
}

// continents are the continents of WooCommerce for the countries of the
// tests.
var continents = map[string]string{
	"GB": "EU", "NL": "EU", "IE": "EU", "DE": "EU", "US": "NA", "CA": "NA", "GH": "AF",
}

// zone returns the shipping zone that WooCommerce selects for the address
// (R-009): the first zone by zone_order and ID whose country, state, or
// continent location matches, or that has none of those, and whose
// postcode locations, if any, match; else 0, Rest of the world.
func (w wooRules) zone(a wooAddress) int {
	country, state := strings.ToUpper(strings.TrimSpace(a.Country)), strings.ToUpper(strings.TrimSpace(a.State))
	norm := normalizePostcode(strings.TrimSpace(a.Postcode))
	zones := slices.Clone(w.zones)
	sort.SliceStable(zones, func(i, j int) bool {
		if zones[i].order != zones[j].order {
			return zones[i].order < zones[j].order
		}
		return zones[i].id < zones[j].id
	})
	for _, z := range zones {
		region, regionOK, codes, codeOK := false, false, false, false
		for _, l := range z.locs {
			switch l[1] {
			case "postcode":
				codes = true
				codeOK = codeOK || postcodeMatches(l[0], norm, country)
			case "country":
				region, regionOK = true, regionOK || l[0] == country
			case "state":
				region, regionOK = true, regionOK || l[0] == country+":"+state
			case "continent":
				region, regionOK = true, regionOK || l[0] == continents[country]
			}
		}
		if (!region || regionOK) && (!codes || codeOK) {
			return z.id
		}
	}
	return 0
}

// postcodeRulesMatching returns the postcode locations of tax rates and
// zones that match the address's postcode: with applying, only those of
// the rates and zones whose country, state, or continent fits the
// address; else every one.
func (w wooRules) postcodeRulesMatching(a wooAddress, applying bool) []string {
	norm, cc, st := normalizePostcode(a.Postcode), strings.ToUpper(a.Country), strings.ToUpper(a.State)
	var out []string
	for _, r := range w.rates {
		if applying && (r.country != "" && r.country != cc || r.state != "" && r.state != st) {
			continue
		}
		for _, p := range r.postcodes {
			if postcodeMatches(p, norm, cc) {
				out = append(out, p)
			}
		}
	}
	for _, z := range w.zones {
		region, regionOK := false, false
		for _, l := range z.locs {
			switch l[1] {
			case "country":
				region, regionOK = true, regionOK || l[0] == cc
			case "state":
				region, regionOK = true, regionOK || l[0] == cc+":"+st
			case "continent":
				region, regionOK = true, regionOK || l[0] == continents[cc]
			}
		}
		if applying && region && !regionOK {
			continue
		}
		for _, l := range z.locs {
			if l[1] == "postcode" && postcodeMatches(l[0], norm, cc) {
				out = append(out, l[0])
			}
		}
	}
	return out
}
