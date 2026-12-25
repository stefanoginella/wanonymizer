package sweep

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The secrets in a link (Q-020.AC-05): the value of a parameter with a
// secret name, the value of key beside an email parameter, and the path
// after package_download/ are cut out, as a token is.
//
// A link can sit percent-encoded in a parameter of another link, and a
// link inside that one is encoded once more. So each character is read
// with its level, the number of times that it is encoded: = is level 0,
// %3D level 1, and %253D level 2. The parts of a link are at the level of
// its separators, and what is encoded more often is a part of a value.

// maxLinkLevel is the highest level that is read. It bounds the work on a
// value whose links are nested without end.
const maxLinkLevel = 16

// linkPart is what a parameter of a link holds, by its name.
type linkPart uint8

const (
	partOther linkPart = iota
	partSecret
	partEmail
	partKey // a secret beside an email parameter
)

// linkGroup is what was read of the link at one level.
type linkGroup struct {
	email bool
	keys  []span // the values of its key parameters
	read  int    // the end of the last of them
}

// linkReader reads the links of v.
type linkReader struct {
	v      string
	out    []span
	parts  map[string]linkPart // the names of v that were read
	groups [maxLinkLevel + 1]linkGroup
	top    int // the highest level with a group, -1 for none
}

// linkSpans returns the secrets in the links of v, in no order. Every
// parameter comes after a ? or a #, so a value without them costs a few
// searches for one byte.
func linkSpans(v string) []span {
	r := linkReader{v: v, top: -1}
	r.downloads()
	marks := [...]byte{'?', '#', '%'}
	next := [...]int{-1, -1, -1} // the next place of each mark
	read := 0                    // where the text begins that no search for a path has read
	for at := 0; ; {
		first := len(v)
		for k, m := range marks {
			if next[k] < at {
				next[k] = len(v)
				if i := strings.IndexByte(v[at:], m); i >= 0 {
					next[k] = at + i
				}
			}
			first = min(first, next[k])
		}
		if first == len(v) {
			return r.out
		}
		at = first + 1
		c, _, _ := percentChar(v, first)
		if c != '?' && (c != '#' || first > 0 && v[first-1] == '&') {
			continue // no separator, or the # of an entity, as in &#8217;
		}
		if endsPath(v, read, first) {
			at = r.query(first)
		}
		read = at
	}
}

// endsPath reports whether the ? or # at v[i] comes after the path of a
// link, so that code such as a?b.token=c:d is none: the text before it, up
// to the last space or quote, holds a slash or ends in .php, or there is
// none. Nothing before v[from] is read.
func endsPath(v string, from, i int) bool {
	if hasSuffixFold(v[:i], ".php") {
		return true
	}
	for j := i - 1; j >= from; j-- {
		switch c := v[j]; {
		case c == '/', (c == 'F' || c == 'f') && j > 1 && v[j-1] == '2' && (v[j-2] == '%' || v[j-2] == '5'):
			return true
		case c < utf8.RuneSelf && c != '\\' && endsLink(rune(c)):
			return j == i-1
		}
	}
	return i == 0
}

// downloads cuts out the part of each path after package_download/.
func (r *linkReader) downloads() {
	const dir = "package_download"
	for at := 0; ; {
		i := strings.Index(r.v[at:], dir)
		if i < 0 {
			return
		}
		start := at + i
		at = start + len(dir)
		c, level, n := linkChar(r.v, at)
		if _, ok := cutSlash(r.v[:start], level); c != '/' || !ok {
			continue
		}
		from := at + n
		var end int
		end, at = r.value(from, level, true)
		if s, ok := r.secret(from, end); ok {
			r.out = append(r.out, s)
		}
	}
}

// query reads the parameters of the link whose ? or # is at i, and of the
// links inside it, up to the end of the link, which it returns.
func (r *linkReader) query(i int) int {
	embed, embedLevel := -1, 0 // the place after the # of an embedded post
	for i < len(r.v) {
		c, level, n := linkChar(r.v, i)
		at := i
		i += n
		switch {
		case c == '&':
			var end bool
			if i, end = afterAmp(r.v, i, level); !end {
				break
			}
			fallthrough
		case endsLink(c):
			r.close(level)
			if level == 0 {
				return i
			}
			continue
		case c == '+':
			r.close(level + 1) // a space in what is encoded more often
			continue
		case c == '#':
			if endsWithEmbed(r.v[:at], level) {
				embed, embedLevel = i, level
			}
		case c == '?':
		default:
			if startsNextLink(r.v, c, i) {
				r.close(level)
			}
			continue
		}
		r.close(level + 1)
		name, from, ok := paramName(r.v, i, level)
		if !ok {
			i = from
			continue
		}
		i = r.param(name, from, level, c == '?' && at == embed && level == embedLevel)
	}
	r.close(0)
	return i
}

// param reads the value at v[from] of the parameter name of a link at
// level, and returns where to read on. embedded: the name is where
// WordPress writes the secret of an embedded post.
func (r *linkReader) param(name string, from, level int, embedded bool) int {
	part, ok := r.parts[name]
	if !ok {
		if r.parts == nil {
			r.parts = map[string]linkPart{}
		}
		part = linkPartOf(name)
		r.parts[name] = part
	}
	if part == partOther {
		return from
	}
	r.top = max(r.top, level)
	g := &r.groups[level]
	if part == partEmail {
		g.email = true
		return from
	}
	if part == partKey && from < g.read {
		return from // a ?key= inside the value of key: read once
	}
	end, next := r.value(from, level, false)
	s, ok := r.secret(from, end)
	kept := embedded && name == "secret" && isEmbedSecret(r.v[from:end])
	switch {
	case part == partKey:
		g.read = next
		if ok {
			g.keys = append(g.keys, s)
		}
		return from // a key that stays can hold a link
	case ok && !kept:
		r.out = append(r.out, s)
	}
	return next
}

// secret returns the span of v[from:end], and false when it is empty or a
// flag (Q-020 D-01).
func (r *linkReader) secret(from, end int) (span, bool) {
	return span{start: from, end: end, kind: kindToken}, from < end && !flags[r.v[from:end]]
}

// close ends the links at level and above: the values of key of each that
// holds an email parameter are cut out.
func (r *linkReader) close(level int) {
	for ; r.top >= level; r.top-- {
		g := &r.groups[r.top]
		if g.email {
			r.out = append(r.out, g.keys...)
		}
		g.email, g.keys = false, g.keys[:0]
	}
}

// value returns the end of the value, or with path of the path, that starts
// at v[from] in a link at level, and where to read on. It ends at the next
// separator, or with its link, and then without the punctuation of the
// text around the link.
func (r *linkReader) value(from, level int, path bool) (end, next int) {
	i := from
	for i < len(r.v) {
		c, l, n := linkChar(r.v, i)
		switch {
		case l > level:
		case c == '&':
			if _, end := afterAmp(r.v, i+n, l); !end {
				return i, i
			}
			return trimText(r.v, from, i), i
		case c == '#' || path && c == '?':
			return i, i
		case endsLink(c), c == '+' && l < level, startsNextLink(r.v, c, i+n):
			return trimText(r.v, from, i), i
		}
		i += n
	}
	return trimText(r.v, from, i), i
}

// linkPartOf returns what the parameter name holds, by the rules for the
// name of a field: data[token] is the field token inside data. A license
// name covers every value here, as a link holds no license status.
func linkPartOf(name string) linkPart {
	path := strings.FieldsFunc(name, func(r rune) bool { return r == '[' || r == ']' })
	kind, hinted := hintOfPath(path)
	last, _ := lastNamed(path)
	switch {
	case hinted && (kind == hintSecret || kind == hintEndSecret), endsWithLicense(last):
		return partSecret
	case isKeyWord(last):
		return partKey
	case hinted && kind == hintEmail:
		return partEmail
	}
	return partOther
}

// paramName returns the name of the parameter that starts at v[i] in a link
// at level, decoded, and the place of its value. ok is false when no name
// with a = is there, and at is then where to read on.
func paramName(v string, i, level int) (name string, at int, ok bool) {
	start := i
	var decoded []byte // nil while the name is as v holds it
	for i < len(v) {
		c, l, n := linkChar(v, i)
		if c == '=' && l <= level {
			if decoded == nil {
				return v[start:i], i + n, true
			}
			return string(decoded), i + n, true
		}
		if l > level+1 || !isAlnum(c) && !strings.ContainsRune("_-.[]", c) {
			break
		}
		if n > 1 && decoded == nil {
			decoded = append(make([]byte, 0, 32), v[start:i]...)
		}
		if decoded != nil {
			decoded = utf8.AppendRune(decoded, c)
		}
		i += n
	}
	return "", i, false
}

// isAlnum reports whether c is an ASCII letter or digit.
func isAlnum(c rune) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// linkChar returns the character at v[i], its level, and the bytes that
// write it: also with percent escapes, as \/ or \u0026 in a JSON text. A
// byte outside ASCII that is percent-encoded, and a character above
// maxLinkLevel, reads as an x, a part of a name or a value. At the end of v
// it returns 0.
func linkChar(v string, i int) (c rune, level, n int) {
	c, level, n = percentChar(v, i)
	if c != '\\' {
		return c, level, n
	}
	for {
		next, l, m := percentChar(v, i+n)
		if next == '\\' && l == level {
			n += m
			continue
		}
		if next == '/' && l == level {
			return '/', level, n + m
		}
		if next == 'u' && m == 1 {
			hi, ok := hexByte(v, i+n+1)
			if lo, ok2 := hexByte(v, i+n+3); ok && ok2 {
				return rune(hi)<<8 | rune(lo), level, n + 5
			}
		}
		return '\\', level, n
	}
}

// percentChar is linkChar without the escapes of a JSON text.
func percentChar(v string, i int) (c rune, level, n int) {
	switch {
	case i >= len(v):
		return 0, 0, 0
	case v[i] == '%':
		b, level, n := percentByte(v, i)
		if n == 0 {
			return '%', 0, 1
		}
		if b >= utf8.RuneSelf || level > maxLinkLevel {
			b = 'x'
		}
		return rune(b), level, n
	case v[i] < utf8.RuneSelf:
		return rune(v[i]), 0, 1
	}
	c, n = utf8.DecodeRuneInString(v[i:])
	if c == utf8.RuneError && n == 1 {
		c = rune(v[i]) // the byte of a latin1 dump
	}
	return c, 0, n
}

// percentByte returns the byte that the percent escape at v[i] writes, the
// number of times that it is encoded, and the bytes that write it, 0 when
// no escape is there.
func percentByte(v string, i int) (b byte, level, n int) {
	if v[i] != '%' {
		return 0, 0, 0
	}
	b, ok := hexByte(v, i+1)
	if !ok {
		return 0, 0, 0
	}
	at := i + 3
	for level = 1; b == '%'; level++ {
		next, ok := hexByte(v, at)
		if !ok {
			break
		}
		b, at = next, at+2
	}
	return b, level, at - i
}

// hexByte returns the byte that the two hex digits at v[i] write.
func hexByte(v string, i int) (byte, bool) {
	if i+2 > len(v) {
		return 0, false
	}
	var b byte
	for _, c := range []byte(v[i : i+2]) {
		switch {
		case isDigit(c):
			c -= '0'
		case 'a' <= c|0x20 && c|0x20 <= 'f':
			c = (c | 0x20) - 'a' + 10
		default:
			return 0, false
		}
		b = b<<4 | c
	}
	return b, true
}

// endsLink reports whether c ends a link: a space, a control character, a
// quote, < or >, a backslash, or punctuation outside ASCII. Other letters
// outside ASCII are a part of it, as WordPress reads a link in a text.
func endsLink(c rune) bool {
	if c < utf8.RuneSelf {
		return c <= ' ' || c == 0x7f || c == '"' || c == '\'' || c == '`' || c == '<' || c == '>' || c == '\\'
	}
	return unicode.IsSpace(c) || unicode.IsControl(c) || unicode.IsPunct(c)
}

// startsNextLink reports whether c, a character of a link, separates it
// from another link at v[i], as in a list of links.
func startsNextLink(v string, c rune, i int) bool {
	if c != ',' && c != ';' && c != '|' || len(v) < i+4 || !strings.EqualFold(v[i:i+4], "http") {
		return false
	}
	i += 4
	if i < len(v) && (v[i] == 's' || v[i] == 'S') {
		i++
	}
	colon, _, _ := percentChar(v, i)
	return colon == ':'
}

// ampEntities are the HTML entities of &, and endEntities those of the
// characters that end a link, in lower case, without & and ;.
var (
	ampEntities = map[string]bool{"amp": true, "#38": true, "#038": true, "#x26": true}
	endEntities = map[string]bool{
		"quot": true, "#34": true, "#034": true, "#x22": true,
		"apos": true, "#39": true, "#039": true, "#x27": true,
		"lt": true, "#60": true, "#060": true, "#x3c": true,
		"gt": true, "#62": true, "#062": true, "#x3e": true, "nbsp": true,
	}
)

// afterAmp returns the place after the & that ends before v[i], also after
// the rest of its HTML entity, as in &amp; and &#038;. end is true when the
// & starts the entity of a character that ends a link.
func afterAmp(v string, i, level int) (at int, end bool) {
	for {
		var buf [4]byte // the longest name of an entity on the lists
		name, j := buf[:0], i
		c, l, w := linkChar(v, j)
		for len(name) < len(buf) && l <= level && (c == '#' || isAlnum(c)) {
			name = utf8.AppendRune(name, unicode.ToLower(c))
			j += w
			c, l, w = linkChar(v, j)
		}
		if c != ';' || l > level || !ampEntities[string(name)] {
			return i, c == ';' && l <= level && endEntities[string(name)]
		}
		i = j + w
	}
}

// trimText returns the end of v[from:to], the end of a link in a text,
// without the punctuation of the text: a closing bracket that nothing in
// it opened, with what comes after it, and the marks at its end.
func trimText(v string, from, to int) int {
	open := 0
	for i := from; i < to; i++ {
		switch v[i] {
		case '(', '[', '{':
			open++
		case ')', ']', '}':
			if open > 0 {
				open--
			} else if i+1 == to || strings.IndexByte(wordEnds, v[i+1]) >= 0 {
				to = i
			}
		}
	}
	return from + len(strings.TrimRight(v[from:to], ".,;:!?"))
}

// endsWithEmbed reports whether v ends with the address of an embedded
// post, before its #, in a link at level: …/embed/, …/embed, or, on a site
// without permalinks, …embed=true.
func endsWithEmbed(v string, level int) bool {
	if hasSuffixFold(v, "embed"+encoded('=', level)+"true") {
		return true
	}
	v, _ = cutSlash(v, level)
	v, ok := strings.CutSuffix(v, "embed")
	if ok {
		_, ok = cutSlash(v, level)
	}
	return ok
}

// isEmbedSecret reports whether v has the form of the secret of an embedded
// post: WordPress draws 10 letters and digits.
func isEmbedSecret(v string) bool {
	for i := range len(v) {
		if !isLetter(v[i]) && !isDigit(v[i]) {
			return false
		}
	}
	return len(v) == 10
}

// cutSlash returns v without the slash of level at its end, and false when
// it ends with none.
func cutSlash(v string, level int) (string, bool) {
	s := encoded('/', level)
	if !hasSuffixFold(v, s) {
		return v, false
	}
	return strings.TrimRight(v[:len(v)-len(s)], `\`), true
}

// encoded returns c as a link at level writes it.
func encoded(c byte, level int) string {
	if level == 0 {
		return string(c)
	}
	return fmt.Sprintf("%%%s%02X", strings.Repeat("25", level-1), c)
}
