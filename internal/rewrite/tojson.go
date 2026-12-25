package rewrite

import "encoding/json"

// ToJSON reads value whole as a PHP-serialized value, as Walk does, and
// returns it as JSON text, for a reader of the JSON form of the same data:
// an array whose keys are all integers as a list of its elements, in their
// order, and any other array, or an object, as an object with its
// properties' names without their class; a string as a string, one that
// looks serialized too, each byte that is not UTF-8 as U+FFFD; a number as
// written; and null for a value that JSON has no form for (an enum, NAN, or
// INF) and for r: and R:, so that no reference makes an endless text. An
// error is ErrUnreadable.
func ToJSON(value []byte) ([]byte, error) {
	d, err := parse(value, 0)
	if err != nil {
		return nil, err
	}
	return appendJSON(make([]byte, 0, len(value)), d, d.root), nil
}

// appendJSON appends n of d to out as ToJSON writes it.
func appendJSON(out []byte, d *doc, n *node) []byte {
	switch n.kind {
	case kindString:
		return append(out, encodeJSONString(n.str, false, false)...)
	case kindArray, kindObject:
		list := n.kind == kindArray
		for _, it := range n.items {
			list = list && it.intKey
		}
		open, end := byte('{'), byte('}')
		if list {
			open, end = '[', ']'
		}
		out = append(out, open)
		for i, it := range n.items {
			if i > 0 {
				out = append(out, ',')
			}
			if !list {
				out = append(append(out, encodeJSONString(it.name, false, false)...), ':')
			}
			out = appendJSON(out, d, it.val)
		}
		return append(out, end)
	case kindScalar:
		if n.tok == 'b' {
			if d.src[n.start+2] == '1' {
				return append(out, "true"...)
			}
			return append(out, "false"...)
		}
		if n.tok == 'i' || n.tok == 'd' {
			if num := d.src[n.start+2 : n.end-1]; json.Valid(num) {
				return append(out, num...)
			}
		}
	}
	return append(out, "null"...)
}
