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
	suffix string
	key    string // the key column in lower case
	value  string // the value column in lower case
	// tiers are the key rules, by name: those of a project's config
	// first, which come before the packs' (M-006 D-02), then the packs';
	// without a config, the first tier is empty.
	tiers     [2]keyTier
	customer  string // the customer key in lower case, or ""
	addresses []Address
}

// keyTier is a set of key rules, which picks one rule for a key name.
type keyTier struct {
	exact    map[string]KeyRule // keyed by the name in lower case
	patterns []pattern          // the longest first
}

// rule returns the rule of a key, in ASCII lower case, in a table of
// prefix: the exact name's, else the first pattern's that matches it.
func (t *keyTier) rule(prefix, key string) (KeyRule, bool) {
	if r, ok := t.exact[key]; ok {
		return r, true
	}
	for _, p := range t.patterns {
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

// named returns the rule of a key that the rules name exactly, in ASCII
// lower case, as it can be in some table: the config's exact rule, else
// the rule of the config's first pattern that can match it with some
// prefix, else the packs' exact rule; "" for a key that no rule names
// exactly. Load checks a customer key and the fields of an address by
// it.
func (k *Keys) named(key string) Rule {
	if r, ok := k.tiers[0].exact[key]; ok {
		return r.Rule
	}
	r, ok := k.tiers[1].exact[key]
	if !ok {
		return ""
	}
	for _, p := range k.tiers[0].patterns {
		if globMatch(p.anyGlob(), key) {
			return p.rule.Rule
		}
	}
	return r.Rule
}

// KeyRule is the rule of a key's value, or of a column's: a rule, or
// the rules of the fields of its PHP-serialized or JSON value.
type KeyRule struct {
	// Name is the name of a key's rule as the pack or config writes it,
	// such as gform_product_info_*, for the report (Q-022 D-10); "" for a
	// column's rule. It is no part of the rule: equal ignores it.
	Name string
	// Rule is the rule of the value: a column rule, or Remove for a
	// key; "" when Fields holds the rules.
	Rule Rule
	// Fields are the rules of the fields of a serialized or JSON value,
	// sorted by path; nil when Rule holds the rule.
	Fields []Field
	// JSON tells that Fields are of a JSON value (json:), not of a
	// PHP-serialized one (serialized:) (M-005 D-15).
	JSON bool
	// Addresses are the addresses of the value (address: beside the
	// fields, M-005 D-22): field paths of Fields, sorted by country.
	// Each address is read in each array or object that holds its
	// fields, whose paths differ only in their last part.
	Addresses []Address
	// Else is the rule of a value that is no serialized or JSON text
	// (else: beside the fields, M-005 D-30): Hash, which takes a value
	// that is a hash whole, 32 or more hex digits; or "", so that every
	// value that cannot be read with Fields is unreadable.
	Else Rule
	// Unswept tells that the strings of the value that no field's rule
	// names keep their bytes, not swept (sweep: false beside the fields,
	// M-008 D-30); false: they are swept, as inside a kept value.
	Unswept bool
	// DisplayMeta tells, on the copy of the rule that the run applies to a
	// value of a display_meta column of Gravity Forms (Table.IsDisplayMeta),
	// that a number stays in a field whose rule finds nothing to replace in
	// one (Q-022 AC-01). No pack sets it: equal ignores it.
	DisplayMeta bool
	// Value is the text of the literal rule, when Rule is Literal (M-007
	// D-07); else "".
	Value string
	// Extension tells that the rule is a key's that a pack of a
	// WooCommerce extension named first, not one of a project's config
	// (M-007): a row with that key is one that such a pack rules
	// (Table.Extension). It is no part of the rule: equal ignores it.
	Extension bool
}

// equal reports whether two rules are the same.
func (r KeyRule) equal(o KeyRule) bool {
	return r.Rule == o.Rule && r.Value == o.Value && r.JSON == o.JSON && r.Else == o.Else && r.Unswept == o.Unswept &&
		slices.Equal(r.Fields, o.Fields) && slices.Equal(r.Addresses, o.Addresses)
}

// Field is the rule of the strings at a path inside a serialized or
// JSON value: keys joined by ".", and * for each element; or, in a JSON
// value, or with the rule empty-all in either form, **.name for the
// value of each property name at any depth (M-005 D-32, record D-16).
type Field struct {
	Path string
	Rule Rule
	// Value is the text of the literal rule, when Rule is Literal (M-007
	// D-07); else "".
	Value string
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

// Customer returns the key whose value is the user ID of the customer of
// the order in the row's order column, in ASCII lower case, or "" when
// the keys name none (M-005 D-20): _customer_user of an order post.
func (k *Keys) Customer() string { return k.customer }

// Addresses returns the addresses of the keys (M-005 D-22), their fields
// key names in ASCII lower case, sorted by country. An address is read
// in each key set: the rows that hold one value in the table's order
// column, else in its user column, else every row of the table (the
// options of a store address).
func (k *Keys) Addresses() []Address { return k.addresses }

// Rule returns the rule of a key in the dump table named table, and
// false when no name of the rules matches it: the row has no rule. An
// exact name wins over a pattern, and a longer pattern over a shorter
// one; {prefix} is the table's name without the pack table's suffix. A
// rule of a project's config that matches the key wins over every rule
// of the packs (M-006 D-02).
func (k *Keys) Rule(table, key string) (KeyRule, bool) {
	key = LowerASCII(key)
	prefix := k.prefix(table)
	for i := range k.tiers {
		if r, ok := k.tiers[i].rule(prefix, key); ok {
			return r, true
		}
	}
	return KeyRule{}, false
}

// ConfigRule returns the rule of a key in the dump table named table
// that a project's config gives (M-006 D-02), as Rule finds it, and
// false when no rule of the config matches it: a config key rule takes
// the key from a forms block of the packs too (M-008 F-18).
func (k *Keys) ConfigRule(table, key string) (KeyRule, bool) {
	return k.tiers[0].rule(k.prefix(table), LowerASCII(key))
}

// prefix returns the prefix of the dump table named table, which
// {prefix} stands for: its name in ASCII lower case without the pack
// table's suffix.
func (k *Keys) prefix(table string) string {
	return strings.TrimSuffix(LowerASCII(table), k.suffix)
}

// all returns every rule of the keys.
func (k *Keys) all() []KeyRule {
	var out []KeyRule
	for _, t := range k.tiers {
		out = append(out, slices.Collect(maps.Values(t.exact))...)
		for _, p := range t.patterns {
			out = append(out, p.rule)
		}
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
	}
	for i := range k.tiers {
		k.tiers[i].exact = make(map[string]KeyRule)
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
		lower := LowerASCII(name)
		if first, dup := seen[lower]; dup {
			return nil, fmt.Errorf("key %s is named twice (%s)", name, first)
		}
		seen[lower] = name
		rule, err := ruleOf(&node, true)
		if err != nil {
			return nil, fmt.Errorf("key %s: %w", name, err)
		}
		rule.Name = name
		rule.Extension = kf.ext[lower] && !kf.config[lower]
		glob, hasPrefix := strings.CutPrefix(lower, prefixMark)
		if strings.ContainsAny(glob, "{}") {
			return nil, fmt.Errorf("key %s: { and } only in a leading %s", name, prefixMark)
		}
		tier := &k.tiers[1]
		if kf.config[lower] {
			tier = &k.tiers[0]
		}
		if !hasPrefix && !strings.Contains(glob, "*") {
			tier.exact[lower] = rule
			continue
		}
		tier.patterns = append(tier.patterns, pattern{
			name:   lower,
			prefix: hasPrefix,
			glob:   glob,
			length: len(glob) - strings.Count(glob, "*"),
			rule:   rule,
		})
	}
	// Two patterns of one length are checked within a tier: between the
	// tiers, the config's wins.
	for _, tier := range k.tiers {
		slices.SortStableFunc(tier.patterns, func(a, b pattern) int { return cmp.Compare(b.length, a.length) })
		for i, a := range tier.patterns {
			for _, b := range tier.patterns[i+1:] {
				if a.length == b.length && globsMeet(a.anyGlob(), b.anyGlob()) {
					return nil, fmt.Errorf("keys %s and %s are patterns of one length that can match one name", a.name, b.name)
				}
			}
		}
	}
	if kf.Customer != "" {
		// The run reads the original user ID, and the output keeps it, so
		// the key is named exactly and kept.
		k.customer = LowerASCII(kf.Customer)
		switch {
		case t.order == "":
			return nil, fmt.Errorf("customer key %s: %w", kf.Customer, errNoOrder)
		case k.named(k.customer) != Keep:
			return nil, fmt.Errorf("customer key %s: its rule must be keep, named exactly", kf.Customer)
		}
	}
	if err := k.addAddresses(kf.Address); err != nil {
		return nil, err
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
// rule name (remove only for a key), the literal rule {value: "<text>"}
// (M-007 D-07), or a mapping whose one key serialized or json maps each
// field path to a rule, whose key address, if any, lists the addresses
// of those fields (M-005 D-22), whose key else, if any, is hash, the
// rule of a value that is a hash whole and no serialized or JSON text
// (M-005 D-30), and whose key sweep, if any, false leaves the strings
// that no field's rule names unswept (M-008 D-30). An error is at the
// line of the node, or of the part of
// it that fails.
func ruleOf(n *yaml.Node, key bool) (KeyRule, error) {
	r, err := decodeRule(n, key)
	return r, withLine(n.Line, err)
}

// literalOf decodes the literal rule of a mapping node, {value: "<text>"}
// (M-007 D-07), and ok when the node names value. The text is a YAML
// string, not empty, and value is the map's one key; it is UTF-8, as
// the YAML decoder refuses a byte that is no UTF-8 and an escape of a
// surrogate. An error quotes no part of the text.
func literalOf(n *yaml.Node) (text string, ok bool, err error) {
	if n.Kind != yaml.MappingNode {
		return "", false, nil
	}
	var v *yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == string(Literal) {
			v = n.Content[i+1]
		}
	}
	switch {
	case v == nil:
		return "", false, nil
	case len(n.Content) != 2:
		return "", true, fmt.Errorf("%s: the one key of its map", Literal)
	case v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str":
		return "", true, withLine(v.Line, fmt.Errorf("%s: not a text; quote it", Literal))
	case v.Value == "":
		return "", true, withLine(v.Line, fmt.Errorf("%s: an empty text; the rule %s writes ''", Literal, Empty))
	}
	return v.Value, true, nil
}

func decodeRule(n *yaml.Node, key bool) (KeyRule, error) {
	switch n.Kind {
	case yaml.ScalarNode:
		rule := Rule(n.Value)
		if !key || rule != Remove {
			if err := checkRule(rule); err != nil {
				return KeyRule{}, err
			}
		}
		if key && rule == EmailSlug {
			return KeyRule{}, errNotColumn
		}
		return KeyRule{Rule: rule}, nil
	case yaml.MappingNode:
		if text, ok, err := literalOf(n); ok {
			return KeyRule{Rule: Literal, Value: text}, err
		}
	default:
		return KeyRule{}, errors.New("not a rule")
	}
	var form string
	var fields, address, other, sweep *yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch k := n.Content[i].Value; {
		case k == "address" && address == nil:
			address = n.Content[i+1]
		case k == "address":
			return KeyRule{}, errors.New("address is named twice")
		case k == "else" && other == nil:
			other = n.Content[i+1]
		case k == "else":
			return KeyRule{}, errors.New("else is named twice")
		case k == sweepKey && sweep == nil:
			sweep = n.Content[i+1]
		case k == sweepKey:
			return KeyRule{}, fmt.Errorf("%s is named twice", sweepKey)
		case k != "serialized" && k != "json":
			return KeyRule{}, fmt.Errorf("unknown key %q", k)
		case fields != nil:
			return KeyRule{}, errors.New("not a rule: one of serialized and json")
		default:
			form, fields = k, n.Content[i+1]
		}
	}
	if fields == nil {
		return KeyRule{}, errors.New("not a rule: one of serialized and json")
	}
	if fields.Kind != yaml.MappingNode || len(fields.Content) == 0 {
		return KeyRule{}, fmt.Errorf("%s: no field rules", form)
	}
	var out []Field
	for i := 0; i+1 < len(fields.Content); i += 2 {
		path, value := fields.Content[i], fields.Content[i+1]
		text, literal, err := literalOf(value)
		switch {
		case err != nil:
			return KeyRule{}, withLine(value.Line, fmt.Errorf("%s: %s: %w", form, path.Value, err))
		case value.Kind != yaml.ScalarNode && !literal:
			return KeyRule{}, fmt.Errorf("%s: %s: not a rule", form, path.Value)
		}
		rule := Rule(value.Value)
		if literal {
			rule = Literal
		}
		// A recursive path is a json: path's, or, in either form, one
		// whose rule is empty-all (record D-16).
		if err := checkPath(path.Value, form == "json" || rule == EmptyAll); err != nil {
			return KeyRule{}, fmt.Errorf("%s: %w", form, err)
		}
		if literal {
			out = append(out, Field{Path: path.Value, Rule: Literal, Value: text})
			continue
		}
		if rule != EmptyAll {
			if err := checkRule(rule); err != nil {
				return KeyRule{}, fmt.Errorf("%s: %s: %w", form, path.Value, err)
			}
		}
		if rule == EmailSlug {
			return KeyRule{}, fmt.Errorf("%s: %s: %w", form, path.Value, errNotColumn)
		}
		out = append(out, Field{Path: path.Value, Rule: rule})
	}
	slices.SortFunc(out, func(a, b Field) int { return strings.Compare(a.Path, b.Path) })
	for i, a := range out {
		for _, b := range out[i+1:] {
			if fieldsMeet(a, b) {
				return KeyRule{}, fmt.Errorf("%s: paths %s and %s can name one field", form, a.Path, b.Path)
			}
		}
	}
	var files []addressFile
	if address != nil {
		if err := address.Load(&files, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
			return KeyRule{}, fmt.Errorf("%s: address: %w", form, yamlError(err))
		}
	}
	addrs, err := fieldAddresses(files, out)
	if err != nil {
		return KeyRule{}, fmt.Errorf("%s: %w", form, err)
	}
	var elseRule Rule
	if other != nil {
		// Only hash: any other rule would copy or replace a value that
		// cannot be read, where the fields' rules fail closed.
		if other.Kind != yaml.ScalarNode || Rule(other.Value) != Hash {
			return KeyRule{}, fmt.Errorf("else: only %s, the rule of a value that is a hash whole", Hash)
		}
		elseRule = Hash
	}
	unswept, err := sweepOf(sweep)
	if err != nil {
		return KeyRule{}, err
	}
	return KeyRule{Fields: out, JSON: form == "json", Addresses: addrs, Else: elseRule, Unswept: unswept}, nil
}

// sweepKey is the key beside the fields of a serialized or JSON value
// that tells whether the strings that no field's rule names are swept
// (M-008 D-30): sweep: false keeps them byte for byte.
const sweepKey = "sweep"

// sweepOf decodes the sweep key of a rule of a value's fields: true, the
// default with no key, or false; it reports whether the value's other
// strings are left unswept.
func sweepOf(n *yaml.Node) (unswept bool, err error) {
	if n == nil {
		return false, nil
	}
	var swept bool
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!bool" || n.Decode(&swept) != nil {
		return false, withLine(n.Line, fmt.Errorf("%s: true or false, whether the strings that no field's rule names are swept", sweepKey))
	}
	return !swept, nil
}

// checkPath reports whether a field path is keys joined by ".", each
// non-empty: * as a whole part names each element of a list, and in a
// middle part each element of an array or object, whatever its key; a
// part can be a key-name pattern such as *_license, naming each key of
// its level whose name fits (M-008 D-26, D-30); or, where rec is true (a JSON
// value, or an empty-all field of either form), a recursive path
// **.name, whose name is a property's: not *, and not an index, digits
// only (M-005 D-32, record D-16).
func checkPath(path string, rec bool) error {
	if name, ok := strings.CutPrefix(path, "**."); ok || strings.Contains(path, "**") {
		switch {
		case !rec:
			return fmt.Errorf("path %q: ** only in a json: path, or with %s", path, EmptyAll)
		case !ok || name == "" || strings.ContainsAny(name, ".*"):
			return fmt.Errorf("path %q: ** only as **.<property>", path)
		case strings.Trim(name, "0123456789") == "":
			return fmt.Errorf("path %q: **.<property> names a property, not an index", path)
		}
		return nil
	}
	parts := strings.Split(path, ".")
	for _, part := range parts {
		if part == "" {
			return fmt.Errorf("path %q: an empty part", path)
		}
	}
	return nil
}

// recursive reports whether a field path is a recursive path, **.name.
func recursive(path string) bool {
	return strings.HasPrefix(path, "**.")
}

// fieldsMeet reports whether two fields of one value can name one
// string, or one string and a field inside it. A recursive path **.name
// meets another of the same name, and a path that is not recursive when
// one of its parts is name, or when its rule is empty-all, under whose
// path name can sit (M-005 D-32). Two recursive paths of different names
// do not meet, an empty-all one included: inside the value of a
// recursive empty-all, a string that another recursive path names takes
// that path's rule, and every other string is emptied (record D-16).
// Two other paths meet as pathsMeet tells.
func fieldsMeet(a, b Field) bool {
	if !recursive(a.Path) {
		a, b = b, a
	}
	if !recursive(a.Path) {
		return pathsMeet(a.Path, b.Path)
	}
	name := strings.TrimPrefix(a.Path, "**.")
	if recursive(b.Path) {
		return name == strings.TrimPrefix(b.Path, "**.")
	}
	return b.Rule == EmptyAll || slices.Contains(strings.Split(b.Path, "."), name)
}

// pathsMeet reports whether two paths can name one field, or one field
// and a field inside it: part by part, as far as the shorter goes, each
// pair is equal, holds a *, or is a key-name pattern and a name that it
// fits or another pattern that one name can fit (M-008 D-26).
func pathsMeet(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(pa), len(pb)) {
		if pa[i] != pb[i] && pa[i] != "*" && pb[i] != "*" && !globsMeet(pa[i], pb[i]) {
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
