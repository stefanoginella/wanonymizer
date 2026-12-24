package forms

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// cf7FormKey is the postmeta key of a contact form's form tags.
const cf7FormKey = "_form"

// cf7Autocomplete is the tag option whose value is a field's input.
const cf7Autocomplete = "autocomplete:"

// cf7NoField are the tag types whose name is another tag's: a count tag
// counts the characters of the field it names, and a captchac tag shows
// the image of the captchar tag of its name.
var cf7NoField = map[string]bool{"count": true, "captchac": true}

// cf7ChoiceTypes are the tag types whose quoted values are the choices
// of the field (R-014).
var cf7ChoiceTypes = map[string]bool{"checkbox": true, "radio": true, "select": true}

// readCF7 reads the form tags of a contact form's _form text, as
// Contact Form 7's tag scanner does: [type name options "values"], the
// type of letters, digits, :, ., _, and - with an optional *; a tag in
// double brackets is text. A tag with a name gives the field
// sanitize_key(name), of the type without its *, with the value of its
// autocomplete: option as its input; a checkbox, radio, or select tag
// with its choices (cf7Choices).
func readCF7(text string) []Field {
	var out []Field
	for len(text) > 0 {
		open := strings.IndexByte(text, '[')
		if open < 0 {
			break
		}
		text = text[open+1:]
		if strings.HasPrefix(text, "[") {
			end := strings.Index(text, "]]")
			if end < 0 {
				break
			}
			text = text[end+2:]
			continue
		}
		end := strings.IndexByte(text, ']')
		if end < 0 {
			break
		}
		if f, ok := cf7Tag(text[:end]); ok {
			out = append(out, f)
		}
		text = text[end+1:]
	}
	return out
}

// cf7Tag reads the body of one form tag: its type, then its options
// (the name first) up to its quoted values. Contact Form 7 gives a tag
// whose options hold another character no name (parse_atts).
func cf7Tag(body string) (Field, bool) {
	typ, rest := body, ""
	if i := strings.IndexAny(body, " \t\r\n"); i >= 0 {
		typ, rest = body[:i], body[i+1:]
	}
	base := strings.TrimSuffix(typ, "*")
	if !cf7IsName(base) || cf7NoField[base] {
		return Field{}, false
	}
	values := ""
	if q := strings.IndexAny(rest, `"'`); q >= 0 {
		rest, values = rest[:q], rest[q:]
	}
	for i := 0; i < len(rest); i++ {
		if !cf7OptionByte(rest[i]) {
			return Field{}, false
		}
	}
	opts := strings.Fields(rest)
	if len(opts) == 0 || !cf7IsName(opts[0]) {
		return Field{}, false
	}
	f := Field{Key: sanitizeKey(opts[0]), Type: base}
	for _, o := range opts[1:] {
		if v, ok := strings.CutPrefix(o, cf7Autocomplete); ok {
			f.Input = v
			break
		}
	}
	if cf7ChoiceTypes[packs.LowerASCII(base)] {
		f.Choices = cf7Choices(values)
	}
	return f, true
}

// cf7Spaces are the no-break and zero-width spaces that Contact Form 7
// turns into one space when it reads a tag (parse_atts).
var cf7Spaces = regexp.MustCompile("[\u00a0\u200b]+")

// cf7Space returns v, a value of a tag in the bytes of the dump, with
// each run of cf7Spaces as one space. In a text that is not UTF-8, such
// as latin1, the byte 0xA0 is a no-break space; in UTF-8 it is also a
// part of other characters, such as à.
func cf7Space(v string) string {
	if utf8.ValidString(v) {
		return cf7Spaces.ReplaceAllString(v, " ")
	}
	const noBreak = 0xA0
	var b strings.Builder
	for i := range len(v) {
		switch {
		case v[i] != noBreak:
			b.WriteByte(v[i])
		case i == 0 || v[i-1] != noBreak:
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// cf7Unslash returns s without its backslashes, as PHP's stripslashes()
// writes it: each one goes, the character after it stays, and \0 is a NUL
// byte. WordPress runs it on a meta value that it saves, so Flamingo
// stores the choice A\B as AB, while _form, which Contact Form 7 slashes
// before, keeps A\B (R-015).
func cf7Unslash(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			if i++; i == len(s) {
				break
			}
			if c = s[i]; c == '0' {
				c = 0
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// cf7Choices returns what Flamingo stores for each choice of a tag, from
// the quoted values of the tag: the part of a value after its first |, or
// the whole value (pipe.php), the spaces at its ends trimmed, its HTML
// entities as the tag writes them; and, of one with a backslash, also the
// form that WordPress saves (cf7Unslash). A value ends at the next quote of its
// kind, so it can hold quotes of the other kind. The list is never nil: a
// tag with no quoted value, such as one whose data: list a plugin fills
// at page load, has no choice in the dump, so each of its values is none.
func cf7Choices(values string) []string {
	out := []string{}
	for {
		i := strings.IndexAny(values, `"'`)
		if i < 0 {
			return out
		}
		v, rest, ok := strings.Cut(values[i+1:], values[i:i+1])
		if !ok {
			return out
		}
		values = rest
		if _, after, pipe := strings.Cut(v, "|"); pipe {
			v = after
		}
		if v = strings.TrimSpace(cf7Space(v)); v != "" {
			out = append(out, v)
		}
		if strings.Contains(v, `\`) {
			if v = gfTrim(cf7Unslash(v)); v != "" {
				out = append(out, v)
			}
		}
	}
}

// cf7List reports whether v is a list of strings as PHP's serialize()
// writes it, a:2:{i:0;s:1:"a";i:1;s:1:"b";}, each s: the bytes of its
// string in v.
func cf7List(v string) bool {
	// number cuts a number and the text after it from the start of v.
	number := func(after string) (int, bool) {
		n, rest, ok := strings.Cut(v, after)
		if !ok || !isDigits(n) {
			return 0, false
		}
		i, err := strconv.Atoi(n)
		v = rest
		return i, err == nil
	}
	skip := func(prefix string) bool {
		var ok bool
		v, ok = strings.CutPrefix(v, prefix)
		return ok
	}
	if !skip("a:") {
		return false
	}
	n, ok := number(":{")
	if !ok {
		return false
	}
	for ; n > 0; n-- {
		if !skip("i:") {
			return false
		}
		if _, ok := number(";s:"); !ok {
			return false
		}
		size, ok := number(`:"`)
		if !ok || size > len(v) {
			return false
		}
		v = v[size:]
		if !skip(`";`) {
			return false
		}
	}
	return v == "}"
}

// cf7IsName reports whether s is a tag type or name: a letter, then
// letters, digits, :, ., _, and - (wpcf7_is_name).
func cf7IsName(s string) bool {
	if s == "" || !isLetter(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !isLetter(c) && !isDigit(c) && strings.IndexByte(":._-", c) < 0 {
			return false
		}
	}
	return true
}

// cf7OptionByte reports whether c may stand in a tag's options, as
// Contact Form 7's parse_atts reads them.
func cf7OptionByte(c byte) bool {
	return isLetter(c) || isDigit(c) || strings.IndexByte("-+*=:.!?#$&@_/|%\r\n\t ", c) >= 0
}

// isLetter reports whether c is an ASCII letter.
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// sanitizeKey is WordPress's sanitize_key: ASCII lower case, and only
// letters, digits, _, and - kept.
func sanitizeKey(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// cf7FieldsKey is the meta key of a Flamingo message's list of posted
// fields, which Flamingo before 2.x kept with each field's value
// (R-011), a serialized array by field name.
const cf7FieldsKey = "_fields"

// locateCF7 reads a Flamingo inbound message's meta key _field_<name>,
// its name starting with a letter, as the tag of that name (the
// sanitize_key form, in ASCII lower case); and a value of its _fields
// key, at the posted name of its field (and each string inside it), as
// the tag of that name.
func locateCF7(w Where) (ref, bool) {
	if packs.LowerASCII(w.Key) == cf7FieldsKey {
		if len(w.Path) == 0 {
			// The value whole: an entry value, read by its names; as a
			// whole it is of the type _fields, which no tag has, so a
			// value that is no serialized array has no known type.
			return ref{typ: cf7FieldsKey}, true
		}
		// A value by its posted name, a string deeper in it (a
		// checkbox's list) the same field's.
		name := sanitizeKey(w.Path[0])
		if name == "" || !isLetter(name[0]) {
			return ref{}, false
		}
		return ref{field: name}, true
	}
	name, ok := cutField(w.Key)
	if !ok || !isLetter(name[0]) {
		return ref{}, false
	}
	return ref{field: packs.LowerASCII(name)}, true
}
