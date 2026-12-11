package pseudo

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// kindPhone is the rule kind of a phone number of the sweep (M-004
// D-06), in the HMAC input kind || 0x00 || country || 0x00 || digits.
const kindPhone = "phone"

// Phone returns the replacement of a phone number that the sweep found
// (M-004 D-06): orig with its length and every byte that is not an
// ASCII digit kept, a leading + or 00 (after any brackets and spaces,
// as in (+44)) kept with the digits of country, the calling code that the number was read with, and every other digit
// drawn from the run key. country is 0 for a number read with no
// calling code; a country whose digits do not follow the + or 00 of
// orig keeps only the + or 00.
//
// The digits come from the HMAC of country and the replaced digits of
// orig, never from its separators, so equal numbers get equal digits in
// a run, also when they are written with + or 00, or with other
// separators. The value differs from orig whenever orig has a digit to
// replace; an orig with none comes back as it is.
func (g *Generator) Phone(orig string, country int) string {
	return g.phone(orig, country, 0, false)
}

// PhoneAgain returns the n-th other draw of Phone's replacement of orig
// (M-004 D-29), for a number whose first draw another original holds in
// a UNIQUE column: of the same shape, with digits from the HMAC of the
// kind with againSuffix, and n after the digits. n 0 is Phone's draw.
func (g *Generator) PhoneAgain(orig string, country, n int) string {
	return g.phone(orig, country, n, false)
}

// PhoneAnyScript returns PhoneAgain's replacement of orig with every
// decimal digit of any script (a Unicode Nd character) taken as a digit
// and drawn as a digit of its own script, ٤ as an Arabic-Indic digit,
// for the phone rule (M-005 D-40). The HMAC takes each digit's value,
// so an orig of ASCII digits only gets PhoneAgain's value.
func (g *Generator) PhoneAnyScript(orig string, country, n int) string {
	return g.phone(orig, country, n, true)
}

// phone returns the n-th draw of the replacement of orig: of its ASCII
// digits, or with anyScript of its decimal digits of every script.
func (g *Generator) phone(orig string, country, n int, anyScript bool) string {
	digit := func(r rune) (rune, int, bool) {
		if !anyScript && r >= utf8.RuneSelf {
			return 0, 0, false
		}
		return digitZero(r)
	}
	keep, cc := phonePrefix(orig, country, digit)
	var digits strings.Builder
	for _, r := range orig[keep:] {
		if _, v, ok := digit(r); ok {
			digits.WriteByte('0' + byte(v)) //nolint:gosec // G115: a digit's value, 0 to 9
		}
	}
	if digits.Len() == 0 {
		return orig
	}
	seed := cc + "\x00" + digits.String()
	w := wordStream{seed: g.sum(kindPhone, seed)}
	if n > 0 {
		w = wordStream{seed: g.sum(kindPhone+againSuffix, seed+"\x00"+strconv.Itoa(n))}
	}
	b := []byte(orig)
	for {
		// The digits of one script are as long in UTF-8 as each other, so
		// each is drawn in place.
		for i, r := range orig[keep:] {
			if zero, _, ok := digit(r); ok {
				utf8.EncodeRune(b[keep+i:], zero+rune(w.digit()-'0'))
			}
		}
		if string(b) != orig {
			return string(b)
		}
		// Every drawn digit equals the original's: draw the next ones
		// from the same stream, so that the value never is orig.
	}
}

// phonePrefix returns the length of the bytes of orig that Phone keeps
// as they are, a leading + or 00 and the digits of country after it,
// and the decimal country code that the HMAC input takes ("" for 0).
// The + or 00 may come after brackets and spaces, as in (+44) 20 7946
// 0018, which then stay too. digit tells a digit's zero and value.
func phonePrefix(orig string, country int, digit func(rune) (rune, int, bool)) (int, string) {
	cc := ""
	if country > 0 {
		cc = strconv.Itoa(country)
	}
	lead := len(orig) - len(strings.TrimLeft(orig, "([ "))
	intl := 0
	switch rest := orig[lead:]; {
	case strings.HasPrefix(rest, "+"):
		intl = lead + 1
	default:
		if n, ok := digitsOf(rest, "00", digit); ok {
			intl = lead + n
		}
	}
	if intl == 0 {
		return 0, cc
	}
	if n, ok := digitsOf(orig[intl:], cc, digit); ok && cc != "" {
		return intl + n, cc
	}
	return intl, cc
}

// digitsOf reports whether s starts with the digits of want, each a
// digit that digit reads with that value, and returns their length in
// bytes in s.
func digitsOf(s, want string, digit func(rune) (rune, int, bool)) (int, bool) {
	at := 0
	for i := 0; i < len(want); i++ {
		r, size := utf8.DecodeRuneInString(s[at:])
		if _, v, ok := digit(r); !ok || v != int(want[i]-'0') {
			return 0, false
		}
		at += size
	}
	return at, true
}

// digit returns a decimal digit, '0' to '9', each as likely, from the
// next bytes of the stream: a byte of 250 or more is skipped, so that
// no digit is drawn more often than another.
func (w *wordStream) digit() byte {
	for {
		if c := w.next(); c < 250 {
			return '0' + c%10
		}
	}
}
