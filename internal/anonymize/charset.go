package anonymize

import (
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// nameIn returns a display, first, or last name, which internal/pseudo
// gives in UTF-8, as the statement's connection charset cs holds it
// (M-010 D-03): its UTF-8 bytes under utf8mb4, utf8mb3, and utf8; its
// cp1252 bytes under latin1, which MySQL reads as cp1252, with each
// letter that cp1252 does not hold in its ASCII form; and its ASCII form
// under any other charset or none declared. A form longer than the name
// is cut to limit characters (0 for none), a byte each, never with a
// space at the end of the cut. An ASCII name is the same in each.
func nameIn(name string, cs dump.Charset, limit int) string {
	if cs == dump.CharsetUTF8 {
		return name
	}
	var v string
	if cs == dump.CharsetLatin1 {
		b := make([]byte, 0, len(name))
		for _, r := range name {
			if c, ok := cp1252Byte(r); ok {
				b = append(b, c)
			} else {
				b = append(b, pseudo.ASCIIForm(string(r))...)
			}
		}
		v = string(b)
	} else {
		v = pseudo.ASCIIForm(name)
	}
	if limit > 0 && len(v) > limit {
		v = strings.TrimRight(v[:limit], " ")
	}
	return v
}

// nameWriters are the sweep's writers of a name in each charset of
// nameIn, made once so that a sweep allocates none; UTF-8 needs none.
var nameWriters = [...]func(string, int) string{
	dump.CharsetOther:  func(name string, limit int) string { return nameIn(name, dump.CharsetOther, limit) },
	dump.CharsetLatin1: func(name string, limit int) string { return nameIn(name, dump.CharsetLatin1, limit) },
	dump.CharsetUTF8:   nil,
}

// nameWriter returns the sweep's writer of a name in cs, nil for UTF-8.
func nameWriter(cs dump.Charset) func(string, int) string {
	if int(cs) < len(nameWriters) {
		return nameWriters[cs]
	}
	return nameWriters[dump.CharsetOther]
}

// cp1252High are the characters of the bytes 0x80 to 0x9F of MySQL's
// latin1, which is cp1252; the five bytes that cp1252 leaves undefined
// are the C1 controls of their value, as MySQL reads them.
var cp1252High = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

// cp1252Len returns the bytes of b, latin1 bytes as MySQL reads them, in
// UTF-8: what the s: of a name in cp1252 bytes counts, as a WordPress
// that reads latin1 tables over a UTF-8 connection writes it (M-010
// D-22).
func cp1252Len[T string | []byte](b T) int {
	n := 0
	for i := range len(b) {
		switch c := b[i]; {
		case c < 0x80:
			n++
		case c < 0xA0:
			n += utf8.RuneLen(cp1252High[c-0x80])
		default:
			n += 2
		}
	}
	return n
}

// cp1252Byte returns the byte of r in MySQL's latin1, and false when
// latin1 holds no such character.
func cp1252Byte(r rune) (byte, bool) {
	if r < 0x80 || r >= 0xA0 && r <= 0xFF {
		return byte(r), true //nolint:gosec // G115: r is below 0x100 here
	}
	for i, h := range cp1252High {
		if h == r {
			return byte(0x80 + i), true
		}
	}
	return 0, false
}
