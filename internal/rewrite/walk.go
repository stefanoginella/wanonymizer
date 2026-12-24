package rewrite

import (
	"bytes"
	"strconv"
)

// visitFunc returns the new bytes of a string leaf from its name and its
// decoded old bytes, or old (or equal bytes) for no change. It must not
// change old.
type visitFunc = func(name string, old []byte) []byte

// Visitor holds what WalkWith and WalkJSONWith call.
type Visitor struct {
	// Leaf returns the new bytes of a string leaf from its path and its
	// decoded old bytes, or old (or equal bytes) for no change. It must
	// not change old or path. The path holds the names of the fields
	// that hold the leaf, the outermost first: in a serialized value,
	// the array key or object property (without its class) of each
	// level, an integer key in decimal; in JSON, the property of each
	// object level, as an array adds no name. A leaf that is the value
	// itself has an empty path.
	Leaf func(path []string, old []byte) []byte
	// LeafCount, when it is not nil, takes Leaf's place in WalkWith and
	// RewriteWith: it returns the new bytes of a string leaf as Leaf
	// does, and n, the length that the s: of a changed one counts, as
	// Rule.Count gives it.
	LeafCount func(path []string, old []byte) (b []byte, n int)
	// LeafRoom, when it is not nil, takes LeafCount's place in WalkWith:
	// it gets room too, the most that the n of a changed leaf may exceed
	// len(old) so that neither the leaf's s: nor the s: of a string
	// around it in the value gains a digit, after the leaves before it.
	LeafRoom func(path []string, old []byte, room int) (b []byte, n int)
	// LeafASCII, when it is not nil, takes Leaf's place in WalkJSONWith:
	// it returns the new bytes of a string leaf as Leaf does, and ascii
	// true to write a changed one with \u for each character from
	// U+0080, as PHP's json_encode() writes it by default, whatever the
	// style of the old string. style is the old string as written, and
	// how a changed one is written anyway (JSONStyle), so that the
	// visitor can count what is written.
	LeafASCII func(path []string, old []byte, style JSONStyle) (b []byte, ascii bool)
	// Key, when it is not nil, returns the new bytes of a string key of
	// a serialized array, of a property name of a serialized object
	// (without the \0Class\0 or \0*\0 of a private or protected one,
	// which stays), or of a property name of a JSON object, from its
	// decoded old bytes, or old for no change; it must not change old.
	// Integer keys are no keys. A key that changes keeps the value's
	// structure: a new key that equals another key of its level, or that
	// PHP would read as an integer key, or a serialized object's property
	// name that would be empty, takes a suffix ~2, ~3, and so on, until
	// it does none of these (settleKeys). The leaves under a key keep its
	// old name in their path.
	Key func(old []byte) []byte
	// Mark, when it is not nil, returns the caller's marks of a name of an
	// array or object, one bit each, from its decoded old bytes, which it
	// must not change or keep. An integer key has none. Marked is called
	// before each leaf with its Holder: the marks of the leaf's own name,
	// and those of all the names of the array or object that holds this
	// name, whatever their order. A string of a list, an array whose keys
	// are all integers, gets those of the list, but one of a list inside a
	// list gets none. Set both or none.
	//
	// At is where the value itself sits, when it is a string of another
	// value: the Holder that Marked gave for that string. So a value that is
	// a list at its top gives its strings the marks of the string that holds
	// it, as a list that is no text does. A serialized string inside a
	// serialized value is read in the same way.
	Mark   func(name []byte) uint8
	Marked func(h Holder)
	At     Holder
}

// lastName adapts a visitFunc to a Leaf: the name of a leaf is the last
// name of its path, or "".
func lastName(visit visitFunc) func([]string, []byte) []byte {
	return func(path []string, old []byte) []byte {
		name := ""
		if len(path) > 0 {
			name = path[len(path)-1]
		}
		return visit(name, old)
	}
}

// Walk reads value whole, as Rewrite does, and calls visit with each
// string leaf in the order of the value: its name and its decoded bytes.
// The name is the array key or the object property (without its class)
// that holds the string, an integer key in decimal, and "" for a value
// that is a string itself. A string that WordPress reads as serialized
// (double serialization) is no leaf: its value is read again, and its
// own strings are, the root of it with the name of the string. Keys,
// class names, other scalars, and r: and R: are no leaves; a string
// that a reference names is visited once, where it sits.
//
// Walk calls visit only once the value, its serialized strings
// included, is read whole, so an error comes before any call. It
// writes the value again with each changed string as s: with its length
// in bytes, the outer strings of a changed serialized string included,
// and every other byte as read; when nothing changes it returns a copy
// of value. An error is ErrUnreadable.
func Walk(value []byte, visit visitFunc) ([]byte, error) {
	return WalkWith(value, Visitor{Leaf: lastName(visit)})
}

// WalkWith walks value as Walk does, and calls v.Leaf, or v.LeafRoom or
// v.LeafCount when it is not nil, with each string leaf and its path.
func WalkWith(value []byte, v Visitor) ([]byte, error) {
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	if err := expand(d.root); err != nil {
		return nil, err
	}
	if !walkLeaves(d.root, v) {
		return bytes.Clone(value), nil
	}
	return writeNew(d), nil
}

// LooksSerialized reports whether WordPress's is_serialized() (strict)
// takes value for a serialized value, so that maybe_unserialize() would
// read it. A value that does not look serialized is text: Walk reports
// it as unreadable, as it does a value that looks serialized and cannot
// be read whole.
func LooksSerialized(value []byte) bool {
	return looksSerialized(value)
}

// expand reads each string under n that looks serialized as a value of
// its own, at any depth, so that a value that cannot be read whole fails
// before visit sees a leaf. An inner value's strings point into the
// bytes of the string that holds it, so the memory grows with the
// nodes, not with the bytes of each level.
func expand(n *node) error {
	switch n.kind {
	case kindString:
		if !looksSerialized(n.str) {
			return nil
		}
		d, err := parse(n.str, n.depth+1)
		if err != nil {
			return err
		}
		n.inner = d
		return expand(d.root)
	case kindArray, kindObject:
		for _, it := range n.items {
			if err := expand(it.val); err != nil {
				return err
			}
		}
	}
	return nil
}

// expandLoose reads each string under n that looks serialized, that
// no rule replaced, and that is not read yet, as expand does, at any
// depth; one that cannot be read whole stays a string, a leaf.
func expandLoose(n *node) {
	switch n.kind {
	case kindString:
		if n.replaced {
			return
		}
		if n.inner == nil && looksSerialized(n.str) {
			if d, err := parse(n.str, n.depth+1); err == nil && expand(d.root) == nil {
				n.inner = d
			}
		}
		if n.inner != nil {
			expandLoose(n.inner.root)
		}
	case kindArray, kindObject:
		for _, it := range n.items {
			expandLoose(it.val)
		}
	}
}

// walkLeaves calls v.Leaf, or v.LeafRoom or v.LeafCount, with each
// string leaf under n, the root of a value, and v.Key with each string
// key of an array and each property name of an object under n, sets
// changed on each node that holds a changed string or key, and reports
// whether n does.
func walkLeaves(n *node, v Visitor) bool {
	w := leafWalk{v: v}
	return w.leaves(n, nil, v.At)
}

// leafWalk is a walk of the leaves of a value (walkLeaves).
type leafWalk struct {
	v Visitor
	// rooms holds, for each string around the node being walked that is
	// read as a serialized value, the most that its s: may still count
	// beyond its old length with as many digits (Visitor.LeafRoom).
	rooms []int
}

// leaves walks n, whose path is path and which sits at h, as walkLeaves
// does.
func (w *leafWalk) leaves(n *node, path []string, h Holder) bool {
	switch n.kind {
	case kindString:
		if n.replaced {
			return true // a rule's string: no leaf
		}
		if n.inner != nil {
			if w.v.LeafRoom == nil {
				n.changed = w.leaves(n.inner.root, path, h)
				return n.changed
			}
			w.rooms = append(w.rooms, sameDigitsMax(len(n.str))-len(n.str))
			n.changed = w.leaves(n.inner.root, path, h)
			w.rooms = w.rooms[:len(w.rooms)-1]
			return n.changed
		}
		if w.v.Marked != nil {
			w.v.Marked(h)
		}
		var nb []byte
		count := -1
		switch {
		case w.v.LeafRoom != nil:
			room := sameDigitsMax(len(n.str)) - len(n.str)
			for _, r := range w.rooms {
				room = min(room, r)
			}
			nb, count = w.v.LeafRoom(path, n.str, room)
		case w.v.LeafCount != nil:
			nb, count = w.v.LeafCount(path, n.str)
		default:
			nb = w.v.Leaf(path, n.str)
		}
		if !bytes.Equal(nb, n.str) {
			n.newStr, n.replaced, n.changed = nb, true, true
			if count < 0 {
				count = len(nb)
			}
			n.extra = count - len(nb)
			for i := range w.rooms {
				w.rooms[i] -= count - len(n.str)
			}
		}
	case kindArray, kindObject:
		if w.v.Key != nil && walkKeys(n, w.v.Key) {
			n.changed = true
		}
		var g groupMarks
		if w.v.Mark != nil {
			g = itemsMarks(n.items, w.v.Mark)
		}
		for _, it := range n.items {
			var at Holder
			if w.v.Mark != nil {
				at = g.under(h, it.name, w.v.Mark)
			}
			if w.leaves(it.val, append(path[:len(path):len(path)], string(it.name)), at) {
				n.changed = true
			}
		}
	}
	return n.changed
}

// sameDigitsMax returns the largest number with as many decimal digits
// as n: 9 for 0 to 9, 99 for 10 to 99, and so on.
func sameDigitsMax(n int) int {
	m := 9
	for n > m {
		m = m*10 + 9
	}
	return m
}

// walkKeys calls key with each string key of the array n, or each
// property name of the object n, keeps each changed one,
// settled by settleKeys, and reports whether one changed. A property
// keeps the class part of its name.
func walkKeys(n *node, key func([]byte) []byte) bool {
	keys := make([]levelKey, len(n.items))
	changed := false
	for i, it := range n.items {
		keys[i].old = it.name
		if it.intKey {
			continue
		}
		if nk := key(it.name); !bytes.Equal(nk, it.name) {
			keys[i].repl, keys[i].changed, changed = nk, true, true
		}
	}
	if !changed {
		return false
	}
	settleKeys(keys, n.kind == kindObject)
	for i := range n.items {
		if keys[i].changed {
			it := &n.items[i]
			it.newKey, it.keyChanged = append(bytes.Clone(it.prefix), keys[i].repl...), true
		}
	}
	return true
}

// levelKey is a key of one array or object level: its old bytes, and
// its new ones when changed.
type levelKey struct {
	old, repl []byte
	changed   bool
}

// settleKeys gives each changed key of one level that equals another
// key of the level, an unchanged one or an earlier changed one as it
// ends, or that PHP reads as an integer key (0, 7, -12; never 07 or
// +7), or, for a property of a serialized object (property), that is
// empty, which PHP does not read for a private one, a suffix ~2, ~3,
// and so on, the first that makes it none of these, so that the level
// keeps its elements and the type of its keys. Unchanged keys stay as
// they are. Keys compare without the class part of a property's name.
func settleKeys(keys []levelKey, property bool) {
	taken := make(map[string]bool, len(keys))
	for _, k := range keys {
		if !k.changed {
			taken[string(k.old)] = true
		}
	}
	for i := range keys {
		k := &keys[i]
		if !k.changed {
			continue
		}
		v := k.repl
		for n := 2; taken[string(v)] || intKey(v) || property && len(v) == 0; n++ {
			v = append(bytes.Clone(k.repl), "~"+strconv.Itoa(n)...)
		}
		k.repl = v
		taken[string(v)] = true
	}
}

// intKey reports whether PHP reads k as an integer array key: 0, or an
// optional - and a digit from 1 to 9 and more digits.
func intKey(k []byte) bool {
	s := k
	if len(s) > 1 && s[0] == '-' {
		s = s[1:]
		if s[0] == '0' {
			return false // -0 stays a string
		}
	}
	if len(s) == 0 || len(s) > 1 && s[0] == '0' {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
