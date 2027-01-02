package rewrite

import (
	"encoding/hex"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxDepth = 4096          // the limit of PHP for lists and objects inside each other
	maxValue = math.MaxInt32 // bytes, so that an offset fits into a place
)

// A reader reads a value in the forms of unserialize in PHP. Its methods go
// on from the offset at, and return false when PHP stops there.
//
// An object with its own format (C:) is not read, because only its class
// knows what is inside. Two other differences are only in values that no PHP
// writes. A length with so many digits that PHP counts from zero again is not
// read. And when a list has the same key two times, a reference to the first
// of the two elements leads to the second one in PHP, but not here.
type reader struct {
	value   string
	oneByte bool
	at      int
	depth   int
	// parts are in the order of the value, so a list stands before its
	// elements.
	parts list[part]
	// numbered are the places in parts to which a reference can point, by
	// its number. A reference of the form R: has no number itself.
	numbered   list[place]
	references bool
}

// A part is the whole value, or a value inside it.
type part struct {
	key   place // where its key starts; the whole value has none
	start place // where it starts
	next  place // the place in parts of the first one that is not inside it
	field place // the first field that has it as a text, or noField
}

const noField = -1

// A place is small, because a value of 64 MB can have 11 million parts.
type place int32

func placeOf(i int) place {
	return place(i) //nolint:gosec // Serialized refuses a value of more than maxValue bytes.
}

// A list grows in blocks, which stay where they are. A slice has its old and
// its new memory at the same time when it grows, which is too much for the
// parts of a large value.
type list[T any] struct{ blocks [][]T }

const blockSize = 1 << 16

func (l *list[T]) add(item T) {
	last := len(l.blocks) - 1
	if last < 0 || len(l.blocks[last]) == blockSize {
		var block []T // The first one grows like a slice, because most values are small.
		if last >= 0 {
			block = make([]T, 0, blockSize)
		}
		l.blocks = append(l.blocks, block)
		last++
	}
	l.blocks[last] = append(l.blocks[last], item)
}

func (l *list[T]) at(i int) *T { return &l.blocks[i/blockSize][i%blockSize] }

func (l *list[T]) len() int {
	last := len(l.blocks) - 1
	if last < 0 {
		return 0
	}
	return last*blockSize + len(l.blocks[last])
}

// read reads a part with all that is inside it.
func (r *reader) read(key int) bool {
	i := r.parts.len()
	r.parts.add(part{key: placeOf(key), start: placeOf(r.at), field: noField})
	form := r.form()
	if form != 'R' {
		r.numbered.add(placeOf(i))
	}
	ok := false
	switch form {
	case 'N':
		ok = r.skip("N;")
	case 'b':
		ok = r.skip("b:0;") || r.skip("b:1;")
	case 'i':
		_, ok = r.integer()
	case 'd':
		ok = r.float()
	case 's', 'S':
		_, ok = r.text()
	case 'E':
		ok = r.enum()
	case 'R', 'r':
		r.references = true
		_, ok = r.reference()
	case 'a', 'O':
		ok = r.list()
	}
	r.parts.at(i).next = placeOf(r.parts.len())
	return ok
}

// form returns the letter of the part here, and 0 at the end of the value.
func (r *reader) form() byte {
	if r.at == len(r.value) {
		return 0
	}
	return r.value[r.at]
}

// skip goes behind these signs when they are here.
func (r *reader) skip(signs string) bool {
	if !strings.HasPrefix(r.value[r.at:], signs) {
		return false
	}
	r.at += len(signs)
	return true
}

// sign goes behind a plus or a minus, and reports a minus.
func (r *reader) sign() (minus bool) {
	if r.skip("-") {
		return true
	}
	r.skip("+")
	return false
}

// digits goes behind a run of digits, and returns it.
func (r *reader) digits() string {
	start := r.at
	for c := r.form(); '0' <= c && c <= '9'; c = r.form() {
		r.at++
	}
	return r.value[start:r.at]
}

// count reads a length, or the number of a part. Nothing can have more of
// them than the value has bytes, so each larger number becomes the same one.
func (r *reader) count() (n int, ok bool) {
	digits := r.digits()
	for _, c := range []byte(digits) {
		n = min(10*n+int(c-'0'), len(r.value)+1)
	}
	return n, digits != ""
}

func (r *reader) integer() (number string, ok bool) {
	if !r.skip("i:") {
		return "", false
	}
	start := r.at
	r.sign()
	if r.digits() == "" {
		return "", false
	}
	return r.value[start:r.at], r.skip(";")
}

func (r *reader) float() bool {
	if !r.skip("d:") {
		return false
	}
	if r.skip("NAN;") || r.skip("INF;") || r.skip("-INF;") {
		return true
	}
	r.sign()
	digits := r.digits()
	if r.skip(".") {
		digits += r.digits()
	}
	if digits != "" && (r.skip("e") || r.skip("E")) {
		r.sign()
		digits = r.digits()
	}
	return digits != "" && r.skip(";")
}

// text reads a text, and returns it without its length and quotes.
func (r *reader) text() (text string, ok bool) {
	read := r.quoted
	if r.skip("S:") {
		read = r.escaped
	} else if !r.skip("s:") {
		return "", false
	}
	text, ok = read()
	return text, ok && r.skip(";")
}

// quoted reads a length and the text in quotes behind it.
func (r *reader) quoted() (text string, ok bool) {
	length, ok := r.count()
	if !ok || !r.skip(`:"`) {
		return "", false
	}
	start := r.at
	if r.oneByte {
		for ; length > 0 && r.at < len(r.value); length-- {
			r.at += r.charSize()
		}
	} else if length <= len(r.value)-start {
		r.at, length = start+length, 0
	}
	return r.value[start:r.at], length == 0 && r.skip(`"`)
}

// escaped is like quoted for the form S:, in which \ and two hex digits are
// one byte. No PHP writes this form, but each one reads it.
func (r *reader) escaped() (text string, ok bool) {
	length, ok := r.count()
	if !ok || !r.skip(`:"`) {
		return "", false
	}
	var read []byte
	for ; length > 0 && r.at < len(r.value); length-- {
		if !r.skip(`\`) {
			size := r.charSize()
			read = append(read, r.value[r.at:r.at+size]...)
			r.at += size
			continue
		}
		code, err := hex.DecodeString(r.value[r.at:min(r.at+2, len(r.value))])
		if err != nil || len(code) == 0 {
			return "", false
		}
		if r.oneByte { // This is the right character only in latin1.
			code = utf8.AppendRune(nil, rune(code[0]))
		}
		read = append(read, code...)
		r.at += 2
	}
	return string(read), length == 0 && r.skip(`"`)
}

// charSize returns the size in the dump of what is one byte in the database.
func (r *reader) charSize() int {
	if !r.oneByte {
		return 1
	}
	_, size := utf8.DecodeRuneInString(r.value[r.at:])
	return size
}

// PHP stops at a class with another sign in its name, also when no plugin has
// the class any more.
var (
	className = regexp.MustCompile(`^[\w[:^ascii:]][\w\\[:^ascii:]]*$`)
	enumCase  = regexp.MustCompile(`^[\w\\[:^ascii:]]+:[\w[:^ascii:]]+$`)
)

func (r *reader) enum() bool {
	if !r.skip("E:") {
		return false
	}
	name, ok := r.quoted()
	return ok && r.skip(";") && enumCase.MatchString(name)
}

// reference reads a reference, and returns the place in parts of its target.
// The form R: is the same variable as the target, and r: the same object.
func (r *reader) reference() (target int, ok bool) {
	start := r.at
	object := r.skip("r:")
	if !object && !r.skip("R:") {
		return 0, false
	}
	number, ok := r.count()
	if !ok || !r.skip(";") || number < 1 || number > r.numbered.len() {
		return 0, false
	}
	target = int(*r.numbered.at(number - 1))
	if !object {
		return target, true
	}
	at := int(r.parts.at(target).start)
	return target, at != start && strings.IndexByte("OEr", r.value[at]) >= 0
}

// list reads a list or an object.
func (r *reader) list() bool {
	object, minus := r.skip("O:"), false
	if object {
		class, ok := r.quoted()
		if !ok || !className.MatchString(class) || !r.skip(":") {
			return false
		}
		minus = r.sign()
	} else if !r.skip("a:") {
		return false
	}
	length, ok := r.count()
	// For an object, PHP also takes a sign, or no number for 0.
	if !ok && !object || minus && length > 0 || !r.skip(":{") {
		return false
	}
	// PHP does not count an empty list, but an empty object.
	if r.depth == maxDepth && (object || length > 0) {
		return false
	}
	r.depth++
	for ; length > 0; length-- {
		key := r.at
		if _, ok := r.key(); !ok || !r.read(key) {
			return false
		}
	}
	r.depth--
	return r.skip("}")
}

// key reads the key of a part. A number has the form that PHP gives it.
func (r *reader) key() (key string, ok bool) {
	if r.form() != 'i' {
		return r.text()
	}
	number, ok := r.integer()
	n, _ := strconv.ParseInt(number, 10, 64) // Like PHP, it takes the nearest one for a number that is too large.
	return strconv.FormatInt(n, 10), ok
}
