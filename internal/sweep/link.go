package sweep

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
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
	partAuth // a secret that a scheme can come before, as in a header
	partEmail
	partKey      // a secret beside an email parameter
	partGroupKey // partKey, and by itself a secret with the form of a key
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
	groups [maxLinkLevel + 1]linkGroup
	top    int // the highest level with a group, -1 for none
	link   linkPlace
	text   brackets // of the text before the link
	inside brackets // of the link before its value
}

// linkPlace is where the link that is read starts. Its start is looked for
// at the first secret at the end of the link only.
type linkPlace struct {
	from, mark int // the start is between from and mark, its first ? or #
	start      int // -1 until it is known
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
		if startsParams(v, read, first) {
			r.startLink(read, first)
			at = r.query(first)
		}
		read = at
	}
}

// startsParams reports whether the parameters of a link start at the ? or #
// at v[i], so that code such as a?b.token=c:d holds none. The text before
// it, up to the last space or quote, then holds a slash, ends in .php, or is
// a domain; or there is none. A path can hold a space too, as in
// https://k.it/my file.pdf. Nothing before v[from] is read.
func startsParams(v string, from, i int) bool {
	if hasSuffixFold(v[:i], ".php") {
		return true
	}
	spaced := false
	for j := i - 1; j >= from; j-- {
		c := v[j]
		switch {
		case c == '/':
			if !spaced || startsPath(v, j) {
				return true
			}
		case (c == 'F' || c == 'f') && j > 1 && v[j-1] == '2' && (v[j-2] == '%' || v[j-2] == '5'):
			return true
		case c >= utf8.RuneSelf || c == '\\' || !endsText(v, rune(c), j+1):
		case j == i-1:
			return true
		case !spaced && endsInDomain(v, j+1, i):
			return true
		case c != ' ':
			return false
		default:
			spaced = true
		}
	}
	if from == i {
		return i == 0 || endsText(v, rune(v[i-1]), i)
	}
	return !spaced && endsInDomain(v, from, i)
}

// startsPath reports whether the slash at v[i] starts the path of a link: it
// is the second one of ://, or the first character of a word.
func startsPath(v string, i int) bool {
	before, second := strings.CutSuffix(strings.TrimRight(v[:i], `\`), "/")
	if second {
		return strings.HasSuffix(strings.TrimRight(before, `\`), ":")
	}
	return (i == 0 || v[i-1] == ' ') && v[i+1] != ' '
}

// endsInDomain reports whether v[from:i], the text before the ? or # at
// v[i], ends in the domain of a link with no scheme and no slash, as in
// see k.it?token=x. In code, a property comes after the ?, as in
// e.id?t.token=x: only a domain that starts with www. counts there.
func endsInDomain(v string, from, i int) bool {
	start := i
	for start > from && (isAlnum(rune(v[start-1])) || strings.IndexByte("-.:", v[start-1]) >= 0) {
		start--
	}
	host := v[start:i]
	if name, port, ok := strings.Cut(host, ":"); ok && digitCount(port) == len(port) {
		host = name
	} else if ok {
		host = host[strings.LastIndexByte(host, ':')+1:]
	}
	if host == "" || len(reDomain.FindString(host)) < len(host) {
		return false
	}
	if len(host) > 4 && strings.EqualFold(host[:4], "www.") {
		return true
	}
	_, level, n := linkChar(v, i)
	name, _, ok := paramName(v, i+n, level, textEnds(v))
	return ok && !strings.Contains(name, ".")
}

// startLink notes the link whose first ? or # is at mark and that starts at
// from or later.
func (r *linkReader) startLink(from, mark int) {
	r.link = linkPlace{from: from, mark: mark, start: -1}
	r.inside = brackets{at: -1}
}

// linkStart returns the start of the link: its scheme, or else the place
// after the last space, quote, or opening bracket before it.
func (r *linkReader) linkStart() int {
	l := &r.link
	if l.start >= 0 {
		return l.start
	}
	l.start = l.mark
	for l.start > l.from && (r.v[l.start-1] >= utf8.RuneSelf || !endsText(r.v, rune(r.v[l.start-1]), l.start) || r.v[l.start-1] == '\\') {
		l.start--
	}
	before := r.v[l.start:l.mark]
	if i := strings.Index(before, ":"); i >= 0 && strings.HasPrefix(strings.TrimLeft(before[i+1:], `\`), "/") {
		for i > 0 && isLetter(before[i-1]) {
			i--
		}
		l.start += i
	} else {
		l.start += max(strings.LastIndexAny(before, "([="), strings.LastIndex(before, "'/")) + 1
		l.start = l.mark - len(strings.TrimLeft(r.v[l.start:l.mark], `\'`))
	}
	return l.start
}

// brackets counts the round and the square brackets of a text that are open
// at a place in it, which only moves on.
type brackets struct {
	at   int // -1 for the start of the link
	open [2]int
}

// openAt reports whether the bracket that c closes is open at v[i].
func (b *brackets) openAt(v string, i int, c byte) bool {
	for ; b.at < i; b.at++ {
		k := strings.IndexByte("([)]", v[b.at])
		if k >= 2 && b.open[k-2] > 0 {
			b.open[k-2]--
		} else if k == 0 || k == 1 {
			b.open[k]++
		}
	}
	k := strings.IndexByte(")]", c)
	return k >= 0 && b.open[k] > 0
}

// downloads cuts out the part of each path after package_download/.
func (r *linkReader) downloads() {
	const dir = "package_download"
	read := 0 // where the text begins that no search for a start has read
	for at := 0; ; {
		i := strings.Index(r.v[at:], dir)
		if i < 0 {
			r.text = brackets{}
			return
		}
		start := at + i
		at = start + len(dir)
		c, level, n := linkChar(r.v, at)
		if _, ok := cutSlash(r.v[:start], level); c != '/' || !ok {
			continue
		}
		from := at + n
		r.startLink(from, from)
		r.link.from = read
		read = from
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
	embed, embedLevel := -1, 0       // the place after the # of an embedded post
	params := -1                     // the level of the parameters before that #, -1 for none
	var named [maxLinkLevel + 1]bool // the last part of the link at a level is name=value
	colon := false                   // that part holds a :, as in x?b=1:c=2;d=3
	for i < len(r.v) {
		c, level, n := linkChar(r.v, i)
		at := i
		i += n
		if c == '&' {
			c, i = entity(r.v, i, level)
			if c != '&' && !r.ends(c, i, level) {
				continue // the entity of a character of a value
			}
		}
		switch {
		case c == '&', c == '?':
		case r.ends(c, i, level):
			r.close(level)
			if level == 0 {
				return i
			}
			continue
		case c == '+':
			r.close(level + 1) // a space in what is encoded more often
			continue
		case c == '#':
			if endsWithEmbed(r.v[:at], level) || params == level {
				embed, embedLevel = i, level
			}
		case startsNextLink(r.v, c, i):
			r.close(level)
			continue
		case c == ':':
			colon = colon || !strings.HasPrefix(r.v[i:], "/")
			continue
		case c == '=' && colon:
			named[level] = false
			continue
		case c != ';' || !named[level]: // in code, a ; ends a statement
			continue
		}
		r.close(level + 1)
		if c == '?' && at != embed {
			params = -1
			if endsWithEmbed(r.v[:at], level) {
				params = level
			}
		}
		name, from, ok := paramName(r.v, i, level, r.ends)
		named[level], colon = ok, false
		if !ok || strings.Contains(name, ".") && (c == ';' || strings.Contains(name, "(")) {
			i = from // no parameter, or code, as in x/2?a:(b.token=c);d.token=e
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
	part := cachedLinkPart(name)
	if part == partOther {
		return from
	}
	r.top = max(r.top, level)
	g := &r.groups[level]
	if part == partEmail {
		g.email = true
		return from
	}
	if part >= partKey && from < g.read {
		return from // a ?key= inside the value of key: read once
	}
	end, next := r.value(from, level, false)
	if part == partAuth && authSchemes[strings.ToLower(r.v[from:end])] {
		// ?authorization=Basic dTpw: the scheme takes the credential.
		if at := skipBlanks(r.v, next, level); at > next {
			end, next = r.value(at, level, false)
		}
	}
	s, ok := r.secret(from, end)
	kept := embedded && name == "secret" && isEmbedSecret(r.v[from:end])
	switch {
	case part == partGroupKey && ok && keyForm(unescape(r.v[from:end])):
		r.out = append(r.out, s)
	case part >= partKey:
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
		if l > level {
			i += n
			continue
		}
		at := i + n
		if c == '&' {
			if c, at = entity(r.v, at, l); c == '&' {
				return i, i
			}
		}
		switch {
		case c == '#' || path && c == '?':
			return i, i
		case r.ends(c, at, l), c == '+' && l < level, startsNextLink(r.v, c, at), c == '[' && reShortcodeEnd.MatchString(r.v[at:min(len(r.v), at+maxShortcode)]):
			return r.trim(from, i), i
		}
		i = at
	}
	return r.trim(from, i), i
}

// reShortcodeEnd is what comes after the [ that ends the text of a
// shortcode, as in [embed]https://k.it/?token=x[/embed], and maxShortcode
// bounds its length.
var reShortcodeEnd = regexp.MustCompile(`^/[A-Za-z][\w-]*\]`)

const maxShortcode = 40

// skipBlanks returns the place after the spaces that start at v[i] in a text
// at level. A + is one in what is encoded.
func skipBlanks(v string, i, level int) int {
	for {
		c, l, n := linkChar(v, i)
		if c != ' ' && c != '\t' && (c != '+' || l == level) || l > level {
			return i
		}
		i += n
	}
}

// trim returns the end of v[from:to], a value at the end of its link,
// without the punctuation of the text (trimText). Where the link is the
// whole of v, no text is around it.
func (r *linkReader) trim(from, to int) int {
	if to == len(r.v) && strings.IndexByte("([", r.v[0]) < 0 && r.linkStart() == 0 {
		return to
	}
	return trimText(r.v, from, to, func(c byte) bool {
		start := r.linkStart()
		if start > 0 && strings.IndexByte("\"'`", r.v[start-1]) >= 0 {
			return false // the quotes end the link
		}
		if r.inside.at < 0 {
			r.inside = brackets{at: start}
		}
		return !r.inside.openAt(r.v, from, c) && r.text.openAt(r.v, start, c)
	})
}

// linkParts holds what linkPartOf returned for the short names that came
// first, so that a name that each row of a table holds is read once. It is
// safe for concurrent use, and maxLinkParts bounds it.
var (
	linkParts      sync.Map // of string to linkPart
	linkPartsCount atomic.Int32
)

const (
	maxLinkParts    = 4096
	maxLinkPartName = 64
)

// cachedLinkPart is linkPartOf by way of linkParts.
func cachedLinkPart(name string) linkPart {
	if p, ok := linkParts.Load(name); ok {
		return p.(linkPart)
	}
	p := linkPartOf(name)
	if len(name) <= maxLinkPartName && linkPartsCount.Load() < maxLinkParts {
		linkPartsCount.Add(1)
		linkParts.Store(strings.Clone(name), p)
	}
	return p
}

// linkPartOf returns what the parameter name holds, by the rules for the
// name of a field: data[token] is the field token inside data. A license
// name covers every value here, as a link holds no license status.
func linkPartOf(name string) linkPart {
	path := strings.FieldsFunc(name, func(r rune) bool { return r == '[' || r == ']' })
	kind, hinted := hintOfPath(path)
	last, _ := lastNamed(path)
	switch {
	case isAuthName(last):
		return partAuth
	case hinted && (kind == hintSecret || kind == hintEndSecret), endsWithLicense(last):
		return partSecret
	case isKeyWord(last) && holdsKeyName(path):
		return partGroupKey
	case isKeyWord(last):
		return partKey
	case hinted && kind == hintEmail:
		return partEmail
	}
	return partOther
}

// paramName returns the name of the parameter that starts at v[i] in a link
// at level, decoded, and the place of its value. A name holds each character
// that the name of a field can hold, so all but those that end a parameter
// or its link. ok is false when no name with a = is there, and at is then
// where to read on.
// ends reports where the link ends (linkReader.ends).
func paramName(v string, i, level int, ends func(c rune, i, level int) bool) (name string, at int, ok bool) {
	start := i
	var decoded []byte // nil while the name is as v holds it
	for i < len(v) {
		c, l, n := linkChar(v, i)
		if c == '=' && l <= level {
			if decoded == nil {
				return v[start:i], i + n, i > start
			}
			return string(decoded), i + n, true
		}
		if l > level+1 || strings.ContainsRune("&=?#;", c) || c == '+' && l < level || l <= level && ends(c, i+n, l) {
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

// ends reports whether c, a character of the link before v[i], encoded level
// times, ends the link: a space, a control character, ", `, <, >, or a
// backslash. An apostrophe and punctuation outside ASCII end it only where
// the text around it goes on (endsMark), as in ?q=dogs'%20bowl&token=x. But
// the apostrophe that stands right before the link ends it, as in
// load('https://k.it/?token=x'+id), if no letter, digit, or parameter
// follows. Letters outside ASCII are a part of the link, as WordPress reads
// one in a text.
func (r *linkReader) ends(c rune, i, level int) bool {
	switch {
	case c == '\\' && strings.HasPrefix(r.v[i:], "'"):
		c, i = '\'', i+1
	case c < utf8.RuneSelf && c != '\'':
		return endsText(r.v, c, i)
	case c != '\'' && !unicode.IsPunct(c):
		return unicode.IsSpace(c) || unicode.IsControl(c)
	}
	if c == '\'' {
		text := authReader{v: r.v, level: maxLinkLevel}
		if q := text.charBefore(r.linkStart()); q.c == '\'' && (q.form == '%') == (level > 0) {
			next, _, n := linkChar(r.v, i)
			if next == '&' {
				_, i = entity(r.v, i+n, level)
				_, _, param := paramName(r.v, i, level, textEnds(r.v))
				return !param
			}
			return !isAlnum(next)
		}
	}
	return endsMark(r.v, i, level)
}

// endsMark reports whether a link that is encoded level times ends before
// v[i], where it holds a mark: at the end, a blank, a quote, < or >, or
// closing punctuation.
func endsMark(v string, i, level int) bool {
	c, l, n := linkChar(v, i)
	switch {
	case n == 0:
		return true
	case l > level:
		return false
	case c == '&':
		c, _ = entity(v, i+n, level)
	case c == '+':
		return l < level
	}
	if c < utf8.RuneSelf {
		return c <= ' ' || strings.ContainsRune("\"`<>\\\x7f"+wordEnds, c)
	}
	return unicode.IsSpace(c) || unicode.IsControl(c) || unicode.In(c, unicode.Pe, unicode.Pf)
}

// endsText reports whether c, the character of a text before v[i], ends a
// word: a space, a control character, a quote, < or >, a backslash, or
// punctuation outside ASCII. An apostrophe and a mark outside ASCII are a
// part of the word when it goes on at once, as in O'Brien.
func endsText(v string, c rune, i int) bool {
	switch {
	case c == '\'' || c >= utf8.RuneSelf && unicode.IsPunct(c):
		return !goesOn(v, i)
	case c == '\\':
		return !strings.HasPrefix(v[i:], "'") || !goesOn(v, i+1)
	case c < utf8.RuneSelf:
		return c <= ' ' || c == 0x7f || c == '"' || c == '`' || c == '<' || c == '>'
	}
	return unicode.IsSpace(c) || unicode.IsControl(c)
}

// textEnds returns endsText for v as the ends of a reader of links.
func textEnds(v string) func(c rune, i, level int) bool {
	return func(c rune, i, _ int) bool { return endsText(v, c, i) }
}

// goesOn reports whether a word goes on at v[i], after a mark that can end
// it: with a letter, a digit, or the next part of the parameters of a link.
func goesOn(v string, i int) bool {
	c, level, n := linkChar(v, i)
	if c == '&' {
		c, _ = entity(v, i+n, level)
	}
	return c == '&' || c == '=' || isAlnum(c) || c >= utf8.RuneSelf && unicode.IsLetter(c)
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

// entity returns the character that the HTML entity after an & writes, and
// the place after it, where v[i] is the character after the & in a text at
// level: < for &lt; and also for &amp;lt;. With no entity of one character
// there, it returns the & itself and i.
func entity(v string, i, level int) (c rune, at int) {
	for {
		var buf [10]byte // more than the & and the name of an entity in use
		name, j := append(buf[:0], '&'), i
		c, l, n := linkChar(v, j)
		for len(name) < len(buf) && l <= level && (c == '#' || isAlnum(c)) {
			name = utf8.AppendRune(name, c)
			j += n
			c, l, n = linkChar(v, j)
		}
		if c != ';' || l > level || len(name) == 1 {
			return '&', i
		}
		text := html.UnescapeString(string(append(name, ';')))
		c, size := utf8.DecodeRuneInString(text)
		if size != len(text) {
			return '&', i
		}
		if c != '&' {
			return c, j + n
		}
		i = j + n
	}
}

// wordEnds is the punctuation that can follow a value in a text and is no
// part of it, the closing brackets last.
const wordEnds = ".,;:!?)]}"

// trimText returns the end of v[from:to], a value at the end of a word of a
// text, without the punctuation of the text after it: the marks at its end,
// and a closing bracket that nothing in the value opened, when only
// punctuation comes after it or when closes says that it closes one of the
// text (nil for none), with what comes after it.
func trimText(v string, from, to int, closes func(c byte) bool) int {
	open, tail := 0, -1 // tail: the bracket at the start of the punctuation at the end
	for i := from; i < to; i++ {
		switch c := v[i]; c {
		case '(', '[', '{':
			open, tail = open+1, -1
		case ')', ']', '}':
			switch {
			case open > 0:
				open--
			case closes != nil && closes(c):
				tail, to = i, i
			case tail < 0:
				tail = i
			}
		case '.', ',', ';', ':', '!', '?':
		default:
			tail = -1
		}
	}
	if tail >= 0 {
		to = tail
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
		if !isAlnum(rune(v[i])) {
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
