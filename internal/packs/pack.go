// Package packs reads packs, which are the files with the rules for the tables
// of WordPress, and applies a pack to the rows of a dump. The comment at the
// top of packs/wordpress.yaml describes the format.
package packs

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/stefanoginella/wanonymizer/internal/replace"
	builtin "github.com/stefanoginella/wanonymizer/packs"
)

// A Pack has the rules of one file.
type Pack struct {
	tables []*table
}

// A table is one entry of a pack. Its columns and keys have the form of fold.
type table struct {
	name       string
	match      []string // in the order of the letters
	columns    map[string]*rule
	conditions []condition
	key, value string           // the columns of a table of keys, else empty
	keys       map[string]*rule // by the exact key
	patterns   []*rule          // the longest first
}

// A condition has other rules for the rows with this text in a column.
type condition struct {
	column, is string
	columns    map[string]*rule
}

// A rule says what happens to a value. Its name is keep, empty, remove, name,
// password, email, url, ip, browser, or serialized.
type rule struct {
	name   string
	change change  // nil for a value that stays, and for a serialized one
	fields []field // of a serialized value, in the order in which they win
	key    string  // the key as the pack has it, or the pattern
	form   string  // the key in the form of fold
}

type change func(r *replace.Replacer, value string, limit int) (string, error)

type field struct {
	path   string
	change change
}

var changes = map[string]change{
	"keep":     nil,
	"empty":    func(*replace.Replacer, string, int) (string, error) { return "", nil },
	"remove":   nil,
	"name":     (*replace.Replacer).Name,
	"password": (*replace.Replacer).Password,
	"email":    (*replace.Replacer).Email,
	"url":      (*replace.Replacer).URL,
	"ip":       (*replace.Replacer).IP,
	"browser":  (*replace.Replacer).Browser,
}

// WordPress returns the built-in pack for the tables of WordPress.
func WordPress() (*Pack, error) { return Load("packs/wordpress.yaml", builtin.WordPress) }

// Load reads the text of a pack, and stops at the first mistake in it: a rule
// that it left out would let a personal value through. The file is only for
// the error, which also names the line.
func Load(file string, text []byte) (pack *Pack, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case mistake:
			pack, err = nil, fmt.Errorf("%s: line %d: %s", file, p.line, p.text)
		default:
			panic(p)
		}
	}()
	var document yaml.Node
	if err := yaml.Load(text, &document); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return readPack(document.Content[0]), nil
}

// A mistake is the value of the panic that ends Load.
type mistake struct {
	line int
	text string
}

func fail(node *yaml.Node, format string, arguments ...any) {
	panic(mistake{node.Line, fmt.Sprintf(format, arguments...)})
}

func readPack(node *yaml.Node) *Pack {
	fields := fieldsOf(node, []string{"format", "name", "tables"})
	if format := textOf(fields["format"]); format != "1" {
		fail(fields["format"], "the format %q is not known", format)
	}
	textOf(fields["name"])
	pack := &Pack{}
	for _, entry := range listOf(fields["tables"]) {
		t := readTable(entry)
		for _, other := range pack.tables {
			if slices.Equal(other.match, t.match) {
				fail(entry, "the tables %q and %q have the same columns", other.name, t.name)
			}
		}
		pack.tables = append(pack.tables, t)
	}
	return pack
}

func readTable(node *yaml.Node) *table {
	fields := fieldsOf(node, []string{"table", "match", "columns"}, "keys", "when")
	t := &table{name: textOf(fields["table"]), columns: columnsOf(fields["columns"]), keys: map[string]*rule{}}
	match := listOf(fields["match"])
	for _, column := range match {
		name := fold(textOf(column))
		if slices.Contains(t.match, name) {
			fail(column, "the column %q stands here two times", column.Value)
		}
		t.match = append(t.match, name)
	}
	slices.Sort(t.match)
	if keys := fields["keys"]; keys != nil {
		t.readKeys(keys)
	}
	if when := fields["when"]; when != nil {
		for _, entry := range listOf(when) {
			t.conditions = append(t.conditions, t.conditionOf(entry))
		}
	}
	for _, column := range match {
		if name := fold(column.Value); t.columns[name] == nil && name != t.value {
			fail(column, "the column %q has no rule", column.Value)
		}
	}
	return t
}

// matched reads the name of a column that decides what happens to a row. Each
// table of the entry must have it.
func (t *table) matched(node *yaml.Node) string {
	name := fold(textOf(node))
	if !slices.Contains(t.match, name) {
		fail(node, "the column %q is not in match", node.Value)
	}
	return name
}

func (t *table) readKeys(node *yaml.Node) {
	fields := fieldsOf(node, []string{"name", "value"}, "rules")
	t.key, t.value = t.matched(fields["name"]), t.matched(fields["value"])
	if t.columns[t.value] != nil || t.key == t.value {
		fail(fields["value"], "the column %q has two rules", fields["value"].Value)
	}
	if fields["rules"] == nil {
		return
	}
	for _, p := range pairsOf(fields["rules"], fold) {
		r := keyRuleOf(p.value)
		r.key, r.form = p.key.Value, p.name
		if strings.Contains(p.name, "*") {
			t.patterns = append(t.patterns, r)
		} else {
			t.keys[p.name] = r
		}
	}
	slices.SortStableFunc(t.patterns, func(a, b *rule) int { return cmp.Compare(len(b.form), len(a.form)) })
}

func (t *table) conditionOf(node *yaml.Node) condition {
	fields := fieldsOf(node, []string{"column", "is", "columns"})
	c := condition{t.matched(fields["column"]), fold(textOf(fields["is"])), columnsOf(fields["columns"])}
	for _, p := range pairsOf(fields["columns"], fold) {
		if t.columns[p.name] == nil {
			fail(p.key, "the column %q has no rule for the other rows", p.key.Value)
		}
	}
	return c
}

func columnsOf(node *yaml.Node) map[string]*rule {
	columns := map[string]*rule{}
	for _, p := range pairsOf(node, fold) {
		columns[p.name] = valueRuleOf(p.value)
	}
	return columns
}

// keyRuleOf reads the rule of a key.
func keyRuleOf(node *yaml.Node) *rule {
	if node.Kind != yaml.MappingNode {
		return ruleOf(node)
	}
	r := &rule{name: "serialized"}
	for _, p := range pairsOf(fieldsOf(node, []string{r.name})[r.name], exact) {
		if slices.Contains(strings.Split(p.name, "."), "") {
			fail(p.key, "the path %q has an empty part", p.name)
		}
		r.fields = append(r.fields, field{p.name, valueRuleOf(p.value).change})
	}
	// Two paths can lead to the same text, and then the first one wins: the
	// one with fewer *, and then the one that is longer.
	slices.SortFunc(r.fields, func(a, b field) int {
		return cmp.Or(cmp.Compare(strings.Count(a.path, "*"), strings.Count(b.path, "*")),
			cmp.Compare(len(b.path), len(a.path)), cmp.Compare(a.path, b.path))
	})
	return r
}

// valueRuleOf reads a rule that cannot remove the row.
func valueRuleOf(node *yaml.Node) *rule {
	r := ruleOf(node)
	if r.name == "remove" {
		fail(node, "only a key can have the rule remove")
	}
	return r
}

func ruleOf(node *yaml.Node) *rule {
	name := textOf(node)
	change, ok := changes[name]
	if !ok {
		fail(node, "the rule %q is not known", name)
	}
	return &rule{name: name, change: change}
}

func textOf(node *yaml.Node) string {
	if node.Kind != yaml.ScalarNode || node.Value == "" {
		fail(node, "a text is missing")
	}
	return node.Value
}

func listOf(node *yaml.Node) []*yaml.Node {
	if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		fail(node, "a list is missing")
	}
	return node.Content
}

// A pair is a name with its value.
type pair struct {
	name       string // in the form in which two names are the same
	key, value *yaml.Node
}

func pairsOf(node *yaml.Node, form func(name string) string) []pair {
	if node.Kind != yaml.MappingNode || len(node.Content) == 0 {
		fail(node, "names with their values are missing")
	}
	var pairs []pair
	for i := 0; i < len(node.Content); i += 2 {
		p := pair{form(textOf(node.Content[i])), node.Content[i], node.Content[i+1]}
		if slices.ContainsFunc(pairs, func(other pair) bool { return other.name == p.name }) {
			fail(p.key, "the name %q stands here two times", p.key.Value)
		}
		pairs = append(pairs, p)
	}
	return pairs
}

// fieldsOf reads the fields of a part of the format, by their name. Only an
// optional one can be missing.
func fieldsOf(node *yaml.Node, needed []string, optional ...string) map[string]*yaml.Node {
	fields := map[string]*yaml.Node{}
	for _, p := range pairsOf(node, exact) {
		if !slices.Contains(needed, p.name) && !slices.Contains(optional, p.name) {
			fail(p.key, "the field %q is not known", p.name)
		}
		fields[p.name] = p.value
	}
	for _, name := range needed {
		if fields[name] == nil {
			fail(node, "the field %q is missing", name)
		}
	}
	return fields
}

func exact(name string) string { return name }

// fold returns the form of a column, a key, or the text of a condition in
// which two of them are compared. For the database, letter case and spaces at
// the end make no difference, so WordPress also finds the key Auth_Key. The
// database also reads é as e. This is left out, because no program writes a
// key of WordPress in this way: such a key has no rule, and the report says so.
func fold(name string) string { return strings.TrimRight(strings.ToLower(name), " ") }

// entryOf returns the entry for a table with these columns, or nil. When the
// columns fit several entries, it is the one that has the columns of all.
func (p *Pack) entryOf(columns map[string]int) *table {
	var best *table
	var others []*table
	for _, t := range p.tables {
		if slices.ContainsFunc(t.match, func(name string) bool { _, ok := columns[name]; return !ok }) {
			continue
		}
		if best == nil || len(t.match) > len(best.match) {
			best = t
		}
		others = append(others, t)
	}
	for _, t := range others {
		if slices.ContainsFunc(t.match, func(name string) bool { return !slices.Contains(best.match, name) }) {
			return nil
		}
	}
	return best
}

// ruleOf returns the rule for a key, or nil.
func (t *table) ruleOf(key string) *rule {
	key = fold(key)
	if r := t.keys[key]; r != nil {
		return r
	}
	for _, r := range t.patterns {
		if fits(r.form, key) {
			return r
		}
	}
	return nil
}

// fits reports whether a key has the form of a pattern, in which a * stands
// for any text.
func fits(pattern, key string) bool {
	start, rest, isPattern := strings.Cut(pattern, "*")
	if !isPattern {
		return key == pattern
	}
	key, ok := strings.CutPrefix(key, start)
	if !ok {
		return false
	}
	for {
		part, after, more := strings.Cut(rest, "*")
		if !more {
			return strings.HasSuffix(key, part)
		}
		i := strings.Index(key, part)
		if i < 0 {
			return false
		}
		key, rest = key[i+len(part):], after
	}
}
