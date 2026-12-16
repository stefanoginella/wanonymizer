package pseudo

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// Locale is the language of the realistic names of --locale (M-010).
type Locale string

// The locales of --locale (M-010).
const (
	LocaleEN Locale = "en" // SSA given names, Census 2010 surnames
	LocaleFR Locale = "fr" // INSEE given names and surnames
	LocaleES Locale = "es" // INE given names and surnames
)

// GivenNames returns a copy of the given-name list of l, in its
// generated order (names_<locale>.go), or nil for another locale.
func GivenNames(l Locale) []string {
	switch l {
	case LocaleEN:
		return slices.Clone(givenNamesEN[:])
	case LocaleFR:
		return slices.Clone(givenNamesFR[:])
	case LocaleES:
		return slices.Clone(givenNamesES[:])
	}
	return nil
}

// Surnames returns a copy of the surname list of l, in its generated
// order (names_<locale>.go), or nil for another locale.
func Surnames(l Locale) []string {
	switch l {
	case LocaleEN:
		return slices.Clone(surnamesEN[:])
	case LocaleFR:
		return slices.Clone(surnamesFR[:])
	case LocaleES:
		return slices.Clone(surnamesES[:])
	}
	return nil
}

// The name indexes are uint32 (I-001 D-18): a list over 2^32 names
// fails to compile.
const (
	_ = uint32(len(givenNamesEN))
	_ = uint32(len(surnamesEN))
	_ = uint32(len(givenNamesFR))
	_ = uint32(len(surnamesFR))
	_ = uint32(len(givenNamesES))
	_ = uint32(len(surnamesES))
)

// localeLists holds the lists of each locale, made once per process on
// the first generator of that locale.
var localeLists = map[Locale]func() *lists{
	LocaleEN: sync.OnceValue(func() *lists { return newLists(givenNamesEN[:], surnamesEN[:], false) }),
	LocaleFR: sync.OnceValue(func() *lists { return newLists(givenNamesFR[:], surnamesFR[:], false) }),
	LocaleES: sync.OnceValue(func() *lists { return newLists(givenNamesES[:], surnamesES[:], true) }),
}

// lists are the name lists of one locale, as a generator draws from
// them: the names in UTF-8 and their login forms, and the bounds of a
// draw. They are read-only once made.
type lists struct {
	given, surnames      []string // UTF-8, with accents, hyphens, apostrophes, and spaces
	givenLogin, surLogin []string // the login form of each name, by the same index
	two                  bool     // es: a last name of two surnames (M-010 D-09)

	// displayFold is the longest fold of a display name, as foldNameAs
	// gives it under any reading; drawFold also counts the login form
	// of a nickname, given.last.tag. perChar is the longest fold of one
	// character of the lists, so that a draw cut to n characters folds
	// to at most perChar*n.
	displayFold, drawFold, perChar int
}

// newLists returns the lists of a locale's given names and surnames.
func newLists(given, surnames []string, two bool) *lists {
	l := &lists{given: given, surnames: surnames, two: two, perChar: 1}
	l.givenLogin = make([]string, len(given))
	l.surLogin = make([]string, len(surnames))
	givenFold, givenLogin := 0, 0
	for i, n := range given {
		l.givenLogin[i] = loginForm(n)
		givenFold = max(givenFold, l.foldLen(n))
		givenLogin = max(givenLogin, len(l.givenLogin[i]))
	}
	surFold, surLogin := 0, 0
	for i, n := range surnames {
		l.surLogin[i] = loginForm(n)
		surFold = max(surFold, l.foldLen(n))
		surLogin = max(surLogin, len(l.surLogin[i]))
	}
	l.displayFold = givenFold + len(" ") + surFold
	login := givenLogin + len(".") + surLogin
	if two {
		l.displayFold += len(" ") + surFold
		login += len("-") + surLogin
	}
	l.drawFold = max(l.displayFold, login+len(".")+minTag)
	return l
}

// foldLen returns the longest fold of name under the readings of
// letterReadings, and keeps perChar at the longest fold of each of its
// characters. The ASCII reading only shortens the unicode one.
func (l *lists) foldLen(name string) int {
	n := 0
	for k := range letterReadings {
		n = max(n, len(foldNameAs(name, k)))
	}
	for _, r := range name {
		for k := range letterReadings {
			l.perChar = max(l.perChar, len(foldNameAs(string(r), k)))
		}
	}
	return n
}

// foldBound returns the longest fold of a draw of at most longest that
// is cut to limit characters; zero is no limit.
func (l *lists) foldBound(longest, limit int) int {
	if limit > 0 {
		return min(longest, l.perChar*limit)
	}
	return longest
}

// realName is a realistic name: indexes into its locale's given names
// and surnames. last2 is the second surname of es (M-010 D-09), 0
// elsewhere.
type realName struct {
	first, last, last2 uint32
}

// nameOf returns the realistic name of a sum: the given name from
// s[0:8], the surname from s[8:16], as before M-010, so that a change of
// list changes only names, and for es the second surname from s[16:24].
func (l *lists) nameOf(s [sha256.Size]byte) realName {
	n := realName{
		first: uint32(binary.BigEndian.Uint64(s[0:8]) % uint64(len(l.given))),     //nolint:gosec // G115: below len(l.given), a uint32
		last:  uint32(binary.BigEndian.Uint64(s[8:16]) % uint64(len(l.surnames))), //nolint:gosec // G115: below len(l.surnames), a uint32
	}
	if l.two {
		n.last2 = uint32(binary.BigEndian.Uint64(s[16:24]) % uint64(len(l.surnames))) //nolint:gosec // G115: below len(l.surnames), a uint32
	}
	return n
}

// givenName returns the given name of n.
func (l *lists) givenName(n realName) string {
	return l.given[n.first]
}

// lastName returns the last name of n: its surname, or for es its two
// surnames with a space between them (M-010 D-09).
func (l *lists) lastName(n realName) string {
	if l.two {
		return l.surnames[n.last] + " " + l.surnames[n.last2]
	}
	return l.surnames[n.last]
}

// displayName returns the display name of n, Given Last, in UTF-8.
func (l *lists) displayName(n realName) string {
	return l.givenName(n) + " " + l.lastName(n)
}

// loginName returns the login form of n, given.last, in lower-case
// ASCII; es joins its two surnames with "-" (maria.garcia-lopez).
func (l *lists) loginName(n realName) string {
	if l.two {
		return l.givenLogin[n.first] + "." + l.surLogin[n.last] + "-" + l.surLogin[n.last2]
	}
	return l.givenLogin[n.first] + "." + l.surLogin[n.last]
}

// loginForm returns the login form of a name (M-010 D-06): each letter
// in lower-case ASCII, a letter with a mark or in a variant form as its
// fold (é e, ñ n, œ oe), a space or a hyphen as "-", and an apostrophe
// or any other character dropped (Jean-Pierre jean-pierre, Le Gall
// le-gall, D'Angelo dangelo).
func loginForm(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case 'a' <= r && r <= 'z':
			b.WriteRune(r)
		case 'A' <= r && r <= 'Z':
			b.WriteRune(r - 'A' + 'a')
		case r == ' ' || r == '-':
			b.WriteByte('-')
		case r >= utf8.RuneSelf:
			if f, ok := foldRune(r); ok {
				for i := 0; i < len(f); i++ {
					if 'a' <= f[i] && f[i] <= 'z' {
						b.WriteByte(f[i])
					}
				}
			}
		}
	}
	return b.String()
}

// cutChars returns v cut to limit characters, never inside one, without
// spaces at the end of a cut; zero is no limit.
func cutChars(v string, limit int) string {
	if limit <= 0 {
		return v
	}
	n := 0
	for i := range v {
		if n == limit {
			return strings.TrimRight(v[:i], " ")
		}
		n++
	}
	return v
}
