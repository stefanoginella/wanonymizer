package wcloc

import (
	"regexp"
	"sync"
)

// compiled are the patterns of patterns.go, compiled on first use.
var compiled = sync.OnceValue(func() map[string]*regexp.Regexp {
	out := make(map[string]*regexp.Regexp, len(patterns))
	for cc, p := range patterns {
		out[cc] = regexp.MustCompile(p)
	}
	return out
})

// HasPattern reports whether the country (a code, in any case) has a
// postcode pattern of postcode-validator (M-005 D-10).
func HasPattern(country string) bool {
	_, ok := patterns[upper(country)]
	return ok
}

// ValidPostcode reports whether the postcode, as written, passes the
// pattern of its country (a code, in any case) of postcode-validator
// (M-005 D-10): a whole-string match. A country without a pattern takes
// any postcode.
func ValidPostcode(country, postcode string) bool {
	re, ok := compiled()[upper(country)]
	return !ok || re.MatchString(postcode)
}
