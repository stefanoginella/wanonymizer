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
// The reading of a text has three steps. (1) What stands around the name
// says whether a value of the header comes for sure (way): a strong sign.
// Else only a known scheme with a word that can be a secret after it counts.
// (2) After a known scheme comes the credential: all its parameters, or one
// word (schemed). (3) With no scheme, a value that is set off from the text
// is the credential as a whole, and in a plain text only a word that can be
// a secret is (plain). A variable or a call in code is no credential.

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
			if s := end - len(n); s >= i && strings.EqualFold(v[s:end], n) && startsName(v, s, end) {
				return s, end
			}
		}
	}
	return -1, -1
}

// startsName reports whether v[i:end] is the whole name of a header: no name
// goes on before it, and it is no parameter of a link, which has a = right
// after its name and which link.go reads. The last character of an escape,
// as in \r\nAuthorization or %20Authorization, is no part of a name.
func startsName(v string, i, end int) bool {
	if i == 0 {
		return true
	}
	r := authReader{v: v, level: maxLinkLevel}
	if before, _ := r.decoded(max(0, i-maxBefore), i); reParamMark.MatchString(before) {
		eq := r.char(end)
		return eq.c != '=' || r.char(end+eq.n).c == '>'
	}
	p := v[i-1]
	if i > 1 && v[i-2] == '\\' && (p == 'n' || p == 'r' || p == 't') {
		return true
	}
	if x := r.charBefore(i); x.n > 1 {
		return !unicode.IsLetter(x.c)
	}
	return !isAlnum(rune(p)) && p != '_' && p != '-'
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
	// reBefore is what stands before the name of a header: the start of its
	// tag (1), the key of a pair of name and value (2), a call that sets a
	// header (3), and code, where a name with no quotes is a property (4) or
	// a variable (5).
	reBefore = regexp.MustCompile("(?is)(?:(<(?:[\\w.-]+:)?)|(\\b(?:name|key|header)[\"'`]?\\s*(?:=>?|:)\\s*[\"'`]?)" +
		"|(\\b(?:\\w*header\\w*|set|append|add)\\s*\\(\\s*[\"'`]?)|([{,]\\s*)|([.$]|\\b(?:var|let|const)\\s+))$")
	// reReads is the start of a call that sets no header.
	reReads = regexp.MustCompile(`(?i)^(?:get|has|is|remove|delete|unset)`)
	// reParamMark is what stands before the name of a parameter of a link.
	reParamMark = regexp.MustCompile(`(?i)(?:[?&#]|&(?:amp|#0*38|#x26);)$`)
	// reCell is the end of the cell or the term that holds a name and the
	// start of the one that holds its value.
	reCell = regexp.MustCompile(`(?i)</t[hd]>\s*<td\b|</dt>\s*<dd\b`)
	// reQuotedKey is what comes after a text in quotes that is the name of
	// another value, and reKey is such a name with no quotes, as PHP
	// prints it.
	reQuotedKey = regexp.MustCompile(`^\]?\s*(?:=>|:)`)
	reKey       = regexp.MustCompile(`^\[?[\w.$-]+\]?\s*=>`)
	// reTags is one tag or more, but no code, and reBlock is a tag that ends
	// a line of the page.
	reTags  = regexp.MustCompile(`^(?:<[^<>?%][^<>]*>\s*)+`)
	reBlock = regexp.MustCompile(`(?i)</?(?:p|div|h\d|[uod]l|li|d[td]|t[rhd]|table|br|hr|pre|section|!--)\b`)
	// reVar is a variable or a placeholder in code, and reVarStart is its
	// start. reCode is also the start of a call.
	reVar      = regexp.MustCompile(`[$%]\{[^{}]*\}|\{\$[^{}]*\}|\{\{[^{}]*\}\}|%(?:\d\$)?s\b|\$[A-Za-z_]+\d?[A-Za-z_]*(?:(?:->|::)\w+|\[[^\]]*\])*\b`)
	reVarStart = regexp.MustCompile(`^(?:[$%]\{|\{[{$]|%(?:\d\$)?s\b|\$[A-Za-z_]+\d?[A-Za-z_]*\b)`)
	reCode     = regexp.MustCompile(`^(?:[$%]\{|\{[{$]|\$[A-Za-z_]+\d?[A-Za-z_]*\b|new\s|[A-Za-z_]\w*(?:(?:->|::|\.)\w+)*\()`)
	// reJoin is what comes after a text in quotes in code that joins it with
	// a variable, and reJoined is a quote that ends such a text, also one
	// that a parameter opens: 'Digest username="' + name.
	reJoin   = regexp.MustCompile(`^\s*(?:[+.]|\|\|)`)
	reJoined = regexp.MustCompile("^[\"'`]([\"'`])?\\s*[+.]")
	// reField and reAssigned are the variable that code gives a property.
	reField    = regexp.MustCompile(`^[A-Za-z_$][A-Za-z_$.]*\d?[A-Za-z_$.]*\s*[,;})]`)
	reAssigned = regexp.MustCompile(`^[A-Za-z_$][A-Za-z_$.]*\d?[A-Za-z_$.]*[ \t]*(?:[,;})\r\n]|$)`)
	// reKeptText is a whole value that is no credential: a number, null, or
	// a link. (A flag is one too.)
	reKeptText = regexp.MustCompile(`(?is)^(?:[+-]?\d[\d.,]*|null|[a-z][a-z0-9+.-]*:(?:\\*/){2}\S*|[^\pL\pN]*)$`)
	// reBraced is a single word in braces, and no object.
	reBraced = regexp.MustCompile(`^\{[^{}:=,]*\}$`)
	// reShortcode is a shortcode after its [: no comma is between its
	// attributes, as it is between the parameters of a credential.
	reShortcode = regexp.MustCompile(`^(?:/|[\w-]+(?:\s+[\w-]+=(?:"[^"]*"|'[^']*'|[^\s"',=\]]+))+\s*/?\])`)
	// rePlace is a placeholder, or a credential, in < and >.
	rePlace    = regexp.MustCompile(`^<[^<>\s/]+>`)
	reTimeWord = regexp.MustCompile(`^(?i:` + reDateTime + `)`)
)

// maxWay bounds the bytes between a name and its value, maxBefore those
// that are read before a name, and maxItem those that are read of the text
// at or after a value.
const (
	maxWay    = 1024
	maxBefore = 48
	maxItem   = 64
)

// authPlace is where the value of a header stands, by what is around its
// name.
type authPlace struct {
	at       int
	strong   bool           // a value comes; else only a scheme shows that one does
	key      bool           // the name is in quotes: a value with none is code or a number
	apart    bool           // the name is in brackets, as PHP prints it
	list     bool           // the value is an element of a list
	square   bool           // the list is one in square brackets
	numbered bool           // the position of the element stands before it
	dump     bool           // var_dump() wrote the value: quotes in it are not escaped
	newLine  bool           // the value is not on the line of the name
	variable *regexp.Regexp // the variable that can be the value in code, or nil
	quote    authChar       // the quote that opened the text that the value is in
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
		text, places := r.decoded(at, at+2*maxItem)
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
	before, _ := r.decoded(max(0, start-maxBefore), start)
	b := reBefore.FindStringSubmatchIndex(before)
	is := func(group int) bool { return b != nil && b[2*group] >= 0 }

	way, closing, pair, sign := text[:m[1]], text[m[2]:m[3]], m[6] >= 0, ""
	if m[4] >= 0 {
		sign = text[m[4]:m[5]]
	}
	p := authPlace{
		at: places[m[1]], key: closing != "" && isQuote(rune(closing[0])), apart: closing == "]",
		list: m[8] >= 0, square: m[8] >= 0 && text[m[8]] == '[', numbered: m[10] >= 0,
		dump: strings.Contains(way, "string("), newLine: strings.Contains(way, "\n") && !reCell.MatchString(way),
	}
	switch {
	case (sign == ":" || sign == "=") && strings.HasPrefix(text[m[5]:], sign):
		return p, false // a class or a comparison in code
	case sign == ":" || sign == "=" || sign == "=>":
		// In code, .name:x is a condition or a style.
		p.strong = !strings.HasSuffix(way, ":") || strings.TrimRight(before, ".#") == before
	case sign == ";": // serialized data
		p.strong = p.list || strings.Contains(way, "s:")
		if p.numbered && !p.list { // the next element of a list of names
			return p, false
		}
	case pair:
		p.strong = is(2)
	case sign == ",":
		p.strong = p.key && is(3) && !reReads.MatchString(before[b[0]:])
	default:
		p.strong = closing == ">" && is(1) || reCell.MatchString(way)
	}
	if !p.strong && !strings.Contains(way, "<") && (!p.key || !pair && sign == "") {
		return p, false
	}
	r.level = 0
	for _, at := range places[:m[1]] {
		_, level, _ := linkChar(r.v, at)
		r.level = max(r.level, level)
	}
	switch {
	case p.key:
	case is(4) && sign == ":":
		p.variable = reField
	case is(5) && sign == "=":
		p.variable = reAssigned
	default:
		if x := r.charBefore(start); isQuote(x.c) {
			p.quote = x
		}
	}
	return p, true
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
		return r.quoted(p, x, next)
	}
	if x.n == 0 || p.at >= next || strings.ContainsRune("}]),;", x.c) || p.list && x.c == '(' || r.startsKey(p.at) {
		return -1
	}
	if _, known := r.scheme(p.at); p.square && !known {
		if text, _ := r.decoded(p.at, p.at+maxWay); reShortcode.MatchString(text) {
			return -1
		}
	}
	ahead, _ := r.decoded(p.at, p.at+maxItem)
	quoted, joined := -1, false // the end of the text in quotes that the header starts
	if p.quote.opens() {
		if end, after := r.quoteEnd(p.at, p.quote, nil); after > end {
			quoted, joined = end, r.joined(end, after)
		}
	}
	if at, to, ok := r.schemed(p, p.at, next); ok {
		if at < to {
			to = max(to, quoted)
			r.cut(at, to)
		}
		return r.second(p, to, next)
	}
	if !p.strong || p.key || reCode.MatchString(ahead) || p.variable != nil && p.variable.MatchString(ahead) {
		return -1
	}
	if quoted < 0 {
		r.v = r.v[:next]
	}
	switch {
	case x.c == '{': // an object, but for a single word
		to := trimText(r.v, p.at, r.word(p.at), nil)
		if word := r.v[p.at:to]; secretWord(word) && reBraced.MatchString(word) {
			r.cut(p.at, to)
		}
		return to
	case p.apart || p.numbered:
		end := r.whole(p.at)
		if !staysWhole(r.v[p.at:end]) {
			r.cut(p.at, end)
		}
		return end
	case quoted >= 0:
		if text := r.v[p.at:quoted]; !joined && !staysWhole(text) && holdsSecret(text) {
			r.cut(p.at, quoted)
		}
	default:
		r.plain(p)
	}
	return -1
}

// quoted reads the value at p that the quote x opens, as value does.
func (r *authReader) quoted(p authPlace, x authChar, next int) int {
	from := p.at + x.n
	end, after := r.quoteEnd(from, x, nil)
	if tail, _ := r.decoded(after, after+maxItem); after > end && reQuotedKey.MatchString(tail) {
		return -1
	}
	p.key, p.quote = false, x
	if p.dump {
		p.quote = authChar{}
	}
	at, to, ok := r.schemed(p, from, next)
	switch text := r.v[from:end]; {
	case ok && at < to:
		r.cut(at, max(to, end))
		return max(to, after)
	case !ok && p.strong && !r.joined(end, after) && !staysWhole(text):
		r.cut(from, end)
	}
	return after
}

// joined reports whether code joins the text in quotes that ends at v[end],
// before the quote that ends at v[after], with what comes next, so that it
// is only the scheme: 'AcmeKey ' . $key.
func (r *authReader) joined(end, after int) bool {
	tail, _ := r.decoded(after, after+maxItem)
	return after > end && r.v[end-1] == ' ' && reJoin.MatchString(tail)
}

// schemed returns the place of the credential in the value at v[i], without
// its scheme, and false when neither a known scheme nor a parameter shows
// one. The credential is empty where the scheme stands alone or before a
// variable. Where p has no strong sign, or a name in quotes and a value with
// none, only a word that can be a secret is a credential.
func (r *authReader) schemed(p authPlace, i, next int) (from, to int, ok bool) {
	weak := !p.strong || p.key
	from, end, folded := i, i, false
	for {
		e, known := r.scheme(from)
		if !known {
			break
		}
		end, ok = e, true
		if from, folded = r.blanks(end); from == end {
			break
		}
	}
	if !ok {
		if weak {
			return 0, 0, false
		}
		return r.otherScheme(p, i, next)
	}
	none := from
	x := r.char(from)
	if weak && folded || from == end && x.c != '<' {
		return none, none, true
	}
	digits := false // only a word with digits is a credential
	if x.c == '<' { // tags, with the credential after them, or a placeholder
		text, places := r.decoded(from, min(max(from, next), from+maxWay))
		if place := rePlace.FindString(text); secretWord(place) && holdsDigit(place) {
			return from, places[len(place)], true
		}
		tags := reTags.FindString(text)
		from = places[len(tags)]
		if _, known := r.scheme(from); known && tags != "" {
			return r.schemed(p, from, next)
		}
		c := r.char(r.word(from)).c
		digits = reBlock.MatchString(tags)
		weak = weak || c != '<' && c != 0 && !isLineEnd(c)
		if x = r.char(from); tags == "" {
			return none, none, true
		}
	}
	if isQuote(x.c) {
		if p.quote.closedBy(x) || !r.opensCredential(from, x) {
			return none, none, true
		}
		from += x.n
		to, _ = r.quoteEnd(from, x, &p.quote)
	} else {
		if to, ok = r.params(from, p.quote); ok && !digits {
			return from, to, true
		}
		if to = r.word(from); to == from || from == next || folded && (r.v[to-1] == ':' || r.startsKey(from)) {
			return none, none, true // nothing, or the next header
		}
		to = trimText(r.v, from, to, nil)
	}
	ahead, _ := r.decoded(from, from+maxItem)
	word := r.v[from:to]
	switch {
	case reVarStart.MatchString(ahead), !strings.ContainsFunc(word, isWordChar),
		(weak || strings.ContainsRune("{[(", x.c)) && !secretWord(word), digits && (!secretWord(word) || !holdsDigit(word)):
		return none, none, true
	}
	return from, to, true
}

// otherScheme is schemed for a value with no known scheme: parameters show
// the credential, alone or after one word, the scheme.
func (r *authReader) otherScheme(p authPlace, from, next int) (at, to int, ok bool) {
	if v := r.v; from < next { // not behind the next name
		r.v = v[:next]
		defer func() { r.v = v }()
	}
	if to, ok = r.params(from, p.quote); ok {
		return from, to, true
	}
	end := r.word(from)
	if at, _ = r.blanks(end); at == end || r.v[end-1] == ',' {
		return 0, 0, false
	}
	if to, ok = r.params(at, p.quote); ok && secretWord(r.v[from:end]) {
		at = from // the scheme stays, but for one that can be a secret
	}
	return at, to, ok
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
func (r *authReader) second(p authPlace, i, next int) int {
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
		from, to, _ := r.schemed(p, at, next)
		r.cut(from, to)
		i = to
	}
}

// params returns the end of the parameters that start at v[i], such as
// username="bob", response="9f86", and false when none starts there. A
// comma, a semicolon, blanks, or a folded line separates two of them. Where
// no parameter holds a value but a variable, the end is i. The = at the end
// of a credential in base64 is no parameter. outer is the quote around the
// header.
func (r *authReader) params(i int, outer authChar) (end int, ok bool) {
	end = i
	code := false // a parameter is empty or gets its value from code
	for at := i; ; at = r.separators(end) {
		from := at
		for x := r.char(at); isAlnum(x.c) || x.c != 0 && strings.ContainsRune("_-.*", x.c); x = r.char(at) {
			at += x.n
		}
		eq, _ := r.blanks(at)
		x := r.char(eq)
		if at == from || x.c != '=' {
			break
		}
		value := eq + x.n
		after, _ := r.blanks(value)
		if c := r.char(after).c; eq > at || isQuote(c) || c == ',' || c == ';' {
			value = after
		}
		x = r.char(value)
		start, to := value, value
		if isQuote(x.c) {
			opens, joined := r.opensValue(value, x, outer, from == i && secretWord(r.v[from:at]))
			code = code || joined
			if !opens {
				break
			}
			start += x.n
			to, after = r.quoteEnd(start, x, &outer)
			code = code || to == start
		} else {
			for x.c != '=' && x.n > 0 && x.c != ',' && !r.endsWord(x, to+x.n) || to > start && x.c == '=' {
				to += x.n
				x = r.char(to)
			}
			if after = to; to == start && x.c != ',' && x.c != ';' {
				break
			}
		}
		end = after
		if ahead, _ := r.decoded(start, min(to, start+maxItem)); reVarStart.MatchString(ahead) {
			code = true
		} else if to > start {
			ok = true
		}
	}
	if !ok && code {
		return i, true
	}
	return end, ok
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
// parameter, opens its value, and whether code joins the text that ends
// there with a variable. x opens none when it closes the text around the
// header: the quote outer, or, where the = can end a credential in base64
// (padded), one that no end of a parameter comes after.
func (r *authReader) opensValue(i int, x, outer authChar, padded bool) (opens, joined bool) {
	next := r.char(i + x.n)
	ahead, _ := r.decoded(i, i+maxItem)
	m := reJoined.FindStringSubmatchIndex(ahead)
	switch {
	case !x.opens():
		return false, false
	case m != nil && (m[2] >= 0 || outer.closedBy(x)):
		return false, true
	case isAlnum(next.c) || next.c >= utf8.RuneSelf && unicode.IsLetter(next.c), next.slashes > 0 && isQuote(next.c), x.closedBy(next) && !outer.closedBy(x):
		return true, false
	}
	end, after := r.quoteEnd(i+x.n, x, &outer)
	c := r.char(after).c
	return after > end && !isAlnum(c) && (!padded && !outer.closedBy(x) || c <= ' ' || c == ',' || c == ';'), false
}

// opensCredential reports whether the quote x at v[i], after a scheme, opens
// the credential. Else it closes a text around the header, as in "Bearer ".
func (r *authReader) opensCredential(i int, x authChar) bool {
	next := r.char(i + x.n)
	return x.opens() && next.c > ' ' && !isQuote(next.c) && !strings.ContainsRune(wordEnds+"+<>", next.c)
}

// whole returns the end of a value that is set off from the text and has no
// quotes: the rest of its line, up to a quote, a tag, or the next name in
// brackets.
func (r *authReader) whole(i int) int {
	from, blank := i, false
	for {
		x := r.char(i)
		if x.n == 0 || isLineEnd(x.c) || isQuote(x.c) || x.c == '<' || blank && x.c == '[' && r.startsKey(i) {
			return trimText(r.v, from, from+len(strings.TrimRight(r.v[from:i], " \t")), nil)
		}
		blank = x.c == ' '
		i += x.n
	}
}

// startsKey reports whether a name with no quotes and its => start at v[i].
func (r *authReader) startsKey(i int) bool {
	ahead, _ := r.decoded(i, i+maxItem)
	return reKey.MatchString(ahead)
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
// date, a link, and a variable are none.
func secretWord(w string) bool {
	core := strings.Trim(reVar.ReplaceAllString(w, ""), wordEnds+"([{*<>")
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

// holdsSecret reports whether a word of text can be a secret.
func holdsSecret(text string) bool {
	return slices.ContainsFunc(strings.Fields(reVar.ReplaceAllString(text, "")), secretWord)
}

// holdsDigit reports whether w holds a digit.
func holdsDigit(w string) bool { return strings.ContainsFunc(w, unicode.IsDigit) }

// isWordChar reports whether c is a letter or a digit.
func isWordChar(c rune) bool { return unicode.IsLetter(c) || unicode.IsDigit(c) }

// staysWhole reports whether v, a value that is set off from the text, is
// no credential: a flag (Q-020 D-01), a number, null, a link, or a variable,
// also after a scheme, a word with no digit.
func staysWhole(v string) bool {
	v = strings.TrimSpace(v)
	if flags[v] || reKeptText.MatchString(v) {
		return true
	}
	at := reVar.FindStringIndex(v)
	if at == nil || at[0] > 0 && v[at[0]-1] != ' ' {
		return false
	}
	rest := strings.TrimSpace(reVar.ReplaceAllString(v, ""))
	return !holdsSecret(rest) || !strings.ContainsAny(rest, " 0123456789")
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
			if isQuote(e) { // &amp;quot; is in a text that &quot; opened
				x.slashes = 1<<min(strings.Count(r.v[i:at], "amp"), 5) - 1
			}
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
	case r.v[i] == '\\' && c != '/' || isQuote(c) && strings.Contains(r.v[i:i+n], "u00"):
		x.slashes, x.form = (n-len("u0022"))/(2*level+1), 'u'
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
// line end closes the text too, as no header goes past it. outer is not nil
// in a parameter: there a folded line goes on, and the quote outer, which
// is around the header, ends the text. An escaped line end counts by its
// backslashes: in "CORP\\rossi" there is none.
func (r *authReader) quoteEnd(i int, q authChar, outer *authChar) (end, after int) {
	escaped := q.slashes + 1
	if outer != nil {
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
		case outer != nil && outer.closedBy(x):
			return i, i
		case isLineEnd(x.c) && (x.slashes == 0 || escaped > 0 && x.slashes%(2*(q.slashes+1)) == escaped):
			if first < 0 {
				first = i
			}
			next, folded := r.fold(i)
			if outer == nil || !folded {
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
// mark that a letter follows (endsText).
func (r *authReader) endsWord(x authChar, i int) bool {
	if x.c == '\\' {
		return false
	}
	return isQuote(x.c) && x.slashes > 0 || endsText(r.v, x.c, i)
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
