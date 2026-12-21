package forms

import (
	"encoding/json"
	"strings"

	"github.com/stefanoginella/wanonymizer/packs"
)

// gfFileType is the type of a Gravity Forms file row: an entry meta key
// of 128 hex digits (a SHA-512 prefix of the file) whose value is the
// file's serialized {path, url, file_name} (R-011, fileupload.php).
const gfFileType = "fileupload"

// gfRadioType is the type of a Gravity Forms radio field, whose entry
// value is what it stores for one of its choices, or the answer that the
// visitor typed in its Other choice (class-gf-field-radio.php).
const gfRadioType = "radio"

// The keys of a Gravity Forms draft's submission JSON whose properties
// are input IDs (R-011, forms_model.php:4290-4310).
var gfDraftKeys = map[string]bool{"submitted_values": true, "partial_entry": true}

// readGravity reads a form's display_meta JSON: each field of its
// fields list, and of a nested fields list (a repeater's), by its id; a
// radio field with its choices (gravityChoices).
func readGravity(value []byte) ([]Field, error) {
	form := object(value)
	if form == nil {
		return nil, errNotJSON
	}
	var out []Field
	var walk func(list json.RawMessage)
	walk = func(list json.RawMessage) {
		for _, raw := range array(list) {
			f := object(raw)
			id, ok := text(f["id"])
			typ, ok2 := text(f["type"])
			if ok && ok2 && isDigits(id) {
				field := Field{Key: id, Type: typ}
				if packs.LowerASCII(typ) == gfRadioType {
					field.Choices = gravityChoices(f["choices"])
				}
				out = append(out, field)
			}
			if nested, ok := f["fields"]; ok {
				walk(nested)
			}
		}
	}
	walk(form["fields"])
	return out, nil
}

// gravityChoices returns what an entry stores for each choice of a radio
// field's choices list: its value, and its text, which Gravity Forms
// stores where the value is empty and the field's choice values are off
// (class-gf-field-radio.php, get_radio_choices); both are admin text. It
// is never nil: a radio field with no choices list has no choice, so
// each of its values is a typed answer.
func gravityChoices(list json.RawMessage) []string {
	out := []string{}
	for _, raw := range array(list) {
		c := object(raw)
		for _, k := range []string{"value", "text"} {
			if v, ok := text(c[k]); ok && v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

// locateGravity reads where a Gravity Forms entry value sits: an entry
// meta key, or an input ID inside a draft's submission JSON.
func locateGravity(w Where) (ref, bool) {
	if w.Key != "" {
		if isHex128(w.Key) {
			return ref{typ: gfFileType}, true
		}
		return gfInputID(w.Key)
	}
	if len(w.Path) < 2 || !gfDraftKeys[w.Path[0]] {
		return ref{}, false
	}
	if len(w.Path) >= 3 {
		// submitted_values keys a multi-input field's value by its field
		// ID, an object of its inputs by input ID (forms_model.php:4282,
		// class-gf-field.php:1273): field/input. A deeper string of a
		// field's value (a list's rows) is the field's.
		if in, ok := gfInputID(w.Path[2]); ok && in.input != "" && in.field == w.Path[1] {
			return in, true
		}
		f, ok := gfInputID(w.Path[1])
		f.input = ""
		return f, ok
	}
	return gfInputID(w.Path[1])
}

// gfInputID reads a field ID N or an input ID N.k.
func gfInputID(s string) (ref, bool) {
	field, input, dot := strings.Cut(s, ".")
	if !isDigits(field) || dot && !isDigits(input) {
		return ref{}, false
	}
	return ref{field: field, input: input}, true
}

// FileRowKey reports whether key, a key whose value an entries block of
// the reader r reads, is a hash of the URL of the file whose row its
// value is: a Gravity Forms key of 128 hex digits, the SHA-512 of the
// url of its {path, url, file_name} value (fileupload.php:1662), which
// the run gives the SHA-512 of the new URL (M-008 D-23).
func FileRowKey(r packs.FormReader, key string) bool {
	return r == packs.GravityForms && isHex128(key)
}

// isHex128 reports whether s is 128 hex digits.
func isHex128(s string) bool {
	if len(s) != 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i] | 0x20; !isDigit(s[i]) && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
