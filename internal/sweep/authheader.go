package sweep

import "strings"

// The authorization headers of an HTTP request (Q-020.AC-02): a field
// that has the name of one holds a secret (nameKind), and in a text the
// credential after such a name is cut out, as a token is.

// authNames are the names of the headers, in lower case. Only the whole
// name counts: payment_authorization is no header.
var authNames = [...]string{"authorization", "proxy-authorization", "http_authorization"}

// authSchemes are the usual schemes of a credential, in lower case: a
// text keeps them. Any other word before a credential is cut out with
// it, as it can be a part of the secret.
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

// authSpans returns the credentials that v, a text, holds after the name
// of an authorization header, in no order. It looks for the z of the name
// first: the letter is rare, so a text without the name costs almost
// nothing.
func authSpans(v string) []span {
	const word, z = "authorization", 7
	var out []span
	for _, c := range [...]byte{'z', 'Z'} {
		for at := 0; ; {
			i := strings.IndexByte(v[at:], c)
			if i < 0 {
				break
			}
			at += i + 1
			start := at - 1 - z
			end := start + len(word)
			if start < 0 || end > len(v) || !strings.EqualFold(v[start:end], word) {
				continue
			}
			for _, n := range authNames {
				if s := end - len(n); s >= 0 && strings.EqualFold(v[s:end], n) && startsName(v, s) {
					if from, to := authValue(v, s, end); from < to {
						out = append(out, span{start: from, end: to, kind: kindToken})
					}
				}
			}
		}
	}
	return out
}

// startsName reports whether a name can start at v[i]: no name goes on
// before it. The letter of an escape, as in \r\nAuthorization, is none.
func startsName(v string, i int) bool {
	if i == 0 {
		return true
	}
	p := v[i-1]
	if i > 1 && v[i-2] == '\\' && (p == 'n' || p == 'r' || p == 't') {
		return true
	}
	return !isLetter(p) && !isDigit(p) && p != '_' && p != '-'
}

// authValue returns the part of v that holds the credential of the header
// whose name is v[start:end], an empty one for none. It reads the forms in
// which a log writes a header: Name: value, also inside quotes,
// "Name":"value", and [Name] => value.
func authValue(v string, start, end int) (from, to int) {
	i, key := end, false
	if n := slashes(v, i); quoteAt(v, i+n) {
		i, key = i+n+1, true
	}
	if i < len(v) && v[i] == ']' {
		i, key = i+1, true
	}
	i = skipBlanks(v, i)
	switch {
	case strings.HasPrefix(v[i:], "::"): // a class, as in PHP code
		return 0, 0
	case strings.HasPrefix(v[i:], ":"):
		i++
	case strings.HasPrefix(v[i:], "=>"):
		i += 2
	default:
		return 0, 0
	}
	i = skipBlanks(v, i)
	if !key && start > 0 && quoteAt(v, start-1) {
		// The quotes are around the whole header.
		if to, closed := quoteEnd(v, i, v[start-1], slashesBefore(v, start-1)); closed {
			return credential(v, i, to)
		}
	}
	if i < len(v) && v[i] == '[' { // a list of values
		if j := skipBlanks(v, i+1); quoteAt(v, j+slashes(v, j)) {
			i = j
		}
	}
	if n := slashes(v, i); quoteAt(v, i+n) {
		to, _ := quoteEnd(v, i+n+1, v[i+n], n)
		return credential(v, i+n+1, to)
	}
	return credential(v, i, bareEnd(v, i))
}

// credential returns the part of v[from:to], the value of a header, that
// is its credential: the value without its scheme. It is empty for a
// scheme alone, a flag (Q-020 D-01), and plain words, as in
// "Authorization: pending".
func credential(v string, from, to int) (int, int) {
	from = skipBlanks(v[:to], from)
	val := strings.TrimRight(v[from:to], " \t")
	to = from + len(val)
	first := val
	if i := strings.IndexAny(val, " \t"); i >= 0 {
		first = val[:i]
	}
	if authSchemes[strings.ToLower(first)] {
		return skipBlanks(v[:to], from+len(first)), to
	}
	if flags[val] {
		return 0, 0
	}
	for _, w := range strings.Fields(val) {
		if !plainWord(w) {
			return from, to
		}
	}
	return 0, 0
}

// plainWord reports whether w is a word of a sentence and no secret:
// under 16 small letters, the first maybe a capital, with - or _ among
// them and punctuation after them.
func plainWord(w string) bool {
	w = strings.TrimRight(w, wordEnds)
	for i := 0; i < len(w); i++ {
		if !isLower(w[i]) && w[i] != '-' && w[i] != '_' && (i > 0 || !isUpper(w[i])) {
			return false
		}
	}
	return len(w) < 16
}

// wordEnds is the punctuation that can follow a value in a text and ends
// no credential.
const wordEnds = ".,;:!?)]}"

// bareEnd returns the end of the value of a header that starts at v[i]
// with no quotes around it: its first word, the next one when the first is
// a scheme or the next one can be a secret, and, where the last of them is
// a parameter (Signature=...), each parameter after a comma.
func bareEnd(v string, i int) int {
	from, end := i, bareWord(v, i)
	if next := skipBlanks(v, end); next > end {
		if e := bareWord(v, next); authSchemes[strings.ToLower(v[from:end])] || !plainWord(v[next:e]) {
			from, end = next, e
		}
	}
	for end > from && isParam(v[from:end]) && (v[end-1] == ',' || v[end-1] == ';') {
		next := skipBlanks(v, end)
		e := bareWord(v, next)
		if !isParam(v[next:e]) {
			break
		}
		from, end = next, e
	}
	return i + len(strings.TrimRight(v[i:end], wordEnds))
}

// isParam reports whether w starts with the name of a parameter and =.
func isParam(w string) bool {
	name, _, ok := strings.Cut(w, "=")
	if !ok || name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		if !isLetter(name[i]) && !isDigit(name[i]) && name[i] != '_' && name[i] != '-' {
			return false
		}
	}
	return true
}

// bareWord returns the end of the word that starts at v[i]: the next
// space, control character, quote, < or >, byte outside ASCII, or escape
// of a JSON text other than \/ and \u. The quotes around the value of a
// parameter, as in realm="My shop", are part of the word.
func bareWord(v string, i int) int {
	from := i
	for i < len(v) {
		c := v[i]
		if c <= ' ' || c >= 0x7f || c == '<' || c == '>' {
			return i
		}
		n := slashes(v, i)
		if n == 0 && !quoteAt(v, i) {
			i++
			continue
		}
		q := i + n
		if q < len(v) && (v[q] == '/' || v[q] == 'u') {
			i = q + 1
			continue
		}
		word := v[from:i]
		if !quoteAt(v, q) || !isParam(word) || strings.IndexByte(word, '=') != len(word)-1 || !opensValue(v, q+1) {
			return i
		}
		end, closed := quoteEnd(v, q+1, v[q], n)
		if !closed {
			return end
		}
		i = end + n + 1
	}
	return i
}

// opensValue reports whether the value of a parameter goes on at v[i],
// after a quote. Else the quote closes a text around the header, as after
// the = that ends a base64 credential.
func opensValue(v string, i int) bool {
	if n := slashes(v, i); n > 0 {
		return quoteAt(v, i+n)
	}
	return i < len(v) && v[i] > ' ' && !strings.ContainsRune(wordEnds, rune(v[i]))
}

// quoteEnd returns the end of the text at v[i] that a quote q with n
// backslashes before it opened, and true when the same quote closes it. A
// quote inside the text has more backslashes. A line end, also an escaped
// one, ends the text too: no header goes past it.
func quoteEnd(v string, i int, q byte, n int) (int, bool) {
	level := 2 * (n + 1) // the backslashes that write one backslash of the text
	for ; i < len(v); i++ {
		s := slashes(v, i)
		i += s
		switch {
		case i == len(v) || v[i] == '\r' || v[i] == '\n':
			return i, false
		case v[i] == q && s%level == n:
			return i - n, true
		case (v[i] == 'r' || v[i] == 'n') && s%level == n+1:
			return i - s%level, false
		}
	}
	return len(v), false
}

// slashes returns the number of backslashes that start at v[i].
func slashes(v string, i int) int {
	n := 0
	for i+n < len(v) && v[i+n] == '\\' {
		n++
	}
	return n
}

// slashesBefore returns the number of backslashes that end before v[i].
func slashesBefore(v string, i int) int {
	n := 0
	for i-n > 0 && v[i-n-1] == '\\' {
		n++
	}
	return n
}

// quoteAt reports whether v holds a quote at i.
func quoteAt(v string, i int) bool {
	return i < len(v) && (v[i] == '"' || v[i] == '\'' || v[i] == '`')
}

// skipBlanks returns the first index from i on that holds no space or tab.
func skipBlanks(v string, i int) int {
	for i < len(v) && (v[i] == ' ' || v[i] == '\t') {
		i++
	}
	return i
}
