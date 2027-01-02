package dump

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
)

// A reader reads a dump byte by byte. It writes each byte that it reads, or
// holds it until the rules have seen the whole row.
type reader struct {
	in  *bufio.Reader
	out *bufio.Writer

	line int // the line of the next byte
	at   int // the line that an error names

	delimiter   string
	conditional bool // inside a comment such as /*!40101 ... */
	ended       bool // the delimiter of the statement was read
	depth       int  // the open brackets of the statement
	program     bool // the statement makes a trigger or another stored program

	keep bool   // the bytes also go to raw
	raw  []byte // the bytes of the current token or cell
	size int    // the kept bytes of the current statement or cell

	to   sink   // where the bytes go
	held []byte // the bytes that wait: the start of a statement, or a row

	rules    Rules
	client   string            // the character set of the dump at this place
	clients  map[string]string // an earlier one, by the variable that keeps it
	database string
	tables   map[key]*table // nil for a table whose columns are not known any more
	places   map[key]int    // in report.Objects
	names    int            // the number of names in memory
	report   Report
}

// A sink is where the bytes of the dump go.
type sink int

const (
	toOutput sink = iota
	toHeld        // to reader.held
	toNowhere
)

type kind int

const (
	word     kind = iota // a word or a number, without quotes
	name                 // `...`
	text                 // '...' or "..."
	variable             // @name, @@name, or @`...`
	sign                 // one other character
	end                  // the delimiter of the statement
)

type token struct {
	kind kind
	text string // without quotes and escapes
}

// is reports whether the token is one of these words or signs.
func (t token) is(words ...string) bool {
	return (t.kind == word || t.kind == sign) &&
		slices.ContainsFunc(words, func(w string) bool { return strings.EqualFold(w, t.text) })
}

// token reads the next token of a statement. After the end of the statement,
// it always returns the end.
func (r *reader) token() token {
	if r.ended {
		return token{kind: end}
	}
	r.gaps()
	// Here raw holds the last token and the comments behind it. A text or
	// comment of a program that does not end where the server ended it also
	// holds the DELIMITER line behind the program.
	if r.program && bytes.Contains(r.raw, []byte("\nDELIMITER ")) {
		r.stop(errUnknown)
	}
	r.raw = r.raw[:0]
	c := r.next()
	switch {
	case r.has(r.delimiter):
		// The client of the database ends the statement here, but the server
		// still waits for the end of the comment or the bracket.
		if r.conditional || r.depth > 0 {
			r.stop(errUnknown)
		}
		r.pass(len(r.delimiter))
		r.ended = true
		return token{kind: end}
	case isWord(c):
		return token{word, r.word()}
	case c == '`':
		return token{name, r.quoted()}
	case c == '\'' || c == '"':
		return token{text, r.quoted()}
	case c == '@':
		return token{variable, r.variable()}
	case c < ' ' || c == 0x7f || c == '\\': // The client has commands such as \g.
		r.stop(errUnknown)
	case c == ';' && !r.program:
		// The delimiter is longer. For the server, another statement can
		// follow here, and it would be copied without a change.
		r.stop(errUnknown)
	case c == '(':
		r.depth++
	case c == ')':
		r.depth--
		if r.depth < 0 {
			r.stop(errUnknown)
		}
	}
	r.pass(1)
	return token{sign, string(c)}
}

// want reads these words or signs, and stops at anything else.
func (r *reader) want(words ...string) {
	for _, w := range words {
		if !r.token().is(w) {
			r.stop(errUnknown)
		}
	}
}

func (r *reader) wantEnd() {
	if r.token().kind != end {
		r.stop(errUnknown)
	}
}

// name reads the name of a table, a column, or another object.
func (r *reader) name() string { return r.nameIn(r.token()) }

func (r *reader) nameIn(t token) string {
	if t.kind != word && t.kind != name || t.text == "" || len(t.text) > maxName {
		r.stop(errUnknown)
	}
	return t.text
}

// gaps passes on all white space and comments before the next token.
func (r *reader) gaps() {
	for r.gap() {
	}
}

// gap passes on white space or one comment, and reports whether there is
// one. The start and the end of a conditional comment count as white space,
// because the server runs what is between them.
func (r *reader) gap() bool {
	switch c := r.peek(); {
	case isSpace(c):
		r.run(isSpace)
	case c == '#', c == '-' && r.startsLineComment():
		from := len(r.raw)
		r.run(func(c byte) bool { return c != '\n' })
		// A program that ends with such a comment hides the delimiter behind it.
		// Then the next statements would look like a part of the program.
		if r.program && bytes.HasSuffix(bytes.TrimSpace(r.raw[from:]), []byte(r.delimiter)) {
			r.stop(errUnknown)
		}
	case c == '/' && r.has("/*"):
		r.comment()
	case c == '*' && r.has("*/"):
		if !r.conditional {
			r.stop(errUnknown)
		}
		r.conditional = false
		r.pass(2)
	default:
		return false
	}
	return true
}

// startsLineComment reports whether two hyphens start a comment here. In
// 5--1 they do not.
func (r *reader) startsLineComment() bool {
	b := r.ahead(3)
	return bytes.HasPrefix(b, []byte("--")) && (len(b) == 2 || isSpace(b[2]))
}

// comment passes on a comment, or only the start of a conditional comment.
func (r *reader) comment() {
	r.pass(2)
	// The first line of mariadb-dump turns on the sandbox mode of its client.
	// The rest of that comment is no SQL. Version 10.11.8 writes no M.
	sandbox := r.has(`M!999999\-`) || r.has(`!999999\-`)
	if !sandbox && (r.has("!") || r.has("M!")) {
		if r.conditional {
			r.stop(errUnknown)
		}
		r.conditional = true
		if r.has("M") {
			r.pass(1)
		}
		r.pass(1)
		if digits := r.run(isDigit); digits != 0 && digits != 5 && digits != 6 {
			r.stop(errUnknown)
		}
		return
	}
	for !r.has("*/") {
		r.next()
		r.pass(1)
	}
	r.pass(2)
}

// word reads a word. It keeps the word also in a cell that is only copied.
func (r *reader) word() string {
	keep, from := r.keep, len(r.raw)
	r.keep = true
	r.run(isWord)
	r.keep = keep
	r.next() // The dump does not end here, so the word is complete.
	return string(r.raw[from:])
}

func (r *reader) variable() string {
	r.run(func(c byte) bool { return c == '@' })
	if c := r.peek(); c == '`' || c == '\'' || c == '"' {
		signs := string(r.raw)
		return signs + r.quoted()
	}
	r.run(func(c byte) bool { return isWord(c) || c == '.' })
	return string(r.raw)
}

// quoted reads a text or name in quotes and returns it without them. The
// result is empty when the reader does not keep the bytes.
func (r *reader) quoted() string {
	quote, from := r.peek(), len(r.raw)
	r.pass(1)
	for {
		r.run(func(c byte) bool { return c != quote && (c != '\\' || quote == '`') })
		if r.next() == '\\' {
			r.pass(2)
			continue
		}
		r.pass(1)
		if r.peek() == quote { // two quotes stand for one
			r.pass(1)
		} else if r.keep {
			return unescape(r.raw[from+1:len(r.raw)-1], quote)
		} else {
			return ""
		}
	}
}

func unescape(raw []byte, quote byte) string {
	if bytes.IndexByte(raw, '\\') < 0 && bytes.IndexByte(raw, quote) < 0 {
		return string(raw)
	}
	var plain strings.Builder // A large text has no room for a second copy.
	plain.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == quote {
			i++ // the second one of two quotes
		} else if c == '\\' && quote != '`' {
			i++
			switch c = raw[i]; c {
			case '0':
				c = 0
			case 'b':
				c = '\b'
			case 'n':
				c = '\n'
			case 'r':
				c = '\r'
			case 't':
				c = '\t'
			case 'Z':
				c = 0x1a
			case '%', '_': // The backslash stays before these two.
				plain.WriteByte('\\')
			}
		}
		plain.WriteByte(c)
	}
	return plain.String()
}

// A byte that is not ASCII is a part of a word in each accepted character
// set. The dollar sign is not, because it can be the delimiter.
func isWord(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || isDigit(c) || c == '_' || c >= 0x80
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isSpace(c byte) bool { return c == ' ' || '\t' <= c && c <= '\r' }

// ahead returns the next n bytes without reading them, or fewer at the end
// of the dump.
func (r *reader) ahead(n int) []byte {
	b, err := r.in.Peek(n)
	if err != nil && !errors.Is(err, io.EOF) {
		panic(stopped{err})
	}
	return b
}

func (r *reader) atEnd() bool { return len(r.ahead(1)) == 0 }

// peek returns the next byte without reading it, and 0 at the end of the
// dump.
func (r *reader) peek() byte {
	if b := r.ahead(1); len(b) > 0 {
		return b[0]
	}
	return 0
}

// next is peek for a place where the dump cannot end.
func (r *reader) next() byte {
	if r.atEnd() {
		r.stop(errCut)
	}
	return r.peek()
}

// has reports whether the next bytes are these.
func (r *reader) has(start string) bool { return string(r.ahead(len(start))) == start }

// run passes on all next bytes of a kind, and returns their number.
func (r *reader) run(of func(byte) bool) int {
	total := 0
	for !r.atEnd() {
		b := r.ahead(r.in.Buffered())
		n := 0
		for n < len(b) && of(b[n]) {
			n++
		}
		r.pass(n)
		total += n
		if n < len(b) {
			break
		}
	}
	return total
}

// pass reads the next bytes, and passes them on to the output and to raw.
func (r *reader) pass(n int) {
	b := r.ahead(n)
	if len(b) < n {
		r.stop(errCut)
	}
	r.line += bytes.Count(b, []byte("\n"))
	if r.keep {
		if r.size += n; r.size > maxStatement {
			r.stop(errTooLong)
		}
		r.raw = append(r.raw, b...)
	}
	switch r.to {
	case toOutput:
		r.write(b)
	case toHeld:
		size := len(r.held) + n
		if size > maxRow {
			r.stop(errLongRow)
		}
		if size > cap(r.held) && size > 1<<20 { // In many steps, append would leave several times the memory as garbage.
			r.held = append(make([]byte, 0, maxRow), r.held...)
		}
		r.held = append(r.held, b...)
	}
	_, _ = r.in.Discard(n) // ahead has read these bytes already
}

// release writes the held bytes. The next bytes go to the output too.
func (r *reader) release() {
	r.write(r.held)
	r.to, r.held = toOutput, r.held[:0]
}

func (r *reader) write(b []byte) {
	if _, err := r.out.Write(b); err != nil {
		panic(stopped{err})
	}
}
