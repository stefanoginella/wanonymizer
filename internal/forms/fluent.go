package forms

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ffRepeater is the element of a Fluent Forms repeater, whose response
// value is a list of rows, each a list of its children's values.
const ffRepeater = "repeater_field"

// ffCaptchas are the captcha responses that a Fluent Forms response
// keeps beside its fields (R-012, Helper.php:1825-1845).
var ffCaptchas = map[string]bool{
	"g-recaptcha-response": true, "h-captcha-response": true, "cf-turnstile-response": true,
}

// readFluent reads a form's form_fields JSON, {"fields": [...]}: each
// field by its attributes.name with its element, the fields of a
// container's columns and of a nested fields list too, and the children
// of a repeater_field by name[column]. A name or address field's fields
// object holds its inputs, which keep their field's element.
func readFluent(value []byte) ([]Field, error) {
	form := object(value)
	if form == nil {
		return nil, errNotJSON
	}
	var out []Field
	var walk func(list json.RawMessage)
	walk = func(list json.RawMessage) {
		for _, raw := range array(list) {
			f := object(raw)
			elem, _ := text(f["element"])
			name, ok := text(object(f["attributes"])["name"])
			if ok && name != "" && elem != "" {
				out = append(out, Field{Key: name, Type: elem})
				if elem == ffRepeater {
					for i, c := range array(f["fields"]) {
						if ce, ok := text(object(c)["element"]); ok && ce != "" {
							out = append(out, Field{Key: ffCell(name, strconv.Itoa(i)), Type: ce})
						}
					}
					continue
				}
			}
			for _, col := range array(f["columns"]) {
				walk(object(col)["fields"])
			}
			walk(f["fields"])
		}
	}
	walk(form["fields"])
	return out, nil
}

// ffCell is the key of a repeater's child: the repeater's name and the
// child's column, as PHP names the posted cell (name[column]).
func ffCell(name, column string) string { return name + "[" + column + "]" }

// locateFluent reads the path of a Fluent Forms value: in a response or
// draft JSON, the path itself; in an entry_details row, the field and
// input columns (field_name, sub_field_name), then the path inside the
// value (a repeater row serialized).
func locateFluent(w Where) (ref, bool) {
	p := w.Path
	if w.Field != "" {
		p = []string{w.Field}
		if w.Input != "" {
			p = append(p, w.Input)
		}
		p = append(p, w.Path...)
	}
	if len(p) == 0 || strings.HasPrefix(p[0], "_") || ffCaptchas[p[0]] {
		return ref{}, false
	}
	switch {
	case len(p) >= 3 && isDigits(p[1]) && isDigits(p[2]):
		return ref{field: ffCell(p[0], p[2])}, true
	case len(p) >= 2 && !isDigits(p[1]):
		return ref{field: p[0], input: p[1]}, true
	}
	return ref{field: p[0]}, true
}
