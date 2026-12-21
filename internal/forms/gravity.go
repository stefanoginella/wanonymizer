package forms

import (
	"encoding/json"
	"html"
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
// (class-gf-field-radio.php, get_radio_choices); both are admin text.
// Each is in two forms, the spaces at its ends trimmed (gfTrim): as
// display_meta holds it, which Gravity Forms' own matcher compares
// (forms_model.php, maybe_trim_input of the choice value); and with its
// HTML entities decoded (gfEntities), as the browser posts it from the
// form's value attribute (kses stores a text's & as &amp;). It is never
// nil: a radio field with no choices list has no choice, so each of its
// values is a typed answer.
func gravityChoices(list json.RawMessage) []string {
	out := []string{}
	for _, raw := range array(list) {
		c := object(raw)
		for _, k := range []string{"value", "text"} {
			v, ok := text(c[k])
			if !ok {
				continue
			}
			for _, f := range []string{gfTrim(v), gfTrim(gfEntities(v))} {
				if f != "" && (len(out) == 0 || out[len(out)-1] != f) {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// gfTrim returns s without the characters that PHP's trim() strips at
// its ends, as Gravity Forms trims a posted value before it stores it
// (forms_model.php, maybe_trim_input).
func gfTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0b")
}

// gfEntities returns s with each HTML character reference that ends in
// a semicolon decoded, as the browser decodes the value attribute that
// WordPress writes with esc_attr: esc_attr keeps such a reference and
// writes any other & as &amp;, so the browser posts that & as it is.
func gfEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '&')
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i:]
		n := entityLen(s)
		if n == 0 {
			b.WriteByte('&')
			s = s[1:]
			continue
		}
		ref := s[:n]
		d := html.UnescapeString(ref)
		// A name that HTML does not know whole stays as it is: a known
		// shorter name at its start (&notit; reads as &not;) is no
		// reference here, as esc_attr would escape its &.
		if d == ref || strings.HasSuffix(d, ";") && ref != "&semi;" {
			b.WriteByte('&')
			s = s[1:]
			continue
		}
		b.WriteString(d)
		s = s[n:]
	}
}

// entityLen returns the length of the character reference at the start
// of s that ends in a semicolon (&name;, &#digits;, &#xhex;), else 0.
func entityLen(s string) int {
	i := 1
	switch {
	case strings.HasPrefix(s, "&#x") || strings.HasPrefix(s, "&#X"):
		i = 3
		for i < len(s) && isHexDigit(s[i]) {
			i++
		}
		if i == 3 {
			return 0
		}
	case strings.HasPrefix(s, "&#"):
		i = 2
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		if i == 2 {
			return 0
		}
	default:
		for i < len(s) && (isDigit(s[i]) || s[i]|0x20 >= 'a' && s[i]|0x20 <= 'z') {
			i++
		}
		if i == 1 {
			return 0
		}
	}
	if i < len(s) && s[i] == ';' {
		return i + 1
	}
	return 0
}

// isHexDigit reports whether c is a hex digit.
func isHexDigit(c byte) bool {
	return isDigit(c) || c|0x20 >= 'a' && c|0x20 <= 'f'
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
