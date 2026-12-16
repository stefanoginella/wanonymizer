package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The compare of M-010.AC-06 (D-04): an output dump against the M-009
// base output of the same case, read with internal/dump, token by token
// and value by value. Every token but a string value must be byte for
// byte the base's. A string value may differ only in a span where the
// base holds a realistic name of the lists before M-010, or a login,
// slug, email, or URL built from one, and the output a name of the en
// lists, or the same kind of value built from one; in an IPv4
// replacement (an address of the documentation ranges or of
// 198.18.0.0/15 in the base, of 240.0.0.0/4 or a kept documentation
// address in the output); or in a serialized s: length. Each such span is masked on both sides, and the
// masked values must be equal, so that a filler, a phone number, a
// token, an IPv6 address, a kept address, a kept value of the shape of
// a name, login, email, or URL, or any other kept byte that differs
// fails.

// The masks of the spans that the compare accepts.
const (
	maskName  = "§NAME"
	maskLogin = "§LOGIN"
	maskEmail = "§EMAIL"
	maskURL   = "§URL"
	maskIP4   = "§IP4"
)

var (
	// reBaseURL is a user URL: https://example.com and a slug, maybe cut.
	reBaseURL = regexp.MustCompile(`https://example\.com(?:/[A-Za-z0-9._~%-]*)?`)
	// reBaseEmail is an email replacement at example.com, whole or cut.
	reBaseEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@example\.com`)
	// reBaseLogin is a realistic login, slug, or nickname, whole or cut:
	// lower-case words joined by . or -, and a tag, with no word
	// character, dot, or hyphen around it.
	reBaseLogin = regexp.MustCompile(`(^|[^A-Za-z0-9._-])([a-z]+(?:[.-][a-z]+)*[.-][a-z2-7]{4,})($|[^A-Za-z0-9_-])`)
	// reBaseIP4 is a dotted quad.
	reBaseIP4 = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)
	// reSerLength is the length of a serialized string.
	reSerLength = regexp.MustCompile(`s:[0-9]+:"`)
	// reCutTail is the part of a capitalized word that a cut leaves at
	// the end of a value, after a whole name.
	reCutTail = regexp.MustCompile(`^\p{Lu}[\p{L}'’-]*$`)
	// reTag is the tag of a login; reTagPart a tag or the part of one
	// that a cut URL keeps.
	reTag     = regexp.MustCompile(`^[a-z2-7]{4,}$`)
	reTagPart = regexp.MustCompile(`^[a-z2-7]*$`)
)

// The IPv4 ranges of each side: the documentation ranges of M-003 D-07
// and 198.18.0.0/15 of M-004 D-29 in the base; in the output
// 240.0.0.0/4, or a documentation range that the input held and the
// sweep kept under an IP hint (AC-05, D-20), where the base redrew it.
var (
	docIP4Ranges = []netip.Prefix{
		netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
	}
	baseIP4Ranges = append(slices.Clone(docIP4Ranges), netip.MustParsePrefix("198.18.0.0/15"))
	newIP4Ranges  = append([]netip.Prefix{netip.MustParsePrefix("240.0.0.0/4")}, docIP4Ranges...)
)

// nameSide holds the names of one side of the compare: the names as
// written and each prefix of one, and the login forms of the given
// names and surnames (testutil.LoginForm), whole and each prefix.
type nameSide struct {
	names, namePrefixes          map[string]bool
	firstWords                   map[string]bool // the first word of each name
	words                        int             // the most words of one name
	given, givenPrefixes, surPre map[string]bool
}

// newNameSide returns the side of the lists given and surnames.
func newNameSide(given, surnames []string) *nameSide {
	s := &nameSide{names: map[string]bool{}, namePrefixes: map[string]bool{}, firstWords: map[string]bool{},
		given: map[string]bool{}, givenPrefixes: map[string]bool{}, surPre: map[string]bool{}}
	prefixes := func(set map[string]bool, v string) {
		for i := range v {
			if i > 0 {
				set[v[:i]] = true
			}
		}
		set[v] = true
	}
	for _, n := range slices.Concat(given, surnames) {
		s.names[n] = true
		prefixes(s.namePrefixes, n)
		first, _, _ := strings.Cut(n, " ")
		s.firstWords[first] = true
		s.words = max(s.words, strings.Count(n, " ")+1)
	}
	for _, n := range given {
		s.given[testutil.LoginForm(n)] = true
		prefixes(s.givenPrefixes, testutil.LoginForm(n))
	}
	for _, n := range surnames {
		prefixes(s.surPre, testutil.LoginForm(n))
	}
	return s
}

var (
	sidesOnce                    sync.Once
	baseSide, newSide, bothSides *nameSide
)

// compareSides returns the names of the base (the lists before M-010),
// of the output (the en lists of the run without --locale), and of both,
// which the masks look for on each side.
func compareSides() (base, out, both *nameSide) {
	sidesOnce.Do(func() {
		given, surnames := pseudo.GivenNames(pseudo.LocaleEN), pseudo.Surnames(pseudo.LocaleEN)
		baseSide = newNameSide(baseGivenNames, baseSurnames)
		newSide = newNameSide(given, surnames)
		bothSides = newNameSide(slices.Concat(baseGivenNames, given), slices.Concat(baseSurnames, surnames))
	})
	return baseSide, newSide, bothSides
}

// nameRun reports whether v is a run of names of the side, one space
// between two, the last one maybe cut to a prefix.
func (s *nameSide) nameRun(v string) bool {
	words := strings.Split(v, " ")
	reach := make([]bool, len(words)+1)
	reach[0] = true
	for k := range words {
		if !reach[k] {
			continue
		}
		for w := 1; w <= s.words && k+w <= len(words); w++ {
			part := strings.Join(words[k:k+w], " ")
			if k+w == len(words) && s.namePrefixes[part] {
				return true
			}
			reach[k+w] = reach[k+w] || s.names[part]
		}
	}
	return false
}

// loginName reports whether p, the name part of a login, slug, or URL
// path, whole or cut, is built from the side's names: a given name and
// a surname in their login forms with sep between them, the surname
// maybe cut, or a given name cut.
func (s *nameSide) loginName(p string, sep byte) bool {
	if s.givenPrefixes[p] {
		return true
	}
	for i := 1; i < len(p); i++ {
		if p[i] == sep && s.given[p[:i]] && (i+1 == len(p) || s.surPre[p[i+1:]]) {
			return true
		}
	}
	return false
}

// login reports whether v, a login, slug, nickname, or the local part of
// an email, whole or cut, is a name part built from the side's names, a
// dot or a hyphen, and a tag.
func (s *nameSide) login(v string) bool {
	i := strings.LastIndexAny(v, ".-")
	return i > 0 && reTag.MatchString(v[i+1:]) && s.loginName(v[:i], v[i])
}

// url reports whether v is https://example.com and a slug built from
// the side's names, maybe cut.
func (s *nameSide) url(v string) bool {
	p, ok := strings.CutPrefix(v, "https://example.com")
	if !ok || p == "" || p == "/" {
		return ok
	}
	p, ok = strings.CutPrefix(p, "/")
	if !ok {
		return false
	}
	if s.loginName(p, '-') {
		return true
	}
	i := strings.LastIndexByte(p, '-')
	return i > 0 && reTagPart.MatchString(p[i+1:]) && s.loginName(p[:i], '-')
}

// built reports whether v, a span of the mask, is built from the side's
// names.
func (s *nameSide) built(mask, v string) bool {
	switch mask {
	case maskName:
		return s.nameRun(v)
	case maskLogin:
		return s.login(v)
	case maskEmail:
		local, ok := strings.CutSuffix(v, "@example.com")
		return ok && s.login(local)
	case maskURL:
		return s.url(v)
	}
	return false
}

// span is a span of a value that the compare masks, and its mask.
type span struct{ mask, text string }

// spanMark is the first of the private-use characters (planes 15 and
// 16) that stand for the spans of a value while it is masked, the i-th
// span as spanMark+i.
const spanMark = 0xF0000

// spans holds the spans of one value, in the order of their marks.
type spans []span

// put records a span and returns its mark.
func (sp *spans) put(mask, text string) string {
	if len(*sp) > unicode.MaxRune-spanMark {
		panic("m010 compare: more spans in one value than marks")
	}
	*sp = append(*sp, span{mask, text})
	return string(rune(spanMark + len(*sp) - 1)) //nolint:gosec // G115: at most unicode.MaxRune, by the check above
}

// marked returns v with each mark replaced by its mask, and the spans
// of the marks in their order in v.
func (sp spans) marked(v string) (string, []span) {
	var b strings.Builder
	var order []span
	for _, r := range v {
		if r >= spanMark {
			s := sp[r-spanMark]
			order = append(order, s)
			b.WriteString(s.mask)
			continue
		}
		b.WriteRune(r)
	}
	return b.String(), order
}

// maskPair returns the base value b and the output value g with each
// span that the compare accepts replaced by its mask on both sides.
// A URL, email, login, or name span that is equal on both sides is a
// kept value, compared as it is; one that differs is accepted only when
// the base's is built from the lists before M-010 and the output's from
// the en lists: else the masked values get the two spans, and differ.
// IPv4 addresses are paired in order: a pair that differs is masked
// when the base's is of baseIP4Ranges and the output's of newIP4Ranges
// (240.0.0.0/4, or a kept documentation address), and an equal pair
// stays, so that a kept address must stay.
func maskPair(b, g string) (string, string) {
	if strings.ContainsFunc(b+g, func(r rune) bool { return r >= spanMark }) {
		return b, g
	}
	var bs, gs spans
	b, g = maskBuilt(b, &bs), maskBuilt(g, &gs)
	bq, gq := reBaseIP4.FindAllStringIndex(b, -1), reBaseIP4.FindAllStringIndex(g, -1)
	if len(bq) == len(gq) {
		var masked []bool
		for i := range bq {
			bi, gi := b[bq[i][0]:bq[i][1]], g[gq[i][0]:gq[i][1]]
			ba, berr := netip.ParseAddr(bi)
			ga, gerr := netip.ParseAddr(gi)
			masked = append(masked, bi != gi && berr == nil && gerr == nil &&
				slices.ContainsFunc(baseIP4Ranges, func(p netip.Prefix) bool { return p.Contains(ba) }) &&
				slices.ContainsFunc(newIP4Ranges, func(p netip.Prefix) bool { return p.Contains(ga) }))
		}
		b, g = maskAt(b, bq, masked), maskAt(g, gq, masked)
	}
	base, out, both := compareSides()
	b, g = maskNames(b, both, &bs), maskNames(g, both, &gs)
	b, bo := bs.marked(b)
	g, gso := gs.marked(g)
	b, g = reSerLength.ReplaceAllString(b, `s:§:"`), reSerLength.ReplaceAllString(g, `s:§:"`)
	if b != g {
		return b, g
	}
	for i := range bo {
		if bo[i].text != gso[i].text && (!base.built(bo[i].mask, bo[i].text) || !out.built(gso[i].mask, gso[i].text)) {
			why := " [%s %q: a kept value, or not built from the names of the %s]"
			return b + fmt.Sprintf(why, bo[i].mask, bo[i].text, "lists before M-010"),
				g + fmt.Sprintf(why, gso[i].mask, gso[i].text, "en lists")
		}
	}
	return b, g
}

// maskBuilt records the URLs, emails, and logins of v in sp, the values
// that the users rules build from a name, and returns v with their marks.
func maskBuilt(v string, sp *spans) string {
	v = reBaseURL.ReplaceAllStringFunc(v, func(m string) string { return sp.put(maskURL, m) })
	v = reBaseEmail.ReplaceAllStringFunc(v, func(m string) string { return sp.put(maskEmail, m) })
	for { // the matches of reBaseLogin share their bounds: mask until none is left
		at := reBaseLogin.FindAllStringSubmatchIndex(v, -1)
		if at == nil {
			return v
		}
		var b strings.Builder
		last := 0
		for _, m := range at {
			b.WriteString(v[last:m[4]])
			b.WriteString(sp.put(maskLogin, v[m[4]:m[5]]))
			last = m[5]
		}
		b.WriteString(v[last:])
		v = b.String()
	}
}

// maskAt replaces the spans at of v whose masked is true with maskIP4.
func maskAt(v string, at [][]int, masked []bool) string {
	var b strings.Builder
	last := 0
	for i, sp := range at {
		if !masked[i] {
			continue
		}
		b.WriteString(v[last:sp[0]])
		b.WriteString(maskIP4)
		last = sp[1]
	}
	b.WriteString(v[last:])
	return b.String()
}

// maskNames records in sp each run of names of s in v that stands as
// words, with no letter, digit, apostrophe, hyphen, or underscore right
// before or after it and one space between two names, the longest run
// first, and the cut part of a name after it at the end of v; it
// returns v with their marks.
func maskNames(v string, s *nameSide, sp *spans) string {
	type word struct{ start, end int }
	var words []word
	for i := 0; i < len(v); {
		r, n := utf8.DecodeRuneInString(v[i:])
		if !nameChar(r) {
			i += n
			continue
		}
		j := i + n
		for j < len(v) {
			r, n := utf8.DecodeRuneInString(v[j:])
			if !nameChar(r) {
				break
			}
			j += n
		}
		words = append(words, word{i, j})
		i = j
	}
	// linked reports whether word k and the next are one space apart.
	linked := func(k int) bool {
		return k+1 < len(words) && words[k+1].start == words[k].end+1 && v[words[k].end] == ' '
	}
	var b strings.Builder
	at := 0
	for i := 0; i < len(words); {
		end := i // words[i:end] is the longest run of names from word i
		if s.firstWords[v[words[i].start:words[i].end]] {
			reach := map[int]bool{i: true}
			for k := i; k < len(words) && (k == i || linked(k-1)); k++ {
				if !reach[k] {
					continue
				}
				for w := 1; w <= s.words && k+w <= len(words) && (w == 1 || linked(k+w-2)); w++ {
					if s.names[v[words[k].start:words[k+w-1].end]] {
						reach[k+w] = true
						end = max(end, k+w)
					}
				}
			}
		}
		if end == i {
			i++
			continue
		}
		stop := words[end-1].end
		if linked(end-1) && words[end].end == len(v) && reCutTail.MatchString(v[words[end].start:]) {
			stop, end = len(v), end+1
		}
		b.WriteString(v[at:words[i].start])
		b.WriteString(sp.put(maskName, v[words[i].start:stop]))
		at, i = stop, end
	}
	b.WriteString(v[at:])
	return b.String()
}

func nameChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '’' || r == '-' || r == '_'
}

// asText returns the bytes of a string value as UTF-8: as they are, or,
// when latin is true, each byte as its latin1 (cp1252) character.
func asText(b []byte, latin bool) string {
	if !latin {
		return string(b)
	}
	v, _ := testutil.DecodeName(string(b), testutil.CharsetLatin1)
	return v
}

// baseToken is one token of a dump: its type, raw bytes, and decoded
// string value; the table and column list of its INSERT, its row and
// column (-1 outside a row and for a token that is not a row value), and
// its statement's connection charset; allowed marks a value that
// M-005.AC-09 checks by its kind, not against the base (allowWooUserMeta).
type baseToken struct {
	typ      dump.TokenType
	raw      []byte
	val      []byte
	table    string
	columns  []string
	row, col int
	cs       dump.Charset
	allowed  bool
}

// dumpTokens reads every token of a dump.
func dumpTokens(t *testing.T, what string, b []byte) []baseToken {
	t.Helper()
	rd := dump.NewReader(bytes.NewReader(b), what)
	var out []baseToken
	for {
		tok, err := rd.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatalf("%s does not read back: %v", what, err)
		}
		bt := baseToken{typ: tok.Type, raw: bytes.Clone(tok.Raw), row: tok.Row, col: tok.Column, cs: tok.Stmt.Charset()}
		if tok.Stmt != nil && tok.Stmt.Class == dump.ClassInsert {
			bt.table, bt.columns = tok.Stmt.Table, tok.Stmt.Columns
		}
		if tok.Type == dump.TokString {
			bt.val = tok.Decode()
		}
		out = append(out, bt)
	}
}

// assertBaseDump fails unless got, an output dump, differs from base,
// the M-009 base output of its case, only as M-010.AC-06 allows and, for
// the billing_* user meta keys that the WooCommerce pack rules, as
// M-005.AC-09 allows (allowWooUserMeta: input is the case's input dump,
// strict its mode), and unless every serialized value of got reads whole
// with its new lengths.
func assertBaseDump(t *testing.T, what string, base, got, input []byte, strict bool) {
	t.Helper()
	bt, gt := dumpTokens(t, what+" (base)", base), dumpTokens(t, what, got)
	gt = allowWooUserMeta(t, what, bt, gt, input, strict)
	if len(bt) != len(gt) {
		t.Errorf("%s: %d tokens, the base %d", what, len(gt), len(bt))
	}
	fails := 0
	fail := func(format string, args ...any) {
		fails++
		if fails <= 10 {
			t.Errorf(what+": "+format, args...)
		}
	}
	for i := range min(len(bt), len(gt)) {
		b, g := bt[i], gt[i]
		if g.allowed {
			if b.typ != dump.TokString {
				fail("token %d, a value that AC-09 allows, is not a string value in the base: %q", i, b.raw)
			}
			continue
		}
		if b.typ == g.typ && bytes.Equal(b.raw, g.raw) {
			continue
		}
		if b.typ != dump.TokString || g.typ != dump.TokString {
			fail("token %d differs from the base outside a string value:\nbase %q\ngot  %q", i, b.raw, g.raw)
			continue
		}
		latin := !utf8.Valid(b.val) || !utf8.Valid(g.val)
		mb, mg := maskPair(asText(b.val, latin), asText(g.val, latin))
		if mb != mg {
			fail("string value %d differs from the base outside a name, an IPv4 replacement, and what is built from them:\n"+
				"base %q\ngot  %q\nmasked base %q\nmasked got  %q", i, b.val, g.val, mb, mg)
		}
	}
	if fails > 10 {
		t.Errorf("%s: and %d more tokens that differ", what, fails-10)
	}
	testutil.CheckSerializedValues(t, got)
}

var (
	// reReportIPCountsJSON and reReportIPCountsText are the counts of the
	// IP and name-hint detectors in the --report JSON and in the text
	// report.
	reReportIPCountsJSON = regexp.MustCompile(`"(ip|name_hint)": [0-9]+`)
	reReportIPCountsText = regexp.MustCompile(`\b[0-9]+ (IP|name hint)\b`)
)

// assertBaseReport fails unless got, the text report (text true) or the
// --report JSON of a run, is byte for byte the base's, but for the
// counts of the IP and name-hint detectors: an IPv4 replacement under
// an IP hint can equal its original in the base, whose 768 addresses
// held the documentation addresses that the generator's dumps hold, and
// never in 240.0.0.0/4, so that the value counts as changed now
// (M-010.AC-06: except for IPv4 replacements). assertBaseDump checks
// the values themselves.
func assertBaseReport(t *testing.T, what string, base, got []byte, text bool) {
	t.Helper()
	re, mask := reReportIPCountsJSON, []byte(`"$1": §`)
	if text {
		re, mask = reReportIPCountsText, []byte(`§ $1`)
	}
	assertSameBytes(t, what+", the IP and name-hint counts aside", re.ReplaceAll(base, mask), re.ReplaceAll(got, mask))
}
