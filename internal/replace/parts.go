package replace

import (
	"bytes"
	"encoding/hex"
	"html"
	"iter"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	shortestWord = 6
	// A longer word, and a longer run of digits or signs, counts as several
	// parts. So a part is always small, also in a text of 64 MB.
	maxPart = 4096 // bytes
)

type kind int

const (
	signs kind = iota
	word
	digits
)

// A part is a word, a run of digits, or the signs between them.
type part struct {
	kind kind
	old  []byte // without codes; signs are as they are written
	new  []byte // in small letters; empty for signs, which stay
}

// longest returns the most characters that the new part can have.
func (p part) longest() int {
	length := utf8.RuneCount(p.old)
	switch {
	case p.new != nil:
		return len(p.new)
	case p.kind == word && length > 1:
		return max(shortestWord, length+2)
	}
	return length
}

// split reads the parts of a text. Each byte that is not ASCII is a letter,
// because its character set is not known. An apostrophe between two letters
// belongs to the word.
//
// The parts come one after another, and the bytes of a part are right only
// until the next one. A list of all parts of a large text would need 200
// times the memory of the text.
func split(text string) iter.Seq[part] {
	return func(yield func(part) bool) {
		var p part
		for text != "" {
			c, size := firstChar(text)
			k := kindOf(c)
			if c == "'" && p.kind == word && len(text) > size {
				if next, _ := firstChar(text[size:]); kindOf(next) == word {
					k = word
				}
			}
			if k == signs {
				c = text[:size]
			}
			if len(p.old) > 0 && (p.kind != k || len(p.old) >= maxPart) {
				if !yield(p) {
					return
				}
				p.old = p.old[:0]
			}
			p.kind = k
			p.old = append(p.old, c...)
			text = text[size:]
		}
		if len(p.old) > 0 {
			yield(p)
		}
	}
}

func kindOf(char string) kind {
	switch c := char[0]; {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', c >= utf8.RuneSelf:
		return word
	case '0' <= c && c <= '9':
		return digits
	}
	return signs
}

// The numbers in a code are so short that html.UnescapeString can read them.
var htmlCode = regexp.MustCompile(`^&(#[0-9]{1,8}|#[xX][0-9a-fA-F]{1,7}|[a-zA-Z][a-zA-Z0-9]{1,31});$`)

const longestCode = 34 // with the & and the semicolon

// firstChar returns the first character of a text, and its length there. It
// reads HTML codes such as &uuml; and percent codes such as %C3. Without
// this, their letters and digits would show the original.
func firstChar(text string) (string, int) {
	switch {
	case text[0] == '&':
		// A look at the whole text at each & would need too much time.
		end := strings.IndexByte(text[:min(len(text), longestCode)], ';')
		code := htmlCode.FindString(text[:end+1])
		// The semicolon stays when the name or its end is unknown.
		if c := html.UnescapeString(code); code != "" && !strings.HasSuffix(c, ";") {
			return c, len(code)
		}
	case text[0] == '%' && len(text) > 2:
		if c, err := hex.DecodeString(text[1:3]); err == nil {
			return string(c), 3
		}
	}
	return text[:1], 1
}

// fold returns a text in lower case. Bytes that are not UTF-8 stay.
func fold(text string) string {
	lower := make([]byte, 0, len(text))
	for text != "" {
		c, size := utf8.DecodeRuneInString(text)
		if c == utf8.RuneError {
			lower = append(lower, text[:size]...)
		} else {
			lower = utf8.AppendRune(lower, unicode.ToLower(c))
		}
		text = text[size:]
	}
	return string(lower)
}

// like makes the new word or digits for a part of about this length. They
// never hold the original.
func (s *source) like(p part, length int) []byte {
	old := []byte(fold(string(p.old)))
	for {
		var made []byte
		switch {
		case p.kind == digits:
			made = s.digits(length)
		case length == 1:
			made = []byte{"abcdefghijklmnopqrstuvwxyz"[s.below(26)]}
		default:
			made = s.letters(max(shortestWord, length-2+s.below(5)))
		}
		if !bytes.Contains(made, old) {
			return made
		}
	}
}

func (s *source) digits(length int) []byte {
	made := make([]byte, length)
	for i := range made {
		made[i] = "0123456789"[s.below(10)]
	}
	return made
}

// letters returns syllables, such as tovema.
func (s *source) letters(length int) []byte {
	const consonants, vowels = "bdfghjklmnprstvz", "aeiou"
	made := make([]byte, length)
	for i := range made {
		if i%2 == 0 {
			made[i] = consonants[s.below(len(consonants))]
		} else {
			made[i] = vowels[s.below(len(vowels))]
		}
	}
	return made
}

// A form is what stays of a value, and the text that gets new words.
type form struct {
	start    []part // always stays, and has its new words already
	text     string
	end      string // always stays too
	password bool
}

// use returns the letter of a use of the hash. A password has its own ones, so
// it has nothing in common with a name that is the same text.
func (f form) use(letter byte) byte {
	if f.password {
		return letter - 'a' + 'A'
	}
	return letter
}

// parts goes through the parts of a form. Those of the text have no new words
// yet.
func (f form) parts() iter.Seq2[int, part] {
	return func(yield func(int, part) bool) {
		i := 0
		for _, p := range f.start {
			if !yield(i, p) {
				return
			}
			i++
		}
		for p := range split(f.text) {
			if !yield(i, p) {
				return
			}
			i++
		}
	}
}

func (f form) hasWord() bool {
	for text := f.text; text != ""; {
		c, size := firstChar(text)
		if kindOf(c) != signs {
			return true
		}
		text = text[size:]
	}
	return slices.ContainsFunc(f.start, func(p part) bool { return p.kind != signs })
}

// invent goes through the parts of a form, and makes the new ones. A word
// gets the same new word everywhere. Digits, and the words of a password,
// depend on the whole text. If each digit always became the same one, a person
// who knows a few originals could read all other digits.
func (r *Replacer) invent(f form) iter.Seq2[int, part] {
	return func(yield func(int, part) bool) {
		inText := r.source(f.use('t'), f.text)
		for i, p := range f.parts() {
			if i >= len(f.start) {
				length := utf8.RuneCount(p.old)
				switch {
				case p.kind == digits, p.kind == word && f.password:
					p.new = inText.like(p, length)
				case p.kind == word:
					p.new = r.source('w', string(p.old)).like(p, length)
				}
			}
			if !yield(i, p) {
				return
			}
		}
	}
}

// A fit says what stays of a form in its column.
type fit struct {
	kept  int // so many parts
	last  int // the last word of them, or the last digits when they have no word
	extra int // the letters that the last word gets at its end
	most  int // the most characters that these parts can have without the extra letters
}

// fit drops the last words when the column has no room for one letter of each
// word. At least the first word stays. It returns false when even this is too
// much. The extra letters are fewer when there is no room for all of them.
func (f form) fit(room, extra int) (found fit, ok bool) {
	n, length, lastKind := 0, 0, signs
	for i, p := range f.parts() {
		most := p.longest()
		if p.kind == signs {
			length += most
		} else {
			length++
		}
		if found.kept > 0 && length > room {
			return found, true
		}
		if p.kind == word || p.kind == digits && lastKind != word {
			found.last, lastKind = i, p.kind
		}
		found.most += most
		n++
		switch {
		case found.kept > 0:
			if p.kind != signs { // Signs stay only when the next word does, or when nothing goes.
				found.kept = n
			}
		case lastKind != signs && n >= len(f.start):
			if found.extra = min(extra, room-length); found.extra < 0 {
				return fit{}, false
			}
			room -= found.extra
			found.kept = n
		}
	}
	found.kept = n
	return found, true
}

// write writes a replacement with at most limit characters. When it is too
// long, its words lose letters at their end, and then the last words go. It
// returns false when one letter for a word is already too much.
func (r *Replacer) write(f form, limit int, from *source, extra int) (string, bool) {
	room := math.MaxInt
	if limit > 0 {
		room = limit - len(f.end)
	}
	fit, ok := f.fit(room, extra)
	if !ok {
		return "", false
	}
	room -= fit.extra
	size := math.MaxInt
	if fit.most > room {
		size = r.sizeFor(f, fit.kept, room)
	}
	var text strings.Builder
	text.Grow(min(fit.most, room) + fit.extra + len(f.end))
	for i, p := range r.invent(f) {
		if i == fit.kept {
			break
		}
		if p.kind == signs {
			text.Write(p.old)
			continue
		}
		made := p.start(size)
		switch {
		case i != fit.last:
		case p.kind == digits:
			made = append(made, from.digits(fit.extra)...)
		default:
			made = append(made, from.letters(fit.extra)...)
		}
		copyCapitals(made, p.old)
		text.Write(made)
	}
	text.WriteString(f.end)
	return text.String(), true
}

// sizeFor returns the length to which the new words must be cut, so that the
// kept parts have room.
func (r *Replacer) sizeFor(f form, kept, room int) int {
	longer, lengths := 0, map[int]int{} // the number of words that are longer than size, and that of each length
	for i, p := range r.invent(f) {
		if i == kept {
			break
		}
		if p.kind == signs {
			room -= len(p.old)
		} else {
			longer++
			lengths[len(p.new)]++
		}
	}
	size := 0
	for longer > 0 && room >= longer {
		size++
		room -= longer
		longer -= lengths[size]
	}
	return size
}

// start returns at most size letters or digits of the new part. The original
// never starts with them.
func (p part) start(size int) []byte {
	made := slices.Clone(p.new[:min(len(p.new), size)])
	if strings.HasPrefix(fold(string(p.old)), string(made)) {
		switch last := &made[len(made)-1]; *last {
		case 'z':
			*last = 'a'
		case '9':
			*last = '0'
		default:
			*last++
		}
	}
	return made
}

// copyCapitals gives a new word the capital letters of the old one. A letter
// that is not ASCII counts only at the start: in the middle, it can be a part
// of another letter in the wrong character set.
func copyCapitals(made, old []byte) {
	upper, lower, i := 0, 0, 0
	for _, c := range string(old) {
		switch {
		case unicode.IsLower(c):
			lower++
		case unicode.IsUpper(c):
			upper++
			if i < len(made) && (i == 0 || c < utf8.RuneSelf) {
				made[i] -= 'a' - 'A'
			}
		}
		i++
	}
	if upper > 1 && lower == 0 {
		copy(made, bytes.ToUpper(made))
	}
}
