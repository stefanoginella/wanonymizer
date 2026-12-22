package packs

// otherPrefixSuffixes are the suffixes of the pack tables whose key
// rules also take values out of a dump table of another prefix than
// that of --prefix (OtherPrefixKeys): the options of a site and the
// network's sitemeta hold a site's secrets under their keys (Q-004,
// Q-010 D-01).
var otherPrefixSuffixes = map[string]bool{"options": true, "sitemeta": true}

// OtherPrefixKeys returns the key rules of the built-in packs for a dump
// table that, read without a prefix, is an options or sitemeta table of
// them, from its name and its column names as Match takes them; nil for
// any other table, and for every table of a pack of Load or
// LoadWithConfig. With --prefix, such a table of another prefix is a
// table without a rule, where only OtherPrefixRule applies. The rules
// are those of the built-in packs alone: no table or rule of a project's
// config changes them.
func (p *Pack) OtherPrefixKeys(name string, columns []string) *Keys {
	if p.base == nil {
		return nil
	}
	t, m := p.base.Match(name, "", columns)
	if m != Matched || !otherPrefixSuffixes[t.suffix] {
		return nil
	}
	return t.keys
}

// OtherPrefixRule returns what the rule of a key, as Rule finds it,
// does in a dump table of another prefix, named table, and false when no
// name of the rules matches the key. Only what takes a value out applies
// there: Remove; Empty; and the Empty and EmptyAll fields of a
// serialized or JSON value. Every other rule, and every other field's,
// gives way to the sweep: the result is Keep, or leaves the field out,
// so that no value there gets a replacement that its other tables do not
// have (Q-010 D-01).
func (k *Keys) OtherPrefixRule(table, key string) (KeyRule, bool) {
	r, ok := k.Rule(table, key)
	if !ok {
		return KeyRule{}, false
	}
	if r.Rule == Remove || r.Rule == Empty {
		return KeyRule{Rule: r.Rule}, true
	}
	var fields []Field
	for _, f := range r.Fields {
		if f.Rule == Empty || f.Rule == EmptyAll {
			fields = append(fields, f)
		}
	}
	if fields == nil {
		return KeyRule{Rule: Keep}, true
	}
	return KeyRule{Fields: fields, JSON: r.JSON}, true
}
