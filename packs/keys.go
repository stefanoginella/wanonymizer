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

// prefixMark is the placeholder of the table's own prefix at the start
// of a key name.
const prefixMark = "{prefix}"

// Keys are the rules of a table of keys and values: the rule of a row's
// value comes from the key in the row's key column.
type Keys struct {
	suffix   string
	key      string             // the key column in lower case
	value    string             // the value column in lower case
	exact    map[string]KeyRule // keyed by the name in lower case
	patterns []pattern          // the longest first
}

// KeyRule is the rule of a key's value, or of a column's: a rule, or
// the rules of the fields of its PHP-serialized or JSON value.
type KeyRule struct {
	// Rule is the rule of the value: a column rule, or Remove for a
	// key; "" when Fields holds the rules.
	Rule Rule
	// Fields are the rules of the fields of a serialized or JSON value,
	// sorted by path; nil when Rule holds the rule.
	Fields []Field
	// JSON tells that Fields are of a JSON value (json:), not of a
	// PHP-serialized one (serialized:) (M-005 D-15).
	JSON bool
}

// equal reports whether two rules are the same.
func (r KeyRule) equal(o KeyRule) bool {
	return r.Rule == o.Rule && r.JSON == o.JSON && slices.Equal(r.Fields, o.Fields)
}

// Field is the rule of the strings at a path inside a serialized or
// JSON value: keys joined by ".", and * for each element.
type Field struct {
	Path string
	Rule Rule
}

// pattern is a key name with * or {prefix}.
type pattern struct {
	name   string // as written, in lower case
	prefix bool   // the name starts with {prefix}
	glob   string // the name after {prefix}, in lower case
	length int    // the characters other than * and {prefix}
	rule   KeyRule
}

// Key returns the key column, in lower case.
func (k *Keys) Key() string { return k.key }

// Value returns the value column, in lower case.
func (k *Keys) Value() string { return k.value }

// Rule returns the rule of a key in the dump table named table, and
// false when no name of the rules matches it: the row has no rule. An
// exact name wins over a pattern, and a longer pattern over a shorter
// one; {prefix} is the table's name without the pack table's suffix.
func (k *Keys) Rule(table, key string) (KeyRule, bool) {
	key = lowerASCII(key)
	if r, ok := k.exact[key]; ok {
		return r, true
	}
	table = lowerASCII(table)
	prefix := strings.TrimSuffix(table, k.suffix)
	for _, p := range k.patterns {
		rest := key
		if p.prefix {
			var ok bool
			if rest, ok = strings.CutPrefix(key, prefix); !ok {
				continue
			}
		}
		if globMatch(p.glob, rest) {
			return p.rule, true
		}
	}
	return KeyRule{}, false
}

// all returns every rule of the keys.
func (k *Keys) all() []KeyRule {
	out := slices.Collect(maps.Values(k.exact))
	for _, p := range k.patterns {
		out = append(out, p.rule)
	}
	return out
}

func (t *Table) newKeys(kf keysFile) (*Keys, error) {
	if kf.Key == "" {
		return nil, errors.New("no key column")
	}
	if kf.Value == "" {
		return nil, errors.New("no value column")
	}
	k := &Keys{
		suffix: t.suffix,
		key:    strings.ToLower(kf.Key),
		value:  strings.ToLower(kf.Value),
		exact:  make(map[string]KeyRule),
	}
	if k.key == k.value {
		return nil, fmt.Errorf("key column %s is the value column", kf.Key)
	}
	if r, ok := t.rules[k.key]; !ok || r.Rule != Keep {
		return nil, fmt.Errorf("key column %s: its column rule must be keep", kf.Key)
	}
	if _, ok := t.rules[k.value]; ok {
		return nil, fmt.Errorf("value column %s: the keys rule it, so it has no column rule", kf.Value)
	}
	seen := make(map[string]string) // a name in lower case: as written
	for _, name := range slices.Sorted(maps.Keys(kf.Rules)) {
		node := kf.Rules[name]
		if name == "" {
			return nil, errors.New("a key without a name")
		}
		lower := lowerASCII(name)
		if first, dup := seen[lower]; dup {
			return nil, fmt.Errorf("key %s is named twice (%s)", name, first)
		}
		seen[lower] = name
		rule, err := ruleOf(&node, true)
		if err != nil {
			return nil, fmt.Errorf("key %s: %w", name, err)
		}
		glob, hasPrefix := strings.CutPrefix(lower, prefixMark)
		if strings.ContainsAny(glob, "{}") {
			return nil, fmt.Errorf("key %s: { and } only in a leading %s", name, prefixMark)
		}
		if !hasPrefix && !strings.Contains(glob, "*") {
			k.exact[lower] = rule
			continue
		}
		k.patterns = append(k.patterns, pattern{
			name:   lower,
			prefix: hasPrefix,
			glob:   glob,
			length: len(glob) - strings.Count(glob, "*"),
			rule:   rule,
		})
	}
	slices.SortStableFunc(k.patterns, func(a, b pattern) int { return cmp.Compare(b.length, a.length) })
	for i, a := range k.patterns {
		for _, b := range k.patterns[i+1:] {
			if a.length == b.length && globsMeet(a.anyGlob(), b.anyGlob()) {
				return nil, fmt.Errorf("keys %s and %s are patterns of one length that can match one name", a.name, b.name)
			}
		}
	}
	return k, nil
}

// anyGlob is the pattern with {prefix} as *, since a table's prefix can
// be any run of characters.
func (p pattern) anyGlob() string {
	if p.prefix {
		return "*" + p.glob
	}
	return p.glob
}

// ruleOf decodes the rule of a key, or of a column when key is false: a
// rule name (remove only for a key), or a mapping whose one key,
// serialized or json, maps each field path to a rule.
func ruleOf(n *yaml.Node, key bool) (KeyRule, error) {
	switch n.Kind {
	case yaml.ScalarNode:
		rule := Rule(n.Value)
		if !key || rule != Remove {
			if err := checkRule(rule); err != nil {
				return KeyRule{}, err
			}
		}
		return KeyRule{Rule: rule}, nil
	case yaml.MappingNode:
	default:
		return KeyRule{}, errors.New("not a rule")
	}
	for i := 0; i < len(n.Content); i += 2 {
		if k := n.Content[i].Value; k != "serialized" && k != "json" {
			return KeyRule{}, fmt.Errorf("unknown key %q", k)
		}
	}
	if len(n.Content) != 2 {
		return KeyRule{}, errors.New("not a rule: one of serialized and json")
	}
	form := n.Content[0].Value
	fields := n.Content[1]
	if fields.Kind != yaml.MappingNode || len(fields.Content) == 0 {
		return KeyRule{}, fmt.Errorf("%s: no field rules", form)
	}
	var out []Field
	for i := 0; i+1 < len(fields.Content); i += 2 {
		path, value := fields.Content[i], fields.Content[i+1]
		if value.Kind != yaml.ScalarNode {
			return KeyRule{}, fmt.Errorf("%s: %s: not a rule", form, path.Value)
		}
		if err := checkPath(path.Value); err != nil {
			return KeyRule{}, fmt.Errorf("%s: %w", form, err)
		}
		rule := Rule(value.Value)
		if rule != EmptyAll {
			if err := checkRule(rule); err != nil {
				return KeyRule{}, fmt.Errorf("%s: %s: %w", form, path.Value, err)
			}
		}
		out = append(out, Field{Path: path.Value, Rule: rule})
	}
	slices.SortFunc(out, func(a, b Field) int { return strings.Compare(a.Path, b.Path) })
	for i, a := range out {
		for _, b := range out[i+1:] {
			if pathsMeet(a.Path, b.Path) {
				return KeyRule{}, fmt.Errorf("%s: paths %s and %s can name one field", form, a.Path, b.Path)
			}
		}
	}
	return KeyRule{Fields: out, JSON: form == "json"}, nil
}

// checkPath reports whether a field path is keys joined by ".", each
// non-empty, with * only as a whole part.
func checkPath(path string) error {
	for _, part := range strings.Split(path, ".") {
		if part == "" {
			return fmt.Errorf("path %q: an empty part", path)
		}
		if part != "*" && strings.Contains(part, "*") {
			return fmt.Errorf("path %q: * only as a whole part", path)
		}
	}
	return nil
}

// pathsMeet reports whether two paths can name one field, or one field
// and a field inside it: part by part, as far as the shorter goes, each
// pair is equal or holds a *.
func pathsMeet(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(pa), len(pb)) {
		if pa[i] != pb[i] && pa[i] != "*" && pb[i] != "*" {
			return false
		}
	}
	return true
}

// globMatch reports whether name matches the glob, where * is any run
// of bytes.
func globMatch(glob, name string) bool {
	g, n := 0, 0
	star, mark := -1, 0
	for n < len(name) {
		switch {
		case g < len(glob) && glob[g] == '*':
			star, mark = g, n
			g++
		case g < len(glob) && glob[g] == name[n]:
			g++
			n++
		case star >= 0:
			g = star + 1
			mark++
			n = mark
		default:
			return false
		}
	}
	for g < len(glob) && glob[g] == '*' {
		g++
	}
	return g == len(glob)
}

// globsMeet reports whether one name can match both globs.
func globsMeet(a, b string) bool {
	type state struct{ i, j int }
	seen := make(map[state]bool)
	var meet func(i, j int) bool
	meet = func(i, j int) bool {
		s := state{i, j}
		if done, ok := seen[s]; ok {
			return done
		}
		seen[s] = false
		var ok bool
		switch {
		case i == len(a) && j == len(b):
			ok = true
		case i < len(a) && a[i] == '*':
			// a's * matches nothing more, or also the next of b.
			ok = meet(i+1, j) || j < len(b) && meet(i, j+1)
		case j < len(b) && b[j] == '*':
			ok = meet(i, j+1) || i < len(a) && meet(i+1, j)
		case i < len(a) && j < len(b):
			ok = a[i] == b[j] && meet(i+1, j+1)
		}
		seen[s] = ok
		return ok
	}
	return meet(0, 0)
}
