package forms

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/packs"
)

// gfFileType is the type of a Gravity Forms file row: an entry meta key
// of 128 hex digits (a SHA-512 prefix of the file) whose value is the
// file's serialized {path, url, file_name} (R-011, fileupload.php).
const gfFileType = "fileupload"

// gfMultiType is the type of a Gravity Forms multiselect field, whose
// entry value holds all of its selected choices (class-gf-field-multiselect.php).
const gfMultiType = "multiselect"

// gfChoiceTypes are the types of the Gravity Forms fields whose entry
// values are checked against their choices: a value is what the field
// stores for its choices, or the answer that the visitor typed in a radio
// field's Other choice, or a choice that the form does not hold (R-014).
var gfChoiceTypes = map[string]bool{"radio": true, "select": true, gfMultiType: true, "checkbox": true}

// gfProductTypes are the types of the fields that are choice fields only
// when their inputType, which names the class of the field, is one of
// gfProductInputs (class-gf-fields.php), or when they have choices and no
// inputType, as an imported form can hold them (R-015). Any other one,
// such as a single product, a price that the visitor types (gfIsPrice), or
// a number, has no choices, also where a list of them stayed in the form.
var gfProductTypes = map[string]bool{"product": true, "option": true, "shipping": true, "quantity": true}

// gfPriceTypes are the types of the fields that store the price of a
// choice with it (enablePrice, R-014).
var gfPriceTypes = map[string]bool{"product": true, "option": true, "shipping": true}

// gfProductInputs are the input types of a product field with choices.
var gfProductInputs = map[string]bool{"radio": true, "select": true, "checkbox": true}

// gfNameType is the type of a Gravity Forms name field, and gfPrefixInput
// and gfSuffixInput are its inputs whose values can be typed text: the
// prefix, a choice of the field's own list of prefixes, or typed text in a
// field without one; and the suffix, always typed text (R-021).
const (
	gfNameType    = "name"
	gfPrefixInput = "2"
	gfSuffixInput = "8"
)

// gfPrice is a price as an entry stores it after a choice, a plain
// number with no symbol and no thousands separator (10, 10.5, 0, -5).
// GFCommon::to_number writes no zeros at the end of its decimals, but an
// entry from the API can hold them (10.00).
var gfPrice = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// The parts of gfAmount. gfNumber is one number of at most 8 digits before
// its decimal mark: with no thousands marks, or with one mark (a comma, a
// point, a space, or ') before each 3 digits, and at most 2 decimals after
// a decimal mark that is not the thousands mark. So a phone number of 9
// digits (612 345 678), and a phone or card number typed with one decimal
// mark (201.5550142), do not fit. With a thousands mark, 3 digits can stand
// before one group of 3, but only 1 or 2 before two groups. gfCurrency is a
// Unicode currency sign, or another symbol or a code of the currencies of Gravity Forms 3.2.3.1 (R-021,
// currency.php), Fr. of its older versions included. The rouble's symbol
// is a Latin p and y and a Cyrillic letter, as Gravity Forms writes it.
const (
	gfNumber = `(?:[0-9]{1,8}(?:[.,][0-9]{1,2})?` +
		`|(?:[0-9]{3}|[0-9]{1,2}(?:,[0-9]{3})?),[0-9]{3}(?:\.[0-9]{1,2})?` +
		`|(?:[0-9]{3}|[0-9]{1,2}(?:\.[0-9]{3})?)\.[0-9]{3}(?:,[0-9]{1,2})?` +
		`|(?:[0-9]{3}|[0-9]{1,2}(?:[ ][0-9]{3})?)[ ][0-9]{3}(?:[.,][0-9]{1,2})?` +
		`|(?:[0-9]{3}|[0-9]{1,2}(?:'[0-9]{3})?)'[0-9]{3}(?:[.,][0-9]{1,2})?)`
	gfCurrency = `(?:\p{Sc}|HK\$|R\$|R|RM|Php|Kr|kr\.|Ft|K\x{10D}|z\x{142}|py\x{431}|Fr\.` +
		`|AUD|BRL|CAD|CHF|CZK|DKK|EUR|GBP|HKD|HUF|ILS|JPY|MXN|MYR|NOK|NZD|PHP|PLN|RUB|SEK|SGD|THB|TWD|USD|ZAR)`
)

// gfAmount is a plain amount (Q-022 D-03, D-12, D-14): a number, alone or
// with one currency before or after it. The Canadian dollar has both a
// symbol and a code, as Gravity Forms writes it.
var gfAmount = regexp.MustCompile(`^(?:(?:` + gfCurrency + ` ?)?` + gfNumber +
	`|` + gfNumber + ` ?` + gfCurrency +
	`|\$ ?` + gfNumber + ` ?CAD)$`)

// The keys of a Gravity Forms draft's submission JSON whose properties
// are input IDs (R-011, forms_model.php:4290-4310).
var gfDraftKeys = map[string]bool{"submitted_values": true, "partial_entry": true}

// readGravity reads a form's display_meta, JSON or, as a Gravity Forms
// version before 1.8 wrote it, PHP-serialized data (R-021), which it reads
// as the JSON of the same form (rewrite.ToJSON): each field of its
// fields list, and of a nested fields list (a repeater's), by its id; a
// choice field (gfHasChoices) with its choices (gravityChoices), a price
// that the visitor enters (gfIsPrice) as a Price with no choice, and a
// name field with its prefixes (gravityPrefixes).
func readGravity(value []byte) ([]Field, error) {
	if rewrite.LooksSerialized(value) {
		v, err := rewrite.ToJSON(value)
		if err != nil {
			return nil, errNotJSON
		}
		value = v
	}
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
				switch in, _ := text(f["inputType"]); {
				case gfHasChoices(typ, in, f["choices"]):
					field.Choices = gravityChoices(f["choices"])
				case gfIsPrice(typ, in):
					field.Choices, field.Price = []string{}, true
				case packs.LowerASCII(typ) == gfNameType:
					field.Prefixes = gravityPrefixes(id, f["inputs"])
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

// gfHasChoices reports whether a field of the type and the inputType
// given, "" for none, with the choices list given is a choice field.
func gfHasChoices(typ, inputType string, choices json.RawMessage) bool {
	typ = packs.LowerASCII(typ)
	switch {
	case gfChoiceTypes[typ]:
		return true
	case !gfProductTypes[typ]:
		return false
	case inputType == "":
		return len(gfList(choices)) > 0
	}
	return gfProductInputs[packs.LowerASCII(inputType)]
}

// gfIsPrice reports whether a field of the type and the inputType given is
// a product whose price the visitor enters: its value is stored as typed.
func gfIsPrice(typ, inputType string) bool {
	return packs.LowerASCII(typ) == "product" && packs.LowerASCII(inputType) == "price"
}

// gfIsAmount reports whether v, one reading of an entry value, is a plain
// amount (gfAmount), trimmed, as it is or with its HTML entities decoded.
func gfIsAmount(v string) bool {
	return gfAmount.MatchString(gfTrim(v)) || strings.Contains(v, "&") && gfAmount.MatchString(gfTrim(gfEntities(v)))
}

// gfList returns the elements of a field's choices list: of a JSON array,
// or of a JSON object, as PHP's json_encode writes a list with a gap in
// its keys, in the order of the text.
func gfList(raw json.RawMessage) []json.RawMessage {
	keys, ok := orderedKeys(raw)
	if !ok {
		return array(raw)
	}
	m := object(raw)
	out := make([]json.RawMessage, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}

// gravityIsChoice reports whether v, one reading of an entry value of the
// choice field e, is made of e's choices only: a choice; in a field with
// prices, also a choice, a pipe, and a price (Q-008 D-03); and in a
// multiselect, also choices joined by commas (Q-008 D-02). A value of a
// field with prices that holds none is a choice too: it is the admin's
// text, as an entry from the API can hold it. The value is compared as it
// is, and with its HTML entities decoded, as Gravity Forms' own matcher
// does with both sides: a choice's value keeps a raw &, which a checkbox
// or radio field stores through wp_kses as &amp; (R-015).
func gravityIsChoice(e entry, v string) bool {
	return gravityStores(e, v) || strings.Contains(v, "&") && gravityStores(e, gfEntities(v))
}

// gravityStores is gravityIsChoice for v in one form.
func gravityStores(e entry, v string) bool {
	if e.isChoice(v) {
		return true
	}
	v = gfTrim(v)
	typ := packs.LowerASCII(e.typ)
	if gfPriceTypes[typ] {
		// Gravity Forms splits at the last pipe, so a choice can hold one.
		// The price is not compared with the one of the choice, which the
		// admin can have changed since.
		i := strings.LastIndexByte(v, '|')
		return i >= 0 && gfPrice.MatchString(v[i+1:]) && e.isChoice(v[:i])
	}
	return typ == gfMultiType && e.isJoined(v)
}

// isJoined reports whether v can be cut at commas into choices of e.
// Gravity Forms escapes no comma of a choice, so a choice can end at any
// comma of v: every start that choices before it reach is tried, once,
// with each length that a choice has. So no order of the choices matters,
// and the tries are at most the length of v times the number of choices.
func (e entry) isJoined(v string) bool {
	starts := make([]bool, len(v)+1) // v[:i-1] is made of choices, v[i-1] a comma
	starts[0] = true
	for i := range len(v) {
		if !starts[i] {
			continue
		}
		for _, n := range e.lens {
			end := i + n
			if end > len(v) || end < len(v) && (v[end] != ',' || starts[end+1]) {
				continue
			}
			if _, ok := e.choices[v[i:end]]; !ok {
				continue
			}
			if end == len(v) {
				return true
			}
			starts[end+1] = true
		}
	}
	return false
}

// ChoiceList reports whether value, an entry value of a field with
// choices of the type typ that is none of them as a whole, is a list of
// strings, each of which is to be decided alone: a JSON list, the value
// of a Gravity Forms multiselect whose storage type is JSON, as the
// partial_entry of a draft's submission JSON holds it, a JSON text inside
// a JSON string (R-014); or a serialized list, as Flamingo stores the
// value of a Contact Form 7 tag (cf7List). A list that holds anything but
// strings is no such value: no rule would read a number in it.
func ChoiceList(r packs.FormReader, typ, value string) bool {
	switch {
	case r == packs.ContactForm7:
		return cf7List(value)
	case r != packs.GravityForms || packs.LowerASCII(typ) != gfMultiType || !strings.HasPrefix(value, "["):
		return false
	}
	var list []string
	return json.Unmarshal([]byte(value), &list) == nil
}

// gravityChoices returns what an entry stores for each choice of a
// field's choices list: its value, and its text, which Gravity Forms
// stores where the value is empty and the field's choice values are off
// (class-gf-field.php, class-gf-field-radio.php); both are admin text.
// Each is in two forms, the spaces at its ends trimmed (gfTrim): as
// display_meta holds it, which Gravity Forms' own matcher compares
// (forms_model.php, maybe_trim_input of the choice value); and with its
// HTML entities decoded (gfEntities), as the browser posts it from the
// form's value attribute (kses stores a text's & as &amp;). It is never
// nil: a choice field with no choices list, or an empty one that a plugin
// fills at page load, has no choice, so each of its values is none.
func gravityChoices(list json.RawMessage) []string {
	out := []string{}
	for _, raw := range gfList(list) {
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

// gravityPrefixes returns what an entry stores for each prefix of the
// name field id (gravityChoices): the choices of its prefix input, which
// its inputs list holds, not the field itself (R-021); nil for a field
// with no list of prefixes, or an empty one.
func gravityPrefixes(id string, inputs json.RawMessage) []string {
	var out []string
	for _, raw := range gfList(inputs) {
		in := object(raw)
		if k, ok := text(in["id"]); ok && k == id+"."+gfPrefixInput {
			out = append(out, gravityChoices(in["choices"])...)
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
