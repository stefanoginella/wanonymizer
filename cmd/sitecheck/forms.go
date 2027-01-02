package main

import (
	"fmt"
	"html"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// forms returns the ways to write one character in a dump: as it is, and
// with up to three escapes around each other, such as HTML inside JSON
// inside a URL. It covers both letter cases. A backslash stands for one or
// more.
func forms(c rune) []string {
	var all []string
	for _, variant := range letterCases(c) {
		all = append(all, escapes(variant)...)
	}
	last := all
	for range 2 {
		var outer []string
		for _, form := range last {
			for _, layer := range layers {
				if written := layer.Replace(form); written != form {
					outer = append(outer, written)
				}
			}
		}
		all = append(all, outer...)
		last = outer
	}
	return all
}

// zeros stands for any number of zeros, also none, at the start of a number
// in HTML. This byte is in no UTF-8 text.
const zeros = "\xff"

// layers escape the special characters of an escape once more: two ways of
// JSON, three of HTML, and one of URLs.
var layers = []*strings.Replacer{
	strings.NewReplacer(`\`, `\\`),
	strings.NewReplacer(`\`, `\u005c`, `&`, `\u0026`),
	strings.NewReplacer(`&`, `&amp;`),
	strings.NewReplacer(`&`, `&#`+zeros+`38;`, `\`, `&#`+zeros+`92;`),
	strings.NewReplacer(`&`, `&#x`+zeros+`26;`, `\`, `&#x`+zeros+`5c;`),
	strings.NewReplacer(`&`, `%26`, `\`, `%5c`, `%`, `%25`, `#`, `%23`, `;`, `%3b`, `+`, `%2b`),
}

// escapes returns a character as it is and with one escape.
func escapes(c rune) []string {
	text := string(c)
	all := []string{
		text,
		unicodeEscape(c),
		fmt.Sprintf("&#"+zeros+"%d;", c),
		fmt.Sprintf("&#x"+zeros+"%x;", c),
		percentEscape(text),
	}
	for _, name := range entityNames[c] {
		all = append(all, "&"+name+";")
	}
	if short, ok := shortEscapes[c]; ok {
		all = append(all, short)
	}
	return all
}

// shortEscapes are the escapes that are not made from the character. The
// quotes and other characters with only a backslash before them are not
// here: see graph.char.
var shortEscapes = map[rune]string{
	'\n': `\n`, '\r': `\r`, '\t': `\t`, '\b': `\b`, '\f': `\f`, 0: `\0`, 26: `\z`,
	' ': "+",
}

// unicodeEscape writes a character as JSON does: \u00eb, and with two
// numbers when one is too short.
func unicodeEscape(c rune) string {
	if c < 1<<16 {
		return fmt.Sprintf(`\u%04x`, c)
	}
	high, low := utf16.EncodeRune(c)
	return fmt.Sprintf(`\u%04x\u%04x`, high, low)
}

func percentEscape(text string) string {
	var all strings.Builder
	for _, b := range []byte(text) {
		fmt.Fprintf(&all, "%%%02x", b)
	}
	return all.String()
}

// letterCases returns a character in all its letter cases, sorted. Most
// characters have only one.
func letterCases(c rune) []rune {
	all := []rune{c}
	for next := unicode.SimpleFold(c); next != c; next = unicode.SimpleFold(next) {
		all = append(all, next)
	}
	slices.Sort(all)
	return all
}

// latin1 returns the characters that a server makes of a character, when it
// reads its UTF-8 bytes as latin1. MySQL means Windows-1252 by latin1, and
// keeps the five bytes that Windows-1252 does not define.
func latin1(c rune) []rune {
	var all []rune
	for _, b := range []byte(string(c)) {
		if b >= 0x80 && b < 0xa0 {
			all = append(all, windows1252[b-0x80])
		} else {
			all = append(all, rune(b))
		}
	}
	return all
}

// windows1252 holds the characters of the bytes 80 to 9f.
var windows1252 = []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f" +
	"\u0090‘’“”•–—˜™š›œ\u009džŸ")

// entityNames holds the names of characters in HTML. The numbers come from
// the standard library. One letter case is enough, because the search
// ignores it.
var entityNames = func() map[rune][]string {
	names := map[rune][]string{}
	for name := range strings.FieldsSeq(`
		Tab NewLine excl quot num dollar percnt amp apos lpar rpar ast plus
		comma period sol colon semi lt equals gt quest commat lsqb lbrack
		bsol rsqb rbrack Hat lowbar grave lcub lbrace verbar vert rcub rbrace

		nbsp iexcl cent pound curren yen brvbar sect uml copy ordf laquo not
		shy reg macr deg plusmn sup2 sup3 acute micro para middot cedil sup1
		ordm raquo frac14 frac12 frac34 iquest times divide

		agrave aacute acirc atilde auml aring aelig ccedil egrave eacute
		ecirc euml igrave iacute icirc iuml eth ntilde ograve oacute ocirc
		otilde ouml oslash ugrave uacute ucirc uuml yacute thorn yuml szlig

		amacr abreve aogon cacute ccirc cdot ccaron dcaron dstrok emacr edot
		eogon ecaron gcirc gbreve gdot Gcedil hcirc hstrok itilde imacr
		iogon Idot imath inodot ijlig jcirc kcedil kgreen lacute lcedil
		lcaron lmidot lstrok nacute ncedil ncaron napos eng omacr odblac
		oelig racute rcedil rcaron sacute scirc scedil scaron tcedil tcaron
		tstrok utilde umacr ubreve uring udblac uogon wcirc ycirc zacute
		zdot zcaron

		alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu
		xi omicron pi rho sigmaf sigma tau upsilon phi chi psi omega

		euro sbquo fnof bdquo hellip dagger Dagger circ permil lsaquo lsquo
		rsquo ldquo rdquo bull ndash mdash tilde trade rsaquo`) {
		text := html.UnescapeString("&" + name + ";")
		c, size := utf8.DecodeRuneInString(text)
		if size != len(text) {
			panic("HTML has no character with the name " + name)
		}
		names[c] = append(names[c], name)
	}
	return names
}()
