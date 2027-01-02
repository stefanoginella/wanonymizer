package report

import (
	"regexp"
	"strings"
)

// personal finds the parts of a name that can be a personal value. It is only
// for a name with a digit.
var personal = []struct {
	run *regexp.Regexp
	is  func(run string) bool
}{
	// a hash, such as that of an email, or a long number
	{regexp.MustCompile(`[0-9A-Fa-f]{6,}`), hasDigit},
	// a long number in parts, such as a phone number, or an IPv4 address
	{regexp.MustCompile(`[0-9](?:[-_.:0-9]*[0-9])?`), func(run string) bool {
		return (sixDigits.MatchString(run) || ipv4.MatchString(run)) && !dateOrTime.MatchString(run)
	}},
	// a hardware address, such as 00-00-5e-00-53-af; one without a letter is a
	// long number in parts
	{regexp.MustCompile(`[0-9A-Fa-f]{2}(?:[-_.:][0-9A-Fa-f]{2}){5,}`), func(run string) bool {
		return strings.ContainsAny(run, "ABCDEFabcdef")
	}},
	// an IPv6 address, or its first half, which stands for one household
	{regexp.MustCompile(`[0-9A-Fa-f:]{4,}`), func(run string) bool {
		groups := len(strings.FieldsFunc(run, func(c rune) bool { return c == ':' }))
		return hasDigit(run) && (groups >= 8 || groups >= 2 && strings.Contains(run, "::"))
	}},
}

var (
	sixDigits = regexp.MustCompile(`(?:[0-9][-_.:]*){6}`)
	ipv4      = regexp.MustCompile(`[0-9]{1,3}(?:[-_.:][0-9]{1,3}){3}`)
	// A date before the year 2000 can be a day of birth.
	dateOrTime = regexp.MustCompile(`^(?:20[0-9]{2}[-_](?:0[1-9]|1[0-2])[-_](?:0[1-9]|[12][0-9]|3[01])` +
		`(?:[-_:](?:[01][0-9]|2[0-3])[-_:][0-5][0-9](?:[-_:][0-5][0-9])?)?` +
		`|(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9])$`)
)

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
