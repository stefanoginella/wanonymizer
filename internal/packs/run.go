package packs

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/replace"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// The reasons to stop. The text of an error is printed, so it never holds a
// part of the dump.
var (
	errNoRoom  = errors.New("a changed serialized value does not fit its column")
	errTooMany = errors.New("too many names of options and keys without a rule")
)

// The dump is not trusted, so there is a limit for the names of keys without
// a rule that stay in memory. It is enough for about 700,000 short names.
const (
	maxNames = 64 << 20 // bytes
	perName  = 64       // bytes that each name needs besides its text
)

// A Run applies a pack to one dump, and counts what happens to it.
type Run struct {
	pack     *Pack
	replacer *replace.Replacer
	show     func(key string) string
	tables   map[*dump.TableRules]*Table
	names    int // the bytes of all names of keys without a rule
}

// A Table says what happened to one table of a dump. It holds no value.
type Table struct {
	Kind string // the name of the table in the pack, such as options
	// Columns are the columns with a rule, in the order of the table. The
	// column with the values of the keys is not one of them.
	Columns []Column
	// ColumnsWithoutRule are all other columns. Their values stay.
	ColumnsWithoutRule []string
	// Keys are the keys with a rule that the table has, and
	// KeysWithoutRule the other ones, both in the order of the dump.
	Keys            []Key
	KeysWithoutRule []Name
}

// A Column is a column with a rule.
type Column struct {
	Name string
	// Rule is the rule for most rows. In some rows, another rule can have
	// changed a value, such as the title of a post with the type user_request.
	Rule    string
	Changed int // the values that are different now
}

// A Key is a key with a rule.
type Key struct {
	Name    string // in the pack, so it can be a pattern
	Rule    string // also remove and serialized
	Rows    int    // in the dump, also the removed ones
	Changed int    // the values that are different now, also those that were not readable
	// NotReadable are the serialized values that became empty, because nobody
	// can tell what is in them.
	NotReadable int
}

// A Name is a key without a rule, in the form that show gave it.
type Name struct {
	Name string
	Rows int
}

// NewRun starts a run. A key without a rule can hold a personal value, and a
// dump can have very many such keys. So show returns the form of a key that a
// report can hold, and keys with the same form count as one. A key that is
// NULL reaches show as an empty text.
func (p *Pack) NewRun(r *replace.Replacer, show func(key string) string) *Run {
	return &Run{pack: p, replacer: r, show: show, tables: map[*dump.TableRules]*Table{}}
}

// Table returns what happened to a table so far. The rules are those that
// Rules returned for it.
func (r *Run) Table(rules *dump.TableRules) *Table { return r.tables[rules] }

// Changed reports whether a value of the table is different now. It does not
// know of removed rows.
func (t *Table) Changed() bool {
	return slices.ContainsFunc(t.Columns, func(c Column) bool { return c.Changed > 0 }) ||
		slices.ContainsFunc(t.Keys, func(k Key) bool { return k.Changed > 0 })
}

// Rules returns the rules for a table with these columns, or nil when the pack
// has none for it.
func (r *Run) Rules(columns []dump.Column) *dump.TableRules {
	places := map[string]int{}
	for i, column := range columns {
		places[fold(column.Name)] = i
	}
	entry := r.pack.entryOf(places)
	if entry == nil {
		return nil
	}
	t := &rows{
		run: r, entry: entry, table: &Table{Kind: entry.name}, columns: columns,
		rules: make([]*rule, len(columns)), counts: make([]int, len(columns)),
		keys: map[*rule]*usedKey{}, names: map[string]int{},
	}
	rules := &dump.TableRules{Users: entry.name == "users", Change: t.change}
	if entry.key != "" {
		t.key, t.value = places[entry.key], places[entry.value]
		rules.Needs = append(rules.Needs, t.key)
	}
	for i, column := range columns {
		name := fold(column.Name)
		t.rules[i] = entry.columns[name]
		switch {
		case t.rules[i] != nil:
			t.counts[i] = len(t.table.Columns)
			t.table.Columns = append(t.table.Columns, Column{Name: column.Name, Rule: t.rules[i].name})
		case entry.value == "" || name != entry.value:
			t.table.ColumnsWithoutRule = append(t.table.ColumnsWithoutRule, column.Name)
		}
	}
	for _, c := range entry.conditions {
		other := placedCondition{column: places[c.column], is: c.is, rules: map[int]*rule{}}
		for name, rule := range c.columns {
			if place, ok := places[name]; ok {
				other.rules[place] = rule
			}
		}
		t.conditions = append(t.conditions, other)
		rules.Needs = append(rules.Needs, other.column)
	}
	r.tables[rules] = t.table
	return rules
}

// rows applies an entry of the pack to the rows of one table. Each list has
// the order of the columns.
type rows struct {
	run        *Run
	entry      *table
	table      *Table
	columns    []dump.Column
	rules      []*rule // nil for a column without a rule, and for the values of the keys
	counts     []int   // the place in table.Columns
	conditions []placedCondition
	key, value int // only for a table of keys
	keys       map[*rule]*usedKey
	names      map[string]int // the place in table.KeysWithoutRule
}

// A placedCondition is a condition with the places of its columns.
type placedCondition struct {
	column int
	is     string
	rules  map[int]*rule
}

// A usedKey is a key of the pack that the table has.
type usedKey struct {
	place  int // in table.Keys
	fields []rewrite.Field
}

func (t *rows) change(row *dump.Row) error {
	if t.entry.key != "" {
		if removed, err := t.changeValue(row); removed || err != nil {
			return err
		}
	}
	for i, r := range t.rulesFor(row) {
		if r == nil || r.change == nil {
			continue
		}
		changed, err := t.set(row, i, r.change)
		if err != nil {
			return err
		}
		if changed {
			t.table.Columns[t.counts[i]].Changed++
		}
	}
	return nil
}

// rulesFor returns the rule for each column of this row.
func (t *rows) rulesFor(row *dump.Row) []*rule {
	rules := t.rules
	for _, c := range t.conditions {
		if text, _ := row.Value(c.column); fold(text) != c.is {
			continue
		}
		rules = slices.Clone(rules)
		for place, other := range c.rules {
			rules[place] = other
		}
	}
	return rules
}

// changeValue applies the rule of the key to its value, or removes the row.
func (t *rows) changeValue(row *dump.Row) (removed bool, err error) {
	name, _ := row.Value(t.key) // A key that is NULL has no name.
	r := t.entry.ruleOf(name)
	if r == nil {
		return false, t.countName(t.run.show(name))
	}
	used := t.keys[r]
	if used == nil {
		used = t.use(r)
	}
	count := &t.table.Keys[used.place]
	count.Rows++
	changed := false
	switch {
	case r.name == "remove":
		row.Remove()
		return true, nil
	case r.fields != nil:
		changed, err = t.setFields(row, used.fields, &count.NotReadable)
	case r.change != nil:
		changed, err = t.set(row, t.value, r.change)
	}
	if changed {
		count.Changed++
	}
	return false, err
}

// use adds a key of the pack that the table has for the first time.
func (t *rows) use(r *rule) *usedKey {
	used := &usedKey{place: len(t.table.Keys)}
	for _, f := range r.fields {
		used.fields = append(used.fields, rewrite.Field{Path: f.path, Change: func(text string) (string, error) {
			if f.change == nil || text == "" {
				return text, nil
			}
			return f.change(t.run.replacer, text, 0) // setFields looks at the length of the whole value.
		}})
	}
	t.table.Keys = append(t.table.Keys, Key{Name: r.key, Rule: r.name})
	t.keys[r] = used
	return used
}

func (t *rows) countName(name string) error {
	place, ok := t.names[name]
	if !ok {
		if t.run.names += len(name) + perName; t.run.names > maxNames {
			return errTooMany
		}
		place = len(t.table.KeysWithoutRule)
		t.names[name] = place
		t.table.KeysWithoutRule = append(t.table.KeysWithoutRule, Name{Name: name})
	}
	t.table.KeysWithoutRule[place].Rows++
	return nil
}

// set changes a cell, and reports whether its value is another one now. An
// empty value stays.
func (t *rows) set(row *dump.Row, column int, change change) (changed bool, err error) {
	value, ok := row.Value(column)
	if !ok || value == "" {
		return false, nil
	}
	newValue, err := change(t.run.replacer, value, cmp.Or(t.columns[column].Length, t.columns[column].Bytes))
	if err != nil || newValue == value {
		return false, err
	}
	row.Set(column, newValue)
	return true, nil
}

// setFields changes the fields of a serialized value. A value that cannot be
// read becomes empty.
func (t *rows) setFields(row *dump.Row, fields []rewrite.Field, notReadable *int) (changed bool, err error) {
	value, ok := row.Value(t.value)
	if !ok || value == "" {
		return false, nil
	}
	oneByte := row.OneByte(t.value)
	newValue, err := changeFields(value, oneByte, fields)
	if errors.Is(err, rewrite.ErrNotReadable) {
		*notReadable++
		newValue, err = "", nil
	}
	if err != nil || newValue == value {
		return false, err
	}
	// PHP cannot read a cut value, so it must fit as a whole. The columns of
	// WordPress for such values can hold 4 GB. Only a table with other types
	// stops here.
	column := t.columns[t.value]
	size := len(newValue)
	if oneByte || column.Length > 0 {
		size = utf8.RuneCountInString(newValue)
	}
	if limit := cmp.Or(column.Length, column.Bytes); limit > 0 && size > limit {
		return false, errNoRoom
	}
	row.Set(t.value, newValue)
	return true, nil
}

// changeFields changes the fields of a serialized value. In a table with a
// one-byte character set, a length in the value has two meanings. It counts
// characters of the dump when WordPress reads the table in this set, and bytes
// when it reads the table as UTF-8. The dump does not say which, so the way
// that fits is the right one. When both fit and give different values, nobody
// can tell what is a personal value, so the value is not readable.
func changeFields(value string, oneByte bool, fields []rewrite.Field) (string, error) {
	changed, err := changeFieldsIn(value, oneByte, fields)
	if !oneByte || utf8.RuneCountInString(value) == len(value) { // Each character is one byte, so both ways are the same.
		return changed, err
	}
	other, otherErr := changeFieldsIn(value, false, fields)
	switch {
	case errors.Is(err, rewrite.ErrNotReadable):
		return other, otherErr
	case !errors.Is(otherErr, rewrite.ErrNotReadable) && changed != other:
		return "", rewrite.ErrNotReadable
	}
	return changed, err
}

// changeFieldsIn is changeFields for one of the two ways. WordPress serializes
// a text that is serialized already one more time, and then the fields are in
// the inner value. Any other text has no field, so it is not readable.
func changeFieldsIn(value string, oneByte bool, fields []rewrite.Field) (string, error) {
	if !isText(value) {
		return rewrite.Serialized(value, oneByte, fields)
	}
	return rewrite.Serialized(value, oneByte, []rewrite.Field{{Change: func(inner string) (string, error) {
		if isText(inner) {
			return "", rewrite.ErrNotReadable
		}
		return rewrite.Serialized(inner, oneByte, fields)
	}}})
}

func isText(serialized string) bool {
	return strings.HasPrefix(serialized, "s:") || strings.HasPrefix(serialized, "S:")
}
