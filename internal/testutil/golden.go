package testutil

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The styles of M-002 D-04, as the --style flag names them.
const (
	Realistic = "realistic"
	Synthetic = "synthetic"
)

// The kinds of a golden-template placeholder: one per replaced column of
// the users rules (M-002 D-10), and the rules of the core pack (M-003).
const (
	KindLogin = "login" // user_login, and every login of the same original
	KindSlug  = "slug"  // user_nicename
	KindEmail = "email" // user_email, and every email of the same original
	KindURL   = "url"   // user_url, and every url rule
	KindName  = "name"  // display_name
	KindPass  = "pass"  // user_pass

	KindFirst     = "first"     // usermeta first_name (M-003 D-09)
	KindLast      = "last"      // usermeta last_name (D-09)
	KindNick      = "nick"      // usermeta nickname (D-09)
	KindAuthor    = "author"    // comments comment_author (D-09)
	KindIP4       = "ip4"       // an IPv4 address of 240.0.0.0/4 (M-010 D-01, D-08)
	KindIP6       = "ip6"       // an IPv6 address of the D-07 range
	KindFiller    = "filler"    // ASCII filler words (D-02)
	KindPostPass  = "postpass"  // the fixed post_password (D-11)
	KindSerLogins = "serlogins" // a serialized list of new logins (site_admins)
	// KindSerLogins2 is KindSerLogins serialized again, as WordPress
	// stores a string that looks serialized (double serialization).
	KindSerLogins2 = "serlogins2"

	// The kinds of the sweep (M-004): see MatchGoldenInput.
	KindPhone = "phone" // a phone number of D-06: the original's shape, other digits
	KindAny   = "any"   // any value: a cell whose result no AC pins
	KindCut   = "cut"   // an email replacement cut to its column's declared length
	KindKnown = "known" // a whole value equal to a known user's (D-03)
	// KindOrig is the value of a {{known}} placeholder on a run whose
	// users row came later on stdin: the original, unchanged.
	KindOrig = "orig"
	// KindN is a decimal number inside a value, such as the s: length of
	// a changed serialized string; CheckSerializedValues checks it.
	KindN = "n"

	// KindPostcode is a postcode of the WooCommerce pack (M-005 D-09,
	// D-10) drawn again from its original: see checkWooValues.
	KindPostcode = "postcode"

	// KindFile is a file upload URL, path, or file name of the forms
	// packs (M-008 D-04): a new file name of the run in the original's
	// folder with its extension; see checkFormValues.
	KindFile = "file"
)

// spanPrefix marks a placeholder that stands for a part of a string
// literal, not for a whole literal (M-004): {{~email G}} and the like.
const spanPrefix = "~"

// The inputs of a run, which D-09 tells apart: a FILE gets a first pass
// that links profile and comment names to their user; stdin does not.
const (
	FileInput  = "file"
	StdinInput = "stdin"
)

// Value is one replaced value of a golden output, at one placeholder of
// its template.
type Value struct {
	Kind  string // one of the Kind constants
	Group string // the placeholder's group; empty for url and pass
	// User is the login group of the user of a first, last, nick, or
	// author placeholder, or "-" for none; empty for the other kinds.
	User  string
	Value string // the decoded value of the SQL string literal
	Line  int    // the template line of the placeholder
}

// Replacements are the replaced values of one golden output, in template
// order: two outputs of one template list their values in the same order.
type Replacements []Value

// Of returns the values of one kind, in template order.
func (r Replacements) Of(kind string) []Value {
	var out []Value
	for _, v := range r {
		if v.Kind == kind {
			out = append(out, v)
		}
	}
	return out
}

// MatchGolden checks got against the expected template want (M-002
// D-12) in the given style, and returns the replaced values.
//
// Every byte of want outside a placeholder must be in got as it is. A
// placeholder {{...}} stands for one whole single-quoted SQL string
// literal with backslash escapes, in one of these forms (max is the
// column's declared length, a group names one original):
//
//	{{login G max}}  user_login of the original login G
//	{{slug G max}}   user_nicename of the original login G
//	{{name G max}}   display_name of a row whose original login is G
//	{{email E max}}  user_email of the original email E (compared
//	                 without case)
//	{{email E max G}} the same, and the email is the login of G at
//	                 example.com (a row where no clash forces another)
//	{{url max}}      user_url
//	{{pass max}}     user_pass
//
// The checks: each value is non-empty and fits max characters; it has
// the D-04 form of its style; one group gives one value, and two groups
// of login, slug, or email give two values (compared without case); the
// slug is the login with "-" for "."; the display name is the name the
// login is built from; the url is an address under example.com; every
// user_pass is one value that is neither a hash form nor 32 hex
// characters. A realistic display name is a given name and a last name
// of the run's locale (M-010.AC-01), written as the connection charset
// at its place holds it (M-010.AC-03): the last SET NAMES of the
// template before it, UTF-8 for utf8mb4, utf8mb3, and utf8, cp1252 for
// latin1, the ASCII form for any other or none; every other value is
// printable ASCII. A failed check is reported through t. MatchGolden
// is a run without --locale, whose locale is en.
func MatchGolden(t testing.TB, want, got []byte, style string) Replacements {
	t.Helper()
	return MatchGoldenInput(t, want, got, style, FileInput)
}

// MatchGoldenInput is MatchGolden for a run on the given input,
// FileInput or StdinInput, which decides how the placeholders of the
// names of D-09 are checked. Besides those of MatchGolden, a template
// can hold these placeholders (M-003):
//
//	{{first U O max}}   first_name of the user whose login group is U,
//	{{last U O max}}    last_name, nickname, or comment_author; U is "-"
//	{{nick U O max}}    for no user (a guest, or a user ID with no users
//	{{author U O max}}  row); O is the group of the original value
//	{{ip4 G max}}       an IP address of the original G, IPv4 or IPv6
//	{{ip6 G max}}
//	{{filler N max}}    filler of an original of N bytes
//	{{postpass max}}    a post_password
//	{{serlogins G...}}  a PHP-serialized list of the logins of groups G
//	{{serlogins2 G...}} the same list serialized twice
//
// and these placeholders of the sweep (M-004), where ORIG is the rest of
// the placeholder, spaces included:
//
//	{{phone G max ORIG}}     a phone number of D-06 for the original ORIG
//	{{url max G}}            a url, one value per group G (a user's url)
//	{{known K G max ORIG}}   a whole value equal to a user's (D-03): on a
//	                         FileInput run the K (login, email, name, or
//	                         url) of group G; on a StdinInput run, whose
//	                         users row comes later, ORIG as it is
//	{{cut email G max}}      the email replacement of the original group
//	                         G cut to fit max (M-002 D-31)
//	{{any max}}              any value, empty included: a cell whose result
//	                         depends on a choice that no AC pins
//
// A placeholder whose kind starts with ~ stands for a part of a string
// literal, inside the literal bytes around it, with no quote of its own:
//
//	{{~email G}}        the email replacement of the original group G
//	{{~ip4 G}}          an IP address of the original G, as {{ip4}}
//	{{~ip6 G}}
//	{{~phone G ORIG}}   a phone number of D-06 for the original ORIG
//	{{~first G}}        a first name, last name, or full name drawn on
//	{{~last G}}         its own, as {{first - G max}} and the like
//	{{~author G}}
//	{{~n}}              a decimal number, such as a changed s: length
//
// and these of the WooCommerce pack (M-005), where CC is a country code
// and ORIG the original postcode, spaces included:
//
//	{{postcode G max CC ORIG}}  a postcode drawn again from ORIG
//	{{~postcode G CC ORIG}}     the same, inside a literal
//	{{~first U G}}              a first or last name inside a literal, of
//	{{~last U G}}               the user of login group U, as {{first U
//	                            G max}} and {{last U G max}}
//	{{~login G}}                the login of the original login group G
//	{{~filler N}}               filler of an original of N bytes
//
// and these of the forms packs (M-008), where ORIG is the original,
// spaces included:
//
//	{{file G max ORIG}}         a file upload URL, path, or file name
//	{{~file G ORIG}}            drawn again from ORIG (D-04), inside a
//	                            literal; G is the group of its original
//	                            file name, wherever it sits
//	{{postcode G max - ORIG}}   a postcode of an entry with no country
//	{{~postcode G - ORIG}}      (D-13): each digit drawn again
//	{{~any}}                    any bytes, empty included, up to the
//	                            first place where the literal after it
//	                            starts: a part whose result no AC pins
//
// The checks, beyond each value being non-empty, of its charset as
// MatchGolden says, and fitting max characters:
//
//   - On a FileInput run, with U a login group: first is the display
//     name of U up to its first space and last what follows that space,
//     nick is the login of U, and author is the display name of U
//     (D-09). Else (U is "-", or a StdinInput run): equal O groups give
//     equal values of a kind; first is a given name and last a last
//     name of the locale (realistic: one surname, two for es, M-010
//     D-09) or "User" and a tag (synthetic), nick has the login form of
//     the style, built from names of the locale, and author the
//     display-name form.
//   - ip4 is in 240.0.0.0/4 (M-010 D-01), and ip6 is an IPv6 address in
//     2001:db8::/32 (D-07); one group gives one value of a kind.
//   - filler has exactly min(N, max) bytes of ASCII letters, spaces,
//     and the punctuation . and , with at least one letter (D-02).
//   - Every postpass of the output is one value.
//   - serlogins is exactly PHP's serialize() of the list of the logins
//     of its groups, in order, keys 0 to n-1; serlogins2 is serialize()
//     of that string.
//   - phone has the byte length of ORIG, a digit where ORIG has one and
//     every other byte of ORIG, the + or 00 and the country code of an
//     ORIG that starts with them, and is not ORIG (D-06); one group gives
//     one value.
//   - a url with a group: one group gives one value.
//   - cut is non-empty printable ASCII that fits max, an address at
//     example.com whose local part is a prefix of a name of the style
//     (realistic first.last, synthetic user) and a tag of its own
//     (.tag or -tag); when the template holds a whole email of group G,
//     the cut keeps that email's tag and a prefix of its name (D-31);
//     one group gives one value.
//   - a span of email, ip4, ip6, first, last, or author is checked as its
//     whole-literal kind (first, last, and author as drawn on their own,
//     but a first or last span with a login group U as {{first U G
//     max}}); a login span and a filler span as their whole-literal kind.
//   - postcode has the byte length of ORIG, a letter where ORIG has one,
//     a digit where ORIG has one, and every other byte of ORIG in place;
//     it is not ORIG in any case, and it passes the pattern of CC of the npm package
//     postcode-validator (PostcodePatterns) when CC has one; one group
//     and country give one value (M-005 D-09, D-10). With the country
//     -, every letter is the original's, in its case, and only the
//     digits are drawn again (M-008 D-13).
//   - file, with every \/ read as /, keeps the original's folders (all
//     up to its last /, scheme and host included) and the extension of
//     its file name (from the name's last .), and its file name before
//     the extension is not empty and not the original's in any case;
//     one group gives one file name, and two groups two (M-008 D-04).
func MatchGoldenInput(t testing.TB, want, got []byte, style, input string) Replacements {
	t.Helper()
	return MatchGoldenLocale(t, want, got, style, input, LocaleEN)
}

// MatchGoldenLocale is MatchGoldenInput for a run with --locale locale,
// one of Locales: every realistic name is checked against that locale's
// lists (M-010.AC-01).
func MatchGoldenLocale(t testing.TB, want, got []byte, style, input, locale string) Replacements {
	t.Helper()
	if input != FileInput && input != StdinInput {
		t.Fatalf("MatchGoldenInput: unknown input %q", input)
	}
	if style != Realistic && style != Synthetic {
		t.Fatalf("MatchGolden: unknown style %q", style)
	}
	names := namesOf(locale)
	if names == nil {
		t.Fatalf("MatchGoldenLocale: locale %q is not one of %q, or its name lists are empty", locale, Locales)
	}
	segs := parseTemplate(t, want)
	for i := range segs {
		if segs[i].kind != KindKnown {
			continue
		}
		if input == FileInput {
			segs[i].kind = segs[i].known
		} else {
			segs[i].kind = KindOrig
		}
	}
	var vals []Value
	var maxes []int
	pos := 0
	for i, s := range segs {
		if s.lit != nil {
			if !bytes.HasPrefix(got[pos:], s.lit) {
				reportMismatch(t, want, got, s, pos)
				return nil
			}
			pos += len(s.lit)
			continue
		}
		if s.span && s.kind == KindAny {
			// {{~any}}: the bytes up to the first place where the literal
			// after it starts.
			if i+1 >= len(segs) || segs[i+1].lit == nil {
				t.Fatalf("template line %d, {{%s}}: no literal after it", s.line, s.raw)
			}
			n := bytes.Index(got[pos:], segs[i+1].lit)
			if n < 0 {
				t.Fatalf("output byte %d (line %d), template line %d, {{%s}}: the literal after it is not in the output; output there: %q",
					pos, lineAt(got, pos), s.line, s.raw, snippet(got, pos))
				return nil
			}
			vals = append(vals, Value{Kind: s.kind, Value: unescapeSQL(string(got[pos : pos+n])), Line: s.line})
			maxes = append(maxes, s.max)
			pos += n
			continue
		}
		if s.span {
			val, ok := matchSpan(s, got[pos:], style, names)
			if !ok {
				t.Fatalf("output byte %d (line %d), template line %d, {{%s}}: no %s here; output there: %q",
					pos, lineAt(got, pos), s.line, s.raw, s.kind, snippet(got, pos))
				return nil
			}
			// The span's bytes are inside a SQL string literal: a name with an
			// apostrophe (O'Brien, M-010 D-06) is there as \'.
			vals = append(vals, Value{Kind: s.kind, Group: s.group, User: s.user, Value: unescapeSQL(val), Line: s.line})
			maxes = append(maxes, s.max)
			pos += len(val)
			continue
		}
		val, end, err := readStringLiteral(got, pos)
		if err != nil {
			t.Fatalf("output byte %d (line %d), template line %d, {{%s}}: %v; output there: %q",
				pos, lineAt(got, pos), s.line, s.raw, err, snippet(got, pos))
			return nil
		}
		vals = append(vals, Value{Kind: s.kind, Group: s.group, User: s.user, Value: val, Line: s.line})
		maxes = append(maxes, s.max)
		pos = end
	}
	if pos != len(got) {
		t.Fatalf("output has %d bytes after the end of the template, from line %d: %q",
			len(got)-pos, lineAt(got, pos), snippet(got, pos))
		return nil
	}
	checkValues(t, segs, vals, maxes, style, names)
	checkCoreValues(t, segs, vals, maxes, style, input, names)
	checkSweepValues(t, segs, vals, style)
	checkWooValues(t, segs, vals)
	checkFormValues(t, segs, vals)
	return vals
}

type segment struct {
	lit       []byte // literal bytes; nil for a placeholder
	raw       string // the placeholder text between {{ and }}
	kind      string
	group     string
	max       int
	loginLink string   // email only: the login group whose login it is
	user      string   // first, last, nick, author: the login group, or "-"
	size      int      // filler: the original's byte length
	groups    []string // serlogins: the login groups, in order
	line      int      // template line of the segment's first byte
	offset    int      // template offset of the segment's first byte
	span      bool     // a part of a string literal, not a whole literal
	orig      string   // phone, known, postcode: the original, as the template holds it
	known     string   // known: the kind of the user's value
	country   string   // postcode: the address's country code
	cs        string   // the charset class at the placeholder: CharsetUTF8, CharsetLatin1, or CharsetASCII
}

// reSetNames is a statement that sets the connection charset, and the
// charset it names.
var reSetNames = regexp.MustCompile(`(?i)\bSET\s+(?:NAMES|CHARACTER\s+SET|CHARSET)\s+['"]?([A-Za-z0-9_]+)`)

// charsetAfter returns the class of the connection charset after lit,
// which starts in class cs: that of the last SET NAMES of lit, else cs.
func charsetAfter(lit []byte, cs string) string {
	if all := reSetNames.FindAllSubmatch(lit, -1); len(all) > 0 {
		return CharsetClass(string(all[len(all)-1][1]))
	}
	return cs
}

// afterFields returns raw after its first n space-separated fields, with
// the spaces inside the rest kept.
func afterFields(raw string, n int) string {
	s := strings.TrimLeft(raw, " ")
	for range n {
		i := strings.IndexByte(s, ' ')
		if i < 0 {
			return ""
		}
		s = strings.TrimLeft(s[i:], " ")
	}
	return strings.TrimRight(s, " ")
}

func parseTemplate(t testing.TB, want []byte) []segment {
	t.Helper()
	var segs []segment
	pos := 0
	cs := CharsetASCII // no charset declared
	for pos < len(want) {
		open := bytes.Index(want[pos:], []byte("{{"))
		if open < 0 {
			segs = append(segs, segment{lit: want[pos:], line: lineAt(want, pos), offset: pos})
			break
		}
		if open > 0 {
			segs = append(segs, segment{lit: want[pos : pos+open], line: lineAt(want, pos), offset: pos})
			cs = charsetAfter(want[pos:pos+open], cs)
		}
		start := pos + open
		closing := bytes.Index(want[start:], []byte("}}"))
		if closing < 0 {
			t.Fatalf("template line %d: {{ without }}", lineAt(want, start))
		}
		raw := string(want[start+2 : start+closing])
		s := segment{raw: raw, line: lineAt(want, start), offset: start, cs: cs}
		f := strings.Fields(raw)
		bad := func() { t.Fatalf("template line %d: malformed placeholder {{%s}}", s.line, raw) }
		if len(f) < 1 {
			bad()
		}
		s.kind = f[0]
		var maxField string
		if k, ok := strings.CutPrefix(s.kind, spanPrefix); ok {
			s.kind, s.span, maxField = k, true, "4294967295"
			switch k {
			case KindEmail, KindIP4, KindIP6, KindLogin:
				if len(f) != 2 {
					bad()
				}
				s.group = f[1]
			case KindFirst, KindLast:
				switch len(f) {
				case 2:
					s.user, s.group = "-", f[1]
				case 3:
					s.user, s.group = f[1], f[2]
				default:
					bad()
				}
			case KindAuthor:
				if len(f) != 2 {
					bad()
				}
				s.user, s.group = "-", f[1]
			case KindFiller:
				if len(f) != 2 {
					bad()
				}
				n, err := strconv.Atoi(f[1])
				if err != nil || n <= 0 {
					bad()
				}
				s.size = n
			case KindPostcode:
				if len(f) < 4 {
					bad()
				}
				s.group, s.country, s.orig = f[1], f[2], afterFields(raw, 3)
			case KindPhone:
				if len(f) < 3 {
					bad()
				}
				s.group, s.orig = f[1], afterFields(raw, 2)
			case KindN, KindAny:
				if len(f) != 1 {
					bad()
				}
			case KindFile:
				if len(f) < 3 {
					bad()
				}
				s.group, s.orig = f[1], afterFields(raw, 2)
			default:
				bad()
			}
			s.max = 4294967295
			segs = append(segs, s)
			pos = start + closing + 2
			continue
		}
		if len(f) < 2 {
			bad()
		}
		switch s.kind {
		case KindLogin, KindSlug, KindName:
			if len(f) != 3 {
				bad()
			}
			s.group, maxField = f[1], f[2]
		case KindEmail:
			if len(f) != 3 && len(f) != 4 {
				bad()
			}
			s.group, maxField = f[1], f[2]
			if len(f) == 4 {
				s.loginLink = f[3]
			}
		case KindURL:
			if len(f) != 2 && len(f) != 3 {
				bad()
			}
			maxField = f[1]
			if len(f) == 3 {
				s.group = f[2]
			}
		case KindPass, KindPostPass, KindAny:
			if len(f) != 2 {
				bad()
			}
			maxField = f[1]
		case KindCut:
			if len(f) != 4 || f[1] != KindEmail {
				bad()
			}
			s.group, maxField = f[2], f[3]
		case KindPhone:
			if len(f) < 4 {
				bad()
			}
			s.group, maxField, s.orig = f[1], f[2], afterFields(raw, 3)
		case KindKnown:
			if len(f) < 5 {
				bad()
			}
			switch f[1] {
			case KindLogin, KindEmail, KindName, KindURL:
			default:
				bad()
			}
			s.known, s.group, maxField, s.orig = f[1], f[2], f[3], afterFields(raw, 4)
		case KindFirst, KindLast, KindNick, KindAuthor:
			if len(f) != 4 {
				bad()
			}
			s.user, s.group, maxField = f[1], f[2], f[3]
		case KindIP4, KindIP6:
			if len(f) != 3 {
				bad()
			}
			s.group, maxField = f[1], f[2]
		case KindPostcode:
			if len(f) < 5 {
				bad()
			}
			s.group, maxField, s.country, s.orig = f[1], f[2], f[3], afterFields(raw, 4)
		case KindFile:
			if len(f) < 4 {
				bad()
			}
			s.group, maxField, s.orig = f[1], f[2], afterFields(raw, 3)
		case KindFiller:
			if len(f) != 3 {
				bad()
			}
			n, err := strconv.Atoi(f[1])
			if err != nil || n <= 0 {
				bad()
			}
			s.size, maxField = n, f[2]
		case KindSerLogins, KindSerLogins2:
			s.groups = f[1:]
			maxField = "4294967295" // longtext
		default:
			bad()
		}
		n, err := strconv.Atoi(maxField)
		if err != nil || n <= 0 {
			bad()
		}
		s.max = n
		segs = append(segs, s)
		pos = start + closing + 2
	}
	return segs
}

// readStringLiteral reads the single-quoted SQL string literal that
// starts at got[pos] and returns its decoded value and the offset after
// its closing quote.
func readStringLiteral(got []byte, pos int) (string, int, error) {
	if pos >= len(got) || got[pos] != '\'' {
		return "", 0, fmt.Errorf("want a single-quoted string literal")
	}
	var b strings.Builder
	i := pos + 1
	for i < len(got) {
		c := got[i]
		switch {
		case c == '\\':
			if i+1 >= len(got) {
				return "", 0, fmt.Errorf("the string literal does not end")
			}
			b.WriteByte(unescape(got[i+1]))
			i += 2
		case c == '\'' && i+1 < len(got) && got[i+1] == '\'':
			b.WriteByte('\'')
			i += 2
		case c == '\'':
			return b.String(), i + 1, nil
		default:
			b.WriteByte(c)
			i++
		}
	}
	return "", 0, fmt.Errorf("the string literal does not end")
}

// unescapeSQL decodes the backslash escapes of the bytes of a SQL string
// literal.
func unescapeSQL(raw string) string {
	if !strings.Contains(raw, `\`) {
		return raw
	}
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) {
			i++
			b.WriteByte(unescape(raw[i]))
			continue
		}
		b.WriteByte(raw[i])
	}
	return b.String()
}

// escapeSQL writes v with the backslash escapes that a dump's string
// literals hold, as the run writes them.
var escapeSQL = strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`)

// unescape decodes the byte after a backslash, as MySQL reads it.
func unescape(c byte) byte {
	switch c {
	case '0':
		return 0
	case 'b':
		return '\b'
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'Z':
		return 0x1a
	}
	return c
}

var (
	reSynName  = regexp.MustCompile(`^User ([a-z2-7]{4,})$`)
	reSynLogin = regexp.MustCompile(`^user-([a-z2-7]{4,})$`)
	reSynEmail = regexp.MustCompile(`^user-[a-z2-7]{4,}@example\.com$`)
	reURL      = regexp.MustCompile(`^https?://(?:[a-z0-9-]+\.)*example\.com(?:/[A-Za-z0-9._~%/-]*)?$`)
	reHex32    = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)
)

// nameKind reports whether a placeholder of kind holds a realistic name,
// which the connection charset writes (M-010 D-03); every other value
// is ASCII.
func nameKind(kind string) bool {
	switch kind {
	case KindName, KindFirst, KindLast, KindAuthor:
		return true
	}
	return false
}

// classOfValue returns the charset class that a value of the
// placeholder s is written in: s's for a name, ASCII for any other.
func classOfValue(s segment) string {
	if nameKind(s.kind) {
		return s.cs
	}
	return CharsetASCII
}

func checkValues(t testing.TB, segs []segment, vals []Value, maxes []int, style string, names *localeNames) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	byGroup := map[string]string{} // kind + " " + group -> value
	maxOf := map[string]int{}      // kind + " " + group -> smallest max
	classOf := map[string]string{} // kind + " " + group -> charset class of its value
	owner := map[string]string{}   // kind + " " + lower(value) -> group
	var pass string
	type link struct{ where, email, group string }
	var links []link
	for i, v := range vals {
		s := holders[i]
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		switch v.Kind {
		case KindAny, KindN, KindOrig:
			continue // checkSweepValues
		}
		if v.Value == "" {
			t.Errorf("%s: empty replacement of a non-empty original", where)
			continue
		}
		cs := classOfValue(s)
		if _, ok := DecodeName(v.Value, cs); !ok {
			if cs == CharsetASCII {
				t.Errorf("%s: %q is not printable ASCII", where, v.Value)
			} else {
				t.Errorf("%s: %q is not text of the %s charset at its place", where, v.Value, cs)
			}
		}
		if n := CharCount(v.Value, cs); n > maxes[i] {
			t.Errorf("%s: %q has %d characters, over the declared %d", where, v.Value, n, maxes[i])
		}
		switch v.Kind {
		case KindFirst, KindLast, KindNick, KindAuthor, KindIP4, KindIP6,
			KindFiller, KindPostPass, KindSerLogins, KindSerLogins2:
			continue // checkCoreValues
		case KindPhone, KindCut:
			continue // checkSweepValues
		case KindPostcode, KindFile:
			continue // checkWooValues, checkFormValues: two originals may share a value
		case KindURL:
			if !reURL.MatchString(v.Value) {
				t.Errorf("%s: %q is not an address under example.com", where, v.Value)
			}
			if s.group != "" {
				key := v.Kind + " " + s.group
				if prev, ok := byGroup[key]; ok && prev != v.Value {
					t.Errorf("%s: %q differs from %q of the same user", where, v.Value, prev)
				}
				byGroup[key] = v.Value
			}
			continue
		case KindPass:
			if strings.HasPrefix(v.Value, "$") || reHex32.MatchString(v.Value) {
				t.Errorf("%s: %q is a password hash form", where, v.Value)
			}
			if pass != "" && v.Value != pass {
				t.Errorf("%s: user_pass %q differs from the earlier %q; want one fixed value", where, v.Value, pass)
			}
			pass = v.Value
			continue
		}
		key := v.Kind + " " + v.Group
		if prev, ok := byGroup[key]; ok && prev != v.Value {
			t.Errorf("%s: %q differs from %q of the same original", where, v.Value, prev)
		}
		byGroup[key] = v.Value
		classOf[key] = cs
		if m, ok := maxOf[key]; !ok || maxes[i] < m {
			maxOf[key] = maxes[i]
		}
		if v.Kind == KindName {
			continue
		}
		okey := v.Kind + " " + strings.ToLower(v.Value)
		if g, ok := owner[okey]; ok && g != v.Group {
			t.Errorf("%s: %q is also the %s of another original (group %s)", where, v.Value, v.Kind, g)
		}
		owner[okey] = v.Group
		form := ReRealisticEmail
		if style == Synthetic {
			form = reSynEmail
		}
		if v.Kind == KindEmail && !form.MatchString(v.Value) {
			t.Errorf("%s: %q does not have the %s email form", where, v.Value, style)
		}
		if v.Kind == KindEmail && s.loginLink != "" {
			links = append(links, link{where: where, email: v.Value, group: s.loginLink})
		}
	}
	for _, l := range links {
		login, ok := byGroup[KindLogin+" "+l.group]
		if !ok {
			t.Fatalf("%s: the template has no login of group %s", l.where, l.group)
		}
		if l.email != login+"@example.com" {
			t.Errorf("%s: %q is not the login %q at example.com", l.where, l.email, login)
		}
	}
	for key, v := range byGroup {
		kind, group, _ := strings.Cut(key, " ")
		switch {
		case kind == KindLogin:
			checkLogin(t, group, v, byGroup, maxOf, classOf, style, names)
		case kind == KindEmail && style == Realistic:
			checkEmailName(t, group, v, maxOf[key], names)
		}
	}
}

// checkEmailName checks that a realistic email of a group, linked to a
// login or not (a guest's, a swept one), is built from names of the
// locale (M-010.AC-01): its local part is the login form of a name and
// a tag, cut only at its column's length, as checkLogin allows a login.
func checkEmailName(t testing.TB, group, email string, limit int, names *localeNames) {
	t.Helper()
	m := ReRealisticLogin.FindStringSubmatch(strings.TrimSuffix(email, "@example.com"))
	if m != nil && !LoginNameOf(names.locale, m[1]) && len(email) < limit-1 {
		t.Errorf("group %s: email %q is not built from names of the %s lists, and it is not cut to %d characters",
			group, email, names.locale, limit)
	}
}

// checkLogin checks the D-04 form of one login group and the D-10
// relations of its slug and display name: a realistic display name is a
// name of the locale (M-010.AC-01), and the login is its login form
// (M-010 D-06), cut only when the whole one does not fit.
func checkLogin(t testing.TB, group, login string, byGroup map[string]string, maxOf map[string]int,
	classOf map[string]string, style string, names *localeNames) {
	t.Helper()
	slug, hasSlug := byGroup[KindSlug+" "+group]
	name, hasName := byGroup[KindName+" "+group]
	if hasSlug && slug != strings.ReplaceAll(login, ".", "-") {
		t.Errorf("group %s: slug %q is not the login %q with - for .", group, slug, login)
	}
	if style == Synthetic {
		m := reSynLogin.FindStringSubmatch(login)
		if m == nil {
			t.Errorf("group %s: login %q does not have the synthetic form user-<tag>", group, login)
			return
		}
		if hasName {
			if n := reSynName.FindStringSubmatch(name); n == nil {
				t.Errorf("group %s: display name %q does not have the synthetic form User <tag>", group, name)
			} else if n[1] != m[1] {
				t.Errorf("group %s: display name %q is not the name of the login %q", group, name, login)
			}
		}
		return
	}
	m := ReRealisticLogin.FindStringSubmatch(login)
	if m == nil {
		t.Errorf("group %s: login %q does not have the realistic form given.last.<tag> in lower-case ASCII", group, login)
		return
	}
	limit := maxOf[KindLogin+" "+group]
	if l, ok := maxOf[KindSlug+" "+group]; ok && l < limit {
		limit = l
	}
	if !hasName {
		if !LoginNameOf(names.locale, m[1]) && len(login) < limit-1 {
			t.Errorf("group %s: login %q is not built from names of the %s lists, and it is not cut to %d characters",
				group, login, names.locale, limit)
		}
		return
	}
	cs := classOf[KindName+" "+group]
	given, surnames, ok := SplitDisplayName(names.locale, name, cs)
	if !ok {
		t.Errorf("group %s: display name %q is not a given name and a last name of the %s lists, written as the %s charset holds them",
			group, name, names.locale, cs)
		return
	}
	full := LoginForm(given) + "." + LoginForm(strings.Join(surnames, " "))
	switch {
	case !strings.HasPrefix(full, m[1]):
		t.Errorf("group %s: login %q is not built from the display name %q (%q)", group, login, name, full)
	case m[1] != full && len(full)+1+len(m[2]) <= limit:
		t.Errorf("group %s: login %q cuts the name %q, but %q fits %d characters",
			group, login, name, full+"."+m[2], limit)
	}
}

func printableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func reportMismatch(t testing.TB, want, got []byte, s segment, pos int) {
	t.Helper()
	i := 0
	for i < len(s.lit) && pos+i < len(got) && got[pos+i] == s.lit[i] {
		i++
	}
	t.Fatalf("output differs from the template at output line %d, template line %d:\nwant %q\ngot  %q",
		lineAt(got, pos+i), lineAt(want, s.offset+i), snippet(s.lit, i), snippet(got, pos+i))
}

func lineAt(b []byte, pos int) int {
	if pos > len(b) {
		pos = len(b)
	}
	return bytes.Count(b[:pos], []byte("\n")) + 1
}

func snippet(b []byte, pos int) []byte {
	if pos > len(b) {
		pos = len(b)
	}
	end := pos + 80
	if end > len(b) {
		end = len(b)
	}
	return b[pos:end]
}
