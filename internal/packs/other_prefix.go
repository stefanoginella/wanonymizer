package packs

import "slices"

// otherPrefixSuffixes are the suffixes of the pack tables whose key
// rules also take values out of a dump table of another prefix than
// that of --prefix (OtherPrefixKeys): the options of a site and the
// network's sitemeta hold a site's secrets under their keys (Q-004,
// Q-010 D-01).
var otherPrefixSuffixes = map[string]bool{"options": true, "sitemeta": true}

// OtherPrefixKeys are the key rules that take values out of a dump table
// of another prefix than that of --prefix (Pack.OtherPrefixKeys).
type OtherPrefixKeys struct {
	key, value string       // the key and value columns in lower case
	builtin    prefixTier   // the rules of the built-in packs
	config     []prefixTier // the rules of each config table that fits the dump table
}

// prefixTier is the key rules of a table and the prefix that {prefix}
// stands for in the dump table: its name without the table's suffix.
type prefixTier struct {
	tier   keyTier
	prefix string
}

// OtherPrefixKeys returns the key rules for a dump table that, read
// without a prefix, is an options or sitemeta table of the built-in
// packs, from its name and its column names as Match takes them; nil for
// any other table, and for every table of a pack of Load. With --prefix,
// such a table of another prefix is a table without a rule, where only
// OtherPrefixKeys.Rule applies. The rules are those of the built-in packs
// as they load without a config, so that no table or rule of the config
// takes one away, and beside them those of the project's config (Q-010
// D-02): of its table that merges into the built-in one, and of each of
// its tables that takes the built-in one whole, under its suffix or a
// longer one such as wp_options. Such a config table fits when the dump
// table's name ends in its suffix, the dump table holds its match
// columns, and its key and value columns are the built-in ones.
func (p *Pack) OtherPrefixKeys(name string, columns []string) *OtherPrefixKeys {
	if p.base == nil {
		return nil
	}
	t, m := p.base.Match(name, "", columns)
	if m != Matched || !otherPrefixSuffixes[t.suffix] {
		return nil
	}
	k := &OtherPrefixKeys{
		key: t.keys.key, value: t.keys.value,
		builtin: prefixTier{t.keys.tiers[1], t.keys.prefix(name)},
	}
	for _, c := range p.tables {
		if c.keys == nil || c.keys.key != k.key || c.keys.value != k.value || !c.names(name, "") || !c.holds(columns) {
			continue
		}
		switch {
		case c.taken == t:
			// No rule of the packs is in it, so its rules are not split
			// into tiers.
			k.config = append(k.config, prefixTier{c.keys.tiers[1], c.keys.prefix(name)})
		case c.suffix == t.suffix:
			k.config = append(k.config, prefixTier{c.keys.tiers[0], c.keys.prefix(name)})
		}
	}
	return k
}

// Key returns the key column, in lower case.
func (k *OtherPrefixKeys) Key() string { return k.key }

// Value returns the value column, in lower case.
func (k *OtherPrefixKeys) Value() string { return k.value }

// Rule returns what the rules of a key do in the dump table: the
// strongest of what the built-in rule and the rule of each config table
// take out (Q-010 D-02), or the zero KeyRule when they take nothing out.
// named tells that a built-in rule names the key: the sweep then reads no
// key name there. A config rule that takes nothing out changes neither
// result.
func (k *OtherPrefixKeys) Rule(key string) (rule KeyRule, named bool) {
	key = LowerASCII(key)
	builtin, named := k.builtin.tier.rule(k.builtin.prefix, key)
	rule = takesOut(builtin)
	for i := range k.config {
		config, _ := k.config[i].tier.rule(k.config[i].prefix, key)
		rule = stronger(rule, takesOut(config))
	}
	return rule, named
}

// wholeRules are the rules that take a whole value out, the strongest
// first: the row removed, the value emptied, the value made [] (Q-010
// D-04).
var wholeRules = []Rule{Remove, Empty, EmptyList}

// takesOut returns the part of a key's rule that applies in a dump table
// of another prefix, what takes a value out: a rule of wholeRules, or the
// fields of a serialized or JSON value whose rule empties them. Any other
// rule, and any other field's, gives way to the sweep, so that no value
// there gets a replacement that its other tables do not have (Q-010
// D-01): the result is the zero KeyRule, or leaves the field out.
func takesOut(r KeyRule) KeyRule {
	if slices.Contains(wholeRules, r.Rule) {
		return KeyRule{Rule: r.Rule}
	}
	var fields []Field
	for _, f := range r.Fields {
		if f.Rule == Empty || f.Rule == EmptyList || f.Rule == EmptyAll {
			fields = append(fields, f)
		}
	}
	if fields == nil {
		return KeyRule{}
	}
	return KeyRule{Fields: fields, JSON: r.JSON}
}

// stronger returns the rule that takes out what a and b, two results of
// takesOut, take out: the first rule of wholeRules that one of them is,
// else the fields of both. A string that two fields name takes the first,
// so the fields that empty it come before those that make it []. No value
// has fields of both forms, serialized and JSON, and a value that one of
// the two cannot read is emptied whole, so with two forms the result is
// Empty.
func stronger(a, b KeyRule) KeyRule {
	for _, rule := range wholeRules {
		if a.Rule == rule || b.Rule == rule {
			return KeyRule{Rule: rule}
		}
	}
	switch {
	case a.Fields == nil:
		return b
	case b.Fields == nil:
		return a
	case a.JSON != b.JSON:
		return KeyRule{Rule: Empty}
	}
	var fields, lists []Field
	for _, f := range slices.Concat(a.Fields, b.Fields) {
		if f.Rule == EmptyList {
			lists = append(lists, f)
		} else {
			fields = append(fields, f)
		}
	}
	return KeyRule{Fields: append(fields, lists...), JSON: a.JSON}
}
