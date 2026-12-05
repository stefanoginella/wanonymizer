package rewrite

import "bytes"

// visitFunc returns the new bytes of a string leaf from its name and its
// decoded old bytes, or old (or equal bytes) for no change. It must not
// change old.
type visitFunc = func(name string, old []byte) []byte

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
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	if err := expand(d.root); err != nil {
		return nil, err
	}
	if !walkLeaves(d.root, "", visit) {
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

// walkLeaves calls visit with each string leaf under n, whose name is
// name when n is a string, sets changed on each node that holds a
// changed string, and reports whether n does.
func walkLeaves(n *node, name string, visit visitFunc) bool {
	switch n.kind {
	case kindString:
		if n.inner != nil {
			n.changed = walkLeaves(n.inner.root, name, visit)
			return n.changed
		}
		nb := visit(name, n.str)
		if !bytes.Equal(nb, n.str) {
			n.newStr, n.replaced, n.changed = nb, true, true
		}
	case kindArray, kindObject:
		for _, it := range n.items {
			if walkLeaves(it.val, string(it.name), visit) {
				n.changed = true
			}
		}
	}
	return n.changed
}
