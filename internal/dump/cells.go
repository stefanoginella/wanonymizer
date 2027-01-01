package dump

import (
	"encoding/hex"
	"slices"
	"strings"
)

// A form is a way to write a value.
type form int

const (
	formNull form = iota
	formNumber
	formText // '...' or "..."
	formHex  // 0x..., X'...', or UNHEX('...')
	formBits // b'...'
	formCall // another call, of which the value is not known
)

// A cell is one value of a row. The places in it are places in reader.held,
// so they are right only while the reader holds the row.
type cell struct {
	form       form
	start, end int    // of the whole cell
	from, to   int    // of its text or digits, without quotes
	charset    string // of the bytes, or empty for that of the connection

	read     bool // value is set
	value    string
	changed  bool // newValue is set
	newValue string
}

// cell reads one cell.
func (r *reader) cell() cell {
	r.raw, r.size = r.raw[:0], 0
	c := cell{start: len(r.held)}
	if r.next() == '_' { // a character set before the text
		if c.charset = strings.ToLower(r.word()[1:]); !charsets[c.charset] {
			r.stop(errCharset)
		}
		inComment := r.conditional
		r.gaps()
		if r.conditional != inComment { // A new value would leave one end of the comment.
			r.stop(errUnknown)
		}
	}
	switch b := r.next(); {
	case b == '\'' || b == '"':
		c.form, c.from = formText, len(r.held)+1
		r.quoted()
		c.to = len(r.held) - 1
	case r.has("0x"):
		r.pass(2)
		r.digits(&c, formHex)
	case isDigit(b) || b == '-' || b == '+' || b == '.':
		c.form, c.from = formNumber, len(r.held)
		r.number()
		c.to = len(r.held)
	default:
		switch function := strings.ToLower(r.word()); function {
		case "null":
		case "x":
			r.digitsInQuotes(&c, formHex)
		case "b":
			r.digitsInQuotes(&c, formBits)
		case "unhex":
			r.only('(')
			r.digitsInQuotes(&c, formHex)
			r.only(')')
		default:
			c.form = formCall
			r.call(function)
		}
	}
	c.end = len(r.held)
	return c
}

// digits reads the digits of a cell. They stand for bytes, which the server
// takes as they are.
func (r *reader) digits(c *cell, form form) {
	of := isHexDigit
	if form == formBits {
		of = func(b byte) bool { return b == '0' || b == '1' }
	}
	if c.charset == "" {
		c.charset = "binary"
	}
	c.form, c.from = form, len(r.held)
	r.run(of)
	c.to = len(r.held)
}

func (r *reader) digitsInQuotes(c *cell, form form) {
	r.only('\'')
	r.digits(c, form)
	r.only('\'')
}

// only passes on this one sign, and stops at anything else.
func (r *reader) only(sign byte) {
	if r.next() != sign {
		r.stop(errUnknown)
	}
	r.pass(1)
}

// call reads one of the calls with which Adminer writes a bit, a place on a
// map, or a vector.
func (r *reader) call(function string) {
	known := []string{"convert", "st_geomfromtext", "geomfromtext", "vec_fromtext", "string_to_vector"}
	if !slices.Contains(known, function) {
		r.stop(errUnknown)
	}
	r.want("(")
	if function == "convert" {
		r.want("b")
	}
	if r.token().kind != text {
		r.stop(errUnknown)
	}
	switch function {
	case "convert":
		r.want(",", "UNSIGNED")
	case "st_geomfromtext", "geomfromtext":
		r.want(",")
		r.gaps()
		r.number()
	}
	r.want(")")
}

// number reads a number. A second sign would be a calculation, and two
// hyphens can start a comment.
func (r *reader) number() {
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
}

func (r *reader) plusOrMinus() {
	if c := r.peek(); c == '+' || c == '-' {
		r.pass(1)
	}
}

func isHexDigit(c byte) bool { return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F' }

// valueIn returns the value of a cell in the held bytes, without the quotes
// and escapes of SQL.
func (c *cell) valueIn(held []byte) string {
	written := held[c.from:c.to]
	switch c.form {
	case formText:
		return unescape(written, held[c.from-1])
	case formHex:
		return bytesOfHex(string(written))
	case formBits:
		return bytesOfBits(written)
	}
	return string(written)
}

func bytesOfHex(digits string) string {
	if len(digits)%2 == 1 { // 0xabc is 0x0abc
		digits = "0" + digits
	}
	value, _ := hex.DecodeString(digits) // It has only hex digits.
	return string(value)
}

func bytesOfBits(bits []byte) string {
	value := make([]byte, (len(bits)+7)/8)
	for i, bit := range bits {
		place := len(bits) - 1 - i // from the right
		value[len(value)-1-place/8] |= (bit - '0') << (place % 8)
	}
	return string(value)
}
