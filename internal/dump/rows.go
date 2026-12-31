package dump

import (
	"encoding/hex"
	"slices"
	"strings"
)

// insert reads the rest of an INSERT or REPLACE. It keeps no row in memory.
func (r *reader) insert() {
	next := r.token()
	if next.is("IGNORE") {
		next = r.token()
	}
	if !next.is("INTO") {
		r.stop(errUnknown)
	}
	into := r.tables[r.object(token{word, "table"})]
	if into == nil {
		r.stop(errNoTable)
	}
	width, changes := into.width, into.changes
	if next = r.token(); next.is("(") {
		width, changes = r.columnList(into)
		next = r.token()
	}
	if !next.is("VALUES") {
		r.stop(errUnknown)
	}
	r.keep = false
	for {
		r.row(width, changes)
		r.report.Objects[into.place].Rows++
		if next = r.token(); !next.is(",") {
			break
		}
	}
	r.keep, r.size = true, 0
	if next.is("ON") {
		next = r.onDuplicateKey()
	}
	if next.kind != end {
		r.stop(errUnknown)
	}
}

// columnList reads the columns that an INSERT names. It returns their number
// and their changes.
func (r *reader) columnList(into *table) (int, []Change) {
	width := 0
	var changes []Change
	for {
		column := r.name()
		if width++; width > into.width {
			r.stop(errUnknown)
		}
		if into.changes != nil {
			i := slices.IndexFunc(into.columns, func(c Column) bool { return strings.EqualFold(c.Name, column) })
			if i < 0 {
				r.stop(errUnknown)
			}
			changes = append(changes, into.changes[i])
		}
		if next := r.token(); next.is(")") {
			return width, changes
		} else if !next.is(",") {
			r.stop(errUnknown)
		}
	}
}

// onDuplicateKey reads the parts column = VALUES(column), and returns the
// token after them. Another value could be a personal one.
func (r *reader) onDuplicateKey() token {
	r.want("DUPLICATE", "KEY", "UPDATE")
	for {
		column := r.name()
		r.want("=", "VALUES", "(")
		if !strings.EqualFold(r.name(), column) {
			r.stop(errUnknown)
		}
		r.want(")")
		if next := r.token(); !next.is(",") {
			return next
		}
	}
}

// row reads one row. An error in it names the line of the row.
func (r *reader) row(width int, changes []Change) {
	statement := r.at
	r.gaps()
	if r.peek() == '(' {
		r.at = r.line
	}
	r.want("(")
	for i := 0; r.depth > 0; i++ {
		r.gaps()
		if i == width || r.next() == ')' {
			r.stop(errRow)
		}
		if changes == nil {
			r.cell(nil)
		} else {
			r.cell(changes[i])
		}
		switch t := r.token(); {
		case t.is(")") && i < width-1:
			r.stop(errRow)
		case !t.is(")", ","):
			r.stop(errUnknown)
		}
	}
	r.at = statement
}

// cell copies one cell, or writes its new value as a text in quotes.
func (r *reader) cell(change Change) {
	r.raw, r.size = r.raw[:0], 0
	if change == nil {
		r.value()
		return
	}
	r.keep, r.hold = true, true
	value, ok := r.value()
	r.keep, r.hold = false, false
	if ok {
		changed, err := change(value)
		if err != nil {
			r.stop(err)
		}
		if changed != value {
			r.write([]byte("'" + escapes.Replace(changed) + "'"))
			return
		}
	}
	r.write(r.raw)
}

var escapes = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\x00", `\0`, "\n", `\n`, "\r", `\r`, "\x1a", `\Z`)

// value reads a cell. It returns false for NULL. The value is empty when the
// reader does not keep the bytes.
func (r *reader) value() (string, bool) {
	if r.next() == '_' { // a character set before the text
		if charset := r.word(); !charsets[strings.ToLower(charset[1:])] {
			r.stop(errCharset)
		}
		r.gaps()
	}
	switch c := r.next(); {
	case c == '\'' || c == '"':
		return r.quoted(), true
	case r.has("0x"):
		r.pass(2)
		return r.hexDigits(), true
	case isDigit(c) || c == '-' || c == '+' || c == '.':
		return r.number(), true
	}
	form := strings.ToLower(r.word())
	if form == "null" {
		return "", false
	}
	if form != "x" && form != "b" || r.next() != '\'' {
		r.stop(errUnknown)
	}
	r.pass(1)
	digits := r.hexDigits
	if form == "b" {
		digits = r.bits
	}
	value := digits()
	if r.next() != '\'' {
		r.stop(errUnknown)
	}
	r.pass(1)
	return value, true
}

// number reads a number. A second sign would be a calculation, and two
// hyphens can start a comment.
func (r *reader) number() string {
	from := len(r.raw)
	r.plusOrMinus()
	digits := r.run(isDigit)
	if r.peek() == '.' {
		r.pass(1)
		digits += r.run(isDigit)
	}
	if c := r.peek(); digits > 0 && (c == 'e' || c == 'E') {
		r.pass(1)
		r.plusOrMinus()
		digits = r.run(isDigit)
	}
	r.next() // A dump that ends here has another reason to stop.
	if digits == 0 {
		r.stop(errUnknown)
	}
	return string(r.raw[from:])
}

func (r *reader) plusOrMinus() {
	if c := r.peek(); c == '+' || c == '-' {
		r.pass(1)
	}
}

func (r *reader) hexDigits() string {
	from := len(r.raw)
	r.run(func(c byte) bool { return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F' })
	digits := string(r.raw[from:])
	if len(digits)%2 == 1 { // 0xabc is 0x0abc
		digits = "0" + digits
	}
	value, _ := hex.DecodeString(digits) // It has only hex digits.
	return string(value)
}

func (r *reader) bits() string {
	from := len(r.raw)
	r.run(func(c byte) bool { return c == '0' || c == '1' })
	bits := r.raw[from:]
	value := make([]byte, (len(bits)+7)/8)
	for i, bit := range bits {
		place := len(bits) - 1 - i // from the right
		value[len(value)-1-place/8] |= (bit - '0') << (place % 8)
	}
	return string(value)
}
