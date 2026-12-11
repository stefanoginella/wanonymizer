package wcloc

import (
	"strings"
	"unicode"
)

// Normalize returns the postcode trimmed, with every white space and -
// removed, in upper case.
func Normalize(postcode string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return r
	}, postcode))
}

// Format returns the formatted form of a postcode of the country (a
// code in upper case): the normalized postcode with the separators of
// R-009: a space before the last 2 (SE) or the last 3 (CA, GB), after the
// 3rd (IE) or the 4th (NL); a - before the last 3 (BR, PL), after the 3rd
// (JP), the 4th (PT), or the 5th (US, PR, MN); the prefix LV- (LV) or
// DK- (DK); the prefix CZ- or SK- and a space before the last 2 (CZ, SK).
// Each separator goes in only when a character follows it.
func Format(country, postcode string) string {
	return formats(country, Normalize(postcode))[0]
}

// formats returns the formatted forms of the normalized postcode n: the
// one of Format, and for a country whose format adds a country prefix,
// also the form without it (R-009 does not say whether WooCommerce adds
// the prefix to a postcode written without one, so both are read).
func formats(country, n string) []string {
	before := func(sep string, k int) string {
		if len(n) > k {
			return n[:len(n)-k] + sep + n[len(n)-k:]
		}
		return n
	}
	after := func(sep string, k int) string {
		if len(n) > k {
			return n[:k] + sep + n[k:]
		}
		return n
	}
	switch country {
	case "SE":
		return []string{before(" ", 2)}
	case "CA", "GB":
		return []string{before(" ", 3)}
	case "IE":
		return []string{after(" ", 3)}
	case "NL":
		return []string{after(" ", 4)}
	case "BR", "PL":
		return []string{before("-", 3)}
	case "JP":
		return []string{after("-", 3)}
	case "PT":
		return []string{after("-", 4)}
	case "US", "PR", "MN":
		return []string{after("-", 5)}
	case "LV", "DK":
		body := strings.TrimPrefix(n, country)
		return []string{country + "-" + body, n}
	case "CZ", "SK":
		n = strings.TrimPrefix(n, country)
		body := before(" ", 2)
		return []string{country + "-" + body, body}
	}
	return []string{n}
}

// postcode is an address's postcode in the forms that its locations are
// compared with.
type postcode struct {
	norm  string
	forms []string // formatted forms; the first is Format's
	zip   string   // the 5-digit ZIP of a US, PR, or MN ZIP+4, else ""
}

func newPostcode(country, p string) postcode {
	n := Normalize(p)
	pc := postcode{norm: n, forms: formats(country, n)}
	if (country == "US" || country == "PR" || country == "MN") && len(n) == 9 && Digits(n) {
		pc.zip = n[:5]
	}
	return pc
}

// storedPostcode returns a stored postcode location as it is compared:
// trimmed, in upper case, the ellipsis … as ...
func storedPostcode(code string) string {
	return strings.ReplaceAll(upper(code), "…", "...")
}

// match returns how the stored location code (as storedPostcode returns
// it) matches the postcode, if it does.
func (p postcode) match(code string) (PostcodeRule, bool) {
	if lo, hi, ok := strings.Cut(code, "..."); ok {
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		return PostcodeRule{Kind: Range, Code: code, Low: lo, High: hi}, p.inRange(lo, hi)
	}
	if code == p.norm {
		return PostcodeRule{Kind: Exact, Code: code, Keep: len(p.norm)}, true
	}
	for _, f := range p.forms {
		if code == f {
			return PostcodeRule{Kind: Exact, Code: code, Keep: len(p.norm)}, true
		}
	}
	if p.zip != "" && code == p.zip {
		return PostcodeRule{Kind: Exact, Code: code, Keep: len(p.zip)}, true
	}
	prefix, ok := strings.CutSuffix(code, "*")
	if !ok {
		return PostcodeRule{}, false
	}
	for _, f := range p.forms {
		if strings.HasPrefix(f, prefix) {
			added := len(Normalize(f)) - len(p.norm)
			return PostcodeRule{Kind: Wildcard, Code: code, Keep: max(0, len(Normalize(prefix))-added)}, true
		}
	}
	return PostcodeRule{}, false
}

// zipRangeEnd is the lowest high end of a range of digits against which
// WooCommerce 11.3.1 compares a ZIP+4 whole: below it, by its ZIP
// (wc-core-functions.php:1641-1650, F-41).
const zipRangeEnd = "100000"

// inRange reports whether the postcode is in the range lo...hi: a ZIP+4
// by its 5-digit ZIP only when both ends are digits and hi is below
// 100000, else whole.
func (p postcode) inRange(lo, hi string) bool {
	v := p.norm
	if Digits(lo) && Digits(hi) {
		if p.zip != "" && numCompare(hi, zipRangeEnd) < 0 {
			v = p.zip
		}
		if !Digits(v) {
			return v >= lo && v <= hi
		}
		return numCompare(v, lo) >= 0 && numCompare(v, hi) <= 0
	}
	c := numeric(v)
	pad := func(s string) string {
		if len(s) < len(c) {
			s += strings.Repeat("0", len(c)-len(s))
		}
		return s
	}
	return numCompare(c, pad(numeric(lo))) >= 0 && numCompare(c, pad(numeric(hi))) <= 0
}

// numeric returns the normalized s with each digit as 0 and itself, each
// letter A to Z as 01 to 26, and any other character as 00.
func numeric(s string) string {
	s = Normalize(s)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			b.WriteByte('0')
			b.WriteByte(c)
		case c >= 'A' && c <= 'Z':
			n := c - 'A' + 1
			b.WriteByte('0' + n/10)
			b.WriteByte('0' + n%10)
		default:
			b.WriteString("00")
		}
	}
	return b.String()
}

// numCompare compares two strings of digits as whole numbers.
func numCompare(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// Digits reports whether s is one or more ASCII digits.
func Digits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
