// Package forms reads the storage of five form plugins (M-008 D-05,
// D-11): from a form definition, the type of each field; and from where
// an entry value sits, the field and the input that it belongs to. The
// readers are written from R-011 and R-012: Gravity Forms 3.2.3.1, Ninja
// Forms 3.16.3, Fluent Forms 7.0.1 (and Pro 6.2.4), Contact Form 7 6.2.6
// with Flamingo 2.7.0, and WPForms Pro 2.0.3. They are pure: Read turns
// one definition into its fields, and a Table, one per site and reader,
// keeps the fields read so far and types each entry value (Lookup). A
// Table grows with the forms and fields of the site, and the choices of
// their choice fields, never with its entries.
//
// No error and no result holds a byte of a value but the field keys,
// types, inputs, and choices of a definition, which the plugin's admin
// chose.
package forms

import (
	"errors"
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/packs"
)

// errReader is the error of a reader that the package does not know.
var errReader = errors.New("unknown form reader")

// Field is a field of a form: its key, as the plugin's entries name it;
// its type, as the plugin's definition names it; and its input, the part
// of a multi-input field that a value holds. In a definition, Input is
// the input of every value of the field (a Contact Form 7 tag's
// autocomplete: option), else "". In a definition, Choices is what an
// entry stores for each choice of a choice field whose entry values are
// checked against them (a Gravity Forms radio field, Q-005 D-01; its
// other choice fields, and a Contact Form 7 checkbox, radio, or select
// tag, Q-008 D-01), an empty list for such a field with no choice; nil
// for any other field, and in what Lookup returns. Own is, in what Lookup
// returns with the input OtherInput, the input that the value has for a
// types map that does not name OtherInput (Q-008 D-04); "" elsewhere.
// Price tells, in a definition, that the visitor enters a price in the
// field (a Gravity Forms product of the inputType price), whose Choices are
// then an empty list; and Amount, in what Lookup returns, that the value of
// such a field is a plain amount (Q-022 D-03). Prefixes is, in the
// definition of a Gravity Forms name field, what an entry stores for each
// choice of the field's own list of prefixes, nil for none (Q-022 D-04).
type Field struct {
	Key, Type, Input, Own string
	Choices, Prefixes     []string
	Price, Amount         bool
}

// OtherInput is the input that Lookup gives a non-empty entry value of
// a field with Choices that is none of them: a typed answer, such as a
// Gravity Forms radio field's Other choice (Q-005 D-01) or the text of a
// Contact Form 7 free_text tag, or the value of a choice that the
// definition does not hold: one renamed or removed later, or one of a
// list that a plugin fills at page load (Q-008 D-01). A value of a field
// with a Price has it unless it is a plain amount. In a Gravity Forms name
// field, a prefix has it unless it is one of the field's Prefixes, and
// each suffix has it (Q-022 D-04); the other inputs never have it.
const OtherInput = "other"

// Definition is a stored form definition, as a definitions block reads
// it (packs.Forms): Key, the key of a table of keys that holds it ("" for
// a column); Field, the value of the block's field column (Ninja Forms:
// the ID of the field, or of the repeater whose fields setting Value
// is); and Value, the definition, unescaped from its SQL literal.
type Definition struct {
	Key, Field string
	Value      []byte
}

// Read returns the fields of one definition of the reader's plugin, in
// the order of the definition:
//
//   - gravity-forms: a form's display_meta, JSON or the PHP-serialized
//     data of an old version, its strings in UTF-8; each field of its fields
//     list, and of the fields list of a field that holds one, by its id,
//     of its type; a radio, select, multiselect, or checkbox field, and a
//     product, option, shipping, or quantity field whose inputType is
//     radio, select, or checkbox, or that has choices and no inputType,
//     with the value and the text of each choice of its choices list as
//     its Choices; a product field whose inputType is price as a Price;
//     and a name field with the value and the text of each choice of its
//     prefix input as its Prefixes.
//   - ninja-forms: a row of nf3_fields (Field its ID, Value its type),
//     or a repeater's serialized fields setting of nf3_field_meta (Key
//     fields), each child by its id (15.1) with its type.
//   - fluent-forms: a form's form_fields JSON; each field by its
//     attributes.name with its element, also inside a container's
//     columns, and each child of a repeater_field by the repeater's
//     name and its column, name[0], with its own element. The sub-fields
//     of a name or address field are its inputs.
//   - contact-form-7: a contact form's _form text; each form tag with a
//     name, by the name as Flamingo's sanitize_key writes it, of the
//     tag's type without its *, with the value of its autocomplete:
//     option as its input; a checkbox, radio, or select tag with its
//     quoted values, each the part after its first |, if any, as its
//     Choices, one with a backslash also as WordPress saves it. A count
//     or captchac tag names another tag's field, so it gives none.
//   - wpforms: an entry's fields JSON (WPForms keeps no definition that
//     entries need): each field object by its ID, of its own type.
//
// A definition that the reader cannot read gives an error with no byte
// of the value; a key of a table of keys that holds no definition of
// the reader gives no fields.
func Read(r packs.FormReader, d Definition) ([]Field, error) {
	switch r {
	case packs.GravityForms:
		return readGravity(d.Value)
	case packs.NinjaForms:
		return readNinja(d)
	case packs.FluentForms:
		return readFluent(d.Value)
	case packs.ContactForm7:
		if packs.LowerASCII(d.Key) != cf7FormKey {
			return nil, nil
		}
		return readCF7(string(d.Value)), nil
	case packs.WPForms:
		return readWPForms(d.Value)
	}
	return nil, errReader
}

// Where is where an entry value sits, as an entries block reads it: Key,
// the key of a table of keys that holds it ("" for a column); Field and
// Input, the values of the block's field and input columns; and Path,
// for a string inside a serialized or JSON value, the key of each level
// that holds it, the outermost first, an array's element by its index in
// decimal (nil for the value itself); and Value, the value itself,
// decoded, as UTF-8 text, for a value that is checked against choices
// (HasChoices; "" for any other value and for an empty one), with Alt, a
// second reading of it where its bytes have two (under latin1: cp1252 in
// Value, the bytes as they are in Alt), "" for none. The value is a choice
// when either reading is one.
type Where struct {
	Key, Field, Input, Value, Alt string
	Path                          []string
}

// Status tells what Lookup found of an entry value.
type Status int

// The statuses of Lookup.
const (
	// NotEntry: the value is no entry value of the reader: a key or a
	// property of the plugin's own (a field's label, a nonce, a
	// gateway's extra), or a key of another plugin.
	NotEntry Status = iota
	// NoForm: an entry value of a form whose definition the table has
	// not read (none in the dump).
	NoForm
	// NoField: an entry value of a field that its form's definition
	// lacks (a deleted field; for Contact Form 7, also a _field_ key of
	// a name that no tag of the site has, which may be another plugin's).
	NoField
	// Mixed: two definitions give the field two types or inputs (two
	// contact forms with one tag name, a WPForms field whose type
	// changed between entries), and the value is no choice of a field
	// whose definitions all have choices.
	Mixed
	// Found: the field and its type.
	Found
)

// ref is the field that an entry value belongs to, from where it sits:
// its key and input, or typ when its storage alone gives its type.
type ref struct {
	field, input, typ string
}

// locate returns the field of an entry value of the reader from where
// it sits, or false for a value that is no entry value of the reader.
func locate(r packs.FormReader, w Where) (ref, bool) {
	switch r {
	case packs.GravityForms:
		return locateGravity(w)
	case packs.NinjaForms:
		return locateNinja(w)
	case packs.FluentForms:
		return locateFluent(w)
	case packs.ContactForm7:
		return locateCF7(w)
	case packs.WPForms:
		return locateWPForms(w)
	}
	return ref{}, false
}

// Table is the field table of one reader on one site: form ID to field
// key to field. Ninja Forms and Contact Form 7 keep one table per site
// (a Ninja Forms field ID is unique on its site, and a Flamingo message
// names no form), so for them the form ID is ignored.
type Table struct {
	reader packs.FormReader
	forms  map[string]map[string]entry
}

// entry is a field of a Table, of one type and input: choices, of a
// field with Choices, those of each of its definitions, else nil; lens,
// each length that one of them has, once; price, that one of them is a
// Price; prefixes, the Prefixes of each of its definitions, nil for none;
// next, the same field with another type or input, as another
// definition gives it (Mixed), nil for none.
type entry struct {
	typ, input string
	choices    map[string]struct{}
	lens       []int
	price      bool
	prefixes   map[string]struct{}
	next       *entry
}

// noChoices are the choices of a value that is always typed text.
var noChoices = map[string]struct{}{}

// at returns e with the choices that its value under the input given is
// checked against, nil for none: those of the field, but in a Gravity Forms
// name field the prefixes for the prefix, and no choice for the suffix.
func (t *Table) at(e *entry, input string) entry {
	v := *e
	if t.reader != packs.GravityForms || input != gfPrefixInput && input != gfSuffixInput ||
		packs.LowerASCII(e.typ) != gfNameType {
		return v
	}
	v.choices = noChoices
	if input == gfPrefixInput && e.prefixes != nil {
		v.choices = e.prefixes
	}
	return v
}

// checked reports whether each definition of the field e gives choices to
// its value under the input given.
func (t *Table) checked(e *entry, input string) bool {
	for ; e != nil; e = e.next {
		if t.at(e, input).choices == nil {
			return false
		}
	}
	return true
}

// isChoice reports whether v, with the spaces at its ends trimmed as
// Gravity Forms trims a posted value (gfTrim), is one of e's choices.
// Contact Form 7 strips those spaces, and more, from a value before
// Flamingo stores it, so for its values the trim changes nothing.
func (e entry) isChoice(v string) bool {
	_, ok := e.choices[gfTrim(v)]
	return ok
}

// NewTable returns an empty table of the reader.
func NewTable(r packs.FormReader) *Table {
	return &Table{reader: r, forms: map[string]map[string]entry{}}
}

// perSite reports whether the reader keeps one table per site.
func (t *Table) perSite() bool {
	return t.reader == packs.NinjaForms || t.reader == packs.ContactForm7
}

// Add adds the fields of one definition of a form (Read): the form
// counts as read even with no field. A field that the table holds with
// another type or input becomes Mixed; a field's choices are those of
// each of its definitions of one type and input.
func (t *Table) Add(form string, fields []Field) {
	if t.perSite() {
		form = ""
	}
	m := t.forms[form]
	if m == nil {
		m = make(map[string]entry, len(fields))
		t.forms[form] = m
	}
	for _, f := range fields {
		first, ok := m[f.Key]
		if !ok {
			first = entry{typ: f.Type, input: f.Input}
		}
		e := &first
		for e.typ != f.Type || e.input != f.Input {
			if e.next == nil {
				e.next = &entry{typ: f.Type, input: f.Input}
			}
			e = e.next
		}
		e.price = e.price || f.Price
		if len(f.Prefixes) > 0 && e.prefixes == nil {
			e.prefixes = make(map[string]struct{}, len(f.Prefixes))
		}
		for _, p := range f.Prefixes {
			e.prefixes[p] = struct{}{}
		}
		if f.Choices != nil {
			if e.choices == nil {
				e.choices = make(map[string]struct{}, len(f.Choices))
			}
			for _, c := range f.Choices {
				e.choices[c] = struct{}{}
				if !slices.Contains(e.lens, len(c)) {
					e.lens = append(e.lens, len(c))
				}
			}
		}
		m[f.Key] = first
	}
}

// amount reports whether e is a Price and the value of w, in one of its
// readings, is a plain amount.
func (e *entry) amount(w Where) bool {
	return e.price && (gfIsAmount(w.Value) || w.Alt != "" && gfIsAmount(w.Alt))
}

// holds reports whether the value of w under the input given, in one of
// its readings, is a choice of e (at), in a form in which the reader's
// plugin stores one, or a plain amount of a Price.
func (t *Table) holds(e *entry, input string, w Where) bool {
	c := t.at(e, input)
	is := c.isChoice
	if t.reader == packs.GravityForms {
		is = func(v string) bool { return gravityIsChoice(c, v) }
	}
	return is(w.Value) || w.Alt != "" && is(w.Alt) || e.amount(w)
}

// find returns where the entry value of the form at w sits, and its field
// (the zero entry where the storage alone gives the type), with Found; or
// a status that tells why it has none.
func (t *Table) find(form string, w Where) (ref, entry, Status) {
	r, ok := locate(t.reader, w)
	switch {
	case !ok:
		return r, entry{}, NotEntry
	case r.typ != "":
		return r, entry{}, Found
	}
	if t.perSite() {
		form = ""
	}
	m, ok := t.forms[form]
	if !ok {
		return r, entry{}, NoForm
	}
	e, ok := m[r.field]
	if !ok {
		return r, entry{}, NoField
	}
	return r, e, Found
}

// HasChoices reports whether the entry value of the form that sits at w
// is one that Lookup checks against choices, so that w needs its Value: a
// value of a field with Choices, or the prefix or the suffix of a Gravity
// Forms name field.
func (t *Table) HasChoices(form string, w Where) bool {
	if t.reader != packs.GravityForms && t.reader != packs.ContactForm7 {
		return false
	}
	r, e, st := t.find(form, w)
	return st == Found && t.checked(&e, r.input)
}

// Lookup returns the field of an entry value of the form that sits at
// w, with its type and input, and Found; or a status that tells why it
// has none. The input is the one of where the value sits, else the
// field's own (Contact Form 7's autocomplete:); a non-empty value
// (w.Value) of a field with choices whose readings (w.Value, and w.Alt
// if any) are none of them, with the spaces at their ends trimmed as
// Gravity Forms trims a posted value (gfTrim), has the input OtherInput,
// in place of the one of where it sits, which is then the field's Own.
// Each reading is compared whole, never a part of one with a part of the
// other. A Gravity Forms value is a choice too with a price after it, or
// as choices joined by commas (gravityIsChoice). A plain amount in a field
// with a Price counts as a choice, and has Amount. The prefix of a Gravity
// Forms name field is compared so with the field's Prefixes, and its suffix
// is never a choice (at). A field with two types or inputs is Mixed, but a
// value that is a choice of it, when each of its definitions has choices,
// is Found, of the first type and input that has the choice.
// Where the storage alone gives the type (a Gravity Forms file row), the
// value is Found with no field key, the form's definition read or not.
// Where each reader's entry values sit:
//
//   - gravity-forms: a key N or N.k of gf_entry_meta is field N, input
//     k; a key of 128 hex digits, a file's {path, url, file_name} row,
//     is of the type fileupload; in a draft's submission JSON (no Key),
//     an input ID under submitted_values or partial_entry, or under
//     submitted_values a field ID whose object holds its inputs by input
//     ID. The other keys are the plugin's.
//   - ninja-forms: a key _field_<digits> is that field; inside a
//     repeater's value, the value of a <child>_<row> element is the
//     child's (15.1 of 15.1_0), its id the plugin's.
//   - fluent-forms: the path of a value (in an entry_details row, the
//     field and input columns before it): its first name is the field,
//     a second that is no index its input, and a cell of a repeater,
//     name/row/column, the child name[column]. A name that starts with
//     _ and a captcha response are the plugin's.
//   - contact-form-7: a key _field_<name>, name starting with a letter
//     (a Ninja Forms key holds digits), is the tag of that name; so is
//     the value at a name in the serialized _fields key, which an older
//     Flamingo kept with the values.
//   - wpforms: in a fields JSON, the first name of the path is the
//     field's ID and the rest, joined by ., each index as *, its input
//     (value_raw.*.file); the field object's own name (its label), id,
//     and type are the plugin's. A row of a field column holds the
//     field's value input.
func (t *Table) Lookup(form string, w Where) (Field, Status) {
	r, first, st := t.find(form, w)
	switch {
	case st != Found:
		return Field{}, st
	case r.typ != "":
		return Field{Type: r.typ, Input: r.input}, Found
	}
	e, mixed := &first, first.next != nil
	check := w.Value != "" && t.checked(&first, r.input)
	choice := false
	if check {
		for d := e; d != nil && !choice; d = d.next {
			if choice = t.holds(d, r.input, w); choice {
				e = d
			}
		}
	}
	if mixed && !choice {
		return Field{}, Mixed
	}
	f := Field{Key: r.field, Type: e.typ, Input: r.input, Amount: check && e.amount(w)}
	if f.Input == "" {
		f.Input = e.input
	}
	if check && !choice {
		f.Input, f.Own = OtherInput, f.Input
	}
	return f, Found
}

// isDigits reports whether s is one or more ASCII digits.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// cutField returns the rest of a key after the prefix _field_, in ASCII
// without case.
func cutField(key string) (string, bool) {
	const prefix = "_field_"
	if len(key) <= len(prefix) || packs.LowerASCII(key[:len(prefix)]) != prefix {
		return "", false
	}
	return key[len(prefix):], true
}

// joinPath joins a path's names with ., each index as *.
func joinPath(path []string) string {
	var b strings.Builder
	for i, p := range path {
		if i > 0 {
			b.WriteByte('.')
		}
		if isDigits(p) {
			p = "*"
		}
		b.WriteString(p)
	}
	return b.String()
}
