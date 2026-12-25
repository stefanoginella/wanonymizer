package sweep

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The names that hold a key or a setting (Q-020.AC-04): a license, and key
// directly inside a license or settings group. Under them only a value
// with the form of a key is a secret (Q-020 D-02, D-05).

// holdsKeyName reports whether the field at path has a name under which a
// value with the form of a key is a secret: one that ends in license or
// licence, or key directly inside a group whose name ends in settings or
// holds license or licence. A position in a list is no name and no group:
// the path of a JSON value does not even hold it. It runs for each swept
// value, so it splits no name into words.
func holdsKeyName(path []string) bool {
	name, rest := lastNamed(path)
	if endsWithLicense(name) {
		return true
	}
	if !isKeyWord(name) {
		return false
	}
	group, _ := lastNamed(rest)
	if hasSuffixFold(group, "settings") {
		return true
	}
	group = strings.ToLower(group)
	return strings.Contains(group, "license") || strings.Contains(group, "licence")
}

// endsWithLicense reports whether name, one that lastNamed gives, ends in
// license or licence.
func endsWithLicense(name string) bool {
	return hasSuffixFold(name, "license") || hasSuffixFold(name, "licence")
}

// isKeyWord reports whether name, one that lastNamed gives, is the word key
// alone.
func isKeyWord(name string) bool {
	return strings.EqualFold(strings.TrimLeftFunc(name, separates), "key")
}

// lastNamed returns the last name of path that is no integer key, without
// the index at its end, and the names before it.
func lastNamed(path []string) (name string, before []string) {
	for i := len(path) - 1; i >= 0; i-- {
		if n := path[i]; n == "" || digitCount(n) < len(strings.TrimPrefix(n, "-")) {
			return trimIndex(n), path[:i]
		}
	}
	return "", nil
}

// trimIndex returns name without the numbers at its end that are words of
// their own, as nameKind reads it: acme_license for acme_license_2, and
// license2 as it is.
func trimIndex(name string) string {
	for {
		name = strings.TrimRightFunc(name, separates)
		t := strings.TrimRight(name, "0123456789")
		if t == name || t != "" && !separates(rune(t[len(t)-1])) {
			return name
		}
		name = t
	}
}

// separates reports whether r is an ASCII character between two words of a
// name (see words).
func separates(r rune) bool {
	return r < utf8.RuneSelf && !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// hasSuffixFold reports whether s ends with suffix, in any case.
func hasSuffixFold(s, suffix string) bool {
	return len(s) >= len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix)
}

// reNoKey matches a value of one piece that is no key, whatever its
// length (Q-020 D-05).
var reNoKey = regexp.MustCompile(`^(?i:` + strings.Join([]string{
	// Words joined by _ or -, as in no_activations_left.
	`\pL+(?:[_-]+\pL+)+$`,
	// A number, also with separators, or with an exponent as PHP writes it.
	`[+-]?(?:\d+|\d{1,3}(?:[.,']\d{3})+)(?:[.,]\d+)?(?:E[+-]\d+)?$`,
	reDateTime,
	// A link, also a percent-encoded one, or one with no scheme.
	`[a-z][a-z0-9+.-]*(?::|%(?:25)*3A)(?:/|%(?:25)*2F){2}`,
	`//[^/]+\.[a-z]`,
	`www\.`,
	`(?-i:(?:[a-z0-9-]+\.)+[a-z]{2,63}(?::\d+)?)(?:/|%(?:25)*2F)`,
	// A path. A key in base64 can start with a slash too, but it holds
	// capitals.
	`(?-i:(?:/[a-z0-9_-]+)+/?)$`,
	// An email address: it goes on to its replacement.
	emailPattern + `$`,
}, "|") + `)`)

// reDateTime is the pattern of a date, a time, or both, maybe with a time
// zone, and reDay and reClock are its parts.
const (
	reDateTime = `(?:` + reDay + `(?:[T_,-]` + reClock + `)?|` + reClock + `|\d{8}T\d{6}(?:Z|[+-]\d{4})?)$`
	reDay      = `(?:\d{4}[-/.](?:\d{1,2}|` + reMonth + `)[-/.]\d{1,2}|(?:\d{1,2}[-/.](?:\d{1,2}|` + reMonth + `)|` + reMonth + `[-/.]\d{1,2})[-/.,]\d{4})`
	reMonth    = `(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`
	reClock    = `\d{1,2}:\d{2}(?::\d{2}(?:[.,]\d+)?)?(?:Z|[+-]\d{2}:?\d{2})?`
)

// keyForm reports whether v has the form of a key (Q-020 D-05): one piece
// of text of 16 characters or more, or of 8 or more with letters and
// digits, that is no words joined by _ or -, no number, no date or time,
// no link or path, and no email address. A flag is too short to have it.
// The spaces around v do not count, so that a key that was pasted with a
// line end is still one.
func keyForm(v string) bool {
	v = strings.ReplaceAll(strings.TrimSpace(v), `\/`, "/")
	if addr, _, ok := decodeAddress(v); ok {
		v = addr
	}
	if len(v) < 8 || strings.ContainsFunc(v, unicode.IsSpace) {
		return false
	}
	if n := utf8.RuneCountInString(v); n < 8 || n < 16 && (digitCount(v) == 0 || !strings.ContainsFunc(v, unicode.IsLetter)) {
		return false
	}
	return !reNoKey.MatchString(v)
}
