package pseudo

import "slices"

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
