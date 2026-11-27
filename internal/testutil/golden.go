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
// the users rules (M-002 D-10).
const (
	KindLogin = "login" // user_login
	KindSlug  = "slug"  // user_nicename
	KindEmail = "email" // user_email
	KindURL   = "url"   // user_url
	KindName  = "name"  // display_name
	KindPass  = "pass"  // user_pass
)

// Value is one replaced value of a golden output, at one placeholder of
// its template.
type Value struct {
	Kind  string // one of the Kind constants
	Group string // the placeholder's group; empty for url and pass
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
// The checks: each value is non-empty printable ASCII and fits max; it
// has the D-04 form of its style; one group gives one value, and two
// groups of login, slug, or email give two values (compared without
// case); the slug is the login with "-" for "."; the display name is the
// name the login is built from; the url is an address under example.com;
// every user_pass is one value that is neither a hash form nor 32 hex
// characters. A failed check is reported through t.
func MatchGolden(t testing.TB, want, got []byte, style string) Replacements {
	t.Helper()
	if style != Realistic && style != Synthetic {
		t.Fatalf("MatchGolden: unknown style %q", style)
	}
	segs := parseTemplate(t, want)
	var vals []Value
	var maxes []int
	pos := 0
	for _, s := range segs {
		if s.lit != nil {
			if !bytes.HasPrefix(got[pos:], s.lit) {
				reportMismatch(t, want, got, s, pos)
				return nil
			}
			pos += len(s.lit)
			continue
		}
		val, end, err := readStringLiteral(got, pos)
		if err != nil {
			t.Fatalf("output byte %d (line %d), template line %d, {{%s}}: %v; output there: %q",
				pos, lineAt(got, pos), s.line, s.raw, err, snippet(got, pos))
			return nil
		}
		vals = append(vals, Value{Kind: s.kind, Group: s.group, Value: val, Line: s.line})
		maxes = append(maxes, s.max)
		pos = end
	}
	if pos != len(got) {
		t.Fatalf("output has %d bytes after the end of the template, from line %d: %q",
			len(got)-pos, lineAt(got, pos), snippet(got, pos))
		return nil
	}
	checkValues(t, segs, vals, maxes, style)
	return vals
}

type segment struct {
	lit       []byte // literal bytes; nil for a placeholder
	raw       string // the placeholder text between {{ and }}
	kind      string
	group     string
	max       int
	loginLink string // email only: the login group whose login it is
	line      int    // template line of the segment's first byte
	offset    int    // template offset of the segment's first byte
}

func parseTemplate(t testing.TB, want []byte) []segment {
	t.Helper()
	var segs []segment
	pos := 0
	for pos < len(want) {
		open := bytes.Index(want[pos:], []byte("{{"))
		if open < 0 {
			segs = append(segs, segment{lit: want[pos:], line: lineAt(want, pos), offset: pos})
			break
		}
		if open > 0 {
			segs = append(segs, segment{lit: want[pos : pos+open], line: lineAt(want, pos), offset: pos})
		}
		start := pos + open
		closing := bytes.Index(want[start:], []byte("}}"))
		if closing < 0 {
			t.Fatalf("template line %d: {{ without }}", lineAt(want, start))
		}
		raw := string(want[start+2 : start+closing])
		s := segment{raw: raw, line: lineAt(want, start), offset: start}
		f := strings.Fields(raw)
		bad := func() { t.Fatalf("template line %d: malformed placeholder {{%s}}", s.line, raw) }
		if len(f) < 2 {
			bad()
		}
		s.kind = f[0]
		var maxField string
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
		case KindURL, KindPass:
			if len(f) != 2 {
				bad()
			}
			maxField = f[1]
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
	reRealName  = regexp.MustCompile(`^([A-Z][a-z]+) ([A-Z][a-z]+)$`)
	reRealLogin = regexp.MustCompile(`^([a-z]+(?:\.[a-z]+)?)\.([a-z2-7]{4,})$`)
	reRealEmail = regexp.MustCompile(`^[a-z]+(?:\.[a-z]+)?\.[a-z2-7]{4,}@example\.com$`)
	reSynName   = regexp.MustCompile(`^User ([a-z2-7]{4,})$`)
	reSynLogin  = regexp.MustCompile(`^user-([a-z2-7]{4,})$`)
	reSynEmail  = regexp.MustCompile(`^user-[a-z2-7]{4,}@example\.com$`)
	reURL       = regexp.MustCompile(`^https?://(?:[a-z0-9-]+\.)*example\.com(?:/[A-Za-z0-9._~%/-]*)?$`)
	reHex32     = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)
)

func checkValues(t testing.TB, segs []segment, vals []Value, maxes []int, style string) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	byGroup := map[string]string{} // kind + " " + group -> value
	maxOf := map[string]int{}      // kind + " " + group -> smallest max
	owner := map[string]string{}   // kind + " " + lower(value) -> group
	var pass string
	type link struct{ where, email, group string }
	var links []link
	for i, v := range vals {
		s := holders[i]
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		if v.Value == "" {
			t.Errorf("%s: empty replacement of a non-empty original", where)
			continue
		}
		if !printableASCII(v.Value) {
			t.Errorf("%s: %q is not printable ASCII", where, v.Value)
		}
		if len(v.Value) > maxes[i] {
			t.Errorf("%s: %q has %d characters, over the declared %d", where, v.Value, len(v.Value), maxes[i])
		}
		switch v.Kind {
		case KindURL:
			if !reURL.MatchString(v.Value) {
				t.Errorf("%s: %q is not an address under example.com", where, v.Value)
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
		form := reRealEmail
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
	for key, login := range byGroup {
		kind, group, _ := strings.Cut(key, " ")
		if kind != KindLogin {
			continue
		}
		checkLogin(t, group, login, byGroup, maxOf, style)
	}
}

// checkLogin checks the D-04 form of one login group and the D-10
// relations of its slug and display name.
func checkLogin(t testing.TB, group, login string, byGroup map[string]string, maxOf map[string]int, style string) {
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
	m := reRealLogin.FindStringSubmatch(login)
	if m == nil {
		t.Errorf("group %s: login %q does not have the realistic form first.last.<tag>", group, login)
		return
	}
	if !hasName {
		return
	}
	n := reRealName.FindStringSubmatch(name)
	if n == nil {
		t.Errorf("group %s: display name %q does not have the realistic form First Last", group, name)
		return
	}
	full := strings.ToLower(n[1]) + "." + strings.ToLower(n[2])
	limit := maxOf[KindLogin+" "+group]
	if l, ok := maxOf[KindSlug+" "+group]; ok && l < limit {
		limit = l
	}
	switch {
	case !strings.HasPrefix(full, m[1]):
		t.Errorf("group %s: login %q is not built from the display name %q", group, login, name)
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
