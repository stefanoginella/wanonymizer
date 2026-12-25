package sweep

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The authorization headers of an HTTP request (Q-020.AC-02): a field
// that has the name of one holds a secret (nameKind), and in a text the
// credential after such a name is cut out, as a token is.
//
// The reading of a text has three rules. (1) Between the name and its
// value stands what a log or a page writes there (reWay). (2) After a
// known scheme, or before a parameter, comes the credential: all its
// parameters, or else one word (schemed). (3) With neither, a value that
// is set off from the text is the credential as a whole (whole), and in a
// plain text only a word that can be a secret is (plain).

// authNames are the names of the headers, in lower case, the longest
// first. Only the whole name counts: payment_authorization is no header.
var authNames = [...]string{
	"redirect_http_authorization", "http_proxy_authorization",
	"http_authorization", "proxy-authorization", "authorization",
}

// authSchemes are the usual schemes of a credential, in lower case: a
// text keeps them.
var authSchemes = map[string]bool{
	"basic": true, "bearer": true, "digest": true, "negotiate": true,
	"ntlm": true, "oauth": true, "token": true, "apikey": true,
	"hawk": true, "aws": true, "aws4-hmac-sha256": true,
}

// isAuthName reports whether name is the name of an authorization
// header, in any case.
func isAuthName(name string) bool {
	for _, n := range authNames {
		if len(name) == len(n) && strings.EqualFold(name, n) {
			return true
		}
	}
	return false
}

// authReader reads the credentials in a text.
type authReader struct {
	v     string // the text, up to the end of what is read
	level int    // the number of times that the header is percent-encoded
	out   []span
}

// authSpans returns the credentials that v, a text, holds after the name
// of an authorization header, in order. No byte is read again for each
// name: the search goes on after a credential, and what stays is read up
// to the next name only.
func authSpans(v string) []span {
	r := authReader{v: v}
	start, end := nextAuthName(v, 0)
	for start >= 0 {
		next, nextEnd := nextAuthName(v, end)
		found := len(r.out)
		r.header(v, start, end, next)
		if len(r.out) > found && r.out[len(r.out)-1].end > next && next >= 0 {
			next, nextEnd = nextAuthName(v, r.out[len(r.out)-1].end)
		}
		start, end = next, nextEnd
	}
	return r.out
}

// nextAuthName returns the place of the first name of a header in v from i
// on, and -1 for none. It looks for the z of the name first: the letter is
// rare, so a text without the name costs almost nothing.
func nextAuthName(v string, i int) (start, end int) {
	const word, z = "authorization", 7
	for at := i + z; at < len(v); at++ {
		n := strings.IndexByte(v[at:], 'z')
		if n < 0 {
			n = len(v) - at
		}
		if m := strings.IndexByte(v[at:at+n], 'Z'); m >= 0 {
			n = m
		}
		at += n
		end := at - z + len(word)
		if end > len(v) || !strings.EqualFold(v[at-z:end], word) {
			continue
		}
		for _, n := range authNames {
			if s := end - len(n); s >= i && strings.EqualFold(v[s:end], n) && startsName(v, s) {
				return s, end
			}
		}
	}
	return -1, -1
}

// startsName reports whether the name of a header can start at v[i]: no
// name goes on before it, and it names no parameter of a link, which
// link.go reads. The last character of an escape, as in \r\nAuthorization
// or %20Authorization, is no part of a name.
func startsName(v string, i int) bool {
	if i == 0 {
		return true
	}
	p := v[i-1]
	if i > 1 && v[i-2] == '\\' && (p == 'n' || p == 'r' || p == 't') {
		return true
	}
	r := authReader{v: v, level: maxLinkLevel}
	x := r.charBefore(i)
	switch {
	case x.n > 1 && x.c == ';': // the end of a percent-encoded &amp;
		return !hasSuffixFold(v[:i-x.n], "amp") && !hasSuffixFold(v[:i-x.n], "38")
	case x.n > 1:
		return x.c != '?' && x.c != '&' && x.c != '#' && !unicode.IsLetter(x.c)
	}
	return !isAlnum(rune(p)) && strings.IndexByte("_-?&#", p) < 0
}

// The parts of reWay, on the decoded text after a name.
const (
	reGap  = `(?:[\s*]|<[^<>]*>)*` // blanks, marks of Markdown, and tags
	reItem = `(\[?\d+\]?\s*=>|i:\d+;)?` + reGap + `(?:string\(\d+\)|s:\d+:)?` + reGap
)

var (
	// reWay is what stands between the name of a header and its value: the
	// rest of the name in quotes, brackets, or a tag (1), a sign that a value
	// comes (2), the word value of a pair of name and value (3), the start
	// of a list (4), and the position (5) and the type of a value.
	reWay = regexp.MustCompile("(?is)^(>|[\"'`]?\\]?)" + reGap + `(:|=>?|[,;])?` + reGap +
		"([\"'`]?value[\"'`]?" + reGap + `[:=]` + reGap + `)?` +
		`(array\s*(?:\(\d+\)\s*)?[({]|a:\d+:\{|\[)?` + reGap + reItem)
	// reNext is what stands between two values of a list.
	reNext = regexp.MustCompile(`(?is)^\s*[,;]?\s*` + reItem)
	// reQuotedKey is what comes after a text in quotes that is the name of
	// another value, and reKey is such a name with no quotes, as PHP
	// prints it.
	reQuotedKey = regexp.MustCompile(`^\]?\s*(?:=>|:)`)
	reKey       = regexp.MustCompile(`^[\w.$-]+\]?\s*=>`)
	// reCell is the end of one cell or term of a page and the start of
	// the next one.
	reCell = regexp.MustCompile(`</[^<>]*>\s*<[^/<>]`)
	// reTags is one tag or more.
	reTags = regexp.MustCompile(`^(?:<[^<>]*>\s*)+`)
	// reCode is the start of a variable or a call in code.
	reCode = regexp.MustCompile(`^(?:\$[A-Za-z_]|[$%]\{|[A-Za-z_]\w*(?:(?:->|::|\.)\w+)*\()`)
	// reKeptText is a whole value that is no credential: a number, null,
	// an object, or a link. (A flag is one too.)
	reKeptText = regexp.MustCompile(`(?is)^(?:[+-]?\d[\d.,]*|null|\{.*\}|\[.*\]|[a-z][a-z0-9+.-]*:(?:\\*/){2}\S*|[^\pL\pN]*)$`)
	reTimeWord = regexp.MustCompile(`^(?i:` + reDateTime + `)`)
)

// maxWay bounds the bytes between a name and its value, and maxItem those
// that are read of the text after a value of a list.
const (
	maxWay  = 1024
	maxItem = 64
)

// authPlace is where the value of a header stands, by the way to it.
type authPlace struct {
	at       int
	sure     bool     // a value comes; else only a scheme shows that one does
	apart    bool     // a name in quotes or brackets sets the value off from the text
	list     bool     // the value is an element of a list
	numbered bool     // the position of the element stands before it
	newLine  bool     // the value is not on the line of the name
	quote    authChar // the quote right before the name, where it opens a text
}

// header reads the header whose name is v[start:end] and adds its
// credentials. next is the start of the next name, or -1.
func (r *authReader) header(v string, start, end, next int) {
	r.v, r.level = v, maxLinkLevel
	if next < 0 {
		next = len(v)
	}
	p, ok := r.way(start, end, next)
	for ok {
		at := r.value(p, next)
		r.v = v
		if !p.list || at < 0 {
			return
		}
		at = r.lines(at)
		text, places := r.decoded(at, at+maxItem)
		m := reNext.FindStringSubmatchIndex(text)
		p.at, p.numbered = places[m[1]], m[2] >= 0
		ok = p.at > at
	}
}

// way returns the place of the value of the header whose name is
// v[start:end], and false when none comes. It reads up to limit.
func (r *authReader) way(start, end, limit int) (authPlace, bool) {
	text, places := r.decoded(end, min(limit, end+maxWay))
	m := reWay.FindStringSubmatchIndex(text)
	way, pair, key := text[:m[1]], m[6] >= 0, m[2] < m[3] && text[0] != '>'
	tags := strings.Contains(way, "<")
	p := authPlace{at: places[m[1]], apart: key, list: m[8] >= 0, numbered: m[10] >= 0, newLine: strings.Contains(way, "\n")}
	sign := ""
	if m[4] >= 0 {
		sign = text[m[4]:m[5]]
	}
	switch sign {
	case ":", "=", "=>":
		if sign == ":" && strings.HasPrefix(text[m[5]:], ":") { // a class, as in PHP code
			return p, false
		}
		p.sure = true
	case ",":
		// A call, as in header("Authorization", "x"), or a pair. In a list
		// of names, only a scheme shows a value.
		p.sure = pair || r.inCall(start)
	case ";": // serialized data
		p.sure = strings.Contains(way[m[5]:], "s:") || m[8] >= 0
		if p.numbered && !p.list { // the next element of a list of names
			return p, false
		}
	default:
		p.sure = pair || reCell.MatchString(text[:min(len(text), m[1]+1)]) || reCell.MatchString(way) ||
			strings.TrimSpace(way) == ">" && r.charBefore(start).c == '<' // the name of a tag
	}
	if !p.sure && !tags && (!key || sign == "") {
		return p, false
	}
	r.level = 0
	for _, at := range places[:m[1]] {
		_, level, _ := linkChar(r.v, at)
		r.level = max(r.level, level)
	}
	if !key {
		p.quote = r.charBefore(start)
	}
	return p, true
}

// inCall reports whether the name in quotes that starts at v[i] is the
// first argument of a call.
func (r *authReader) inCall(i int) bool {
	q := r.charBefore(i)
	return isQuote(q.c) && strings.HasSuffix(strings.TrimRight(r.v[:i-q.n], " "), "(")
}

// value reads the value at p and adds its credentials. It returns where the
// value ends, and -1 when none is there. next is the start of the next name
// of a header: a value that no quotes end is not looked for behind it.
func (r *authReader) value(p authPlace, next int) int {
	x := r.char(p.at)
	if isQuote(x.c) {
		if !x.opens() || p.quote.closedBy(x) {
			return -1
		}
		from := p.at + x.n
		end, after := r.quoteEnd(from, x, false)
		if text, _ := r.decoded(after, after+maxItem); after > end && reQuotedKey.MatchString(text) {
			return -1
		}
		if at, to, ok := r.schemed(from, next); ok {
			r.cut(at, max(to, end))
			return max(to, after)
		}
		if !p.sure {
			return -1
		}
		if !staysWhole(r.v[from:end]) {
			r.cut(from, end)
		}
		return after
	}
	if x.n == 0 || p.at >= next || strings.ContainsRune("{}[]),;", x.c) || p.list && x.c == '(' {
		return -1 // an object, a list in a list, or no value
	}
	if text, _ := r.decoded(p.at, p.at+maxItem); reKey.MatchString(text) {
		return -1
	}
	quoted := -1 // the end of the text in quotes that the header starts
	if p.quote.opens() {
		if end, after := r.quoteEnd(p.at, p.quote, false); after > end {
			quoted = end
		}
	}
	if at, to, ok := r.schemed(p.at, next); ok {
		to = max(to, quoted)
		r.cut(at, to)
		return r.second(to, next)
	}
	if !p.sure {
		return -1
	}
	if quoted < 0 {
		r.v = r.v[:next]
	}
	switch {
	case reCode.MatchString(r.v[p.at:min(len(r.v), p.at+maxItem)]):
		return -1
	case p.apart || p.numbered:
		end := r.whole(p.at)
		if !staysWhole(r.v[p.at:end]) {
			r.cut(p.at, end)
		}
		return end
	case quoted >= 0:
		if text := r.v[p.at:quoted]; !staysWhole(text) && slices.ContainsFunc(strings.Fields(text), secretWord) {
			r.cut(p.at, quoted)
		}
		return -1
	}
	r.plain(p)
	return -1
}

// schemed returns the place of the credential in the value at v[i], without
// its scheme, and false when neither a known scheme nor a parameter shows
// one. The credential is empty where the scheme stands alone.
func (r *authReader) schemed(i, next int) (from, to int, ok bool) {
	from = i
	folded := false
	for {
		end, known := r.scheme(from)
		if !known {
			break
		}
		ok = true
		if from, folded = r.blanks(end); from == end {
			return from, from, true
		}
	}
	if !ok {
		if v := r.v; i < next { // no scheme: not behind the next name
			r.v = v[:next]
			defer func() { r.v = v }()
		}
		if to, ok = r.params(from); ok {
			return from, to, true
		}
		end := r.word(from)
		at, _ := r.blanks(end)
		if at == end {
			return 0, 0, false
		}
		if to, ok = r.params(at); ok && !secretWord(r.v[from:end]) {
			from = at // the scheme stays, but for one that can be a secret
		}
		return from, to, ok
	}
	x := r.char(from)
	if x.c == '<' { // the credential in a tag of its own
		text, places := r.decoded(from, min(max(from, next), from+maxWay))
		at := places[len(reTags.FindString(text))]
		if end := r.word(at); end > at && r.char(end).c == '<' {
			from, x = at, r.char(at)
		}
	}
	if isQuote(x.c) {
		if !r.opensCredential(from, x) {
			return from, from, true
		}
		to, _ = r.quoteEnd(from+x.n, x, true)
		return from + x.n, to, true
	}
	if to, params := r.params(from); params {
		return from, to, true
	}
	to = r.word(from)
	if from == next || folded && (r.v[to-1] == ':' || x.c == '[') {
		return from, from, true // the next header
	}
	return from, trimText(r.v, from, to, nil), true
}

// scheme returns the end of the word at v[i], and whether it is a known
// scheme. It reads no more than a scheme can hold.
func (r *authReader) scheme(i int) (end int, known bool) {
	const longest = len("aws4-hmac-sha256:")
	short := authReader{v: r.v[:min(len(r.v), i+longest+1)], level: r.level}
	end = short.word(i)
	return end, authSchemes[strings.ToLower(strings.TrimSuffix(r.v[i:end], ":"))]
}

// second reads the credential after a comma at v[i], as in Basic x, Bearer
// y, and the ones after it. It returns where the last one ends.
func (r *authReader) second(i, next int) int {
	for {
		at, _ := r.blanks(i)
		x := r.char(at)
		if x.c != ',' {
			return i
		}
		at, _ = r.blanks(at + x.n)
		if _, known := r.scheme(at); !known {
			return i
		}
		from, to, _ := r.schemed(at, next)
		r.cut(from, to)
		i = to
	}
}

// params returns the end of the parameters that start at v[i], such as
// username="bob", response="9f86", and false when none with a value starts
// there. A comma, a semicolon, blanks, or a folded line separates two of
// them. The = at the end of a credential in base64 is no parameter.
func (r *authReader) params(i int) (end int, ok bool) {
	end = i
	for at := i; ; at = r.separators(end) {
		from := at
		for x := r.char(at); isAlnum(x.c) || x.c != 0 && strings.ContainsRune("_-.*", x.c); x = r.char(at) {
			at += x.n
		}
		eq, _ := r.blanks(at)
		x := r.char(eq)
		if at == from || x.c != '=' {
			return end, ok
		}
		value := eq + x.n
		if after, _ := r.blanks(value); after > value && (eq > at || isQuote(r.char(after).c)) {
			value = after
		}
		switch x = r.char(value); {
		case x.c == '=':
			return end, ok
		case isQuote(x.c):
			if !r.opensValue(value, x) {
				return max(end, value), ok
			}
			var after int
			if end, after = r.quoteEnd(value+x.n, x, true); after == end {
				return end, true
			}
			end = after
		default:
			to := value
			for x.n > 0 && x.c != ',' && !r.endsWord(x, to+x.n) {
				to += x.n
				x = r.char(to)
			}
			if to == value {
				return max(end, value), ok
			}
			end = to
		}
		ok = true
	}
}

// separators returns the first place from i on that holds nothing that
// separates two parameters.
func (r *authReader) separators(i int) int {
	for {
		at, _ := r.blanks(i)
		x := r.char(at)
		if x.c != ',' && x.c != ';' {
			return at
		}
		i = at + x.n
	}
}

// opensValue reports whether the quote x at v[i], after the = of a
// parameter, opens its value. Else it closes a text around the header, as
// after the = that ends a credential in base64. Where a mark comes after
// it, it opens a value when the parameter ends after the closing quote.
func (r *authReader) opensValue(i int, x authChar) bool {
	if !x.opens() {
		return false
	}
	next := r.char(i + x.n)
	if isQuote(next.c) {
		return next.slashes > 0 || x.closedBy(next)
	}
	if next.c > ' ' && !strings.ContainsRune(wordEnds+`+<>&|\`, next.c) {
		return true
	}
	return r.endsAfterQuote(i, x)
}

// opensCredential reports whether the quote x at v[i], after a scheme, opens
// the credential. Else it closes a text around the header, as in "Bearer ".
func (r *authReader) opensCredential(i int, x authChar) bool {
	next := r.char(i + x.n)
	return x.opens() && next.c > ' ' && !isQuote(next.c) && !strings.ContainsRune(wordEnds+"+<>", next.c)
}

// endsAfterQuote reports whether a parameter whose value the quote x at
// v[i] opens ends with the quote that closes it.
func (r *authReader) endsAfterQuote(i int, x authChar) bool {
	end, after := r.quoteEnd(i+x.n, x, true)
	next := r.char(after)
	return after > end && (next.c <= ' ' || next.c == ',' || next.c == ';')
}

// whole returns the end of a value that is set off from the text and has no
// quotes: the rest of its line, up to a quote, a tag, or the next name in
// brackets.
func (r *authReader) whole(i int) int {
	from, blank := i, false
	for {
		x := r.char(i)
		if x.n == 0 || isLineEnd(x.c) || isQuote(x.c) || x.c == '<' || blank && x.c == '[' {
			return trimText(r.v, from, from+len(strings.TrimRight(r.v[from:i], " \t")), nil)
		}
		blank = x.c == ' '
		i += x.n
	}
}

// maxPlainWords is the number of plain words that can stand before a
// credential with no known scheme. After them, a text is a sentence.
const maxPlainWords = 3

// plain adds the words of the plain text at p that can be a secret. It
// stops at a mark of the text, such as a full stop, and after
// maxPlainWords other words. On the line after the name, only a word alone
// is a value: other lines are other text.
func (r *authReader) plain(p authPlace) {
	if p.newLine {
		end := r.word(p.at)
		at, _ := r.blanks(end)
		if x := r.char(at); x.n > 0 && !isLineEnd(x.c) || strings.HasSuffix(r.v[p.at:end], ":") {
			return
		}
	}
	last := -1 // the end of the word before, when it was cut out
	kept := 0
	for i := p.at; kept <= maxPlainWords; {
		end := r.word(i)
		if end == i {
			return
		}
		word := r.v[i:end]
		mark := strings.IndexByte(".,;:!?", word[len(word)-1]) >= 0
		switch {
		case !secretWord(word) || i > p.at && word[len(word)-1] == ':':
			kept++
			last = -1
		case last >= 0:
			last = trimText(r.v, i, end, nil)
			r.out[len(r.out)-1].end = last
		default:
			last = trimText(r.v, i, end, nil)
			r.cut(i, last)
		}
		at, _ := r.blanks(end)
		if mark || at == end {
			return
		}
		i = at
	}
}

// secretWord reports whether w, a word of a plain text, can be a secret: it
// has letters and digits, a capital after its first letter, or 16 letters
// or more (Q-020 D-08). A word of up to 3 characters, such as EUR or ID, a
// date, and a link are none.
func secretWord(w string) bool {
	core := strings.Trim(w, wordEnds+"([{*")
	if utf8.RuneCountInString(core) <= 3 || strings.Contains(core, "://") || reTimeWord.MatchString(core) {
		return false
	}
	letters, digits, capital := 0, 0, false
	for _, c := range core {
		switch {
		case unicode.IsLetter(c):
			capital = capital || letters+digits > 0 && unicode.IsUpper(c)
			letters++
		case unicode.IsDigit(c):
			digits++
		}
	}
	return letters > 0 && (digits > 0 || capital || letters >= 16 || strings.HasSuffix(core, "="))
}

// staysWhole reports whether v, a value that is set off from the text, is
// no credential: a flag (Q-020 D-01), a number, null, an object, or a link.
func staysWhole(v string) bool {
	v = strings.TrimSpace(v)
	return flags[v] || reKeptText.MatchString(v)
}

// cut adds v[from:to] as a credential when it is not empty.
func (r *authReader) cut(from, to int) {
	if from < to {
		r.out = append(r.out, span{start: from, end: to, kind: kindToken})
	}
}

// authChar is a character of the text as a reader of the page or the log
// sees it: also where an escape or an HTML entity writes it.
type authChar struct {
	c       rune // 0 at the end of the text
	n       int  // the bytes that write it
	slashes int  // the backslashes before it
	form    byte // 0 for the character itself, & for an entity, u for \u0022, % for %22
}

// char returns the character at v[i]. One that is encoded more often than
// the header is a part of a value, and reads as an x.
func (r *authReader) char(i int) authChar {
	c, level, n := linkChar(r.v, i)
	x := authChar{c: c, n: n}
	switch {
	case n == 0:
	case level > r.level:
		x.c = 'x'
	case c == '&':
		if e, at := entity(r.v, i+n, level); e != '&' {
			x.c, x.n, x.form = e, at-i, '&'
		}
	case c == '+' && level < r.level: // a space in an encoded text
		x.c = ' '
	case c == '\\':
		x.slashes = n
		next, _, m := linkChar(r.v, i+n)
		e := next
		if next == '&' {
			var at int
			e, at = entity(r.v, i+n+m, level)
			m = at - i - n
		}
		switch {
		case isQuote(e):
			x.c, x.n = e, n+m
			if next == '&' {
				x.form = '&'
			}
		case m == 1 && next == 'n':
			x.c, x.n = '\n', n+m
		case m == 1 && next == 'r':
			x.c, x.n = '\r', n+m
		case m == 1 && next == 't':
			x.c, x.n = '\t', n+m
		}
	case r.v[i] == '\\' && c != '/':
		x.slashes, x.form = n-len("u0022"), 'u'
	case level > 0:
		x.form = '%'
	}
	if x.c == 0 && n > 0 {
		x.c = 'x' // a zero byte ends no text
	}
	return x
}

// charBefore returns the character that ends before v[i], and one of no
// bytes when none of up to 10 bytes is there.
func (r *authReader) charBefore(i int) authChar {
	for n := min(i, 10); n > 0; n-- {
		if x := r.char(i - n); x.n == n {
			return x
		}
	}
	return authChar{}
}

// isQuote reports whether c is a quote.
func isQuote(c rune) bool { return c == '"' || c == '\'' || c == '`' }

// isLineEnd reports whether c ends a line.
func isLineEnd(c rune) bool { return c == '\n' || c == '\r' }

// opens reports whether x can open a text in quotes: it is a quote, and its
// backslashes are those of a text that is escaped a few times: 0, 1, 3, 7,
// or 15. So a text has few kinds of quotes, and each is looked for in vain
// once.
func (x authChar) opens() bool {
	return isQuote(x.c) && x.slashes <= 15 && x.slashes&(x.slashes+1) == 0
}

// closedBy reports whether y closes the text that the quote x opened: it is
// the same quote, written in the same way. A quote inside the text has more
// backslashes.
func (x authChar) closedBy(y authChar) bool {
	return x.n > 0 && x.c == y.c && x.form == y.form && y.slashes%(2*(x.slashes+1)) == x.slashes
}

// quoteEnd returns the end of the text at v[i] that the quote q opened, and
// the place after the quote that closes it, or the end again for none. A
// line end closes the text too, as no header goes past it, but in a
// parameter (param) a folded line goes on. An escaped line end counts by its
// backslashes: in "CORP\\rossi" there is none.
func (r *authReader) quoteEnd(i int, q authChar, param bool) (end, after int) {
	escaped := q.slashes + 1
	if param {
		escaped /= 2 // the quotes of a parameter are escaped once more than its line
	}
	first := -1 // the first line end
	for {
		x := r.char(i)
		switch {
		case x.n == 0:
			if first >= 0 {
				i = first
			}
			return i, i
		case q.closedBy(x):
			return i, i + x.n
		case isLineEnd(x.c) && (x.slashes == 0 || escaped > 0 && x.slashes%(2*(q.slashes+1)) == escaped):
			if first < 0 {
				first = i
			}
			next, folded := r.fold(i)
			if !param || !folded {
				return first, first
			}
			i = next
			continue
		}
		i += x.n
	}
}

// fold returns the place after the line end at v[i], and true when the next
// line starts with a blank, as a folded header does.
func (r *authReader) fold(i int) (at int, folded bool) {
	x := r.char(i)
	at = i + x.n
	if y := r.char(at); x.c == '\r' && y.c == '\n' {
		at += y.n
	}
	x = r.char(at)
	return at, x.c == ' ' || x.c == '\t'
}

// blanks returns the first place from i on that holds no blank, and whether
// a folded line is before it.
func (r *authReader) blanks(i int) (at int, folded bool) {
	for {
		x := r.char(i)
		if isLineEnd(x.c) {
			next, ok := r.fold(i)
			if !ok {
				return i, folded
			}
			i, folded = next, true
			continue
		}
		if !unicode.IsSpace(x.c) {
			return i, folded
		}
		i += x.n
	}
}

// lines returns the first place from i on that holds no blank and no line
// end.
func (r *authReader) lines(i int) int {
	for {
		x := r.char(i)
		if !unicode.IsSpace(x.c) {
			return i
		}
		i += x.n
	}
}

// word returns the end of the word that starts at v[i].
func (r *authReader) word(i int) int {
	for {
		x := r.char(i)
		if x.n == 0 || r.endsWord(x, i+x.n) {
			return i
		}
		i += x.n
	}
}

// endsWord reports whether x, the character before v[i], ends a word: a
// blank, a quote, < or >, or a mark outside ASCII, but no apostrophe or
// mark that a letter follows (endsLink).
func (r *authReader) endsWord(x authChar, i int) bool {
	if x.c == '\\' {
		return false
	}
	return isQuote(x.c) && x.slashes > 0 || endsLink(r.v, x.c, i)
}

// decoded returns the text of v from from up to to, one byte for each
// character, and the place in v of each byte and of the end.
func (r *authReader) decoded(from, to int) (text string, places []int) {
	var b []byte
	at := from
	for at < to {
		x := r.char(at)
		if x.n == 0 {
			break
		}
		c := x.c
		switch {
		case c < utf8.RuneSelf:
		case unicode.IsSpace(c):
			c = ' '
		default:
			c = 0x7f
		}
		b, places = utf8.AppendRune(b, c), append(places, at)
		at += x.n
	}
	return string(b), append(places, at)
}
