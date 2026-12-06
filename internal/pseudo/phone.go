package pseudo

import (
	"strconv"
	"strings"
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
	return g.PhoneAgain(orig, country, 0)
}

// PhoneAgain returns the n-th other draw of Phone's replacement of orig
// (M-004 D-29), for a number whose first draw another original holds in
// a UNIQUE column: of the same shape, with digits from the HMAC of the
// kind with againSuffix, and n after the digits. n 0 is Phone's draw.
func (g *Generator) PhoneAgain(orig string, country, n int) string {
	keep, cc := phonePrefix(orig, country)
	b := []byte(orig)
	var digits strings.Builder
	for _, c := range b[keep:] {
		if isDigit(c) {
			digits.WriteByte(c)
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
	for {
		for i := keep; i < len(b); i++ {
			if isDigit(b[i]) {
				b[i] = w.digit()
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
// 0018, which then stay too.
func phonePrefix(orig string, country int) (int, string) {
	cc := ""
	if country > 0 {
		cc = strconv.Itoa(country)
	}
	lead := len(orig) - len(strings.TrimLeft(orig, "([ "))
	intl := 0
	switch rest := orig[lead:]; {
	case strings.HasPrefix(rest, "+"):
		intl = lead + 1
	case strings.HasPrefix(rest, "00"):
		intl = lead + 2
	}
	if intl == 0 {
		return 0, cc
	}
	if cc != "" && strings.HasPrefix(orig[intl:], cc) {
		return intl + len(cc), cc
	}
	return intl, cc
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

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}
