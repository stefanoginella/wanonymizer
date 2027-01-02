package report

import (
	"regexp"
	"strings"
)

// A number or an address in a name has parts of hex digits with signs between
// them. All these patterns read a name in small letters, in which a hyphen
// stands for most signs.
const (
	// A part without a digit, such as the cafe of an IPv6 address, must be a
	// whole word. If not, the last letter of acme would be one too.
	part = `(?:[0-9a-f]*[0-9][0-9a-f]*|\b[a-f]+\b)`

	hour  = `(?:[01][0-9]|2[0-3])`
	sixty = `[0-5][0-9]` // a minute or a second
	day   = `(?:0[1-9]|[12][0-9]|3[01])(?:[-:]` + hour + `[-:]` + sixty + `(?:[-:]` + sixty + `)?)?`
	date  = `20[0-9]{2}-(?:0[1-9]|1[0-2])(?:-` + day + `)?` // an earlier one can be a day of birth
)

var (
	oneSign = strings.NewReplacer("_", "-", "/", "-", `\`, "-")
	parts   = regexp.MustCompile(`(?:::)?` + part + `(?:[-.:]+` + part + `)*(?:::)?`)

	// personal is only for parts of which one has a digit.
	personal = regexp.MustCompile(
		`(?:[0-9][-.:a-f]*){6}` + // a long number, such as a phone number
			`|(?:[0-9]+[-.:]+){3}[0-9]` + // an IPv4 address
			`|[0-9a-f]{6}` + // a hash, such as that of an email
			`|(?:[0-9a-f][-.:]*){11}` + // a hardware address, or an IPv6 address in full
			`|[0-9a-f][-.:]{2,}[0-9a-f]|[-.:][0-9a-f]+::$`) // an IPv6 address in short form, or its first half

	// One word can stand on each side, such as feed. With more of them, the
	// parts can be a hardware address.
	dateOrTime = regexp.MustCompile(`^[a-f]*[-.:]?(?:` + date + `|` + hour + `:` + sixty + `:` + sixty + `)[-.:]?[a-f]*$`)
)

// ShownKey returns the name of an option or key in the form that a report can
// hold. A plugin can make such a name from a personal value. Each part that
// can be one is a *, and so is a whole name with a character that is rare in
// names, such as the @ of an email.
func ShownKey(name string) string {
	if strings.ContainsFunc(name, isRare) {
		return "*"
	}
	form := oneSign.Replace(strings.ToLower(name))
	var shown strings.Builder
	from := 0
	for _, at := range parts.FindAllStringIndex(form, -1) {
		found := form[at[0]:at[1]]
		if strings.ContainsAny(found, "0123456789") && personal.MatchString(found) && !dateOrTime.MatchString(found) {
			shown.WriteString(name[from:at[0]] + "*")
			from = at[1]
		}
	}
	return shown.String() + name[from:]
}

func isRare(c rune) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return false
	}
	return !strings.ContainsRune(`_-.:/\`, c)
}
