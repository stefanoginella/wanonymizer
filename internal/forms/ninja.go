package forms

import (
	"errors"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// nfFieldsKey is the nf3_field_meta key of a repeater's fields setting.
const nfFieldsKey = "fields"

// errNinjaFields is the error of a repeater's fields setting that is not
// a serialized value. It is a fixed text.
var errNinjaFields = errors.New("form definition: a repeater's fields setting that is not serialized")

// readNinja reads a row of nf3_fields (no Key: Field the field's ID,
// Value its type), or a repeater's serialized fields setting (Key
// fields), each child by its id with its type (R-011: a list of
// {id, type, label, ...}, child IDs <repeater>.<n>). Another key gives
// no field.
func readNinja(d Definition) ([]Field, error) {
	switch {
	case d.Key == "":
		if !isDigits(d.Field) {
			return nil, nil
		}
		return []Field{{Key: d.Field, Type: string(d.Value)}}, nil
	case packs.LowerASCII(d.Key) != nfFieldsKey:
		return nil, nil
	}
	type child struct{ id, typ string }
	var children []child
	at := map[string]int{}
	_, err := rewrite.WalkWith(d.Value, rewrite.Visitor{Leaf: func(path []string, old []byte) []byte {
		if len(path) != 2 || path[1] != "id" && path[1] != "type" {
			return old
		}
		i, ok := at[path[0]]
		if !ok {
			i = len(children)
			at[path[0]] = i
			children = append(children, child{})
		}
		if path[1] == "id" {
			children[i].id = string(old)
		} else {
			children[i].typ = string(old)
		}
		return old
	}})
	if err != nil {
		return nil, errNinjaFields
	}
	var out []Field
	for _, c := range children {
		if c.id != "" && c.typ != "" {
			out = append(out, Field{Key: c.id, Type: c.typ})
		}
	}
	return out, nil
}

// locateNinja reads a Ninja Forms submission's meta key _field_<id>; in
// a repeater's value, the value of each element <child>_<row> is the
// child's, and the rest of the element (its id) is the plugin's.
func locateNinja(w Where) (ref, bool) {
	id, ok := cutField(w.Key)
	if !ok || !isDigits(id) {
		return ref{}, false
	}
	if len(w.Path) > 0 {
		if child, ok := nfChild(id, w.Path[0]); ok {
			if len(w.Path) < 2 || w.Path[1] != "value" {
				return ref{}, false
			}
			return ref{field: child}, true
		}
	}
	return ref{field: id}, true
}

// nfChild reads an element key of a repeater's value, <id>.<n>_<row>,
// as the child ID <id>.<n>.
func nfChild(id, key string) (string, bool) {
	rest, ok := strings.CutPrefix(key, id+".")
	if !ok {
		return "", false
	}
	n, row, ok := strings.Cut(rest, "_")
	if !ok || !isDigits(n) || !isDigits(row) {
		return "", false
	}
	return id + "." + n, true
}
