// Package cp1252 maps between Unicode and the bytes of MySQL's latin1,
// which is cp1252 (M-010 D-03): the run writes a name in it, and the
// always and never lists of a project's config read a latin1 value in
// it (M-006 D-16).
package cp1252

// high are the characters of the bytes 0x80 to 0x9F of MySQL's latin1,
// which is cp1252; the five bytes that cp1252 leaves undefined are the
// C1 controls of their value, as MySQL reads them.
var high = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

// Rune returns the character of the latin1 byte b, as MySQL reads it.
func Rune(b byte) rune {
	if b >= 0x80 && b < 0xA0 {
		return high[b-0x80]
	}
	return rune(b)
}

// Byte returns the byte of r in MySQL's latin1, and false when latin1
// holds no such character.
func Byte(r rune) (byte, bool) {
	if r < 0x80 || r >= 0xA0 && r <= 0xFF {
		return byte(r), true //nolint:gosec // G115: r is below 0x100 here
	}
	for i, h := range high {
		if h == r {
			return byte(0x80 + i), true
		}
	}
	return 0, false
}

// Encode returns s, UTF-8 text, in latin1 bytes, and false when latin1
// does not hold a character of s, or s is not UTF-8.
func Encode(s string) (string, bool) {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		c, ok := Byte(r)
		if !ok {
			return "", false
		}
		b = append(b, c)
	}
	return string(b), true
}
