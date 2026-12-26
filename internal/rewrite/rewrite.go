// Package rewrite changes strings inside a PHP-serialized value and
// keeps every other byte of it.
//
// It reads a value from its decoded bytes (the caller undoes and redoes
// any SQL escaping) as PHP's unserialize() does, with the tokens N, b,
// i, d, s, S, a, O, E, r, and R. It hands each s: or S: string that a
// rule's path names to the rule, and writes the value again: a replaced
// string as s: with its length in bytes (or as the rule's Count counts
// it), every other byte as read. No
// element is added or removed, so the slots of r: and R: stay put.
//
// A string that WordPress would read as serialized (maybe_unserialize)
// is read again when a path goes through it, so a double-serialized
// value gets both of its lengths. As WordPress does, a value is read
// inside the PHP whitespace around it, which stays as it is. A value that cannot be read whole is
// unreadable (ErrUnreadable): a wrong length, an unknown token, C:,
// data after the end, or nesting deeper than PHP's 4096. So is a value
// where a rule's path meets its data in another shape than a string: it
// ends at an array, an object, an integer, a float, or an enum, or goes
// on through one of the last three or through a string that is not
// serialized, or a * last part meets an element of a string key, which
// a list does not have (a * middle part names each element, whatever
// its key: M-008 D-30). A path that ends at or meets N or b, or that the
// value does not hold, changes nothing.
//
// A rule can ask that a number at the end of its path stays (Numbers),
// where it knows that such a number holds nothing to replace: with
// WholeNumber, one written in digits only, such as an ID (i:6; and 6);
// with AnyNumber, each i: and d: token and each JSON number. The number
// keeps its bytes, and Replace does not see it. Any other number at the
// end of the path, an enum there, and a path that goes on through a number
// still make the value unreadable, and so does the number when another
// rule whose path ends at it does not ask for it (Q-022 AC-01, D-11).
//
// A rule with All takes every string under its path, whatever the
// shape there (M-003 D-44): the string at the path, or each string of
// the array or object at the path, at any depth and through r: and R:,
// a string that holds a serialized value included, which is replaced
// whole. Keys, class names, N, b, integers, floats, and enums under the
// path stay as they are; on its way to the end of its path, it reads
// the value as any rule does. A string under an All rule's path that
// another rule's path ends at takes that rule (record D-16).
//
// A recursive path, **.name, names the value of each object property
// or string array key name at any depth, through r: and R:, and inside
// each string that looks serialized and can be read whole: a string
// there is the rule's, an array or object is the rule's whole with All,
// and any other value does not match, so it never makes the value
// unreadable (record D-16).
//
// Walk and WalkJSON hand every string leaf of a serialized value, or of
// a JSON object or array, to the sweep (M-004) with its field name, and
// write the value again with only the changed strings rewritten: s:
// lengths recomputed, or JSON escapes written for the new string.
// RewriteJSON and RewriteJSONWith apply rules by path inside a JSON
// object or array the same way (M-005 D-15), before that walk.
package rewrite

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

// ErrUnreadable reports a value that cannot be read whole, or a JSON
// value where a rule's path meets its data in another shape
// (RewriteJSON). An error of this package never holds a byte of the
// value.
var ErrUnreadable = errors.New("unreadable serialized or JSON value")

// Rule replaces the strings at a path of a serialized value, or of a JSON
// value (RewriteJSON).
type Rule struct {
	// Path names the strings: keys joined by ".", and * for each
	// element of a list, whose keys are integers, or, in a middle part,
	// for each element of an array or object, whatever its key (M-008
	// D-30); a key-name pattern, a part with * in it but not * alone
	// (*_license), names each string key or property of its level whose
	// name fits, in any part (M-008 D-26, D-30). An integer key
	// matches its decimal form; an object property matches its name
	// without its class. **.name names the property name of each object
	// at any depth (M-005 D-32), in a serialized value each string key
	// name of an array too (record D-16). The empty path names the
	// value itself: with All, every string of it, each with its keys
	// (M-008, the strings of a form entry value).
	Path string
	// Replace returns the new bytes of a string from its decoded old
	// bytes. It must not change old.
	Replace func(old []byte) []byte
	// Count, when it is not nil, returns the length that the s: of a
	// string that Replace gave counts, from its new bytes, in place of
	// their number; the s: of each serialized string around it counts
	// the difference too. So a name written in cp1252 bytes counts its
	// UTF-8 bytes, as a WordPress that reads latin1 tables over a UTF-8
	// connection writes it (M-010 D-22). It must not change b.
	Count func(b []byte) int
	// All gives Replace every string under the path, whatever the
	// shape there, but a string that another rule's path ends at, and
	// keeps every other value; without it, the path must end at a
	// string, or, for a recursive path, it matches a string only.
	All bool
	// Numbers tells which numbers stay when the path ends at them; by
	// default none does, and such a value is unreadable. A rule with All,
	// or with a recursive path, never makes a value unreadable for a
	// number, so it does not read Numbers.
	Numbers Numbers
	// ASCII, in a JSON value (RewriteJSON), writes a string that Replace
	// changed with \u for each character from U+0080, as PHP's
	// json_encode() writes it by default, whatever the style of the old
	// string: so a name in UTF-8 stays ASCII text, which a latin1 column
	// holds (M-010 AC-03). A serialized value has no escapes, so Rewrite
	// does not read it.
	ASCII bool
	// Keys, when it is not nil, is called before Replace with the keys
	// of the levels that hold the string, the outermost first: each
	// array key or object property, an integer key and a JSON array's
	// index in decimal. So the strings of one element of a * path can be
	// told from another element's (M-005 F-26). It must not keep or
	// change keys.
	Keys func(keys []string)
}

// Numbers are the numbers that stay at the end of a rule's path
// (Rule.Numbers).
type Numbers uint8

const (
	NoNumber    Numbers = iota // none: the value is unreadable
	WholeNumber                // a number written in digits only: no sign, no decimal point, no exponent
	AnyNumber                  // every number
)

// keep reports whether a number stays, whole telling that it is written
// in digits only.
func (n Numbers) keep(whole bool) bool {
	return n == AnyNumber || n == WholeNumber && whole
}

// digitsOnly reports whether b is one or more ASCII digits.
func digitsOnly(b []byte) bool {
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(b) > 0
}

// Rewrite reads value whole and returns it with the strings that the
// rules name, or that are under the path of an All rule, replaced. With no rule, or when no rule names a string, it
// returns a copy of value. A string that two rules name takes the first
// rule whose path ends at it, else the first All rule above it. An
// error is ErrUnreadable.
func Rewrite(value []byte, rules []Rule) ([]byte, error) {
	return RewriteWith(value, rules, Visitor{})
}

// RewriteWith rewrites value as Rewrite does, then walks it as
// WalkWith does, with v, over the strings and keys that no rule
// touched, so that the sweep reads the fields that no rule names
// (M-004 D-01): a string that a rule replaced is no leaf, and a string
// that looks serialized is read again unless a rule replaced it, or as
// a leaf when it cannot be read whole. With no v.Leaf, no v.LeafCount,
// and no v.Key, it
// is Rewrite. An error is ErrUnreadable, from the rules' paths only.
func RewriteWith(value []byte, rules []Rule, v Visitor) ([]byte, error) {
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	if err := applyRules(d, rules); err != nil {
		return nil, err
	}
	if v.Leaf != nil || v.LeafCount != nil || v.Key != nil {
		if v.Leaf == nil && v.LeafCount == nil {
			v.Leaf = func(_ []string, old []byte) []byte { return old }
		}
		if v.Ruled {
			var paths [][]string
			for _, r := range rules {
				paths = append(paths, splitPath(r.Path))
			}
			for _, it := range ruledItems(d.root, paths) {
				expandLoose(it.val)
				walkLeaves(it.val, []string{string(it.name)}, v)
			}
		} else {
			expandLoose(d.root)
			walkLeaves(d.root, nil, v)
		}
	}
	if !mark(d.root) {
		return bytes.Clone(value), nil
	}
	return writeNew(d), nil
}

// writeNew returns d written again, with its changed strings.
func writeNew(d *doc) []byte {
	b, _ := sizeDoc(d)
	return writeDoc(make([]byte, 0, b), d)
}

// applyRules replaces the strings of d that the rules name.
func applyRules(d *doc, rules []Rule) error {
	w := walker{}
	var states []state
	for _, r := range rules {
		if r.Replace == nil {
			continue
		}
		states = append(states, state{rule: len(w.rules)})
		w.rules = append(w.rules, r)
		w.parts = append(w.parts, splitPath(r.Path))
		w.wantKeys = w.wantKeys || r.Keys != nil
	}
	if len(states) == 0 {
		return nil
	}
	if d.refs {
		w.seen = map[seen]struct{}{}
	}
	return w.visit(d.root, states)
}

// splitPath returns the parts of a rule's path, none for the empty
// path, which names the value itself.
func splitPath(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path, ".")
}

// state is a rule part way along its path: parts[rule][part] is the
// next key to match; at the end of the path, the string is the rule's.
// A recursive rule (**.name) at its first part searches every level for
// a property name (searching). under: the state is past the end of an
// All rule's path, inside the array or object there, where a string
// takes the rule only when no rule's path ends at it (record D-16).
type state struct {
	rule, part int
	under      bool
}

// firstRule returns the rule of a string that states reach: the first
// rule whose path ends at it, else the first All rule whose path ends
// above it (record D-16), else -1. through tells that a state goes on
// through the string; a state that skip tells is no part of either.
func firstRule(states []state, parts [][]string, skip func(state) bool) (first int, through bool) {
	first, under := -1, -1
	for _, st := range states {
		switch {
		case skip != nil && skip(st):
		case st.part < len(parts[st.rule]):
			through = true
		case st.under:
			if under < 0 || st.rule < under {
				under = st.rule
			}
		case first < 0 || st.rule < first:
			first = st.rule
		}
	}
	if first < 0 {
		first = under
	}
	return first, through
}

// seen is a node that a state has reached, so that a value that r: or
// R: names twice is walked once per state.
type seen struct {
	n  *node
	st state
}

// walker applies the rules to a tree.
type walker struct {
	rules []Rule
	parts [][]string
	seen  map[seen]struct{} // nil when no value holds a reference
	// keys holds the key of each level above the node being visited,
	// when a rule wants them (wantKeys; Rule.Keys).
	keys     []string
	wantKeys bool
}

// visit applies the states that have reached n.
func (w *walker) visit(n *node, states []state) error {
	if w.seen != nil {
		var fresh []state
		for _, st := range states {
			k := seen{n, st}
			if _, ok := w.seen[k]; !ok {
				w.seen[k] = struct{}{}
				fresh = append(fresh, st)
			}
		}
		states = fresh
	}
	if len(states) == 0 {
		return nil
	}
	switch n.kind {
	case kindRef:
		return w.visit(n.target, states)
	case kindString:
		return w.visitString(n, states)
	case kindScalar:
		// A path that ends at, or goes on through, an integer, a float,
		// or an enum finds its data in another shape than a string: the
		// value is unreadable (D-05 fails closed), but for a number that
		// the rule keeps at the end of its path. N and b hold no data.
		// Under the path of an All rule, every value but a string stays,
		// and a recursive rule meets no data here.
		if n.tok != 'N' && n.tok != 'b' {
			for _, st := range states {
				if !w.loose(st) && !w.keepsNumber(st, n) {
					return unreadable("a ruled field that is not a string", n.start)
				}
			}
		}
	case kindArray, kindObject:
		for _, st := range states {
			if st.part == len(w.parts[st.rule]) && !w.loose(st) {
				return unreadable("a ruled field that is not a string", n.start)
			}
		}
		var next []state
		for _, it := range n.items {
			next = next[:0]
			for _, st := range states {
				parts := w.parts[st.rule]
				switch {
				case w.searching(st):
					// A recursive rule searches each level; a property of
					// its name, not a list's integer key, is at the end of
					// its path (record D-16).
					next = append(next, st)
					if !it.intKey && parts[1] == string(it.name) {
						next = append(next, state{rule: st.rule, part: len(parts)})
					}
				case st.part >= len(parts):
					// An All rule: every element is under its path. A
					// recursive rule without All takes a string only.
					if w.rules[st.rule].All {
						next = append(next, state{rule: st.rule, part: st.part, under: true})
					}
				case parts[st.part] == "*":
					if !it.intKey && st.part == len(parts)-1 {
						// * at the end names the elements of a list, which
						// WordPress writes with integer keys: a string key
						// holds data that no rule reads (D-05 fails
						// closed). In a middle part, * names each element
						// of an array or object, whatever its key (M-008
						// D-30): the rest of the path names the data.
						return unreadable("a ruled list element with a string key", it.keyStart)
					}
					next = append(next, state{rule: st.rule, part: st.part + 1})
				case partNames(parts[st.part], string(it.name), it.intKey):
					next = append(next, state{rule: st.rule, part: st.part + 1})
				}
			}
			if len(next) > 0 {
				if w.wantKeys {
					w.keys = append(w.keys, string(it.name))
				}
				err := w.visit(it.val, next)
				if w.wantKeys {
					w.keys = w.keys[:len(w.keys)-1]
				}
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// partNames reports whether a part of a path that is not recursive names
// the element name of its level: * names each one, a key-name pattern the
// ones that fit, but no index, and any other part the one of its name.
func partNames(part, name string, index bool) bool {
	return part == "*" || part == name || !index && namePattern(part) && nameMatch(part, name)
}

// namePattern reports whether a part of a path is a key-name pattern
// (M-008 D-26): a name with * in it, not * alone, which names each
// string key or property of its level whose name fits, * standing for
// any run of bytes; an integer key or a list's element never fits.
func namePattern(part string) bool {
	return part != "*" && strings.Contains(part, "*")
}

// nameMatch reports whether name fits the key-name pattern.
func nameMatch(pattern, name string) bool {
	p, n := 0, 0
	star, mark := -1, 0
	for n < len(name) {
		switch {
		case p < len(pattern) && pattern[p] == '*':
			star, mark = p, n
			p++
		case p < len(pattern) && pattern[p] == name[n]:
			p++
			n++
		case star >= 0:
			p = star + 1
			mark++
			n = mark
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}

// searching reports whether st is a recursive rule's search for its
// property name, which reads every level of the value but strings.
func (w *walker) searching(st state) bool {
	return st.part == 0 && isRecursive(w.parts[st.rule])
}

// loose reports whether st is a state whose value may hold another
// shape than a string, which then changes nothing: an All rule at or
// under the end of its path, where every value but a string stays, a
// recursive rule at the end of its path, or a recursive rule's search.
func (w *walker) loose(st state) bool {
	parts := w.parts[st.rule]
	return w.searching(st) || st.part == len(parts) && (w.rules[st.rule].All || isRecursive(parts))
}

// keepsNumber reports whether n is a number at the end of st's path that
// its rule keeps (Rule.Numbers).
func (w *walker) keepsNumber(st state, n *node) bool {
	return st.part == len(w.parts[st.rule]) && (n.tok == 'i' || n.tok == 'd') && w.rules[st.rule].Numbers.keep(n.whole)
}

// visitString replaces a string at the end of a path (firstRule), or
// reads it as a serialized value when a path goes on through it. A
// string that does not look serialized where a path goes on is
// unreadable: the field's data is there in another shape (D-05 fails
// closed); an empty one holds none. A recursive rule's search reads a
// string that looks serialized and can be read whole, and leaves any
// other string as it is.
func (w *walker) visitString(n *node, states []state) error {
	if n.replaced {
		return nil
	}
	first, through := firstRule(states, w.parts, w.searching)
	if first >= 0 {
		r := w.rules[first]
		if r.Keys != nil {
			r.Keys(w.keys)
		}
		n.newStr = r.Replace(n.str)
		n.replaced = true
		if r.Count != nil {
			n.extra = r.Count(n.newStr) - len(n.newStr)
		}
		return nil
	}
	if n.inner == nil {
		if len(n.str) == 0 {
			return nil
		}
		if !looksSerialized(n.str) {
			if !through {
				return nil
			}
			return unreadable("a ruled field inside a string that is not serialized", n.start)
		}
		d, err := parse(n.str, n.depth+1)
		if err != nil && !through {
			return nil
		}
		if err != nil {
			return err
		}
		n.inner = d
		if d.refs && w.seen == nil {
			w.seen = map[seen]struct{}{}
		}
	}
	return w.visit(n.inner.root, states)
}

// mark sets changed on each node that holds a replaced string, and
// reports whether n does. A reference never changes: the value that it
// names does, where it sits.
func mark(n *node) bool {
	switch n.kind {
	case kindString:
		n.changed = n.replaced || n.inner != nil && mark(n.inner.root)
	case kindArray, kindObject:
		for _, it := range n.items {
			if mark(it.val) || it.keyChanged {
				n.changed = true
			}
		}
	}
	return n.changed
}

// sizeDoc returns the bytes that writeDoc appends for d, and the length
// that an s: of them counts: their bytes and the extra of each replaced
// string in them (Rule.Count, Visitor.LeafCount).
func sizeDoc(d *doc) (bytes, count int) {
	b, c := size(d, d.root)
	around := d.lo + len(d.src) - d.hi
	return around + b, around + c
}

// writeDoc appends d to buf: its value, with the whitespace around it
// as read.
func writeDoc(buf []byte, d *doc) []byte {
	buf = append(buf, d.src[:d.lo]...)
	buf = write(buf, d, d.root)
	return append(buf, d.src[d.hi:]...)
}

// size returns the bytes that write appends for n of d, and the length
// that an s: around them counts, as sizeDoc does. It keeps the new s:
// length of each changed string read as a serialized value in its node,
// so that write puts each level's bytes straight into one buffer: the
// memory stays the size of the value, whatever its nesting.
func size(d *doc, n *node) (bytes, count int) {
	if !n.changed {
		return n.end - n.start, n.end - n.start
	}
	switch n.kind {
	case kindString:
		b, l := len(n.newStr), len(n.newStr)+n.extra
		if !n.replaced {
			b, l = sizeDoc(n.inner)
			n.innerSize = l
		}
		head := len(`s:`) + len(strconv.Itoa(l)) + len(`:"`) + len(`";`)
		return head + b, head + l
	default: // kindArray, kindObject
		total := n.open - n.start + 1
		count = total
		for _, it := range n.items {
			b, c := size(d, it.val)
			total += keySize(it) + b
			count += keySize(it) + c
		}
		return total, count
	}
}

// write appends n of d to buf: its bytes as read when nothing in it
// changed, else its header, keys, and closing as read, around its
// rewritten parts. A changed string read as a serialized value takes
// the length that size kept, so size runs first.
func write(buf []byte, d *doc, n *node) []byte {
	if !n.changed {
		return append(buf, d.src[n.start:n.end]...)
	}
	switch n.kind {
	case kindString:
		l := len(n.newStr) + n.extra
		if !n.replaced {
			l = n.innerSize
		}
		buf = append(buf, "s:"...)
		buf = strconv.AppendInt(buf, int64(l), 10)
		buf = append(buf, ":\""...)
		if n.replaced {
			buf = append(buf, n.newStr...)
		} else {
			buf = writeDoc(buf, n.inner)
		}
		return append(buf, "\";"...)
	default: // kindArray, kindObject
		buf = append(buf, d.src[n.start:n.open]...)
		for _, it := range n.items {
			buf = writeKey(buf, d, it)
			buf = write(buf, d, it.val)
		}
		return append(buf, d.src[n.end-1:n.end]...)
	}
}

// keySize returns the bytes that writeKey appends for the key of it.
func keySize(it item) int {
	if !it.keyChanged {
		return it.val.start - it.keyStart
	}
	return len(`s:`) + len(strconv.Itoa(len(it.newKey))) + len(`:"`) + len(it.newKey) + len(`";`)
}

// writeKey appends the key of it to buf: as read, or a changed key as
// s: with its length in bytes.
func writeKey(buf []byte, d *doc, it item) []byte {
	if !it.keyChanged {
		return append(buf, d.src[it.keyStart:it.val.start]...)
	}
	buf = append(buf, "s:"...)
	buf = strconv.AppendInt(buf, int64(len(it.newKey)), 10)
	buf = append(buf, ":\""...)
	buf = append(buf, it.newKey...)
	return append(buf, "\";"...)
}
