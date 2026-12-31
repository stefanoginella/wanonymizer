package replace

import (
	"bytes"
	"encoding/hex"
	"html"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const shortestWord = 6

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

// split reads the parts of a text. Each byte that is not ASCII is a letter,
// because its character set is not known. An apostrophe between two letters
// belongs to the word.
func split(text string) []part {
	var parts []part
	for last := -1; text != ""; {
		c, size := firstChar(text)
		k := kindOf(c)
		if c == "'" && last >= 0 && parts[last].kind == word && len(text) > size {
			if next, _ := firstChar(text[size:]); kindOf(next) == word {
				k = word
			}
		}
		if k == signs {
			c = text[:size]
		}
		if last < 0 || parts[last].kind != k {
			parts = append(parts, part{kind: k})
			last++
		}
		parts[last].old = append(parts[last].old, c...)
		text = text[size:]
	}
	return parts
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
var htmlCode = regexp.MustCompile(`^&(#[0-9]{1,8}|#[xX][0-9a-fA-F]{1,7}|[a-zA-Z][a-zA-Z0-9]{1,31});`)

// firstChar returns the first character of a text, and its length there. It
// reads HTML codes such as &uuml; and percent codes such as %C3. Without
// this, their letters and digits would show the original.
func firstChar(text string) (string, int) {
	switch {
	case text[0] == '&':
		code := htmlCode.FindString(text)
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

// invent reads the parts of a text and makes the new ones. A word gets the
// same new word everywhere. Digits, and a single letter next to digits,
// depend on the whole text. If each digit always became the same one, a
// person who knows a few originals could read all other digits.
func (r *Replacer) invent(text string) []part {
	parts := split(text)
	inText := r.source('t', fold(text))
	for i := range parts {
		p := &parts[i]
		length := utf8.RuneCount(p.old)
		nextToDigits := i > 0 && parts[i-1].kind == digits || i+1 < len(parts) && parts[i+1].kind == digits
		switch {
		case p.kind == digits, p.kind == word && length == 1 && nextToDigits:
			p.new = inText.like(*p, length)
		case p.kind == word:
			p.new = r.source('w', fold(string(p.old))).like(*p, length)
		}
	}
	return parts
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

// A form is a replacement before it is made to fit its column.
type form struct {
	parts []part
	fixed int    // so many parts at the start always stay
	end   string // stays too
}

// firstWord returns the place of the first word or run of digits, or -1.
func (f form) firstWord() int {
	return slices.IndexFunc(f.parts, func(p part) bool { return p.kind != signs })
}

// write writes a replacement with at most limit characters. When it is too
// long, its words lose letters at their end, and then the last words go. The
// last word that stays gets the extra letters, or fewer when there is no
// room. It returns false when one letter for a word is already too much.
func (f form) write(limit int, from *source, extra int) (string, bool) {
	room := math.MaxInt
	if limit > 0 {
		room = limit - len(f.end)
	}
	least := max(f.fixed, f.firstWord()+1)
	extra = min(extra, room-shortenedLength(f.parts[:least], 1))
	if extra < 0 {
		return "", false
	}
	room -= extra
	parts := f.parts
	for shortenedLength(parts, 1) > room {
		parts = parts[:len(parts)-1]
		for len(parts) > least && parts[len(parts)-1].kind == signs {
			parts = parts[:len(parts)-1]
		}
	}
	longest, last := 0, 0
	for i, p := range parts {
		longest = max(longest, len(p.new))
		if p.kind == word || p.kind == digits && parts[last].kind != word {
			last = i
		}
	}
	size := sort.Search(longest, func(n int) bool { return shortenedLength(parts, n+1) > room })

	var text []byte
	for i, p := range parts {
		if p.kind == signs {
			text = append(text, p.old...)
			continue
		}
		made := p.start(size)
		switch {
		case i != last:
		case p.kind == digits:
			made = append(made, from.digits(extra)...)
		default:
			made = append(made, from.letters(extra)...)
		}
		copyCapitals(made, p.old)
		text = append(text, made...)
	}
	return string(text) + f.end, true
}

// shortenedLength returns the length of the parts when no new word, and no
// run of digits, is longer than size.
func shortenedLength(parts []part, size int) int {
	sum := 0
	for _, p := range parts {
		if p.kind == signs {
			sum += len(p.old)
		} else {
			sum += min(len(p.new), size)
		}
	}
	return sum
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
