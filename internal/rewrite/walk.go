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
	// Integer keys are no keys (IntKey). A key that changes keeps the value's
	// structure: a new key that equals another key of its level, or that
	// PHP would read as an integer key, or a serialized object's property
	// name that would be empty, takes a suffix ~2, ~3, and so on, until
	// it does none of these (settleKeys). The leaves under a key keep its
	// old name in their path.
	Key func(old []byte) []byte
	// KeyCount, when it is not nil, takes Key's place in WalkWith and
	// RewriteWith. It gets path too, the names of the fields that hold the
	// array or object of the key, as Leaf gets those of a leaf: the key
	// itself is not in it. It returns n too, what the s: of a changed key
	// counts, as LeafCount does. It must not change path.
	KeyCount func(path []string, old []byte) (b []byte, n int)
	// KeyASCII, when it is not nil, takes Key's place in WalkJSONWith and
	// RewriteJSONWith: it gets the path that KeyCount gets, and the style
	// of the old name, and returns ascii, as LeafASCII does.
	KeyASCII func(path []string, old []byte, style JSONStyle) (b []byte, ascii bool)
	// IntKey, when it is not nil, gets each integer key of a serialized
	// array or object in decimal, as KeyCount gets a string key. One that
	// changes becomes a string key.
	IntKey func(path []string, old []byte) (b []byte, n int)
	// KeyAgain, when it is not nil, is called for a changed key that takes
	// a suffix of less characters: old is the key, and repl what Key,
	// KeyCount, KeyASCII, or IntKey gave for it. It returns the new bytes
	// that the suffix follows, and what they count in the s: of the key, so
	// that the whole key can stay as long as repl.
	KeyAgain func(path []string, old, repl []byte, less int) (b []byte, n int)
	// Unreadable, when it is not nil, takes the place of Leaf in WalkWith
	// and RewriteWith for each string inside the value that looks or
	// starts serialized (MaybeSerialized) and cannot be read whole: it
	// returns the new bytes of the string, or old for no change. The rest of the value is walked as usual. When it is
	// nil, a string that looks serialized and cannot be read whole makes
	// the whole value unreadable in WalkWith, and is a leaf in RewriteWith.
	Unreadable func(old []byte) []byte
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
// v.LeafCount when it is not nil, with each string leaf and its path. With
// v.Unreadable, a string inside the value that cannot be read whole gives
// no error: v.Unreadable gets it.
func WalkWith(value []byte, v Visitor) ([]byte, error) {
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	if v.Unreadable != nil {
		expandLoose(d.root)
	} else if err := expand(d.root); err != nil {
		return nil, err
	}
	if !walkLeaves(d.root, nil, v) {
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

// MaybeSerialized reports whether value looks serialized
// (LooksSerialized) or starts so (StartsSerialized): the sweep reads such
// a value as a serialized one, and empties it when it cannot be read
// whole.
func MaybeSerialized(value []byte) bool {
	return looksSerialized(value) || StartsSerialized(value)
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

// expandLoose reads each string under n that looks serialized or starts
// so, that no rule replaced, and that is not read yet, as expand does, at
// any depth. One that cannot be read whole stays a string, marked unread,
// and the strings around it are still read.
func expandLoose(n *node) {
	switch n.kind {
	case kindString:
		if n.replaced {
			return
		}
		if n.inner == nil && !n.unread && MaybeSerialized(n.str) {
			d, err := parse(n.str, n.depth+1)
			n.inner, n.unread = d, err != nil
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
// string leaf under n, whose path is path, v.Unreadable, when it is not
// nil, with each string marked unread, v.Key, or v.KeyCount, with
// each string key of an array and each property name of an object under
// n, and v.IntKey with each integer key, sets changed on each node that
// holds a changed string or key, and reports whether n does.
func walkLeaves(n *node, path []string, v Visitor) bool {
	w := leafWalk{v: v}
	return w.leaves(n, path)
}

// leafWalk is a walk of the leaves of a value (walkLeaves).
type leafWalk struct {
	v Visitor
	// rooms holds, for each string around the node being walked that is
	// read as a serialized value, the most that its s: may still count
	// beyond its old length with as many digits (Visitor.LeafRoom).
	rooms []int
}

// leaves walks n, whose path is path, as walkLeaves does.
func (w *leafWalk) leaves(n *node, path []string) bool {
	switch n.kind {
	case kindString:
		if n.replaced {
			return true // a rule's string: no leaf
		}
		if n.inner != nil {
			if w.v.LeafRoom == nil {
				n.changed = w.leaves(n.inner.root, path)
				return n.changed
			}
			w.rooms = append(w.rooms, sameDigitsMax(len(n.str))-len(n.str))
			n.changed = w.leaves(n.inner.root, path)
			w.rooms = w.rooms[:len(w.rooms)-1]
			return n.changed
		}
		var nb []byte
		count := -1
		switch {
		case n.unread && w.v.Unreadable != nil:
			nb = w.v.Unreadable(n.str)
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
		if walkKeys(n, path, w.v) {
			n.changed = true
		}
		for _, it := range n.items {
			if w.leaves(it.val, append(path[:len(path):len(path)], string(it.name))) {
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

// walkKeys calls v.Key, or v.KeyCount, with each string key of the array
// n, or each property name of the object n, whose path is path, and
// v.IntKey with each integer key, keeps each changed one, settled by
// settleKeys, and reports whether one changed. A property keeps the class
// part of its name.
func walkKeys(n *node, path []string, v Visitor) bool {
	if v.Key == nil && v.KeyCount == nil && v.IntKey == nil {
		return false
	}
	keys := make([]levelKey, len(n.items))
	changed := false
	for i := range n.items {
		it := &n.items[i]
		keys[i].old = it.name
		var nk []byte
		var count int
		switch {
		case it.intKey && v.IntKey != nil:
			nk, count = v.IntKey(path, it.name)
		case it.intKey || v.Key == nil && v.KeyCount == nil:
			continue
		case v.KeyCount != nil:
			nk, count = v.KeyCount(path, it.name)
		default:
			nk = v.Key(it.name)
			count = len(nk)
		}
		if !bytes.Equal(nk, it.name) {
			keys[i].repl, keys[i].changed, changed = nk, true, true
			keys[i].extra = count - len(nk)
		}
	}
	if !changed {
		return false
	}
	settleKeys(keys, n.kind == kindObject, path, v.KeyAgain)
	for i := range n.items {
		if keys[i].changed {
			it := &n.items[i]
			it.newKey, it.keyChanged = append(bytes.Clone(it.prefix), keys[i].repl...), true
			it.extra = keys[i].extra
		}
	}
	return true
}

// levelKey is a key of one array or object level: its old bytes, and
// its new ones when changed, with what the s: of the key counts beyond
// them (item.extra).
type levelKey struct {
	old, repl []byte
	changed   bool
	extra     int
}

// settleKeys gives each changed key of one level that equals another
// key of the level, an unchanged one or an earlier changed one as it
// ends, or that PHP reads as an integer key (0, 7, -12; never 07 or
// +7), or, for a property of a serialized object (property), that is
// empty, which PHP does not read for a private one, a suffix ~2, ~3,
// and so on, the first that makes it none of these, so that the level
// keeps its elements and the type of its keys. Unchanged keys stay as
// they are. Keys compare without the class part of a property's name.
// again, when it is not nil, is the Visitor.KeyAgain of the walk, and path
// that of the level: it gives the text before each longer suffix.
func settleKeys(keys []levelKey, property bool, path []string, again func(path []string, old, repl []byte, less int) ([]byte, int)) {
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
		v, text, less := k.repl, k.repl, 0
		for n := 2; taken[string(v)] || intKey(v) || property && len(v) == 0; n++ {
			suffix := "~" + strconv.Itoa(n)
			if again != nil && len(suffix) != less {
				count := 0
				text, count = again(path, k.old, k.repl, len(suffix))
				k.extra = count - len(text)
				less = len(suffix)
			}
			v = append(bytes.Clone(text), suffix...)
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
