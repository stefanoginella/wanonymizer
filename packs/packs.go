// Package packs holds the built-in rule packs, embedded as YAML data
// (M-002 D-05), and matches the tables of a dump to their rules (D-07).
//
// A pack names tables by suffix. A table of the dump is a pack table
// when its name ends in the suffix, or with a prefix is exactly the
// prefix plus the suffix, and its columns hold every match column of
// the pack table. When several pack tables fit, the one with the longest
// suffix wins (M-006 D-03): acme_postmeta over postmeta for
// wp_acme_postmeta, in any order of the tables and the packs, so no pack
// wins by its order. Names are compared in ASCII without case, as MySQL
// compares column names, so that a column spelled in another case is
// never missed by its rule.
//
// Format 1 (M-003 D-06) gives a pack table these keys:
//
//   - suffix, match, and columns: the table's name, the columns that make
//     a dump table one of its tables, and one rule per column.
//   - user: the column that holds the row's user ID, for the rules that
//     take a name from that user (first-name, last-name, nickname, and
//     name). In a users table it is the ID column, which the run's first
//     pass keys each user's new names by (M-003 D-09). nickname needs it.
//   - order: the column that holds the row's order ID. In a table that
//     names one, first-name and last-name take the name of the order's
//     customer where it is the customer's account name (M-005 D-05); in
//     a table with neither a user nor an order column, they give a name
//     of their own (M-005 D-21), but inside a serialized or JSON value
//     whose ruled login or email names a user, that user's where it is
//     the user's account name (M-005 D-35).
//   - customer: in a table that names its order column, the column that
//     holds the user ID of the order's customer, kept (M-005 D-20).
//   - address: a list of addresses, each the country (or country-state,
//     one value of country and state such as US:CA), state, city, and
//     postcode columns of one address in a row, so that the city and
//     postcode rules read their own country and state (M-005 D-22). A
//     country and a state are kept, a city is ruled city, a postcode
//     postcode, and the country column is a match column. Every column
//     ruled city or postcode is in an address, no when block names a
//     column of one, and a column is in one address at most.
//   - a column's rule is a rule, or serialized: or json:, the rules of
//     the fields of its PHP-serialized or JSON value, as for a key's
//     value below (M-005 D-15).
//   - keys: a table of keys and values, such as usermeta: the key
//     column, the value column, customer and address as for a table
//     (the customer key named exactly, kept; an address names keys
//     exactly, each ruled as a column of an address is), and rules, a
//     map from a key name to the
//     rule of the value in a row with that key. A name matches exactly,
//     or as a pattern: * stands for any run of characters, and a
//     leading {prefix} for the table's own prefix ({prefix}capabilities
//     is wp_2_capabilities in wp_2_usermeta). An exact name wins over a
//     pattern, and a pattern with more characters other than * and
//     {prefix} wins over one with fewer; Load rejects two patterns of
//     the same length that can match one name, so a pack never depends
//     on the order of its map. A key's rule is a column rule, remove
//     (the row leaves the output), serialized: a map from a field path
//     inside the PHP-serialized value (keys joined by ".", * for each
//     element) to a column rule, or json: the same map for a JSON value
//     (M-005 D-15). A path part compares with its key byte for byte,
//     with case, so a key that holds a "." or is "*" cannot be named on
//     its own. A json: path can also be recursive, **.<property>, a
//     property name that is not digits only: it names the string of each
//     property of that name in the value, at any depth, in objects
//     inside arrays too, and a value of another shape there does not
//     match, so nothing is unreadable for it (M-005 D-32). It is never
//     empty-all or an address field, and it meets a path of the same
//     value that holds its property as a part, or whose rule is
//     empty-all. A field's rule can also be empty-all, which empties
//     every string under the path, whatever its shape. Beside
//     serialized: or json:, address: lists the addresses of the value
//     by field path, as for a table; the paths of one address differ
//     only in their last part, and an address under * is read in each
//     element on its own: a field that an element lacks, or holds as no
//     string, leaves that element's address without it, never with
//     another element's. Beside them, else: hash gives a value that is no
//     serialized or JSON text and is a hash whole, 32 or more hex
//     digits, the hash rule (M-005 D-30): the MD5 that Action Scheduler
//     keeps in args when the JSON sits in extended_args. Any other value
//     that cannot be read stays unreadable. A row whose key matches no
//     rule has no rule.
//   - when: blocks of a column and a value, or of match, several columns
//     and their values (M-005 D-47), and columns, the rules that replace
//     the table's rules in a row where that column holds that value, or
//     each column of match its value. A when block's rule of a column is
//     a rule, or serialized: or json: with their fields, as a table's
//     (M-005 D-30). Two blocks that one row can meet, as no column that
//     both test holds two values there, never rule a column differently,
//     in one pack or across packs, so no block wins by its order.
//   - locations: the role of a table whose rows hold a shop's location
//     rules (tax-rate, tax-rate-location, or zone-location) and the
//     match columns that the run reads from them: a tax rate's id,
//     country, and state, a location's id, code, and type (M-005 D-26).
//     The run reads its rows as the rules that a city or a postcode
//     keeps matching and keeps them byte for byte: its column rules, if
//     any, are keep, its match columns need none, and it has no keys,
//     when blocks, addresses, or user, order, or customer column.
//
// Key names and when values are compared in ASCII without case, like
// column names. Unknown keys are rejected, so that a mistyped pack
// fails to load.
//
// Load reads one pack, or several in order (M-005): a table of a later
// pack whose suffix is the suffix of a table of an earlier one adds its
// column rules, its user, order, and customer columns, its key rules,
// its addresses, its locations key, and its when blocks to that table,
// and names no match columns, which stay those of the earlier table. A
// column, a key, a when value's column, a user, order, customer, key, or
// value column, a customer key, an address field, or a locations key
// that two packs rule differently fails the load, so that no pack's rule
// wins by the order of the packs.
package packs

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Format is the pack format that Load reads.
const Format = 1

// Rule is what a run does with the values of a column.
type Rule string

// The rules of a pack. Every rule leaves an empty or NULL value as it
// is (D-10), but remove, which drops the row whatever its value.
const (
	Keep        Rule = "keep"         // the value stays as it is
	Empty       Rule = "empty"        // the value becomes ''
	Login       Rule = "login"        // a new unique login
	Slug        Rule = "slug"         // the slug of the new login
	Email       Rule = "email"        // a new unique address at example.com
	URL         Rule = "url"          // an address under example.com
	DisplayName Rule = "display-name" // the name that the new login is built from
	Password    Rule = "password"     // one fixed value that matches no password

	// The rules of M-003 (D-06).
	FirstName    Rule = "first-name"    // the first word of the new display name of the row's user
	LastName     Rule = "last-name"     // what follows the first word of the new display name of the row's user
	Nickname     Rule = "nickname"      // the new login of the row's user
	Name         Rule = "name"          // a name in the run's style, the row's user's when the table names its user column
	IP           Rule = "ip"            // IPv4 of 240.0.0.0/4, IPv6 of 2001:db8::/32 (D-07; M-010 D-01)
	Filler       Rule = "filler"        // ASCII words of the original's byte length (D-02)
	PostPassword Rule = "post-password" // one fixed value (D-11)
	EmptyList    Rule = "empty-list"    // the value becomes [] (report D-21)
	Remove       Rule = "remove"        // the row leaves the output: a key's rule only

	// The rules of M-005: the address fields of a shop.
	Phone    Rule = "phone"    // the replacement that the sweep's phone detector gives the original
	Street   Rule = "street"   // one fixed street value (I-001 D-16)
	Company  Rule = "company"  // one fixed company value (D-08)
	City     Rule = "city"     // kept when a tax rate names it, else one fixed city value (D-11)
	Postcode Rule = "postcode" // kept when a rule names it exactly, else redrawn in its shape (D-09, D-12)

	// The rules of M-005 whose replacement depends on the value (report
	// D-29), for the values that hold a user ID, an email, or a hash.
	EmailOrID Rule = "email-or-id" // a value of only digits kept, else the email rule's replacement
	IDEmail   Rule = "id-email"    // a <digits>: prefix kept, the rest the email rule's replacement
	EmailList Rule = "email-list"  // each address of a list separated by commas the email rule's replacement, the commas and spaces kept (D-45)
	Hash      Rule = "hash"        // a trailing hash of 32 or more hex digits redrawn in hex of its length, unique in the run; any other value as keep keeps it

	// EmptyAll empties every string under a field's path, whatever the
	// shape there, and keeps its keys, numbers, booleans, nulls, and
	// structure: a rule of a serialized or JSON field only (report
	// D-44).
	EmptyAll Rule = "empty-all"
)

// rules are the rules of a column, and of a field of a serialized or
// JSON value. Remove is not one: only a key's rule can remove its row;
// nor is EmptyAll, which only a field takes.
var rules = map[Rule]bool{
	Keep: true, Empty: true, Login: true, Slug: true,
	Email: true, URL: true, DisplayName: true, Password: true,
	FirstName: true, LastName: true, Nickname: true, Name: true,
	IP: true, Filler: true, PostPassword: true, EmptyList: true,
	Phone: true, Street: true, Company: true, City: true, Postcode: true,
	EmailOrID: true, IDEmail: true, EmailList: true, Hash: true,
}

// userOnlyRules take their value from the row's user only, so a table
// that uses one names its user column. first-name and last-name take it
// from the row's user, else from the order's customer (D-05), else give
// a name of their own (D-21), so they need no column.
var userOnlyRules = map[Rule]bool{Nickname: true}

// Pack is a decoded rule pack.
type Pack struct {
	tables []*Table
}

// Table is a table of a pack: its suffix, its match columns, the rule
// of each column it names, and its keys and when blocks.
type Table struct {
	suffix    string
	match     []string           // in lower case
	rules     map[string]KeyRule // keyed by the column name in lower case
	user      string             // the user column in lower case, or ""
	order     string             // the order column in lower case, or ""
	customer  string             // the customer column in lower case, or ""
	addresses []Address
	keys      *Keys
	whenCols  []string    // the columns that the when blocks test, in lower case, sorted
	whens     []whenBlock // sorted by their tests
	locations *Locations  // nil for a table whose rows hold no location rules
}

// whenBlock is a when block of a table (M-005 D-47): the values that its
// columns must all hold in a row, and the rules that it gives columns
// there.
type whenBlock struct {
	tests []whenTest         // sorted by column
	cols  map[string]KeyRule // keyed by the column in lower case
	label string             // "when <column> is <value> and ...", as written
}

// whenTest is a column that a when block tests and the value that it
// must hold, compared in ASCII without case.
type whenTest struct {
	at     int    // the column's index in Table.whenCols
	column string // in lower case
	value  string // in ASCII lower case
}

// holds reports whether a row whose when columns hold values, in the
// order of Table.WhenColumns, meets every test of the block.
func (b *whenBlock) holds(values []string) bool {
	for _, w := range b.tests {
		if w.at >= len(values) || !equalFoldASCII(values[w.at], w.value) {
			return false
		}
	}
	return true
}

// meets reports whether a row can meet both blocks: no column that both
// test must hold two values.
func (b *whenBlock) meets(o *whenBlock) bool {
	for _, w := range b.tests {
		for _, v := range o.tests {
			if w.column == v.column && w.value != v.value {
				return false
			}
		}
	}
	return true
}

// equalFoldASCII reports whether s, as written, is lower (in ASCII lower
// case) with A to Z in any case, as LowerASCII compares.
func equalFoldASCII(s, lower string) bool {
	if len(s) != len(lower) {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// Rule returns the rule of a column, compared without case, and false
// when the table names no rule for it: the column is not checked
// (D-09). The value column of the table's keys has no column rule. A
// column whose value's fields hold its rules (serialized: or json:)
// returns "" and true: Column returns its fields.
func (t *Table) Rule(column string) (Rule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r.Rule, ok
}

// Column returns the rule of a column, compared without case, as a
// rule or as the rules of the fields of its value, and false when the
// table names no rule for it.
func (t *Table) Column(column string) (KeyRule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r, ok
}

// User returns the column that holds the row's user ID, in lower case,
// or "" when the table names none.
func (t *Table) User() string { return t.user }

// Order returns the column that holds the row's order ID, in lower
// case, or "" when the table names none (D-05).
func (t *Table) Order() string { return t.order }

// Customer returns the column that holds the user ID of the customer of
// the row's order, in lower case, or "" when the table names none
// (M-005 D-20): customer_id of wc_orders.
func (t *Table) Customer() string { return t.customer }

// Addresses returns the addresses of a row of the table (M-005 D-22),
// their fields column names in lower case, sorted by country.
func (t *Table) Addresses() []Address { return t.addresses }

// Prefix returns the prefix of a dump table of t: its name in ASCII
// lower case without the table's suffix (wp_2_ of wp_2_comments).
func (t *Table) Prefix(name string) string {
	return strings.TrimSuffix(LowerASCII(name), t.suffix)
}

// Keys returns the keys of the table, or nil when it is not a table of
// keys.
func (t *Table) Keys() *Keys { return t.keys }

// WhenColumns returns the columns that the table's when blocks test, in
// lower case and sorted, or none when it has no when block.
func (t *Table) WhenColumns() []string { return t.whenCols }

// RowRule returns the rule of a column in a row whose when columns hold
// values, in the order of WhenColumns: the rule of a when block whose
// tests the row meets when it names the column, else the table's rule.
// A rule of the fields of the column's value returns "" and true:
// RowColumn returns its fields.
func (t *Table) RowRule(values []string, column string) (Rule, bool) {
	r, ok := t.RowColumn(values, column)
	return r.Rule, ok
}

// RowColumn returns the rule of a column in a row whose when columns
// hold values, in the order of WhenColumns, as a rule or as the rules of
// the fields of its value: the rule of a when block whose tests the row
// meets when it names the column, else the table's (Column). Two blocks
// that one row can meet never rule a column differently (Load), so the
// rule is the same whichever block gives it.
func (t *Table) RowColumn(values []string, column string) (KeyRule, bool) {
	key := strings.ToLower(column)
	for i := range t.whens {
		b := &t.whens[i]
		if r, ok := b.cols[key]; ok && b.holds(values) {
			return r, true
		}
	}
	return t.Column(column)
}

// WhenRules returns the rules that the when blocks give a column,
// compared without case, in the order of their tests, each a rule or the
// rules of its value's fields; none when no block names it.
func (t *Table) WhenRules(column string) []KeyRule {
	var out []KeyRule
	key := strings.ToLower(column)
	for _, b := range t.whens {
		if r, ok := b.cols[key]; ok {
			out = append(out, r)
		}
	}
	return out
}

// Match is how a table of the dump relates to a pack.
type Match uint8

// The results of Pack.Match.
const (
	// NoRule: the table is not a table of the pack, so no rule applies.
	NoRule Match = iota
	// Matched: the table is a table of the pack, and its rules apply.
	Matched
	// ColumnsUnknown: the table is named like a table of the pack, but
	// the dump gives no column names for it, so whether its rules apply
	// is unknown.
	ColumnsUnknown
)

// Match finds the pack table of a dump table, from its name and its
// column names: those of its CREATE TABLE, else those of the INSERT's
// column list. Empty columns mean that the dump gives neither. With a
// non-empty prefix, only the table named exactly prefix plus suffix
// matches. Among the tables that the name fits and whose match columns
// the dump table holds, the one with the longest suffix is Matched
// (M-006 D-03), whatever the order of the tables and the packs: the
// longer name is the one written for that table. A table whose name
// ends in a suffix and whose columns are unknown is ColumnsUnknown, with
// a prefix too (D-26), for the longest such suffix: whether it is a pack
// table cannot be told, so the run stops rather than guess. The pack
// table is returned for Matched and ColumnsUnknown, and nil for NoRule.
// Two tables of one suffix are merged by Load, so no two fits tie.
func (p *Pack) Match(name, prefix string, columns []string) (*Table, Match) {
	var best *Table
	for _, t := range p.tables {
		if best != nil && len(t.suffix) <= len(best.suffix) {
			continue
		}
		if len(columns) == 0 {
			if t.names(name, "") {
				best = t
			}
			continue
		}
		if t.names(name, prefix) && t.holds(columns) {
			best = t
		}
	}
	switch {
	case best == nil:
		return nil, NoRule
	case len(columns) == 0:
		return best, ColumnsUnknown
	}
	return best, Matched
}

// names reports whether a dump table's name is the table's name: it
// ends in the suffix, or with a prefix it is prefix plus suffix.
func (t *Table) names(name, prefix string) bool {
	name = strings.ToLower(name)
	if prefix != "" {
		return name == strings.ToLower(prefix)+t.suffix
	}
	return strings.HasSuffix(name, t.suffix)
}

// holds reports whether the columns hold every match column.
func (t *Table) holds(columns []string) bool {
	have := make(map[string]bool, len(columns))
	for _, c := range columns {
		have[strings.ToLower(c)] = true
	}
	for _, m := range t.match {
		if !have[m] {
			return false
		}
	}
	return true
}

// builtin holds the built-in packs: core.yaml and the packs that merge
// into it (M-005).
//
//go:embed *.yaml
var builtin embed.FS

// coreFile is the built-in pack that Builtin loads first.
const coreFile = "core.yaml"

// Core returns the core pack, decoded from the embedded core.yaml.
func Core() (*Pack, error) {
	data, err := builtin.ReadFile(coreFile)
	if err == nil {
		var p *Pack
		if p, err = Load(data); err == nil {
			return p, nil
		}
	}
	return nil, fmt.Errorf("core pack: %w", err)
}

// Builtin returns the built-in packs as one pack: core.yaml first, then
// every other embedded pack in the order of its file name, each loaded
// after the ones before it as Load loads several packs.
func Builtin() (*Pack, error) {
	names, err := fs.Glob(builtin, "*.yaml")
	if err != nil {
		return nil, err
	}
	docs := []packDoc{{name: coreFile}}
	for _, name := range names {
		if name != coreFile {
			docs = append(docs, packDoc{name: name})
		}
	}
	for i := range docs {
		if docs[i].data, err = builtin.ReadFile(docs[i].name); err != nil {
			return nil, fmt.Errorf("pack %s: %w", docs[i].name, err)
		}
	}
	return load(docs)
}

// packFile, tableFile, keysFile, and whenFile are the YAML form of a
// pack.
type packFile struct {
	Format int         `yaml:"format"`
	Tables []tableFile `yaml:"tables"`
}

type tableFile struct {
	Suffix   string        `yaml:"suffix"`
	Match    []string      `yaml:"match"`
	User     string        `yaml:"user"`
	Order    string        `yaml:"order"`
	Customer string        `yaml:"customer"`
	Address  []addressFile `yaml:"address"`
	// A column's rule is a scalar (a rule name) or a mapping
	// (serialized: or json:), so each is decoded from its node by
	// ruleOf.
	Columns   map[string]yaml.Node `yaml:"columns"`
	Keys      *keysFile            `yaml:"keys"`
	When      []whenFile           `yaml:"when"`
	Locations *locationsFile       `yaml:"locations"`
}

type keysFile struct {
	Key      string        `yaml:"key"`
	Value    string        `yaml:"value"`
	Customer string        `yaml:"customer"`
	Address  []addressFile `yaml:"address"`
	// A rule is a scalar (a rule name) or a mapping (serialized: or
	// json:), so each is decoded from its node by ruleOf.
	Rules map[string]yaml.Node `yaml:"rules"`
}

type whenFile struct {
	// One column and its value, or match: several columns and their
	// values, each of which a row must hold (M-005 D-47).
	Column string            `yaml:"column"`
	Value  string            `yaml:"value"`
	Match  map[string]string `yaml:"match"`
	// A rule is a scalar (a rule name) or a mapping (serialized: or
	// json:), so each is decoded from its node by ruleOf (M-005 D-30).
	Columns map[string]yaml.Node `yaml:"columns"`
}

// tests returns the columns and values that the block tests, as written:
// its column and value, or its match sorted by column.
func (w whenFile) tests() [][2]string {
	if len(w.Match) == 0 {
		return [][2]string{{w.Column, w.Value}}
	}
	var out [][2]string
	for _, c := range slices.Sorted(maps.Keys(w.Match)) {
		out = append(out, [2]string{c, w.Match[c]})
	}
	return out
}

// label names the block in an error: when <column> is <value>, and each
// other test after "and".
func (w whenFile) label() string {
	var parts []string
	for _, t := range w.tests() {
		parts = append(parts, t[0]+" is "+t[1])
	}
	return "when " + strings.Join(parts, " and ")
}

// sameTests reports whether two blocks test the same columns for the
// same values, the columns compared without case and the values in
// ASCII without case.
func (w whenFile) sameTests(o whenFile) bool {
	key := func(f whenFile) []string {
		var out []string
		for _, t := range f.tests() {
			out = append(out, strings.ToLower(t[0])+"\x00"+LowerASCII(t[1]))
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(key(w), key(o))
}

// packDoc is one pack to load: its YAML and the name that its errors
// start with, "" for none.
type packDoc struct {
	name string
	data []byte
}

func (d packDoc) wrap(err error) error {
	if d.name == "" {
		return err
	}
	return fmt.Errorf("pack %s: %w", d.name, err)
}

// Load decodes a pack from one YAML document, or one pack from several,
// in order: a table of a later document whose suffix is the suffix of a
// table of an earlier one merges into that table (see the package
// comment). It rejects a key that the format does not know, a duplicate
// key, a format other than Format, a rule outside the fixed list, a
// column named twice in any case, a match column without a rule, a
// malformed keys or when block, two key patterns that leave the rule of
// a name to the order of the map, a customer, an address, or a locations
// key that breaks the checks of the package comment, a city or postcode
// rule outside an address, and a column, key, when value, table column,
// address field, or locations key that two documents rule differently,
// so that a mistyped pack fails instead of leaving a column or a key
// without its rule.
func Load(docs ...[]byte) (*Pack, error) {
	if len(docs) == 0 {
		return nil, errors.New("no pack")
	}
	named := make([]packDoc, len(docs))
	for i, data := range docs {
		named[i].data = data
		if len(docs) > 1 {
			named[i].name = fmt.Sprint(i + 1)
		}
	}
	return load(named)
}

func load(docs []packDoc) (*Pack, error) {
	var files []tableFile          // the tables so far, merged
	var tables []*Table            // the table of each file
	bySuffix := map[string][]int{} // the files of earlier packs by suffix in lower case
	for _, d := range docs {
		var f packFile
		if err := yaml.Load(d.data, &f, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
			return nil, d.wrap(err)
		}
		if f.Format != Format {
			return nil, d.wrap(fmt.Errorf("format %d: only format %d is known", f.Format, Format))
		}
		if len(f.Tables) == 0 {
			return nil, d.wrap(errors.New("the pack names no table"))
		}
		var added []tableFile
		for i, tf := range f.Tables {
			at := bySuffix[strings.ToLower(tf.Suffix)]
			if len(at) > 1 {
				return nil, d.wrap(fmt.Errorf("table %d: %s: the suffix of %d tables of earlier packs", i+1, tf.Suffix, len(at)))
			}
			if len(at) == 1 {
				merged, err := mergeTable(files[at[0]], tf)
				if err == nil {
					tables[at[0]], err = newTable(merged)
				}
				if err != nil {
					return nil, d.wrap(fmt.Errorf("table %d: %w", i+1, err))
				}
				files[at[0]] = merged
				continue
			}
			t, err := newTable(tf)
			if err != nil {
				return nil, d.wrap(fmt.Errorf("table %d: %w", i+1, err))
			}
			added = append(added, tf)
			tables = append(tables, t)
		}
		for _, tf := range added {
			suffix := strings.ToLower(tf.Suffix)
			bySuffix[suffix] = append(bySuffix[suffix], len(files))
			files = append(files, tf)
		}
	}
	return &Pack{tables: tables}, nil
}

// mergeTable returns the table base with the rules of add, a table of a
// later pack with base's suffix, or an error when add names match
// columns or rules a column, a key, a when value's column, or a table
// column otherwise than base. The result is checked as any table is.
func mergeTable(base, add tableFile) (tableFile, error) {
	s := base.Suffix
	if len(add.Match) > 0 {
		return tableFile{}, fmt.Errorf("%s: match: a table of an earlier pack keeps its match columns", s)
	}
	out := base
	var err error
	if out.User, err = mergeName(s, "user column", base.User, add.User, strings.ToLower); err != nil {
		return tableFile{}, err
	}
	if out.Order, err = mergeName(s, "order column", base.Order, add.Order, strings.ToLower); err != nil {
		return tableFile{}, err
	}
	if out.Customer, err = mergeName(s, "customer column", base.Customer, add.Customer, strings.ToLower); err != nil {
		return tableFile{}, err
	}
	if out.Locations, err = mergeLocations(s, base.Locations, add.Locations); err != nil {
		return tableFile{}, err
	}
	out.Address = mergeAddresses(base.Address, add.Address, strings.ToLower)
	out.Columns, err = mergeRules(base.Columns, add.Columns, strings.ToLower, func(name string, a, b yaml.Node) error {
		return sameRule(a, b, false, fmt.Sprintf("%s: column %s", s, name))
	})
	if err != nil {
		return tableFile{}, err
	}
	if add.Keys != nil {
		if base.Keys == nil {
			k := *add.Keys
			out.Keys = &k
		} else {
			k := *base.Keys
			if k.Key, err = mergeName(s, "key column", base.Keys.Key, add.Keys.Key, strings.ToLower); err != nil {
				return tableFile{}, err
			}
			if k.Value, err = mergeName(s, "value column", base.Keys.Value, add.Keys.Value, strings.ToLower); err != nil {
				return tableFile{}, err
			}
			if k.Customer, err = mergeName(s, "customer key", base.Keys.Customer, add.Keys.Customer, LowerASCII); err != nil {
				return tableFile{}, err
			}
			k.Address = mergeAddresses(base.Keys.Address, add.Keys.Address, LowerASCII)
			k.Rules, err = mergeRules(base.Keys.Rules, add.Keys.Rules, LowerASCII, func(name string, a, b yaml.Node) error {
				return sameRule(a, b, true, fmt.Sprintf("%s: key %s", s, name))
			})
			if err != nil {
				return tableFile{}, err
			}
			out.Keys = &k
		}
	}
	// A block of add that tests what a block of base tests adds its
	// columns to it; any other is a block of its own, which newTable
	// checks against the others (M-005 D-47).
	out.When = slices.Clone(base.When)
	for _, w := range add.When {
		at := slices.IndexFunc(out.When, w.sameTests)
		if at < 0 || w.checkTests(0) != nil {
			out.When = append(out.When, w)
			continue
		}
		out.When[at].Columns, err = mergeRules(out.When[at].Columns, w.Columns, strings.ToLower, func(name string, a, b yaml.Node) error {
			return sameRule(a, b, false, fmt.Sprintf("%s: %s: column %s", s, w.label(), name))
		})
		if err != nil {
			return tableFile{}, err
		}
	}
	return out, nil
}

// mergeName returns the column or key that base names, or add when base
// names none, and an error when both name one and they differ by fold,
// the comparison of their names.
func mergeName(suffix, what, base, add string, fold func(string) string) (string, error) {
	switch {
	case add == "" || fold(base) == fold(add):
		return base, nil
	case base == "":
		return add, nil
	}
	return "", fmt.Errorf("%s: %s %s: an earlier pack names %s", suffix, what, add, base)
}

// mergeRules returns base with the entries of add whose names, compared
// by fold, base does not have; for a name that both have, same returns
// the error of a different rule.
func mergeRules[V any](base, add map[string]V, fold func(string) string, same func(name string, a, b V) error) (map[string]V, error) {
	out := maps.Clone(base)
	if out == nil {
		out = make(map[string]V, len(add))
	}
	names := make(map[string]string, len(base))
	for name := range base {
		names[fold(name)] = name
	}
	for _, name := range slices.Sorted(maps.Keys(add)) {
		if had, ok := names[fold(name)]; ok {
			if err := same(name, base[had], add[name]); err != nil {
				return nil, err
			}
			continue
		}
		out[name] = add[name]
	}
	return out, nil
}

// sameRule returns an error, which starts with what, when the rules of
// two nodes differ or one is no rule; key tells a key's rule from a
// column's.
func sameRule(a, b yaml.Node, key bool, what string) error {
	ra, err := ruleOf(&a, key)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	rb, err := ruleOf(&b, key)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if !ra.equal(rb) {
		return fmt.Errorf("%s: an earlier pack rules it differently", what)
	}
	return nil
}

func newTable(tf tableFile) (*Table, error) {
	if tf.Suffix == "" {
		return nil, errors.New("no suffix")
	}
	t := &Table{
		suffix:   strings.ToLower(tf.Suffix),
		rules:    make(map[string]KeyRule, len(tf.Columns)),
		user:     strings.ToLower(tf.User),
		order:    strings.ToLower(tf.Order),
		customer: strings.ToLower(tf.Customer),
	}
	if tf.Locations != nil {
		l, err := newLocations(*tf.Locations)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tf.Suffix, err)
		}
		t.locations = l
	}
	// A table of location rules keeps every row as it is, so it needs no
	// column rule (M-005 D-26).
	if len(tf.Columns) == 0 && t.locations == nil {
		return nil, fmt.Errorf("%s: no column rules", tf.Suffix)
	}
	// In sorted order, so that the error of a column named twice is the
	// same on every load.
	for _, column := range slices.Sorted(maps.Keys(tf.Columns)) {
		node := tf.Columns[column]
		if column == "" {
			return nil, fmt.Errorf("%s: a column without a name", tf.Suffix)
		}
		rule, err := ruleOf(&node, false)
		if err != nil {
			return nil, fmt.Errorf("%s: column %s: %w", tf.Suffix, column, err)
		}
		key := strings.ToLower(column)
		if _, dup := t.rules[key]; dup {
			return nil, fmt.Errorf("%s: column %s is named twice", tf.Suffix, column)
		}
		t.rules[key] = rule
	}
	if tf.Keys != nil {
		k, err := t.newKeys(*tf.Keys)
		if err != nil {
			return nil, fmt.Errorf("%s: keys: %w", tf.Suffix, err)
		}
		t.keys = k
	}
	if len(tf.Match) == 0 {
		return nil, fmt.Errorf("%s: no match columns", tf.Suffix)
	}
	for _, m := range tf.Match {
		key := strings.ToLower(m)
		_, ok := t.rules[key]
		if !ok && (t.keys == nil || key != t.keys.value) && (t.locations == nil || !slices.Contains(t.locations.columns(), key)) {
			return nil, fmt.Errorf("%s: match column %s has no rule", tf.Suffix, m)
		}
		t.match = append(t.match, key)
	}
	// The columns that the rows' rules read must be in every matched
	// table: the user and order columns, the keys' columns, and each
	// column that a when block tests.
	need := func(what, column string) error {
		if !slices.Contains(t.match, column) {
			return fmt.Errorf("%s: %s column %s is not a match column", tf.Suffix, what, column)
		}
		return nil
	}
	if t.keys != nil {
		if err := need("key", t.keys.key); err != nil {
			return nil, err
		}
		if err := need("value", t.keys.value); err != nil {
			return nil, err
		}
	}
	if err := t.addWhens(tf.Suffix, tf.When); err != nil {
		return nil, err
	}
	for _, c := range t.whenCols {
		if err := need("when", c); err != nil {
			return nil, err
		}
	}
	if t.order != "" {
		if err := need("order", t.order); err != nil {
			return nil, err
		}
	}
	if t.customer != "" {
		// The run reads the original user ID, and the output keeps it.
		switch {
		case t.order == "":
			return nil, fmt.Errorf("%s: customer column %s: %w", tf.Suffix, tf.Customer, errNoOrder)
		case t.rules[t.customer].Rule != Keep:
			return nil, fmt.Errorf("%s: customer column %s: its column rule must be keep", tf.Suffix, tf.Customer)
		}
		if err := need("customer", t.customer); err != nil {
			return nil, err
		}
	}
	if err := t.addAddresses(tf.Suffix, tf.Address); err != nil {
		return nil, err
	}
	// first-name and last-name take the name of the row's user, else of
	// its order's customer, else a name of their own (D-21); nickname is
	// the user's new login, so only a user column gives it.
	switch {
	case t.user != "":
		if err := need("user", t.user); err != nil {
			return nil, err
		}
	case t.uses(userOnlyRules):
		return nil, fmt.Errorf("%s: nickname without a user column", tf.Suffix)
	}
	if t.locations != nil {
		if err := t.checkLocations(tf.Suffix); err != nil {
			return nil, err
		}
	}
	return t, nil
}

// checkRule reports whether rule is a rule of a column or a field.
func checkRule(rule Rule) error {
	if rule == Remove {
		return errors.New("remove is a rule of a key only")
	}
	if rule == EmptyAll {
		return errors.New("empty-all is a rule of a serialized or JSON field only")
	}
	if !rules[rule] {
		return fmt.Errorf("unknown rule %q", rule)
	}
	return nil
}

// uses reports whether a rule of the table, of a column, a field, a when
// block, or a key, is one of set.
func (t *Table) uses(set map[Rule]bool) bool {
	in := func(kr KeyRule) bool {
		return set[kr.Rule] || slices.ContainsFunc(kr.Fields, func(f Field) bool { return set[f.Rule] })
	}
	for _, kr := range t.rules {
		if in(kr) {
			return true
		}
	}
	for _, b := range t.whens {
		for _, r := range b.cols {
			if in(r) {
				return true
			}
		}
	}
	return t.keys != nil && slices.ContainsFunc(t.keys.all(), in)
}

// addWhens adds the when blocks of a table (M-005 D-47). A block tests
// one column for a value, or several (match), each of which a row must
// hold, and names columns that the table rules, each with a rule or the
// rules of its value's fields (M-005 D-30). One row can meet several
// blocks, so two blocks that one row can meet (no column that both test
// holds two values) must not rule a column differently: no rule wins by
// the order of the blocks or of the packs.
func (t *Table) addWhens(suffix string, blocks []whenFile) error {
	tested := map[string]bool{}
	for i, w := range blocks {
		if err := w.checkTests(i + 1); err != nil {
			return fmt.Errorf("%s: %w", suffix, err)
		}
		for _, wt := range w.tests() {
			tested[strings.ToLower(wt[0])] = true
		}
	}
	t.whenCols = slices.Sorted(maps.Keys(tested))
	for i, w := range blocks {
		label := w.label()
		if slices.ContainsFunc(blocks[:i], w.sameTests) {
			return fmt.Errorf("%s: %s: named twice", suffix, label)
		}
		if len(w.Columns) == 0 {
			return fmt.Errorf("%s: %s: no column rules", suffix, label)
		}
		b := whenBlock{cols: make(map[string]KeyRule, len(w.Columns)), label: label}
		for _, wt := range w.tests() {
			column := strings.ToLower(wt[0])
			b.tests = append(b.tests, whenTest{at: slices.Index(t.whenCols, column), column: column, value: LowerASCII(wt[1])})
		}
		slices.SortFunc(b.tests, func(x, y whenTest) int { return strings.Compare(x.column, y.column) })
		for _, c := range slices.Sorted(maps.Keys(w.Columns)) {
			node := w.Columns[c]
			key := strings.ToLower(c)
			if _, ok := t.rules[key]; !ok {
				return fmt.Errorf("%s: %s: column %s has no table rule", suffix, label, c)
			}
			rule, err := ruleOf(&node, false)
			if err != nil {
				return fmt.Errorf("%s: %s: column %s: %w", suffix, label, c, err)
			}
			if _, dup := b.cols[key]; dup {
				return fmt.Errorf("%s: %s: column %s is named twice", suffix, label, c)
			}
			b.cols[key] = rule
		}
		t.whens = append(t.whens, b)
	}
	slices.SortFunc(t.whens, func(x, y whenBlock) int {
		return slices.CompareFunc(x.tests, y.tests, func(a, b whenTest) int {
			return cmp.Or(strings.Compare(a.column, b.column), strings.Compare(a.value, b.value))
		})
	})
	for i := range t.whens {
		for j := i + 1; j < len(t.whens); j++ {
			a, b := &t.whens[i], &t.whens[j]
			if !a.meets(b) {
				continue
			}
			for _, c := range slices.Sorted(maps.Keys(a.cols)) {
				if r, ok := b.cols[c]; ok && !r.equal(a.cols[c]) {
					return fmt.Errorf("%s: %s and %s: column %s: one row can meet both blocks, which rule it differently", suffix, a.label, b.label, c)
				}
			}
		}
	}
	return nil
}

// checkTests returns an error, which starts with the block's number i,
// when the block tests no column or no value, or gives column and value
// beside match, or match names a column twice in another case.
func (w whenFile) checkTests(i int) error {
	if len(w.Match) == 0 {
		switch {
		case w.Column == "":
			return fmt.Errorf("when %d: no column", i)
		case w.Value == "":
			return fmt.Errorf("when %s: no value", w.Column)
		}
		return nil
	}
	if w.Column != "" || w.Value != "" {
		return fmt.Errorf("when %d: column and value beside match: a block tests one column, or several in match", i)
	}
	seen := map[string]bool{}
	for _, wt := range w.tests() {
		switch c := strings.ToLower(wt[0]); {
		case c == "":
			return fmt.Errorf("when %d: match: no column", i)
		case wt[1] == "":
			return fmt.Errorf("when %d: match: column %s: no value", i, wt[0])
		case seen[c]:
			return fmt.Errorf("when %d: match: column %s is named twice", i, wt[0])
		default:
			seen[c] = true
		}
	}
	return nil
}

// LowerASCII maps A to Z to a to z and keeps every other byte, so that
// a name that is not UTF-8 is never changed into another.
func LowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}
