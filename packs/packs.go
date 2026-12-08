// Package packs holds the built-in rule packs, embedded as YAML data
// (M-002 D-05), and matches the tables of a dump to their rules (D-07).
//
// A pack names tables by suffix. A table of the dump is a pack table
// when its name ends in the suffix, or with a prefix is exactly the
// prefix plus the suffix, and its columns hold every match column of
// the pack table. Names are compared in ASCII without case, as MySQL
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
//     pass keys each user's new names by (M-003 D-09).
//   - keys: a table of keys and values, such as usermeta: the key
//     column, the value column, and rules, a map from a key name to the
//     rule of the value in a row with that key. A name matches exactly,
//     or as a pattern: * stands for any run of characters, and a
//     leading {prefix} for the table's own prefix ({prefix}capabilities
//     is wp_2_capabilities in wp_2_usermeta). An exact name wins over a
//     pattern, and a pattern with more characters other than * and
//     {prefix} wins over one with fewer; Load rejects two patterns of
//     the same length that can match one name, so a pack never depends
//     on the order of its map. A key's rule is a column rule, remove
//     (the row leaves the output), or serialized: a map from a field
//     path inside the PHP-serialized value (keys joined by ".", * for
//     each element) to a column rule. A path part compares with its key
//     byte for byte, with case, so a key that holds a "." or is "*"
//     cannot be named on its own. A field's rule can also be empty-all,
//     which empties every string under the path, whatever its shape.
//     A row whose key matches no rule has no rule.
//   - when: blocks of a column, a value, and columns, the rules that
//     replace the table's rules in a row where that column holds that
//     value.
//
// Key names and when values are compared in ASCII without case, like
// column names. Unknown keys are rejected, so that a mistyped pack
// fails to load.
package packs

import (
	_ "embed"
	"errors"
	"fmt"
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

	// EmptyAll empties every string under a field's path, whatever the
	// shape there, and keeps its keys, numbers, booleans, nulls, and
	// structure: a rule of a serialized field only (report D-44).
	EmptyAll Rule = "empty-all"
)

// rules are the rules of a column, and of a field of a serialized
// value. Remove is not one: only a key's rule can remove its row; nor
// is EmptyAll, which only a serialized field takes.
var rules = map[Rule]bool{
	Keep: true, Empty: true, Login: true, Slug: true,
	Email: true, URL: true, DisplayName: true, Password: true,
	FirstName: true, LastName: true, Nickname: true, Name: true,
	IP: true, Filler: true, PostPassword: true, EmptyList: true,
}

// userRules take their value from the row's user, so a table that uses
// one names its user column.
var userRules = map[Rule]bool{FirstName: true, LastName: true, Nickname: true}

// Pack is a decoded rule pack.
type Pack struct {
	tables []*Table
}

// Table is a table of a pack: its suffix, its match columns, the rule
// of each column it names, and its keys and when blocks.
type Table struct {
	suffix string
	match  []string        // in lower case
	rules  map[string]Rule // keyed by the column name in lower case
	user   string          // the user column in lower case, or ""
	keys   *Keys
	when   string                     // the column of the when blocks in lower case, or ""
	whens  map[string]map[string]Rule // keyed by the value, then the column, in lower case
}

// Rule returns the rule of a column, compared without case, and false
// when the table names no rule for it: the column is not checked
// (D-09). The value column of the table's keys has no column rule.
func (t *Table) Rule(column string) (Rule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r, ok
}

// User returns the column that holds the row's user ID, in lower case,
// or "" when the table names none.
func (t *Table) User() string { return t.user }

// Prefix returns the prefix of a dump table of t: its name in ASCII
// lower case without the table's suffix (wp_2_ of wp_2_comments).
func (t *Table) Prefix(name string) string {
	return strings.TrimSuffix(lowerASCII(name), t.suffix)
}

// Keys returns the keys of the table, or nil when it is not a table of
// keys.
func (t *Table) Keys() *Keys { return t.keys }

// When returns the column that the table's when blocks test, in lower
// case, or "" when it has none.
func (t *Table) When() string { return t.when }

// RowRule returns the rule of a column in a row whose When column holds
// value: the rule of the when block of that value when it names the
// column, else the table's rule.
func (t *Table) RowRule(value, column string) (Rule, bool) {
	if cols, ok := t.whens[lowerASCII(value)]; ok {
		if r, ok := cols[strings.ToLower(column)]; ok {
			return r, true
		}
	}
	return t.Rule(column)
}

// WhenRules returns the rules that the when blocks give a column,
// compared without case, in the order of their values; none when no
// block names it.
func (t *Table) WhenRules(column string) []Rule {
	var out []Rule
	key := strings.ToLower(column)
	for _, value := range slices.Sorted(maps.Keys(t.whens)) {
		if r, ok := t.whens[value][key]; ok {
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
// matches. A table whose name ends in a suffix and whose columns are
// unknown is ColumnsUnknown, with a prefix too (D-26): whether it is a
// pack table cannot be told, so the run stops rather than guess. The
// pack table is returned for Matched and ColumnsUnknown, and nil for
// NoRule.
func (p *Pack) Match(name, prefix string, columns []string) (*Table, Match) {
	var named *Table
	for _, t := range p.tables {
		if len(columns) == 0 {
			if named == nil && t.names(name, "") {
				named = t
			}
			continue
		}
		if t.names(name, prefix) && t.holds(columns) {
			return t, Matched
		}
	}
	if named != nil {
		return named, ColumnsUnknown
	}
	return nil, NoRule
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

//go:embed core.yaml
var coreYAML []byte

// Core returns the core pack, decoded from the embedded core.yaml.
func Core() (*Pack, error) {
	p, err := Load(coreYAML)
	if err != nil {
		return nil, fmt.Errorf("core pack: %w", err)
	}
	return p, nil
}

// packFile, tableFile, keysFile, and whenFile are the YAML form of a
// pack.
type packFile struct {
	Format int         `yaml:"format"`
	Tables []tableFile `yaml:"tables"`
}

type tableFile struct {
	Suffix  string          `yaml:"suffix"`
	Match   []string        `yaml:"match"`
	User    string          `yaml:"user"`
	Columns map[string]Rule `yaml:"columns"`
	Keys    *keysFile       `yaml:"keys"`
	When    []whenFile      `yaml:"when"`
}

type keysFile struct {
	Key   string `yaml:"key"`
	Value string `yaml:"value"`
	// A rule is a scalar (a rule name) or a mapping (serialized:), so
	// each is decoded from its node by keyRuleOf.
	Rules map[string]yaml.Node `yaml:"rules"`
}

type whenFile struct {
	Column  string          `yaml:"column"`
	Value   string          `yaml:"value"`
	Columns map[string]Rule `yaml:"columns"`
}

// Load decodes a pack from one YAML document. It rejects a key that the
// format does not know, a duplicate key, a format other than Format, a
// rule outside the fixed list, a column named twice in any case, a
// match column without a rule, a malformed keys or when block, and two
// key patterns that leave the rule of a name to the order of the map,
// so that a mistyped pack fails instead of leaving a column or a key
// without its rule.
func Load(data []byte) (*Pack, error) {
	var f packFile
	if err := yaml.Load(data, &f, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
		return nil, err
	}
	if f.Format != Format {
		return nil, fmt.Errorf("format %d: only format %d is known", f.Format, Format)
	}
	if len(f.Tables) == 0 {
		return nil, errors.New("the pack names no table")
	}
	p := &Pack{}
	for i, tf := range f.Tables {
		t, err := newTable(tf)
		if err != nil {
			return nil, fmt.Errorf("table %d: %w", i+1, err)
		}
		p.tables = append(p.tables, t)
	}
	return p, nil
}

func newTable(tf tableFile) (*Table, error) {
	if tf.Suffix == "" {
		return nil, errors.New("no suffix")
	}
	t := &Table{
		suffix: strings.ToLower(tf.Suffix),
		rules:  make(map[string]Rule, len(tf.Columns)),
		user:   strings.ToLower(tf.User),
	}
	if len(tf.Columns) == 0 {
		return nil, fmt.Errorf("%s: no column rules", tf.Suffix)
	}
	// In sorted order, so that the error of a column named twice is the
	// same on every load.
	for _, column := range slices.Sorted(maps.Keys(tf.Columns)) {
		rule := tf.Columns[column]
		if column == "" {
			return nil, fmt.Errorf("%s: a column without a name", tf.Suffix)
		}
		if err := checkRule(rule); err != nil {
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
		if !ok && (t.keys == nil || key != t.keys.value) {
			return nil, fmt.Errorf("%s: match column %s has no rule", tf.Suffix, m)
		}
		t.match = append(t.match, key)
	}
	// The columns that the rows' rules read must be in every matched
	// table: the user column, the keys' columns, and the when column.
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
	if t.when != "" {
		if err := need("when", t.when); err != nil {
			return nil, err
		}
	}
	if t.user != "" {
		if err := need("user", t.user); err != nil {
			return nil, err
		}
	} else if t.usesUser() {
		return nil, fmt.Errorf("%s: a rule of the row's user (first-name, last-name, nickname) without a user column", tf.Suffix)
	}
	return t, nil
}

// checkRule reports whether rule is a rule of a column or a field.
func checkRule(rule Rule) error {
	if rule == Remove {
		return errors.New("remove is a rule of a key only")
	}
	if rule == EmptyAll {
		return errors.New("empty-all is a rule of a serialized field only")
	}
	if !rules[rule] {
		return fmt.Errorf("unknown rule %q", rule)
	}
	return nil
}

// usesUser reports whether a rule of the table takes its value from the
// row's user.
func (t *Table) usesUser() bool {
	for _, r := range t.rules {
		if userRules[r] {
			return true
		}
	}
	for _, cols := range t.whens {
		for _, r := range cols {
			if userRules[r] {
				return true
			}
		}
	}
	if t.keys != nil {
		for _, kr := range t.keys.all() {
			if userRules[kr.Rule] {
				return true
			}
			for _, f := range kr.Fields {
				if userRules[f.Rule] {
					return true
				}
			}
		}
	}
	return false
}

// addWhens adds the when blocks of a table. Every block tests one
// column, so at most one block applies to a row, and each names columns
// that the table rules.
func (t *Table) addWhens(suffix string, blocks []whenFile) error {
	for i, w := range blocks {
		if w.Column == "" {
			return fmt.Errorf("%s: when %d: no column", suffix, i+1)
		}
		column := strings.ToLower(w.Column)
		if t.when != "" && column != t.when {
			return fmt.Errorf("%s: when %d: column %s: every when block of a table tests one column", suffix, i+1, w.Column)
		}
		t.when = column
		if w.Value == "" {
			return fmt.Errorf("%s: when %s: no value", suffix, w.Column)
		}
		value := lowerASCII(w.Value)
		if _, dup := t.whens[value]; dup {
			return fmt.Errorf("%s: when %s is %s: named twice", suffix, w.Column, w.Value)
		}
		if len(w.Columns) == 0 {
			return fmt.Errorf("%s: when %s is %s: no column rules", suffix, w.Column, w.Value)
		}
		cols := make(map[string]Rule, len(w.Columns))
		for _, c := range slices.Sorted(maps.Keys(w.Columns)) {
			rule := w.Columns[c]
			key := strings.ToLower(c)
			if _, ok := t.rules[key]; !ok {
				return fmt.Errorf("%s: when %s is %s: column %s has no table rule", suffix, w.Column, w.Value, c)
			}
			if err := checkRule(rule); err != nil {
				return fmt.Errorf("%s: when %s is %s: column %s: %w", suffix, w.Column, w.Value, c, err)
			}
			if _, dup := cols[key]; dup {
				return fmt.Errorf("%s: when %s is %s: column %s is named twice", suffix, w.Column, w.Value, c)
			}
			cols[key] = rule
		}
		if t.whens == nil {
			t.whens = make(map[string]map[string]Rule)
		}
		t.whens[value] = cols
	}
	return nil
}

// lowerASCII maps A to Z to a to z and keeps every other byte, so that
// a name that is not UTF-8 is never changed into another.
func lowerASCII(s string) string {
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
