package pseudo

import (
	"unicode"
	"unicode/utf8"
)

// digitZero returns, for a decimal digit r of any script (a Unicode Nd
// character, M-005 D-40), the zero of its script and its value, and
// false for any other rune. Unicode keeps the ten digits of each script
// in one run of code points, 0 to 9 in order, and its runs of Nd
// characters are whole runs of ten, so r's value is its distance from
// the start of its run, modulo 10.
func digitZero(r rune) (zero rune, value int, ok bool) {
	if r < utf8.RuneSelf {
		if '0' <= r && r <= '9' {
			return '0', int(r - '0'), true
		}
		return 0, 0, false
	}
	if !unicode.IsDigit(r) {
		return 0, 0, false
	}
	start := r
	for unicode.IsDigit(start - 1) {
		start--
	}
	v := int(r-start) % 10
	return r - rune(v), v, true
}
