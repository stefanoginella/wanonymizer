package main

import (
	"bytes"
	"errors"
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
// byte the base's. A string value may differ only where both sides hold
// a realistic name (of the lists before M-010 or of the en lists), a
// login, slug, email, or URL built from one, an IPv4 replacement (an
// address of the documentation ranges or of 198.18.0.0/15 in the base,
// of 240.0.0.0/4 in the output), or a serialized s: length. Each such
// span is masked on both sides, and the masked values must be equal, so
// that a filler, a phone number, a token, an IPv6 address, a kept
// address, or any other kept byte that differs fails.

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
	// reCutNameTail is a name cut at the end of a value: a part of a
	// capitalized word after a whole name.
	reCutNameTail = regexp.MustCompile(maskName + ` \p{Lu}[\p{L}'’-]*$`)
)

// The IPv4 ranges of each side: the documentation ranges of M-003 D-07
// and 198.18.0.0/15 of M-004 D-29 in the base, 240.0.0.0/4 in the output.
var (
	baseIP4Ranges = []netip.Prefix{
		netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	}
	newIP4Range = netip.MustParsePrefix("240.0.0.0/4")
)

var (
	namesOnce sync.Once
	nameRunRe *regexp.Regexp
)

// compareNames returns the regexp of a run of realistic names: of the
// lists before M-010, which the base drew from, or of the en lists of
// the run without --locale. Both sides mask the names of both lists,
// so that a name that a value keeps masks alike on each side.
func compareNames() *regexp.Regexp {
	namesOnce.Do(func() {
		l := pseudo.LocaleEN
		all := slices.Concat(baseGivenNames, baseSurnames, pseudo.GivenNames(l), pseudo.Surnames(l))
		nameRunRe = nameRun(all)
	})
	return nameRunRe
}

// nameRun returns the regexp of a run of names of list: one or more,
// one space between two, the longer names tried first.
func nameRun(list []string) *regexp.Regexp {
	list = slices.Clone(list)
	slices.SortFunc(list, func(a, b string) int { return len(b) - len(a) })
	list = slices.Compact(list)
	quoted := make([]string, len(list))
	for i, n := range list {
		quoted[i] = regexp.QuoteMeta(n)
	}
	one := "(?:" + strings.Join(quoted, "|") + ")"
	return regexp.MustCompile(one + "(?: " + one + ")*")
}

// maskPair returns the base value b and the output value g with each
// span that the compare accepts replaced by its mask on both sides.
// IPv4 addresses are paired in order: a pair that differs is masked
// when the base's is of baseIP4Ranges and the output's of 240.0.0.0/4,
// and an equal pair stays, so that a kept address must stay.
func maskPair(b, g string) (string, string) {
	b, g = maskBuilt(b), maskBuilt(g)
	bq, gq := reBaseIP4.FindAllStringIndex(b, -1), reBaseIP4.FindAllStringIndex(g, -1)
	if len(bq) == len(gq) {
		var masked []bool
		for i := range bq {
			bi, gi := b[bq[i][0]:bq[i][1]], g[gq[i][0]:gq[i][1]]
			ba, berr := netip.ParseAddr(bi)
			ga, gerr := netip.ParseAddr(gi)
			masked = append(masked, bi != gi && berr == nil && gerr == nil &&
				slices.ContainsFunc(baseIP4Ranges, func(p netip.Prefix) bool { return p.Contains(ba) }) && newIP4Range.Contains(ga))
		}
		b, g = maskAt(b, bq, masked), maskAt(g, gq, masked)
	}
	names := compareNames()
	b, g = maskNames(b, names), maskNames(g, names)
	b, g = reCutNameTail.ReplaceAllString(b, maskName), reCutNameTail.ReplaceAllString(g, maskName)
	return reSerLength.ReplaceAllString(b, `s:§:"`), reSerLength.ReplaceAllString(g, `s:§:"`)
}

// maskBuilt masks the URLs, emails, and logins of v: the values that the
// users rules build from a name.
func maskBuilt(v string) string {
	v = reBaseURL.ReplaceAllString(v, maskURL)
	v = reBaseEmail.ReplaceAllString(v, maskEmail)
	for { // the matches of reBaseLogin share their bounds: mask until none is left
		w := reBaseLogin.ReplaceAllString(v, "${1}"+maskLogin+"${3}")
		if w == v {
			return v
		}
		v = w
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

// maskNames replaces each run of names of re that stands as words,
// with no letter, apostrophe, or hyphen right before or after it.
func maskNames(v string, re *regexp.Regexp) string {
	var b strings.Builder
	at := 0
	for _, m := range re.FindAllStringIndex(v, -1) {
		before, _ := utf8.DecodeLastRuneInString(v[:m[0]])
		after, _ := utf8.DecodeRuneInString(v[m[1]:])
		if m[0] > 0 && nameChar(before) || m[1] < len(v) && nameChar(after) {
			continue
		}
		b.WriteString(v[at:m[0]])
		b.WriteString(maskName)
		at = m[1]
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
// string value.
type baseToken struct {
	typ dump.TokenType
	raw []byte
	val []byte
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
		bt := baseToken{typ: tok.Type, raw: bytes.Clone(tok.Raw)}
		if tok.Type == dump.TokString {
			bt.val = tok.Decode()
		}
		out = append(out, bt)
	}
}

// assertBaseDump fails unless got, an output dump, differs from base,
// the M-009 base output of its case, only as M-010.AC-06 allows, and
// unless every serialized value of got reads whole with its new lengths.
func assertBaseDump(t *testing.T, what string, base, got []byte) {
	t.Helper()
	bt, gt := dumpTokens(t, what+" (base)", base), dumpTokens(t, what, got)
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
