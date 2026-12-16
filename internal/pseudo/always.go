package pseudo

import (
	"strconv"
	"unicode"
	"unicode/utf8"
)

// kindAlways is the rule kind of the filler of an entry of the
// always-anonymize list of a project's local config file (M-006 D-06).
const kindAlways = "always"

// The letters that the filler of an always entry draws for a non-ASCII
// letter of the entry (M-006 D-20), by their length in UTF-8 and their
// case: for 2 bytes, the letters of Latin-1, which cp1252 holds, so that
// a letter that cp1252 holds gets one that it holds too; for 3 bytes,
// those of Latin Extended Additional; for 4, those of Deseret. Each
// list holds at most 256 letters, so a byte draws one.
var (
	alwaysUpper = [5][]rune{
		2: alwaysLetters(0xC0, 0xDE, unicode.IsUpper),
		3: alwaysLetters(0x1E00, 0x1EFF, unicode.IsUpper),
		4: alwaysLetters(0x10400, 0x1044F, unicode.IsUpper),
	}
	alwaysLower = [5][]rune{
		2: alwaysLetters(0xE0, 0xFE, unicode.IsLower),
		3: alwaysLetters(0x1E00, 0x1EFF, unicode.IsLower),
		4: alwaysLetters(0x10400, 0x1044F, unicode.IsLower),
	}
)

// alwaysLetters returns the letters from lo to hi, both included, of
// which is reports true.
func alwaysLetters(lo, hi rune, is func(rune) bool) []rune {
	var out []rune
	for r := lo; r <= hi; r++ {
		if unicode.IsLetter(r) && is(r) {
			out = append(out, r)
		}
	}
	return out
}

// Always returns the filler of entry, an entry of the always-anonymize
// list (M-006 D-06, D-20, D-24), of the entry's shape: an ASCII letter
// for each ASCII letter of the entry, an ASCII digit for each ASCII
// digit, a non-ASCII letter of the same length in UTF-8 for each
// non-ASCII letter (a Latin-1 one, which cp1252 holds, for a letter of 2
// bytes, as each letter that cp1252 holds is), and every other character
// of the entry as it is; each letter that starts the entry or follows
// white space in upper case, every other in lower case, also one after
// a hyphen, an apostrophe, or a digit. An entry with neither a letter nor a digit is
// its own filler: the config rejects one (internal/config).
// So the filler has the entry's length in characters and in UTF-8 bytes,
// and, where cp1252 holds the entry, in cp1252 bytes too. It comes from
// the HMAC of the run key, the kind, and the entry in ASCII lower case,
// so the entry gets one filler in the run in any ASCII case, and another
// one in another run. n is the draw: n 0 is the first, and a later one
// comes from the HMAC of the kind with againSuffix and the entry, 0x00,
// and n, for a filler that the caller cannot take, such as one that is
// an entry itself. An empty entry gives an empty filler.
func (g *Generator) Always(entry string, n int) string {
	if entry == "" {
		return ""
	}
	orig := LowerASCII(entry)
	s := g.sum(kindAlways, orig)
	if n > 0 {
		s = g.sum(kindAlways+againSuffix, orig+"\x00"+strconv.Itoa(n))
	}
	w := wordStream{seed: s}
	// pick returns a letter of letters, each as likely as the others: a
	// byte of the word stream past the largest multiple of their number
	// that a byte holds is drawn again.
	pick := func(letters []rune) rune {
		k := len(letters)
		below := k * (256 / k) // at most 256
		c := int(w.next())
		for c >= below {
			c = int(w.next())
		}
		return letters[c%k]
	}
	b := make([]byte, 0, len(entry))
	start := true
	for i := 0; i < len(entry); {
		c, size := utf8.DecodeRuneInString(entry[i:])
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z':
			if start {
				b = utf8.AppendRune(b, pick(asciiUpper))
			} else {
				b = utf8.AppendRune(b, pick(asciiLower))
			}
		case '0' <= c && c <= '9':
			b = utf8.AppendRune(b, pick(asciiDigits))
		case c >= utf8.RuneSelf && size > 1 && unicode.IsLetter(c):
			if start {
				b = utf8.AppendRune(b, pick(alwaysUpper[size]))
			} else {
				b = utf8.AppendRune(b, pick(alwaysLower[size]))
			}
		default:
			b = append(b, entry[i:i+size]...)
		}
		start = unicode.IsSpace(c)
		i += size
	}
	return string(b)
}

// The ASCII letters of a filler, by case, and its digits.
var (
	asciiUpper  = alwaysLetters('A', 'Z', unicode.IsUpper)
	asciiLower  = alwaysLetters('a', 'z', unicode.IsLower)
	asciiDigits = []rune("0123456789")
)
