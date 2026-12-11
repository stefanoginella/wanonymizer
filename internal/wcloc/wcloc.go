// Package wcloc matches an address to the tax rate and shipping zone
// location rows of a WooCommerce shop, and checks a postcode against
// its country's pattern (M-005 D-09 to D-12). The matching is written
// from the words of R-009 (WooCommerce 11.3.1), not from WooCommerce's
// code:
//
//   - A postcode is normalized: trimmed, every white space and - removed,
//     in upper case. Its formatted form adds the separators of its
//     country (Format).
//   - A stored postcode location (trimmed, in upper case, the ellipsis …
//     read as ...) matches as an exact value (the normalized or the
//     formatted postcode, or the 5-digit ZIP of a US, PR, or MN ZIP+4), as
//     a PREFIX* wildcard (PREFIX a prefix of the formatted postcode,
//     separators included), or as a range a...b: both ends digits, the
//     postcode (a ZIP+4 by its 5-digit ZIP when b is below 100000, else
//     whole, as WooCommerce 11.3.1's code does) compared as a number when
//     it is digits, else as a string; otherwise the whole postcode with
//     each letter as 2 digits
//     (A=01 to Z=26), each digit as 0 and itself, any other character as
//     00, the ends padded with 0 at the right to the postcode's length,
//     compared as numbers.
//   - A tax rate fits an address when its country and its state are the
//     address's or empty (any); a shipping zone fits when it has no country,
//     state, or continent location, or one of them is the address's
//     country, COUNTRY:STATE, or a continent of its country.
//   - A city location of a tax rate matches the city in upper case.
//
// The rule set of an address is the set of the postcode location rows of
// the tax rates and zones that fit it and match its postcode: a postcode
// drawn again keeps the address's rates and zone when it matches the
// same rule set (the country and state stay). Where R-009 leaves a
// reading open, the package reads a row as matching or fitting rather
// than not (a location row of an unknown tax rate fits; a country of two
// continents is in both; the letter case of a stored value is ignored,
// as a case-insensitive collation does): a rule set can only be larger,
// which keeps more of a postcode, never less.
package wcloc

import (
	"slices"
	"strings"
)

// Address is the location of an address: its country and state codes,
// its postcode, and its city, as written.
type Address struct {
	Country, State, Postcode, City string
}

// Rules holds the location rows of a shop: tax rates, tax rate
// locations, and shipping zone locations, in any order. The zero value
// holds none. Its Match keeps an index and a memo of its own, so one
// Rules is for one goroutine at a time.
type Rules struct {
	rates map[string]taxRate // by tax_rate_id
	// postcodes are the postcode location rows of tax rates and zones, in
	// the order they were added: a RuleSet holds their indexes.
	postcodes []postcodeRow
	cities    []cityRow
	zones     map[string]*zone // by zone_id

	// What Match reads instead of every row (F-17): exact, the rows whose
	// code is one postcode, by code; loose, the indexes of the others
	// (wildcards and ranges), ascending; byCountry, per country in upper
	// case, the rows of loose whose rate or zone can fit an address of
	// that country, made on first need, at most maxCountries countries
	// of maxCountryKey bytes; and memo, the rule sets of the addresses
	// matched so far, at most maxMemo, each of fields of maxMemoKey bytes
	// at most (F-43). A row added drops byCountry and memo.
	exact     map[string][]int
	loose     []int
	byCountry map[string][]int
	memo      map[memoKey]RuleSet
}

// memoKey is an address as Match reads it: its country and state in
// upper case, and its postcode as written.
type memoKey struct{ country, state, postcode string }

// maxMemo bounds the rule sets that Match keeps; it starts again once
// it holds that many.
const maxMemo = 1 << 14

// maxCountryKey and maxCountries bound the countries whose rows Match
// keeps (byCountry): a country code of at most that many bytes, at most
// that many countries, more than the world has; it starts again once
// it holds that many.
const (
	maxCountryKey = 8
	maxCountries  = 512
)

// maxMemoKey bounds the bytes of the country, state, and postcode of an
// address whose rule set Match keeps: an address with longer fields,
// which no real address has, is matched each time, so that the memo
// never holds memory that grows with one field's length (F-43).
const maxMemoKey = 128

// changed drops what Match made from the rows so far.
func (r *Rules) changed() {
	r.byCountry, r.memo = nil, nil
}

// addPostcode adds a postcode location row and indexes it.
func (r *Rules) addPostcode(row postcodeRow) {
	at := len(r.postcodes)
	r.postcodes = append(r.postcodes, row)
	if strings.Contains(row.code, "...") || strings.HasSuffix(row.code, "*") {
		r.loose = append(r.loose, at)
		return
	}
	if r.exact == nil {
		r.exact = map[string][]int{}
	}
	r.exact[row.code] = append(r.exact[row.code], at)
}

type taxRate struct{ country, state string }

type postcodeRow struct {
	code  string
	rate  string // the tax_rate_id of a tax rate location, else ""
	zone  string // the zone_id of a zone location, else ""
	ofTax bool
}

type cityRow struct{ code, rate string }

// zone holds the country, state, and continent location codes of a
// shipping zone, in upper case.
type zone struct{ regions []region }

type region struct{ kind, code string }

// AddTaxRate adds a row of woocommerce_tax_rates: its tax_rate_id,
// tax_rate_country, and tax_rate_state.
func (r *Rules) AddTaxRate(id, country, state string) {
	if r.rates == nil {
		r.rates = map[string]taxRate{}
	}
	r.rates[id] = taxRate{upper(country), upper(state)}
	r.changed()
}

// AddTaxRateLocation adds a row of woocommerce_tax_rate_locations: its
// tax_rate_id, location_code, and location_type (postcode or city; any
// other type is no location of WooCommerce's and is ignored).
func (r *Rules) AddTaxRateLocation(rateID, code, kind string) {
	switch kind {
	case "postcode":
		r.addPostcode(postcodeRow{code: storedPostcode(code), rate: rateID, ofTax: true})
	case "city":
		r.cities = append(r.cities, cityRow{upper(code), rateID})
	}
	r.changed()
}

// AddZoneLocation adds a row of woocommerce_shipping_zone_locations: its
// zone_id, location_code, and location_type (postcode, country, state,
// or continent; any other type is ignored).
func (r *Rules) AddZoneLocation(zoneID, code, kind string) {
	r.changed()
	switch kind {
	case "postcode":
		r.zone(zoneID)
		r.addPostcode(postcodeRow{code: storedPostcode(code), zone: zoneID})
	case "country", "state", "continent":
		z := r.zone(zoneID)
		z.regions = append(z.regions, region{kind, upper(code)})
	}
}

func (r *Rules) zone(id string) *zone {
	if r.zones == nil {
		r.zones = map[string]*zone{}
	}
	z, ok := r.zones[id]
	if !ok {
		z = &zone{}
		r.zones[id] = z
	}
	return z
}

// Kind is how a postcode location matched.
type Kind uint8

const (
	// Exact: the location is the postcode, normalized or formatted, or
	// the 5-digit ZIP of a ZIP+4.
	Exact Kind = iota + 1
	// Wildcard: the location is a prefix of the formatted postcode and *.
	Wildcard
	// Range: the location is a range a...b that holds the postcode.
	Range
)

// PostcodeRule is a postcode location row that an address's postcode
// matches, and what of the postcode it needs.
type PostcodeRule struct {
	Kind Kind
	// Code is the stored location: trimmed, in upper case, the ellipsis
	// as ...
	Code string
	// Keep is, for Exact and Wildcard, the number of letters and digits
	// at the start of the normalized postcode that the rule needs: each
	// of them for an exact postcode, 5 for the ZIP of a ZIP+4, those of
	// the prefix for a wildcard (letters that Format adds before the
	// postcode, as LV-, not counted). It is 0 for a Range.
	Keep int
	// Low and High are the ends of a Range, trimmed.
	Low, High string
}

// RuleSet is the rule set of an address: the postcode location rows that
// fit it and match its postcode.
type RuleSet struct {
	rows  []int // indexes of Rules.postcodes, ascending
	Rules []PostcodeRule
}

// Equal reports whether s and o hold the same location rows.
func (s RuleSet) Equal(o RuleSet) bool { return slices.Equal(s.rows, o.rows) }

// Empty reports whether s holds no location row.
func (s RuleSet) Empty() bool { return len(s.rows) == 0 }

// Match returns the rule set of a: the postcode location rows of the tax
// rates and zones that fit a and that match its postcode, in the order
// they were added. An empty postcode matches none. It reads only the
// rows of a's postcode's exact forms and the wildcards and ranges that
// can fit a's country, and keeps the result for the next Match of the
// same address; the caller must not change it.
func (r *Rules) Match(a Address) RuleSet {
	country, state := upper(a.Country), upper(a.State)
	key := memoKey{country, state, a.Postcode}
	memo := len(country)+len(state)+len(a.Postcode) <= maxMemoKey
	if memo {
		if s, ok := r.memo[key]; ok {
			return s
		}
	}
	var s RuleSet
	pc := newPostcode(country, a.Postcode)
	if pc.norm == "" {
		return s
	}
	rows := slices.Clone(r.looseOf(country))
	for _, code := range append([]string{pc.norm, pc.zip}, pc.forms...) {
		rows = append(rows, r.exact[code]...)
	}
	slices.Sort(rows)
	for _, i := range slices.Compact(rows) {
		row := r.postcodes[i]
		if row.ofTax && !r.rateFits(row.rate, country, state) || !row.ofTax && !r.zones[row.zone].fits(country, state) {
			continue
		}
		if m, ok := pc.match(row.code); ok {
			s.rows = append(s.rows, i)
			s.Rules = append(s.Rules, m)
		}
	}
	if !memo {
		return s
	}
	if r.memo == nil || len(r.memo) >= maxMemo {
		r.memo = map[memoKey]RuleSet{}
	}
	r.memo[key] = s
	return s
}

// looseOf returns the wildcard and range rows whose tax rate or zone
// can fit an address of country (in upper case), whatever its state.
func (r *Rules) looseOf(country string) []int {
	if rows, ok := r.byCountry[country]; ok {
		return rows
	}
	rows := []int{}
	for _, i := range r.loose {
		row := r.postcodes[i]
		if row.ofTax && r.rateFitsCountry(row.rate, country) || !row.ofTax && r.zones[row.zone].fitsCountry(country) {
			rows = append(rows, i)
		}
	}
	if len(country) > maxCountryKey {
		return rows
	}
	if r.byCountry == nil || len(r.byCountry) >= maxCountries {
		r.byCountry = map[string][]int{}
	}
	r.byCountry[country] = rows
	return rows
}

// rateFitsCountry reports whether the tax rate id can fit an address of
// country: its country is the address's or empty, or it is unknown.
func (r *Rules) rateFitsCountry(id, country string) bool {
	t, ok := r.rates[id]
	return !ok || t.country == "" || t.country == country
}

// fitsCountry reports whether the zone can fit an address of country:
// fits with some state of it.
func (z *zone) fitsCountry(country string) bool {
	if z == nil || len(z.regions) == 0 {
		return true
	}
	return slices.ContainsFunc(z.regions, func(l region) bool {
		switch l.kind {
		case "country":
			return l.code == country
		case "state":
			return strings.HasPrefix(l.code, country+":")
		}
		return slices.Contains(continentsOf(country), l.code)
	})
}

// CityRule reports whether a tax rate that fits a names its city: a city
// location equal to the city in upper case, trimmed.
func (r *Rules) CityRule(a Address) bool {
	city := upper(a.City)
	if city == "" {
		return false
	}
	country, state := upper(a.Country), upper(a.State)
	for _, c := range r.cities {
		if c.code == city && r.rateFits(c.rate, country, state) {
			return true
		}
	}
	return false
}

// NamesCity reports whether a city location of any tax rate is city, in
// upper case, trimmed.
func (r *Rules) NamesCity(city string) bool {
	city = upper(city)
	return city != "" && slices.ContainsFunc(r.cities, func(c cityRow) bool { return c.code == city })
}

// rateFits reports whether the tax rate id fits the country and state:
// each of its own is the address's or empty (any). An unknown rate fits.
func (r *Rules) rateFits(id, country, state string) bool {
	t, ok := r.rates[id]
	if !ok {
		return true
	}
	return (t.country == "" || t.country == country) && (t.state == "" || t.state == state)
}

// fits reports whether the zone fits the country and state: it has no
// country, state, or continent location, or one of them is the country,
// COUNTRY:STATE, or a continent of the country.
func (z *zone) fits(country, state string) bool {
	if z == nil || len(z.regions) == 0 {
		return true
	}
	for _, l := range z.regions {
		switch l.kind {
		case "country":
			if l.code == country {
				return true
			}
		case "state":
			if l.code == country+":"+state {
				return true
			}
		case "continent":
			if slices.Contains(continentsOf(country), l.code) {
				return true
			}
		}
	}
	return false
}

// upper returns s trimmed, in upper case.
func upper(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
