package main

import (
	"encoding/json/v2"
	"html"
	"net/url"
	"regexp"
)

// wholeWord returns the pattern of a common word: in any letter case, and
// with no letter or digit beside it.
func wholeWord(word string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL\pM\pN])` + regexp.QuoteMeta(word) + `($|[^\pL\pM\pN])`)
}

// holdsWord tells if a cell holds a common word, as it is or with up to
// three escapes around each other. The search in the dump makes the escapes
// from the value. Here the cell is decoded, because only then it is clear
// what is beside the word.
func holdsWord(cell string, word *regexp.Regexp) bool {
	for range 3 {
		if word.MatchString(cell) {
			return true
		}
		cell = unescape(cell)
	}
	return word.MatchString(cell)
}

// escape is an escape of JSON, PHP, or SQL, or one of a URL. JSON writes
// some characters with two numbers.
var escape = regexp.MustCompile(`(\\u[0-9a-fA-F]{4})+|\\.|(%[0-9a-fA-F]{2})+`)

// unescape takes one escape away from each character.
func unescape(text string) string {
	text = escape.ReplaceAllStringFunc(text, func(form string) string {
		if form[0] == '%' {
			plain, _ := url.PathUnescape(form) // it has only complete escapes
			return plain
		}
		var plain string
		if json.Unmarshal([]byte(`"`+form+`"`), &plain) != nil {
			return form[1:] // one that JSON does not know, such as \'
		}
		return plain
	})
	return html.UnescapeString(text)
}
