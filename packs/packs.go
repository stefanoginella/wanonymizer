// Package packs holds the built-in rule packs, embedded as YAML data
// (M-002 D-05), and matches the tables of a dump to their rules (D-07).
//
// A pack names tables by suffix. A table of the dump is a pack table
// when its name ends in the suffix, or with a prefix is exactly the
// prefix plus the suffix, and its columns hold every match column of
// the pack table. Names are compared in ASCII without case, as MySQL
// compares column names, so that a column spelled in another case is
// never missed by its rule.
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

// The rules of a pack. Every rule but keep leaves an empty or NULL
// value as it is (D-10).
const (
	Keep        Rule = "keep"         // the value stays as it is
	Empty       Rule = "empty"        // the value becomes ''
	Login       Rule = "login"        // a new unique login
	Slug        Rule = "slug"         // the slug of the new login
	Email       Rule = "email"        // a new unique address at example.com
	URL         Rule = "url"          // an address under example.com
	DisplayName Rule = "display-name" // the name that the new login is built from
	Password    Rule = "password"     // one fixed value that matches no password
)

var rules = map[Rule]bool{
	Keep: true, Empty: true, Login: true, Slug: true,
	Email: true, URL: true, DisplayName: true, Password: true,
}

// Pack is a decoded rule pack.
type Pack struct {
	tables []*Table
}

// Table is a table of a pack: its suffix, its match columns, and the
// rule of each column it names.
type Table struct {
	suffix string
	match  []string        // in lower case
	rules  map[string]Rule // keyed by the column name in lower case
}

// Suffix returns the suffix that the names of the table's dump tables
// end in, such as "users".
func (t *Table) Suffix() string { return t.suffix }

// Rule returns the rule of a column, compared without case, and false
// when the table names no rule for it: the column is not checked
// (D-09).
func (t *Table) Rule(column string) (Rule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r, ok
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

// packFile and tableFile are the YAML form of a pack.
type packFile struct {
	Format int         `yaml:"format"`
	Tables []tableFile `yaml:"tables"`
}

type tableFile struct {
	Suffix  string          `yaml:"suffix"`
	Match   []string        `yaml:"match"`
	Columns map[string]Rule `yaml:"columns"`
}

// Load decodes a pack from one YAML document. It rejects a key that the
// format does not know, a duplicate key, a format other than Format, a
// rule outside the fixed list, a column named twice in any case, and a
// match column without a rule, so that a mistyped pack fails instead of
// leaving a column without its rule.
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
	t := &Table{suffix: strings.ToLower(tf.Suffix), rules: make(map[string]Rule, len(tf.Columns))}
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
		if !rules[rule] {
			return nil, fmt.Errorf("%s: column %s: unknown rule %q", tf.Suffix, column, rule)
		}
		key := strings.ToLower(column)
		if _, dup := t.rules[key]; dup {
			return nil, fmt.Errorf("%s: column %s is named twice", tf.Suffix, column)
		}
		t.rules[key] = rule
	}
	if len(tf.Match) == 0 {
		return nil, fmt.Errorf("%s: no match columns", tf.Suffix)
	}
	for _, m := range tf.Match {
		key := strings.ToLower(m)
		if _, ok := t.rules[key]; !ok {
			return nil, fmt.Errorf("%s: match column %s has no rule", tf.Suffix, m)
		}
		t.match = append(t.match, key)
	}
	return t, nil
}
