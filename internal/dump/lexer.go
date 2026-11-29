package dump

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"unicode/utf8"
)

// readBufferSize is the size of the read buffer. With the largest
// single token of the dump, it bounds the memory that reading takes.
const readBufferSize = 64 << 10

// maxTokenSize caps a token that is not a value: a comment, a run of
// spaces, a word or a quoted name, or a DELIMITER line (D-24). A value
// can be as long as its column allows; these have no reason to be.
const maxTokenSize = 64 << 20

// reasonTooLong is the stop on a token past maxTokenSize.
const reasonTooLong = "a comment, space run, name, or DELIMITER line longer than 64 MiB"

// reasonSpaceByte is the stop on a byte that the charset may read as a
// space, inside what the reader takes for one word (F-81).
const reasonSpaceByte = "a byte 0xA0 or 0xFF outside a string, a quoted name, or a comment, which the charset may read as a space"

// reasonHighByte is the stop on a byte of 0x80 or more in a word, in a
// charset other than UTF-8 or when none is declared, which a collation
// may read as a space (F-93).
const reasonHighByte = "a byte of 0x80 or more outside a string, a quoted name, or a comment, in a charset other than UTF-8, which a collation may read as a space"

// reasonDashByte is the stop on -- before a byte that a client or a
// server may read as a space or a control byte, which starts a comment
// there (F-89).
const reasonDashByte = "a -- before a byte of 0x7F or more, which a client or a server may read as the start of a comment"

// reasonDashControl is the stop on -- before a control byte other than
// a space byte: the servers take it as a comment, but the import
// clients do not, and run the backslash commands after it (F-92).
const reasonDashControl = "a -- before a control byte other than a space, after which the import client may run a command"

// reasonCommentCommand is the stop on a backslash inside a /*!, /*M!,
// or /*+ comment: the mariadb client runs backslash commands inside the
// first two, and the mysql client inside an optimizer hint (F-94).
const reasonCommentCommand = "a backslash inside a /*!, /*M!, or /*+ comment, which the import client may run as a command"

// sandboxLines are the first line of a mariadb-dump export, its \- the
// mariadb client's sandbox command: a comment for every server, and the
// one backslash inside a /*! or /*M! comment that passes (F-94).
// mariadb-dump 11.4.2 and 10.11.8 write the /*! form, later ones the
// /*M! form (F-96).
var sandboxLines = [...]string{
	"/*M!999999\\- enable the sandbox mode */",
	"/*!999999\\- enable the sandbox mode */",
}

// reasonAtLiteral is the stop on a hex or bit literal right after @:
// the servers end the variable name at the quote of an X'…' or B'…'
// literal, while the reader would take the literal, and the word after
// it, as the name (F-91). No export writes one.
const reasonAtLiteral = "a hex or bit literal right after @, where the server may end the variable name at a quote"

// The classes of the connection charset, as far as the bytes that end a
// word go (F-81). MySQL and MariaDB read 0xA0 as a space under latin1,
// latin2, latin5, latin7, cp1250, greek, hebrew, armscii8, dec8, and
// geostd8, 0xFF under cp852, cp866, and keybcs2, and, under the
// collation latin2_czech_cs, 0x88 to 0x8C and 0x9F (F-93), where the
// reader joins every byte of 0x80 or more to a word. So outside UTF-8,
// any such byte in a word stops. A dump that declares no charset is
// read in the client's, which may be latin1 (F-88). A lower class is
// stricter.
const (
	csOther uint8 = iota // none declared, or a charset other than UTF-8: a byte of 0x80 or more stops
	csUTF8               // utf8mb4, utf8mb3, or utf8: 0xA0 and 0xFF stop outside a UTF-8 character
)

var (
	newline    = []byte{'\n'}
	commentEnd = []byte("*/")
)

// lexError stops the run on a byte sequence that the reader does not
// read. Its reason is fixed text, never a byte of the dump.
type lexError struct {
	kind   string // the kind outside a statement: "comment", "DELIMITER"
	reason string
}

func (e *lexError) Error() string { return e.reason }

func stop(reason string) error { return &lexError{reason: reason} }

// readError is a failure of the input itself: a read or gzip error.
type readError struct{ err error }

func (e *readError) Error() string { return e.err.Error() }

// lexer splits the input into tokens. Each token's raw bytes are its
// exact bytes in the input, so the tokens concatenate back to it.
type lexer struct {
	br    *bufio.Reader
	line  int    // the line of the next unread byte
	start int    // the line on which the current token starts
	buf   []byte // the raw bytes of the current token
	rerr  error  // the read error that ended the input, other than io.EOF
	cs    uint8  // the class of the connection charset (F-81)
	at    bool   // the last token was an @, or a name run right after one (F-91)
}

// newLexer returns a lexer of r. On an Input, it reads through the
// Input's own read buffer when the input is plain, so that plain input
// has one buffer, not two.
func newLexer(r io.Reader) *lexer {
	if in, ok := r.(*Input); ok {
		r = in.r
	}
	return &lexer{br: bufio.NewReaderSize(r, readBufferSize), line: 1, cs: csOther}
}

// peek returns the next n bytes, or fewer at the end of the input.
// After a read error it returns only what is still buffered. The slice
// is valid until the next peek, which can move the buffered bytes.
func (l *lexer) peek(n int) []byte {
	if l.rerr != nil {
		n = min(n, l.br.Buffered())
	}
	b, err := l.br.Peek(n)
	if err != nil && !errors.Is(err, io.EOF) && l.rerr == nil {
		l.rerr = err
	}
	return b
}

// window returns the buffered bytes, reading more when none is
// buffered, and nil at the end of the input. The slice is valid until
// the next peek.
func (l *lexer) window() []byte {
	if l.br.Buffered() == 0 && len(l.peek(1)) == 0 {
		return nil
	}
	b, _ := l.br.Peek(l.br.Buffered())
	return b
}

// take moves the next n bytes, which are buffered, into the token.
func (l *lexer) take(n int) {
	b, _ := l.br.Peek(n)
	l.buf = append(l.buf, b...)
	l.line += bytes.Count(b, newline)
	_, _ = l.br.Discard(n)
}

// end returns the error for the end of the input: the read error that
// ended it, else err.
func (l *lexer) end(err error) error {
	if l.rerr != nil {
		return &readError{err: l.rerr}
	}
	return err
}

// tooLong returns the stop on a token past maxTokenSize, of the kind
// that the reader names outside a statement, or nil.
func (l *lexer) tooLong(kind string) error {
	if len(l.buf) <= maxTokenSize {
		return nil
	}
	return &lexError{kind: kind, reason: reasonTooLong}
}

// runCapped takes the bytes for which ok holds, up to maxTokenSize.
func (l *lexer) runCapped(ok func(byte) bool) error {
	for {
		w := l.window()
		if w == nil {
			return nil
		}
		i := 0
		for i < len(w) && ok(w[i]) {
			i++
		}
		l.take(i)
		if err := l.tooLong(""); err != nil {
			return err
		}
		if i < len(w) {
			return nil
		}
	}
}

// run takes the bytes for which ok holds.
func (l *lexer) run(ok func(byte) bool) {
	for {
		w := l.window()
		if w == nil {
			return
		}
		i := 0
		for i < len(w) && ok(w[i]) {
			i++
		}
		l.take(i)
		if i < len(w) {
			return
		}
	}
}

// atDelim reports whether the input continues with delim.
func (l *lexer) atDelim(delim string) bool {
	b := l.peek(len(delim))
	return len(b) == len(delim) && string(b) == delim
}

// next lexes one token outside a row value. inCond tells whether a
// conditional comment is open, so that */ closes it. It returns io.EOF
// at the end of the input. It stops on a hex or bit literal in the run
// of words, numbers, dots, and @ right after an @ (F-91).
func (l *lexer) next(delim string, inCond bool) (TokenType, error) {
	t, err := l.token(delim, inCond)
	if err != nil {
		return t, err
	}
	at := l.at
	l.at = false
	switch {
	case t == TokPunct && (l.buf[0] == '@' || at && l.buf[0] == '.'):
		l.at = true
	case at && (t == TokHex || t == TokBit):
		return 0, stop(reasonAtLiteral)
	case at && (t == TokWord || t == TokNumber):
		l.at = true
	}
	return t, nil
}

// token lexes one token outside a row value, for next.
func (l *lexer) token(delim string, inCond bool) (TokenType, error) {
	l.buf = l.buf[:0]
	l.start = l.line
	// atDelim can move the buffered bytes, so it comes before the peek.
	if l.atDelim(delim) {
		l.take(len(delim))
		return TokDelimiter, nil
	}
	b := l.peek(4)
	if len(b) == 0 {
		return 0, l.end(io.EOF)
	}
	c := b[0]
	switch {
	case isSpace(c):
		return TokSpace, l.runCapped(isSpace)
	case c == '#':
		return TokComment, l.lineComment("comment")
	case c == '-' && len(b) >= 2 && b[1] == '-' && (len(b) == 2 || isSpace(b[2])):
		return TokComment, l.lineComment("comment")
	case c == '-' && len(b) >= 3 && b[1] == '-' && b[2] < ' ':
		// F-92: the mysql and mariadb clients take -- mid-line as a
		// comment only before a space byte (0x09 to 0x0D, 0x20) or the
		// line end, and run a backslash command later on the line, such
		// as \C, which switches the charset unseen.
		return 0, stop(reasonDashControl)
	case c == '-' && len(b) >= 3 && b[1] == '-' && b[2] >= 0x7F:
		// F-89: a client in latin1, latin2, or cp1250 reads 0xA0 as a
		// space (cp852: 0xFF), and a server reads DEL, in the ISO
		// charsets 0x80 to 0x9F, and in hebrew, hp8, latin7, and
		// macroman bytes above 0xA0, as a control byte: either starts a
		// comment, in a charset that the dump may not show.
		return 0, stop(reasonDashByte)
	case c == '/' && len(b) >= 2 && b[1] == '*':
		if len(b) >= 3 && b[2] == '!' || len(b) >= 4 && b[2] == 'M' && b[3] == '!' {
			return l.condOpen(inCond)
		}
		if inCond {
			return 0, stop(reasonCondComment)
		}
		hint := len(b) >= 3 && b[2] == '+'
		l.take(2)
		if err := l.commentRest(); err != nil {
			return 0, err
		}
		if hint && bytes.IndexByte(l.buf, '\\') >= 0 {
			return 0, stop(reasonCommentCommand)
		}
		return TokComment, nil
	case c == '*' && inCond && len(b) >= 2 && b[1] == '/':
		l.take(2)
		return TokCondClose, nil
	case c == '\'' || c == '"':
		return TokString, l.quoted(c)
	case c == '`':
		return TokName, l.name()
	case isDigit(c):
		t := l.numeric()
		if p := l.peek(1); len(p) == 1 && isIdent(p[0]) && !l.atDelim(delim) {
			// An identifier that starts with digits.
			return TokWord, l.identRun(delim)
		}
		return t, nil
	case isIdent(c):
		return l.word(delim)
	case c == '\\':
		return 0, stop(reasonBackslash)
	}
	l.take(1)
	return TokPunct, nil
}

// value lexes one token at the place of a row value: a literal, or the
// space, comment, or delimiter before it.
func (l *lexer) value(delim string, inCond bool) (TokenType, error) {
	if l.atDelim(delim) {
		return l.next(delim, inCond)
	}
	b := l.peek(3)
	if len(b) == 0 {
		return 0, l.end(io.EOF)
	}
	c := b[0]
	if isSpace(c) || c == '#' || c == '/' || c == '-' && len(b) >= 2 && b[1] == '-' {
		return l.next(delim, inCond)
	}
	l.buf = l.buf[:0]
	l.start = l.line
	switch {
	case c == '\'' || c == '"':
		return TokString, l.quoted(c)
	case c == '_':
		return l.introduced()
	case (c|0x20 == 'x' || c|0x20 == 'b') && len(b) >= 2 && b[1] == '\'':
		l.take(1)
		return l.quotedLiteral()
	case c == '-' || c == '.' || isDigit(c):
		return l.signedNumber()
	case c|0x20 == 'n':
		if p := l.peek(5); len(p) >= 4 && isKeyword(p[:4], "NULL") && (len(p) == 4 || !isIdent(p[4])) {
			l.take(4)
			return TokNull, nil
		}
	}
	return 0, stop(reasonNotLiteral)
}

// lineComment takes the bytes up to the line end, which it leaves:
// those of a comment or a DELIMITER line, the kind of its errors.
func (l *lexer) lineComment(kind string) error {
	for {
		w := l.window()
		if w == nil {
			return l.end(nil)
		}
		if i := bytes.IndexByte(w, '\n'); i >= 0 {
			l.take(i)
			return l.tooLong(kind)
		}
		l.take(len(w))
		if err := l.tooLong(kind); err != nil {
			return err
		}
	}
}

// commentRest takes the rest of a /* */ comment, through its */.
func (l *lexer) commentRest() error {
	for {
		w := l.window()
		if w == nil {
			return l.end(&lexError{kind: "comment", reason: reasonComment})
		}
		if i := bytes.Index(w, commentEnd); i >= 0 {
			l.take(i + 2)
			return nil
		}
		n := len(w)
		if w[n-1] == '*' {
			n-- // a '/' may follow in the next read
		}
		if n > 0 {
			l.take(n)
			if err := l.tooLong("comment"); err != nil {
				return err
			}
			continue
		}
		if len(l.peek(2)) < 2 {
			return l.end(&lexError{kind: "comment", reason: reasonComment})
		}
	}
}

// condOpen takes the /*! or /*M! and the version of a conditional
// comment. mariadb-dump's sandbox line, exactly, in either form, is a
// comment for the server, so it is taken whole; a backslash right after
// the version stops, as the mariadb client may run it as a command
// (F-94), and so does one later in the comment, which the reader lexes
// as code.
func (l *lexer) condOpen(inCond bool) (TokenType, error) {
	if inCond {
		return 0, stop(reasonCondNested)
	}
	for _, line := range sandboxLines {
		if b := l.peek(len(line)); string(b) == line {
			l.take(len(line))
			return TokComment, nil
		}
	}
	if b := l.peek(3); b[2] == '!' {
		l.take(3)
	} else {
		l.take(4)
	}
	if err := l.runCapped(isDigit); err != nil {
		return 0, err
	}
	if b := l.peek(1); len(b) == 1 && b[0] == '\\' {
		return 0, stop(reasonCommentCommand)
	}
	return TokCondOpen, nil
}

// quoted takes a string in quote q, with its backslash escapes and
// doubled quotes.
func (l *lexer) quoted(q byte) error {
	l.take(1)
	for {
		w := l.window()
		if w == nil {
			return l.end(stop(reasonString))
		}
		lim := w
		if i := bytes.IndexByte(w, '\\'); i >= 0 {
			lim = w[:i]
		}
		if i := bytes.IndexByte(lim, q); i >= 0 {
			l.take(i + 1)
			if p := l.peek(1); len(p) == 1 && p[0] == q {
				l.take(1) // a doubled quote
				continue
			}
			return nil
		}
		if len(lim) < len(w) {
			// A backslash: take it with the byte that it escapes.
			l.take(len(lim))
			if len(l.peek(2)) < 2 {
				return l.end(stop(reasonString))
			}
			l.take(2)
			continue
		}
		l.take(len(w))
	}
}

// name takes a `quoted` name, with its doubled backticks.
func (l *lexer) name() error {
	l.take(1)
	for {
		w := l.window()
		if w == nil {
			return l.end(stop(reasonName))
		}
		if i := bytes.IndexByte(w, '`'); i >= 0 {
			l.take(i + 1)
			if p := l.peek(1); len(p) == 1 && p[0] == '`' {
				l.take(1)
				continue
			}
			return l.tooLong("")
		}
		l.take(len(w))
		if err := l.tooLong(""); err != nil {
			return err
		}
	}
}

// word takes a keyword or an unquoted name, or an X'…' or b'…' literal.
func (l *lexer) word(delim string) (TokenType, error) {
	if err := l.identRun(delim); err != nil {
		return 0, err
	}
	if len(l.buf) == 1 && (l.buf[0]|0x20 == 'x' || l.buf[0]|0x20 == 'b') {
		if p := l.peek(1); len(p) == 1 && p[0] == '\'' {
			return l.quotedLiteral()
		}
	}
	return TokWord, nil
}

// identRun takes identifier bytes, up to a delimiter that starts with
// one (such as $$), and up to maxTokenSize, and stops on a byte in them
// that the charset may read as a space.
func (l *lexer) identRun(delim string) error {
	identDelim := delim != "" && isIdent(delim[0])
	for {
		w := l.window()
		if w == nil {
			return l.spaceByte()
		}
		i := 0
		for i < len(w) && isIdent(w[i]) && (!identDelim || w[i] != delim[0]) {
			i++
		}
		l.take(i)
		if err := l.tooLong(""); err != nil {
			return err
		}
		if i == len(w) {
			continue
		}
		if !identDelim || w[i] != delim[0] || l.atDelim(delim) {
			return l.spaceByte()
		}
		l.take(1)
	}
}

// spaceByte stops on a byte of the word in the token that the charset
// may read as a space, so that the word ends there for the server: any
// byte of 0x80 or more in a charset other than UTF-8, or when no charset
// is declared (F-81, F-88, F-93), and in UTF-8, a 0xA0 or 0xFF that is
// not part of a valid character, which a server may trim or read
// otherwise.
func (l *lexer) spaceByte() error {
	b := l.buf
	if bytes.IndexByte(b, 0xA0) < 0 && bytes.IndexByte(b, 0xFF) < 0 {
		if l.cs != csUTF8 && !isASCII(b) {
			return stop(reasonHighByte)
		}
		return nil
	}
	if l.cs != csUTF8 {
		return stop(reasonSpaceByte)
	}
	for i := 0; i < len(b); {
		_, n := utf8.DecodeRune(b[i:])
		if n == 1 && (b[i] == 0xA0 || b[i] == 0xFF) {
			return stop(reasonSpaceByte)
		}
		i += n
	}
	return nil
}

// quotedLiteral takes the quoted part of an X'…' or b'…' literal whose
// letter is the last byte taken.
func (l *lexer) quotedLiteral() (TokenType, error) {
	hex := l.buf[len(l.buf)-1]|0x20 == 'x'
	digit, t, reason := isBit, TokBit, reasonBitDigits
	if hex {
		digit, t, reason = isHex, TokHex, reasonHexDigits
	}
	l.take(1)
	n := len(l.buf)
	l.run(digit)
	digits := len(l.buf) - n
	p := l.peek(1)
	if len(p) == 0 {
		return 0, l.end(stop(reasonString))
	}
	if p[0] != '\'' || hex && digits%2 != 0 {
		return 0, stop(reason)
	}
	l.take(1)
	return t, nil
}

// numeric takes a number: 0x and hex digits, 0b and bits, or digits
// with an optional fraction and exponent. It starts at a digit, or at
// a '.' before one.
func (l *lexer) numeric() TokenType {
	if b := l.peek(3); len(b) == 3 && b[0] == '0' {
		switch {
		case b[1] == 'x' && isHex(b[2]):
			l.take(2)
			l.run(isHex)
			return TokHex
		case b[1] == 'b' && isBit(b[2]):
			l.take(2)
			l.run(isBit)
			return TokBit
		}
	}
	l.run(isDigit)
	if b := l.peek(1); len(b) == 1 && b[0] == '.' {
		l.take(1)
		l.run(isDigit)
	}
	if b := l.peek(3); len(b) >= 2 && b[0]|0x20 == 'e' {
		switch {
		case isDigit(b[1]):
			l.take(1)
			l.run(isDigit)
		case len(b) == 3 && (b[1] == '+' || b[1] == '-') && isDigit(b[2]):
			l.take(2)
			l.run(isDigit)
		}
	}
	return TokNumber
}

// signedNumber takes a number row value, with an optional minus sign.
func (l *lexer) signedNumber() (TokenType, error) {
	signed := false
	if b := l.peek(1); b[0] == '-' {
		l.take(1)
		signed = true
	}
	b := l.peek(2)
	digit := len(b) >= 1 && isDigit(b[0])
	fraction := len(b) == 2 && b[0] == '.' && isDigit(b[1])
	if !digit && !fraction {
		return 0, stop(reasonNotLiteral)
	}
	t := l.numeric()
	if signed && t != TokNumber {
		return 0, stop(reasonNotLiteral)
	}
	if p := l.peek(1); len(p) == 1 && (isIdent(p[0]) || p[0] == '.') {
		return 0, stop(reasonNotLiteral)
	}
	return t, nil
}

// introducers are the charset introducers that a row value may carry.
var introducers = map[string]bool{
	"_binary": true, "_utf8mb4": true, "_utf8mb3": true, "_utf8": true, "_latin1": true, "_ascii": true,
}

// introduced takes a row value with a charset introducer, such as
// _binary '…': the introducer, the spaces after it, and its literal.
func (l *lexer) introduced() (TokenType, error) {
	if err := l.runCapped(isIdent); err != nil {
		return 0, err
	}
	if !introducers[lower(l.buf)] {
		return 0, stop(reasonIntroducer)
	}
	if err := l.runCapped(isSpace); err != nil {
		return 0, err
	}
	b := l.peek(3)
	switch {
	case len(b) >= 1 && (b[0] == '\'' || b[0] == '"'):
		return TokString, l.quoted(b[0])
	case len(b) >= 2 && b[1] == '\'' && (b[0]|0x20 == 'x' || b[0]|0x20 == 'b'):
		l.take(1)
		return l.quotedLiteral()
	case len(b) == 3 && b[0] == '0' && (b[1] == 'x' && isHex(b[2]) || b[1] == 'b' && isBit(b[2])):
		t := l.numeric()
		if p := l.peek(1); len(p) == 1 && isIdent(p[0]) {
			return 0, stop(reasonNotLiteral)
		}
		return t, nil
	}
	return 0, l.end(stop(reasonNotLiteral))
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// isASCII reports whether b holds no byte of 0x80 or more.
func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isBit(c byte) bool { return c == '0' || c == '1' }

func isHex(c byte) bool { return isDigit(c) || 'a' <= c|0x20 && c|0x20 <= 'f' }

// isIdent reports whether c can be part of an unquoted name.
func isIdent(c byte) bool {
	return isDigit(c) || 'a' <= c|0x20 && c|0x20 <= 'z' || c == '_' || c == '$' || c >= 0x80
}
