// Package rewrite changes fields inside a value that PHP has serialized. Each
// other byte of the value stays.
package rewrite

import (
	"errors"
	"strconv"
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
	findTexts(r, fields)
	var changed strings.Builder
	written := 0
	for i := range r.parts.len() {
		p := r.parts.at(i)
		if p.field == noField {
			continue
		}
		start := int(p.start)
		r.at = start
		old, _ := r.text()
		text, err := fields[p.field].Change(old)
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
		if written == 0 {
			changed.Grow(len(value))
		}
		for _, piece := range []string{value[written:start], "s:", strconv.Itoa(length), `:"`, text, `";`} {
			changed.WriteString(piece)
		}
		written = r.at
	}
	if written == 0 {
		return value, nil
	}
	changed.WriteString(value[written:])
	return changed.String(), nil
}

// An open is a field on the way to its texts. So many bytes of its path are
// left, with a dot before each key. Inside the field, none is left.
type open struct{ field, left place }

// A finder looks for the texts of all fields at the same time.
type finder struct {
	*reader
	paths   []string // of the fields, with a dot before each key
	waiting []target
	// seen has one bit for each part that an open field has reached. Most
	// fields reach only a few parts, so only an area with a bit is there.
	seen map[area]*[areaSize / 64]uint64
}

// A target is the part to which a reference in an open field points.
type target struct {
	part place
	open open
}

// An area is the bits of an open field for areaSize parts.
type area struct {
	open   open
	number int
}

const areaSize = 1 << 12

// findTexts marks each part that is a text of a field.
func findTexts(r *reader, fields []Field) {
	f := finder{reader: r, seen: map[area]*[areaSize / 64]uint64{}}
	var all []open
	for i, field := range fields {
		path := ""
		if field.Path != "" {
			path = "." + field.Path
		}
		f.paths = append(f.paths, path)
		o := open{placeOf(i), placeOf(len(path))}
		if f.isNew(0, o) {
			all = append(all, o)
		}
	}
	f.visit(0, all)
	for len(f.waiting) > 0 {
		last := len(f.waiting) - 1
		next := f.waiting[last]
		f.waiting = f.waiting[:last]
		f.visit(int(next.part), []open{next.open})
	}
}

// visit follows the open fields into a part.
func (f *finder) visit(i int, fields []open) {
	p := f.parts.at(i)
	f.at = int(p.start)
	switch f.form() {
	case 's', 'S':
		for _, o := range fields {
			if o.left == 0 && (p.field == noField || o.field < p.field) {
				p.field = o.field
			}
		}
	case 'R', 'r':
		// The targets wait, because each one can lead to the next one, and
		// too many calls inside each other would stop the program.
		part, _ := f.reference()
		for _, o := range fields {
			if f.isNew(part, o) {
				f.waiting = append(f.waiting, target{placeOf(part), o})
			}
		}
	case 'a', 'O':
		var inside []open
		for child := i + 1; child < int(p.next); child = int(f.parts.at(child).next) {
			f.at = int(f.parts.at(child).key)
			key, _ := f.key()
			inside = inside[:0]
			for _, o := range fields {
				path := f.paths[o.field]
				rest, ok := behind(path[len(path)-int(o.left):], key)
				if next := (open{o.field, placeOf(len(rest))}); ok && f.isNew(child, next) {
					inside = append(inside, next)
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
	at := area{o, part / areaSize}
	seen := f.seen[at]
	if seen == nil {
		seen = new([areaSize / 64]uint64)
		f.seen[at] = seen
	}
	bits, bit := &seen[part%areaSize/64], uint64(1)<<(part%64)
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
