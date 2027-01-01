// Package rewrite changes fields inside a value that PHP has serialized. Each
// other byte of the value stays.
package rewrite

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// ErrNotReadable is the error for a value that PHP cannot read.
var ErrNotReadable = errors.New("the value cannot be read")

// A Field is a place in a value, with the change of the texts there.
type Field struct {
	// Path joins the keys that lead to the field with a dot, such as
	// image_meta.credit. A * is each element of a list or an object. An
	// empty path is the value as a whole.
	Path string
	// Change gets each text in the field: the field itself, or each text
	// inside it when it is a list or an object. Numbers and keys stay.
	Change func(text string) (string, error)
}

// Serialized changes the texts in the fields of a value, and returns the new
// value. The value is the text of a cell without the quotes and escapes of
// SQL. When two fields have the same text, the first one changes it.
//
// The number before a text counts bytes. With oneByte, it counts characters,
// because each one is one byte in the database, and more in the dump.
//
// A field can be a reference to another part of the value. For PHP, both are
// the same thing, so the texts of that part change.
//
// The error is ErrNotReadable, or the first one of a Change. This package puts
// no part of the value into it.
func Serialized(value string, oneByte bool, fields []Field) (string, error) {
	r := &reader{value: value, oneByte: oneByte}
	if len(value) > maxValue || !r.read(0) || r.at < len(value) {
		return "", ErrNotReadable
	}
	var changed strings.Builder
	written := 0
	for _, f := range findTexts(r, fields) {
		start := int(r.parts[f.part].start)
		r.at = start
		old, _ := r.text()
		text, err := fields[f.field].Change(old)
		if err != nil {
			return "", err
		}
		if text == old { // It can have the form S:, and keeps it.
			continue
		}
		length := len(text)
		if oneByte {
			length = utf8.RuneCountInString(text)
		}
		changed.WriteString(value[written:start])
		fmt.Fprintf(&changed, `s:%d:"%s";`, length, text)
		written = r.at
	}
	changed.WriteString(value[written:])
	return changed.String(), nil
}

// A found is a text in a field.
type found struct{ part, field int }

// An open is a field on the way to its texts. Its rest is the path that is
// left, with a dot before each key. It is empty inside the field.
type open struct {
	field int
	rest  string
}

// A finder looks for the texts of all fields at the same time.
type finder struct {
	*reader
	texts   []found
	waiting []target
	// seen has one bit for each part that a field has reached, for each
	// length of its rest.
	seen [][][]uint64
}

// A target is the part to which a reference in an open field points.
type target struct {
	part int
	open open
}

// findTexts returns each text of a field one time, in the order of the value.
func findTexts(r *reader, fields []Field) []found {
	f := finder{reader: r, seen: make([][][]uint64, len(fields))}
	var all []open
	for i, field := range fields {
		f.seen[i] = make([][]uint64, len(field.Path)+2)
		o := open{i, "." + field.Path}
		if field.Path == "" {
			o.rest = ""
		}
		if f.isNew(0, o) {
			all = append(all, o)
		}
	}
	f.visit(0, all)
	for len(f.waiting) > 0 {
		last := len(f.waiting) - 1
		next := f.waiting[last]
		f.waiting = f.waiting[:last]
		f.visit(next.part, []open{next.open})
	}
	slices.SortFunc(f.texts, func(a, b found) int {
		return cmp.Or(cmp.Compare(a.part, b.part), cmp.Compare(a.field, b.field))
	})
	return slices.CompactFunc(f.texts, func(a, b found) bool { return a.part == b.part })
}

// visit follows the open fields into a part.
func (f *finder) visit(i int, fields []open) {
	f.at = int(f.parts[i].start)
	switch f.form() {
	case 's', 'S':
		for _, o := range fields {
			if o.rest == "" {
				f.texts = append(f.texts, found{i, o.field})
			}
		}
	case 'R', 'r':
		// The targets wait, because each one can lead to the next one, and
		// too many calls inside each other would stop the program.
		part, _ := f.reference()
		for _, o := range fields {
			if f.isNew(part, o) {
				f.waiting = append(f.waiting, target{part, o})
			}
		}
	case 'a', 'O':
		var inside []open
		for child := i + 1; child < int(f.parts[i].next); child = int(f.parts[child].next) {
			f.at = int(f.parts[child].key)
			key, _ := f.key()
			inside = inside[:0]
			for _, o := range fields {
				if rest, ok := behind(o.rest, key); ok && f.isNew(child, open{o.field, rest}) {
					inside = append(inside, open{o.field, rest})
				}
			}
			if len(inside) > 0 {
				f.visit(child, inside)
			}
		}
	}
}

// isNew reports whether an open field reaches a part for the first time. Only
// a reference can lead to a part again, and even around in a circle.
func (f *finder) isNew(part int, o open) bool {
	if !f.references {
		return true
	}
	seen := &f.seen[o.field][len(o.rest)]
	if *seen == nil {
		*seen = make([]uint64, len(f.parts)/64+1)
	}
	bits, bit := &(*seen)[part/64], uint64(1)<<(part%64)
	known := *bits&bit != 0
	*bits |= bit
	return !known
}

// behind returns what is left of a path behind a key, if it leads there.
func behind(path, key string) (rest string, ok bool) {
	if path == "" {
		return "", true
	}
	for _, name := range []string{key, "*"} {
		if rest, ok := strings.CutPrefix(path[1:], name); ok && (rest == "" || rest[0] == '.') {
			return rest, true
		}
	}
	return "", false
}
