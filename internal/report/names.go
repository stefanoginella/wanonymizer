package report

import (
	"regexp"
	"strings"
)

// personal finds the parts of a name that can be a personal value. Each of
// them has a digit.
var personal = []struct {
	run *regexp.Regexp
	is  func(run string) bool
}{
	// a hash, such as that of an email, or a long number
	{regexp.MustCompile(`[0-9A-Fa-f]{6,}`), hasDigit},
	// a long number with dots, such as a phone number, or an IPv4 address
	{regexp.MustCompile(`[0-9](?:[0-9.]*[0-9])?`), func(run string) bool {
		return len(run)-strings.Count(run, ".") >= 6 || ipv4.MatchString(run)
	}},
	// an IPv6 address, or its first half, which stands for one household
	{regexp.MustCompile(`[0-9A-Fa-f:]{4,}`), func(run string) bool {
		groups := len(strings.FieldsFunc(run, func(c rune) bool { return c == ':' }))
		return hasDigit(run) && (groups >= 8 || groups >= 2 && strings.Contains(run, "::"))
	}},
}

var ipv4 = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)

// ShownKey returns the name of an option or key in the form that a report can
// hold. A plugin can make such a name from a personal value. Each part that
// can be one is a *, and so is a whole name with a character that is rare in
// names, such as the @ of an email.
func ShownKey(name string) string {
	if strings.ContainsFunc(name, isRare) {
		return "*"
	}
	if !hasDigit(name) {
		return name
	}
	hidden := make([]bool, len(name)) // Two parts can overlap.
	for _, p := range personal {
		for from := 0; ; {
			at := p.run.FindStringIndex(name[from:])
			if at == nil {
				break
			}
			start, end := from+at[0], from+at[1]
			if p.is(name[start:end]) {
				for i := start; i < end; i++ {
					hidden[i] = true
				}
			}
			from = end
		}
	}
	var shown strings.Builder
	for i := range len(name) {
		switch {
		case !hidden[i]:
			shown.WriteByte(name[i])
		case i == 0 || !hidden[i-1]:
			shown.WriteByte('*')
		}
	}
	return shown.String()
}

func isRare(c rune) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return false
	}
	return !strings.ContainsRune(`_-.:/\`, c)
}

func hasDigit(text string) bool { return strings.ContainsAny(text, "0123456789") }
