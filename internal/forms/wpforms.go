package forms

import (
	"encoding/json"
	"strconv"
)

// wpValueInput is the input of a wpforms_entry_fields row: the field's
// value, as its entry's fields JSON names it.
const wpValueInput = "value"

// wpOwn are the properties of a WPForms field object that are no entry
// value: its label, its ID, and its type (R-012, every field object
// carries name, value, id, and type).
var wpOwn = map[string]bool{"name": true, "id": true, "type": true}

// readWPForms reads an entry's fields JSON, an object keyed by field ID:
// each field object by its ID, of its own type. PHP's json_encode writes
// fields whose IDs run 0, 1, 2, ... as a list, each field at the index
// of its ID, and no field as [].
func readWPForms(value []byte) ([]Field, error) {
	keys, ok := orderedKeys(value)
	fields := object(value)
	if !ok {
		list := array(value)
		if list == nil {
			return nil, errNotJSON
		}
		fields = make(map[string]json.RawMessage, len(list))
		keys = make([]string, len(list))
		for i, f := range list {
			keys[i] = strconv.Itoa(i)
			fields[keys[i]] = f
		}
	}
	var out []Field
	for _, id := range keys {
		typ, ok := text(object(fields[id])["type"])
		if isDigits(id) && ok && typ != "" {
			out = append(out, Field{Key: id, Type: typ})
		}
	}
	return out, nil
}

// locateWPForms reads where a WPForms value sits: in a fields JSON, the
// field ID and the path in its field object, each index as * (the
// input); in a wpforms_entry_fields row, the field column, the field's
// value input.
func locateWPForms(w Where) (ref, bool) {
	if w.Field != "" {
		return ref{field: w.Field, input: wpValueInput}, isDigits(w.Field)
	}
	if len(w.Path) < 2 || !isDigits(w.Path[0]) || len(w.Path) == 2 && wpOwn[w.Path[1]] {
		return ref{}, false
	}
	return ref{field: w.Path[0], input: joinPath(w.Path[1:])}, true
}
