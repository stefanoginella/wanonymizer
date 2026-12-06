package rewrite

import "bytes"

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

// WalkWith walks value as Walk does, and calls v.Leaf with each string
// leaf and its path.
func WalkWith(value []byte, v Visitor) ([]byte, error) {
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	if err := expand(d.root); err != nil {
		return nil, err
	}
	if !walkLeaves(d.root, nil, v.Leaf) {
		return bytes.Clone(value), nil
	}
	return writeDoc(make([]byte, 0, sizeDoc(d)), d), nil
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

// walkLeaves calls leaf with each string leaf under n, whose path is
// path, sets changed on each node that holds a changed string, and
// reports whether n does.
func walkLeaves(n *node, path []string, leaf func([]string, []byte) []byte) bool {
	switch n.kind {
	case kindString:
		if n.inner != nil {
			n.changed = walkLeaves(n.inner.root, path, leaf)
			return n.changed
		}
		nb := leaf(path, n.str)
		if !bytes.Equal(nb, n.str) {
			n.newStr, n.replaced, n.changed = nb, true, true
		}
	case kindArray, kindObject:
		for _, it := range n.items {
			if walkLeaves(it.val, append(path[:len(path):len(path)], string(it.name)), leaf) {
				n.changed = true
			}
		}
	}
	return n.changed
}
