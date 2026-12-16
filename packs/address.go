package packs

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Address is one address of a row, a key set, or a serialized or JSON
// value (M-005 D-22): the fields that hold its country, state, city,
// and postcode, so that the postcode and city rules read the country
// and state of their own address. A table's fields are column names in
// lower case, a keys block's are key names in ASCII lower case, and a
// value's are field paths as written. State, City, and Postcode are ""
// when the address has none of them.
type Address struct {
	// Country is the field of the country, a code such as GB.
	Country string
	// CountryState tells that the Country field holds the country and
	// the state in one value, GB or US:CA, as WooCommerce's
	// woocommerce_default_country does; State is then "".
	CountryState bool
	State        string
	City         string
	Postcode     string
}

// addressFile is the YAML form of an address: country or
// country-state, and state, city, and postcode.
type addressFile struct {
	Country      string `yaml:"country"`
	CountryState string `yaml:"country-state"`
	State        string `yaml:"state"`
	City         string `yaml:"city"`
	Postcode     string `yaml:"postcode"`
}

// folded returns the address with every field name passed through fold.
func (a addressFile) folded(fold func(string) string) addressFile {
	return addressFile{fold(a.Country), fold(a.CountryState), fold(a.State), fold(a.City), fold(a.Postcode)}
}

// mergeAddresses returns base with each address of add that base does
// not name the same, by fold. An address of add that shares a field with
// one of base fails the check of the merged table.
func mergeAddresses(base, add []addressFile, fold func(string) string) []addressFile {
	out := slices.Clone(base)
	for _, a := range add {
		if !slices.ContainsFunc(out, func(b addressFile) bool { return a.folded(fold) == b.folded(fold) }) {
			out = append(out, a)
		}
	}
	return out
}

// roles returns the fields of the address by role, in the order of
// the format, each with its name as written, "" for none.
func (a addressFile) roles() [5][2]string {
	return [5][2]string{
		{"country", a.Country}, {"country-state", a.CountryState}, {"state", a.State},
		{"city", a.City}, {"postcode", a.Postcode},
	}
}

// names returns the fields of the address joined by ", ", in the order
// of the format: country, state, city, postcode.
func (a addressFile) names() string {
	var out []string
	for _, f := range a.roles() {
		if f[1] != "" {
			out = append(out, f[1])
		}
	}
	return strings.Join(out, ", ")
}

// node returns the YAML form of the address.
func (a addressFile) node() *yaml.Node {
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, f := range a.roles() {
		if f[1] != "" {
			n.Content = append(n.Content, scalarNode(f[0]), scalarNode(f[1]))
		}
	}
	return n
}

// overrideAddresses returns the addresses of add, a config's (M-006
// D-02), then each of base that is not one of add's and shares no field
// with one of add's (by fold), and the addresses of base that add
// replaced, those that share a field. An address of base that stays
// keeps only the fields whose rule, by ruleOf of the folded name, its
// role still requires (a config rule that changes it takes the field out
// of the address), and goes when it is left without its country or
// without a city and a postcode. orphans are the city and postcode
// fields of the addresses that add replaced or that went, as base names
// them, whose rule is still city or postcode and that no address of out
// holds: a rule that only works inside an address, which the caller
// turns into empty (M-006 D-14).
func overrideAddresses(base, add []addressFile, fold func(string) string, ruleOf func(field string) Rule) (out, replaced []addressFile, orphans []string) {
	out = slices.Clone(add)
	in := map[string]bool{}
	for _, a := range add {
		for _, f := range a.roles() {
			if f[1] != "" {
				in[fold(f[1])] = true
			}
		}
	}
	gone := func(b addressFile) {
		for _, f := range []struct{ role, name string }{{"city", b.City}, {"postcode", b.Postcode}} {
			if f.name != "" && !in[fold(f.name)] && ruleOf(fold(f.name)) == addressRole[f.role] {
				orphans = append(orphans, f.name)
			}
		}
	}
	for _, b := range base {
		if slices.ContainsFunc(add, func(a addressFile) bool { return a.folded(fold) == b.folded(fold) }) {
			continue
		}
		shares := false
		for _, f := range b.roles() {
			shares = shares || f[1] != "" && in[fold(f[1])]
		}
		if shares {
			replaced = append(replaced, b)
			gone(b)
			continue
		}
		kept := b
		for _, f := range []struct {
			role string
			name *string
		}{
			{"country", &kept.Country}, {"country-state", &kept.CountryState}, {"state", &kept.State},
			{"city", &kept.City}, {"postcode", &kept.Postcode},
		} {
			if *f.name != "" && ruleOf(fold(*f.name)) != addressRole[f.role] {
				*f.name = ""
			}
		}
		if kept.Country == "" && kept.CountryState == "" || kept.City == "" && kept.Postcode == "" {
			gone(b)
			continue
		}
		out = append(out, kept)
	}
	return out, replaced, orphans
}

// addressRole is the rule that each field of an address must have where
// the address is named, by the field's role.
var addressRole = map[string]Rule{"country": Keep, "country-state": Keep, "state": Keep, "city": City, "postcode": Postcode}

// newAddresses checks the addresses of a table, a keys block, or a field
// set and returns them, their field names passed through fold, sorted by
// their country field. ruleOf returns the rule that the same place gives
// a field (a column's, a key's, or a field's rule), "" for none: a
// country and a state must be kept, a city ruled city, and a postcode
// ruled postcode. A field is in at most one address, so that a postcode
// or a city has one country.
func newAddresses(files []addressFile, fold func(string) string, ruleOf func(field string) Rule) ([]Address, error) {
	var out []Address
	in := make(map[string]bool) // the fields of the addresses so far, folded
	for i, f := range files {
		name := fmt.Sprint(i + 1)
		switch {
		case f.Country != "" && f.CountryState != "":
			return nil, fmt.Errorf("address %s: country and country-state at once", f.Country)
		case f.Country != "":
			name = f.Country
		case f.CountryState != "":
			name = f.CountryState
		default:
			return nil, fmt.Errorf("address %s: no country (country or country-state)", name)
		}
		if f.CountryState != "" && f.State != "" {
			return nil, fmt.Errorf("address %s: country-state holds the state, so no state", name)
		}
		if f.City == "" && f.Postcode == "" {
			return nil, fmt.Errorf("address %s: no city or postcode", name)
		}
		for _, field := range []struct{ role, name string }{
			{"country", f.Country}, {"country-state", f.CountryState}, {"state", f.State},
			{"city", f.City}, {"postcode", f.Postcode},
		} {
			if field.name == "" {
				continue
			}
			key := fold(field.name)
			if in[key] {
				return nil, fmt.Errorf("address %s: %s %s is a field of another address or named twice", name, field.role, field.name)
			}
			in[key] = true
			if want := addressRole[field.role]; ruleOf(key) != want {
				return nil, fmt.Errorf("address %s: %s %s: its rule must be %s", name, field.role, field.name, want)
			}
		}
		a := f.folded(fold)
		out = append(out, Address{
			Country:      a.Country + a.CountryState,
			CountryState: a.CountryState != "",
			State:        a.State,
			City:         a.City,
			Postcode:     a.Postcode,
		})
	}
	slices.SortFunc(out, func(a, b Address) int { return cmp.Compare(a.Country, b.Country) })
	return out, nil
}

// fields returns every field of the addresses.
func fields(addrs []Address) map[string]bool {
	out := make(map[string]bool)
	for _, a := range addrs {
		for _, f := range []string{a.Country, a.State, a.City, a.Postcode} {
			if f != "" {
				out[f] = true
			}
		}
	}
	return out
}

// checkAddressed returns an error, which names what and the field, for
// the first field of rules, in sorted order, whose rule is city or
// postcode and which is not the city or postcode of an address: such a
// field would be drawn without its country (M-005 D-22).
func checkAddressed(what string, rules map[string]Rule, addrs []Address) error {
	for _, field := range slices.Sorted(maps.Keys(rules)) {
		rule := rules[field]
		if rule != City && rule != Postcode {
			continue
		}
		if !slices.ContainsFunc(addrs, func(a Address) bool {
			return rule == City && a.City == field || rule == Postcode && a.Postcode == field
		}) {
			return fmt.Errorf("%s %s: a %s rule outside an address: name its address, so that it has its country", what, field, rule)
		}
	}
	return nil
}

// fieldAddresses checks the addresses of a serialized or JSON field set
// against its fields: each address names fields of the set, all in one
// array or object (their paths differ only in the last part), and every
// city and postcode field is in an address.
func fieldAddresses(files []addressFile, set []Field) ([]Address, error) {
	rules := make(map[string]Rule, len(set))
	for _, f := range set {
		rules[f.Path] = f.Rule
	}
	addrs, err := newAddresses(files, func(s string) string { return s }, func(path string) Rule { return rules[path] })
	if err != nil {
		return nil, err
	}
	for _, a := range addrs {
		for _, f := range []string{a.Country, a.State, a.City, a.Postcode} {
			if recursive(f) {
				// A recursive path names fields in many objects, so it
				// tells no one address's (M-005 D-32).
				return nil, fmt.Errorf("address %s: %s is a recursive path, which names no one address", a.Country, f)
			}
		}
		parent := parentPath(a.Country)
		for _, f := range []string{a.State, a.City, a.Postcode} {
			if f != "" && parentPath(f) != parent {
				return nil, fmt.Errorf("address %s: %s is not beside it: the paths of one address differ only in their last part", a.Country, f)
			}
		}
	}
	if err := checkAddressed("field", rules, addrs); err != nil {
		return nil, err
	}
	return addrs, nil
}

// parentPath returns a field path without its last part.
func parentPath(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[:i]
	}
	return ""
}

// addAddresses checks and sets the addresses of a table: each country
// column is a match column, so that no matched table lacks it, no when
// block names a column of an address, and every column ruled city or
// postcode, in the table or in a when block, is in an address.
func (t *Table) addAddresses(suffix string, files []addressFile) error {
	addrs, err := newAddresses(files, strings.ToLower, func(column string) Rule { return t.rules[column].Rule })
	if err != nil {
		return fmt.Errorf("%s: %w", suffix, err)
	}
	for _, a := range addrs {
		if !slices.Contains(t.match, a.Country) {
			return fmt.Errorf("%s: address %s: the country column is not a match column", suffix, a.Country)
		}
	}
	in := fields(addrs)
	for _, b := range t.whens {
		for _, c := range slices.Sorted(maps.Keys(b.cols)) {
			if in[c] {
				return fmt.Errorf("%s: %s: column %s is a field of an address", suffix, b.label, c)
			}
			if r := b.cols[c].Rule; r == City || r == Postcode {
				return fmt.Errorf("%s: %s: column %s: a %s rule outside an address", suffix, b.label, c, r)
			}
		}
	}
	rules := make(map[string]Rule, len(t.rules))
	for c, r := range t.rules {
		rules[c] = r.Rule
	}
	if err := checkAddressed(suffix+": column", rules, addrs); err != nil {
		return err
	}
	t.addresses = addrs
	return nil
}

// addAddresses checks and sets the addresses of a keys block: each field
// is a key named exactly, with no * or {prefix}, and every key ruled city
// or postcode is in an address, so no pattern rules a city or a
// postcode.
func (k *Keys) addAddresses(files []addressFile) error {
	for _, f := range files {
		for _, name := range []string{f.Country, f.CountryState, f.State, f.City, f.Postcode} {
			if strings.ContainsAny(name, "*{}") {
				return fmt.Errorf("address key %s: an address names keys exactly, with no * or %s", name, prefixMark)
			}
		}
	}
	addrs, err := newAddresses(files, LowerASCII, k.named)
	if err != nil {
		return err
	}
	rules := make(map[string]Rule)
	for i := len(k.tiers) - 1; i >= 0; i-- {
		for name, r := range k.tiers[i].exact {
			rules[name] = r.Rule
		}
	}
	if err := checkAddressed("key", rules, addrs); err != nil {
		return err
	}
	for _, t := range k.tiers {
		for _, p := range t.patterns {
			if r := p.rule.Rule; r == City || r == Postcode {
				return fmt.Errorf("key %s: a %s rule on a pattern: an address names its keys exactly", p.name, r)
			}
		}
	}
	k.addresses = addrs
	return nil
}

// errNoOrder is the error of a customer column or key in a table that
// names no order column (M-005 D-20).
var errNoOrder = errors.New("a customer needs the table's order column (order:)")
