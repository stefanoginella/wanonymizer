package packs

import "slices"

// otherPrefixSuffixes are the suffixes of the pack tables whose key
// rules also take values out of a dump table of another prefix than
// that of --prefix (OtherPrefixKeys): the options of a site and the
// network's sitemeta hold a site's secrets under their keys (Q-004,
// Q-010 D-01).
var otherPrefixSuffixes = map[string]bool{"options": true, "sitemeta": true}

// OtherPrefixKeys returns the key rules for a dump table that, read
// without a prefix, is an options or sitemeta table of the built-in
// packs, from its name and its column names as Match takes them; nil for
// any other table, and for every table of a pack of Load or
// LoadWithConfig. With --prefix, such a table of another prefix is a
// table without a rule, where only OtherPrefixRule applies. The rules
// are those of the built-in packs as they load without a config, and,
// as the first tier (ConfigRule), those that a project's config gives
// under the same suffix (Q-010 D-02): so no table or rule of the config
// takes a built-in one away.
func (p *Pack) OtherPrefixKeys(name string, columns []string) *Keys {
	if p.base == nil {
		return nil
	}
	t, m := p.base.Match(name, "", columns)
	if m != Matched || !otherPrefixSuffixes[t.suffix] {
		return nil
	}
	k := *t.keys
	k.tiers[0] = p.configTier(t, columns)
	return &k
}

// configTier returns the key rules that a project's config gives under
// the suffix of t, a table of the built-in packs, for a dump table with
// the columns; no rule when it gives none. They are the first tier of
// the pack table that the config merged into, or every rule of a config
// table that takes t whole and whose match columns the dump table holds.
func (p *Pack) configTier(t *Table, columns []string) keyTier {
	for _, c := range p.tables {
		if c.suffix != t.suffix || c.keys == nil || c.keys.key != t.keys.key || c.keys.value != t.keys.value || !c.holds(columns) {
			continue
		}
		if c.taken != nil {
			// No rule of the packs is in it, so its rules are not split
			// into tiers.
			return c.keys.tiers[1]
		}
		if len(c.keys.tiers[0].exact)+len(c.keys.tiers[0].patterns) > 0 {
			return c.keys.tiers[0]
		}
	}
	return keyTier{}
}

// OtherPrefixRule returns what the rules of a key do in a dump table of
// another prefix, named table: the stronger of what the built-in rule
// and the config's rule take out (Q-010 D-02), or the zero KeyRule when
// they take nothing out. named tells that a built-in rule names the key:
// the sweep then reads no key name there. A config rule that takes
// nothing out changes neither result.
func (k *Keys) OtherPrefixRule(table, key string) (rule KeyRule, named bool) {
	builtin, named := k.tiers[1].rule(k.prefix(table), LowerASCII(key))
	config, _ := k.ConfigRule(table, key)
	return stronger(takesOut(builtin), takesOut(config)), named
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
// else the fields of both, a's first, as a string that two fields name
// takes the first. No value has fields of both forms, serialized and
// JSON, and a value that one of the two cannot read is emptied whole, so
// with two forms the result is Empty.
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
	for _, f := range b.Fields {
		if !slices.Contains(a.Fields, f) {
			a.Fields = append(a.Fields, f)
		}
	}
	return a
}
