package sweep

import (
	"crypto/sha256"
	"net/netip"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The IP addresses that a host name holds with a hyphen between all
// their parts (Q-021 D-05, D-06), as an internet provider names the
// computer of a customer: host-81-2-69-142.example.net. Only the address
// is a span. The words before it and the domain stay.

// maxHostName is the most bytes of a host name (RFC 1035).
const maxHostName = 253

// hostSpans returns the addresses of part that a host name holds with
// hyphens and for which want reports true, in order; part is a part of
// value at offset base. want gets the address in its plain form.
//
// An address ends right before the dot of a domain (hostDomain). An IPv6
// address (hostAddr6) comes before an IPv4 one (hostAddr4), as its last
// groups can look like four numbers.
//
// A name with the word version does not matter here: a version number
// has no domain after it.
func hostSpans(part string, base int, value string, want func(v string, four bool) bool) []span {
	if strings.IndexByte(part, '-') < 0 {
		return nil // most values
	}
	var out []span
	for at := 0; ; at++ {
		i := strings.IndexByte(part[at:], '.')
		if i < 0 {
			return out
		}
		at += i
		if at == 0 || !isHex(part[at-1]) {
			continue
		}
		e := base + at
		s, four := hostAddr6(value, base, e), false
		if s < 0 {
			s, four = hostAddr4(value, base, e), true
		}
		if s >= 0 && hostDomain(value, e) && want(plainAddr(value[s:e]), four) {
			out = append(out, span{start: s, end: e, kind: kindIP})
		}
	}
}

// hostAddr4 returns the start of the four numbers of 1 to 3 digits, with
// a hyphen between them, that end at e in v, or -1; it starts at from or
// after it. A letter or more numbers with hyphens can come before them
// (ip81-2-69-142, 5-81-2-69-142): the last four numbers are the address.
func hostAddr4(v string, from, e int) int {
	i := e
	for n := range 4 {
		if n > 0 {
			if i == from || v[i-1] != '-' {
				return -1
			}
			i--
		}
		end := i
		for i > from && isDigit(v[i-1]) {
			i--
		}
		if i == end || end-i > 3 {
			return -1
		}
	}
	if digitAt(v, i-1) {
		return -1
	}
	return i
}

// hostAddr6 returns the start of the IPv6 address with hyphens that ends
// at e in v, or -1; it starts at from or after it. The address is eight
// groups of 1 to 4 hex digits, or fewer with one double hyphen in the
// place of a double colon. Its first group has 4 digits, and a letter
// can come right before it, but no digit.
//
// The short form can look like words (a--b.example.com), so its first
// group must also start with 2 or 3, as every public address in use does
// (2000::/3). Of the groups that can be the first, the farthest from e
// is.
func hostAddr6(v string, from, e int) int {
	start, short := -1, false
	i := e
	for n := 1; n <= 8; n++ {
		end := i
		for i > from && isHex(v[i-1]) {
			i--
		}
		if i == end {
			break
		}
		if s := end - 4; s >= i && !digitAt(v, s-1) {
			if !short && n == 8 || short && n < 8 && (v[s] == '2' || v[s] == '3') {
				start = s
			}
		}
		if end-i > 4 || i == from || v[i-1] != '-' {
			break
		}
		i--
		if i > from && v[i-1] == '-' {
			if short {
				break
			}
			short = true
			i--
		}
	}
	return start
}

// hostDomain reports whether the dot at i in v starts a domain: two
// labels or more, of which the last one is a top-level domain and no
// file type. Another dot can end the domain, as at the end of a
// sentence, and so can a dot and a number, as in example.net.51234. A
// hyphen in the last label ends the domain too, as in the key
// host-81-2-69-142.example.net-login.
//
// A label is letters, digits, and hyphens, and v is read a second time
// with the labels that also hold _ or a letter outside ASCII. One
// reading that gives a domain is enough, so that no address stays.
func hostDomain(v string, i int) bool {
	return domainAt(v, i, false) || domainAt(v, i, true)
}

// domainAt is hostDomain for one reading of the labels: with wide, a
// label can also hold _ and letters outside ASCII.
func domainAt(v string, i int, wide bool) bool {
	last, labels := "", 0 // the last label that is no number, and its place
	for at, n := i, 1; at < len(v) && v[at] == '.'; n++ {
		end := at + 1
		for end < len(v) {
			size := labelChar(v[end:], wide)
			if size == 0 {
				break
			}
			if end += size; end-i > maxHostName {
				return false
			}
		}
		if end == at+1 {
			break
		}
		if l := v[at+1 : end]; !numberLabel(l) {
			last, labels = l, n
		}
		at = end
	}
	if labels < 2 {
		return false
	}
	if last[0] >= utf8.RuneSelf {
		return true // no file type starts with such a letter
	}
	last = strings.ToLower(last)
	if strings.HasPrefix(last, "xn--") {
		return true
	}
	end := 0
	for alnumAt(last, end) {
		end++
	}
	last = last[:end]
	for j := range len(last) {
		if !isLetter(last[j]) {
			return false // mp4, woff2
		}
	}
	return len(last) >= 2 && !fileEnding(last)
}

// labelChar returns the bytes of the first character of v, which is not
// empty, when a label can hold it (domainAt), else 0. A byte that is no
// UTF-8 is a character of a latin1 dump: a letter from 0xC0 on.
func labelChar(v string, wide bool) int {
	c := v[0]
	switch {
	case isLetter(c) || isDigit(c) || c == '-' || wide && c == '_':
		return 1
	case !wide || c < utf8.RuneSelf:
		return 0
	}
	r, n := utf8.DecodeRuneInString(v)
	if r == utf8.RuneError && n == 1 {
		r = cp1252.Rune(c)
	}
	if !unicode.IsLetter(r) && !unicode.IsMark(r) {
		return 0
	}
	return n
}

// numberLabel reports whether the label l is a number, also one with
// more text after a hyphen or _, as a date has: no domain ends so.
func numberLabel(l string) bool {
	n := 0
	for digitAt(l, n) {
		n++
	}
	return n > 0 && (n == len(l) || l[n] == '-' || l[n] == '_')
}

// domainEndings are the file types of pseudo.FileType that are also a
// top-level domain with host names of providers: those of Moldova,
// Anguilla, and Palestine, and mobi. They count as a domain, so that no
// address stays.
var domainEndings = map[string]bool{"md": true, "ai": true, "ps": true, "mobi": true}

// moreFileTypes are the file types, in lower case, that end the names of
// a site's own files and that pseudo.FileType, the types of uploads,
// does not know. A type that is also the domain of a country (pl, sh,
// rs, py, so, br) is not one of them, and a type with a digit needs no
// place here, as no top-level domain holds one.
var moreFileTypes = func() map[string]bool {
	m := map[string]bool{}
	for t := range strings.FieldsSeq("js mjs cjs jsx ts tsx vue css scss sass less map wasm php phtml phar " +
		"asp aspx jsp cgi xhtml shtml webmanifest jsonl rss atom xsl xslt xsd dtd " +
		"woff ttf otf eot ttc avifs apng cur jxl lottie swf vtt srt indd sketch glb gltf " +
		"ini conf cfg env lock bak old orig tmp temp swp part dat bin db sqlite wpress pot po pem crt cer csr " +
		"iso img dmg exe msi apk ipa deb rpm jar war lz lzma") {
		m[t] = true
	}
	return m
}()

// fileEnding reports whether t, in lower case, ends a file name and no
// domain.
func fileEnding(t string) bool {
	return moreFileTypes[t] || pseudo.FileType(t) && !domainEndings[t]
}

// plainAddr returns the address v, a span of the IP detector, in its
// plain form: one that a host name holds gets its dots or colons back,
// and the numbers of an IPv4 one lose the extra zeros at their start, as
// some providers write each number with three digits (081-002-069-142).
// Any other address stays.
func plainAddr(v string) string {
	if !inHostName(v) {
		return v
	}
	if strings.Count(v, "-") != 3 || strings.Contains(v, "--") {
		return strings.ReplaceAll(v, "-", ":")
	}
	parts := strings.Split(v, "-")
	for i, p := range parts {
		for len(p) > 1 && p[0] == '0' {
			p = p[1:]
		}
		parts[i] = p
	}
	return strings.Join(parts, ".")
}

// inHostName reports whether v, a span of the IP detector, is an address
// that a host name holds with hyphens.
func inHostName(v string) bool { return !strings.ContainsAny(v, ".:") }

// ipSpan returns the replacement of sp, a span of the IP detector in
// value, as ip does. An address that a host name holds gets the
// replacement of its plain address, of an IPv6 one in its normal form, and
// is written with hyphens too. When it shares a number with a plain
// address, it gets the numbers of its replacement but for that one.
//
// In a UNIQUE column, an address in another form than the normal one, an
// IPv6 one or one with extra zeros, is an original of its own: two host
// names that differ only in that form must stay distinct. So must the
// numbers without a shared one, which are drawn again on their own and are
// empty when no free ones are left.
func (s *Sweeper) ipSpan(value string, sp span, limit int, unique bool) string {
	orig := sp.text(value)
	if !inHostName(orig) {
		return s.ip(orig, limit, unique)
	}
	addr := netip.MustParseAddr(plainAddr(orig)).String() // the detector parsed it
	if orig != value[sp.start:sp.end] {
		if limit > 0 {
			limit++ // the number that is left out has a digit or more
		}
		draw := func(n int) (string, bool) {
			v, err := s.gen.IPAgain(addr, limit, n)
			if err != nil {
				return "", false
			}
			v = hyphens(v)
			if sp.end < sp.whole[1] {
				v = v[:strings.LastIndexByte(v, '-')+1]
			}
			if sp.start > sp.whole[0] {
				v = v[strings.IndexByte(v, '-'):]
			}
			return v, true
		}
		if !unique {
			v, _ := draw(0)
			return v
		}
		if v, ok := s.claim(uniqueIP, sha256.Sum256([]byte(uniqueIP+"\x00"+orig)), draw); ok {
			return v
		}
		return ""
	}
	owner := addr
	if hyphens(addr) != orig {
		owner = orig
	}
	return hyphens(s.ipOwned(owner, addr, limit, unique))
}

// hyphens returns the address v as a host name holds it.
func hyphens(v string) string {
	return strings.NewReplacer(".", "-", ":", "-").Replace(v)
}

// isHex reports whether c is an ASCII hex digit.
func isHex(c byte) bool {
	return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}
