package packs

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// LocationRole is the role of a table whose rows hold a shop's location
// rules (M-005 D-26): the run reads them as the rules that a postcode or
// a city keeps matching, and keeps them byte for byte.
type LocationRole string

// The roles of a locations table, as WooCommerce stores its tax and
// shipping rules (R-009).
const (
	// TaxRate: a tax rate's ID, country, and state (woocommerce_tax_rates).
	TaxRate LocationRole = "tax-rate"
	// TaxRateLocation: a postcode or city location of a tax rate, by the
	// rate's ID (woocommerce_tax_rate_locations).
	TaxRateLocation LocationRole = "tax-rate-location"
	// ZoneLocation: a postcode, country, state, or continent location of
	// a shipping zone, by the zone's ID
	// (woocommerce_shipping_zone_locations).
	ZoneLocation LocationRole = "zone-location"
)

// Locations is the locations key of a table (M-005 D-26): its role and
// the columns of its rows that the run reads, in lower case. A tax rate
// names its ID, Country, and State columns; a tax rate location and a
// zone location their ID (the rate's or the zone's), Code, and Type
// columns.
type Locations struct {
	Role                           LocationRole
	ID, Country, State, Code, Type string
}

// locationsFile is the YAML form of a locations key.
type locationsFile struct {
	Role    string `yaml:"role"`
	ID      string `yaml:"id"`
	Country string `yaml:"country"`
	State   string `yaml:"state"`
	Code    string `yaml:"code"`
	Type    string `yaml:"type"`
}

// Locations returns the locations key of the table, or nil when its rows
// hold no location rules.
func (t *Table) Locations() *Locations { return t.locations }

// columns returns the columns that the role reads, by their YAML key, and
// those that it does not take.
func (l locationsFile) columns() (named, other map[string]string) {
	all := map[string]string{"id": l.ID, "country": l.Country, "state": l.State, "code": l.Code, "type": l.Type}
	want := []string{"id", "code", "type"}
	if LocationRole(l.Role) == TaxRate {
		want = []string{"id", "country", "state"}
	}
	named, other = map[string]string{}, map[string]string{}
	for k, v := range all {
		if slices.Contains(want, k) {
			named[k] = v
		} else if v != "" {
			other[k] = v
		}
	}
	return named, other
}

// newLocations checks a locations key and returns it, its columns in
// lower case: a known role, and each column that the role reads, and no
// other, named once.
func newLocations(lf locationsFile) (*Locations, error) {
	switch LocationRole(lf.Role) {
	case TaxRate, TaxRateLocation, ZoneLocation:
	case "":
		return nil, errors.New("locations: no role (tax-rate, tax-rate-location, or zone-location)")
	default:
		return nil, fmt.Errorf("locations: unknown role %q", lf.Role)
	}
	named, other := lf.columns()
	if len(other) > 0 {
		k := slices.Sorted(maps.Keys(other))[0]
		return nil, fmt.Errorf("locations: %s %s: a %s table has no %s column", k, other[k], lf.Role, k)
	}
	seen := map[string]string{}
	for _, k := range slices.Sorted(maps.Keys(named)) {
		c := strings.ToLower(named[k])
		if c == "" {
			return nil, fmt.Errorf("locations: a %s table names its %s column", lf.Role, k)
		}
		if first, dup := seen[c]; dup {
			return nil, fmt.Errorf("locations: column %s is the %s and the %s column", named[k], first, k)
		}
		seen[c] = k
	}
	return &Locations{
		Role: LocationRole(lf.Role), ID: strings.ToLower(lf.ID), Country: strings.ToLower(lf.Country),
		State: strings.ToLower(lf.State), Code: strings.ToLower(lf.Code), Type: strings.ToLower(lf.Type),
	}, nil
}

// columns returns the columns of the locations key.
func (l *Locations) columns() []string {
	var out []string
	for _, c := range []string{l.ID, l.Country, l.State, l.Code, l.Type} {
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}

// checkLocations checks a table with a locations key, whose rows the run
// keeps byte for byte (M-005 D-26): each column of the key is a match
// column, so that every matched table holds it; every column rule is
// keep; and the table has no keys, when blocks, addresses, user, order,
// or customer column, or forms blocks, whose rules would change a row.
func (t *Table) checkLocations(suffix string) error {
	l := t.locations
	for _, c := range l.columns() {
		if !slices.Contains(t.match, c) {
			return fmt.Errorf("%s: locations: column %s is not a match column", suffix, c)
		}
	}
	for _, c := range slices.Sorted(maps.Keys(t.rules)) {
		if r := t.rules[c]; r.Rule != Keep {
			return fmt.Errorf("%s: locations: column %s: its rule must be keep, as the rows stay as they are", suffix, c)
		}
	}
	for _, other := range []struct {
		what string
		has  bool
	}{
		{"keys", t.keys != nil}, {"when blocks", len(t.whens) > 0}, {"address", len(t.addresses) > 0},
		{"user column", t.user != ""}, {"order column", t.order != ""}, {"customer column", t.customer != ""},
		{"forms blocks", len(t.forms) > 0},
	} {
		if other.has {
			return fmt.Errorf("%s: locations: a table of location rules has no %s, as its rows stay as they are", suffix, other.what)
		}
	}
	return nil
}

// mergeLocations returns the locations key of base, or of add when base
// has none, and an error when both have one and they differ; with ov,
// add's (the config's, M-006 D-02), base's listed as replaced.
func mergeLocations(suffix string, base, add *locationsFile, ov *replaced) (*locationsFile, error) {
	switch {
	case add == nil:
		return base, nil
	case base == nil:
		return add, nil
	}
	fold := func(l locationsFile) locationsFile {
		return locationsFile{l.Role, strings.ToLower(l.ID), strings.ToLower(l.Country), strings.ToLower(l.State),
			strings.ToLower(l.Code), strings.ToLower(l.Type)}
	}
	if fold(*base) != fold(*add) {
		if ov != nil {
			ov.add("locations")
			return add, nil
		}
		return nil, fmt.Errorf("%s: locations: an earlier pack names them differently", suffix)
	}
	return base, nil
}
