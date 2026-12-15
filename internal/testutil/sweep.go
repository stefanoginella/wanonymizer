package testutil

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The forms of a span placeholder (M-004): the bytes that the output
// holds there, read from the start of the rest of the output.
var (
	spanEmail   = regexp.MustCompile(`^[a-z0-9.-]+@example\.com`)
	spanIP4     = regexp.MustCompile(`^[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)
	spanIP6     = regexp.MustCompile(`^[0-9a-fA-F]{0,4}(?::[0-9a-fA-F]{0,4}){2,7}`)
	spanN       = regexp.MustCompile(`^[0-9]+`)
	spanLogin   = regexp.MustCompile(`^[a-z][a-z0-9.-]*`)
	spanSynTag  = regexp.MustCompile(`^[a-z2-7]{4,}`)
	spanSynName = regexp.MustCompile(`^User [a-z2-7]{4,}`)
	// spanFile is a URL, path, or file name inside a SQL string literal
	// (M-008): its / also as the \/ of a JSON string, which the literal
	// holds as \\/; it ends at any other backslash, so at the quote of a
	// JSON or serialized string.
	spanFile = regexp.MustCompile(`^(?:[A-Za-z0-9 ._~%+()=:,-]|/|\\\\/)+`)
)

// matchSpan returns the bytes at the start of rest that a span
// placeholder stands for, and false when rest does not start with them.
// A realistic name span is the longest name of the locale's lists, of
// its kind, written in the charset class at the placeholder.
func matchSpan(s segment, rest []byte, style string, names *localeNames) (string, bool) {
	var re *regexp.Regexp
	switch s.kind {
	case KindEmail:
		re = spanEmail
	case KindIP4:
		re = spanIP4
	case KindIP6:
		re = spanIP6
	case KindN:
		re = spanN
	case KindLogin:
		re = spanLogin
	case KindFile:
		re = spanFile
	case KindPhone, KindPostcode:
		if len(rest) < len(s.orig) {
			return "", false
		}
		return string(rest[:len(s.orig)]), true
	case KindFiller:
		if len(rest) < s.size {
			return "", false
		}
		return string(rest[:s.size]), true
	case KindFirst:
		if style == Synthetic {
			if bytes.HasPrefix(rest, []byte("User")) {
				return "User", true
			}
			return "", false
		}
		return names.nameSpan(s.kind, rest, s.cs)
	case KindLast:
		if style == Synthetic {
			re = spanSynTag
			break
		}
		return names.nameSpan(s.kind, rest, s.cs)
	case KindAuthor:
		if style == Synthetic {
			re = spanSynName
			break
		}
		return names.nameSpan(s.kind, rest, s.cs)
	default:
		return "", false
	}
	m := re.Find(rest)
	if m == nil {
		return "", false
	}
	return string(m), true
}

// countryCodes are the calling codes of the regions of M-004 D-05, the
// longest first, so that the code of a number written with + or 00 is
// told by its first digits.
var countryCodes = []string{"353", "44", "49", "33", "39", "34", "31", "32", "41", "43", "61", "55", "91", "1"}

// checkSweepValues checks the placeholders of the sweep (M-004) that
// checkValues and checkCoreValues leave: phone, cut, and orig.
func checkSweepValues(t testing.TB, segs []segment, vals []Value, style string) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	phones := map[string]string{}
	cuts := map[string]string{}
	for i, v := range vals {
		s := holders[i]
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		switch v.Kind {
		case KindPhone:
			checkPhone(t, where, v.Value, s.orig)
			if prev, ok := phones[s.group]; ok && prev != v.Value {
				t.Errorf("%s: %q differs from %q of the same original", where, v.Value, prev)
			}
			phones[s.group] = v.Value
		case KindCut:
			checkCut(t, where, v.Value, s.group, vals, style)
			if prev, ok := cuts[s.group]; ok && prev != v.Value {
				t.Errorf("%s: %q differs from %q of the same original", where, v.Value, prev)
			}
			cuts[s.group] = v.Value
		case KindOrig:
			if v.Value != s.orig {
				t.Errorf("%s: %q, want the original %q as it is (its user comes later on stdin)", where, v.Value, s.orig)
			}
		}
	}
}

var (
	reCutTag      = regexp.MustCompile(`^[.-][a-z2-7]{4,}$`)
	reCutRealName = regexp.MustCompile(`^[a-z][a-z-]*(?:\.[a-z-]+)?$`)
)

// checkCut checks an email replacement of the original group cut to fit
// its column (M-002 D-31): an address at example.com whose local part
// is a prefix of a name of the style and a tag; when vals hold a whole
// email of the group, the cut keeps its tag and a prefix of its name.
func checkCut(t testing.TB, where, got, group string, vals []Value, style string) {
	t.Helper()
	local, ok := strings.CutSuffix(got, "@example.com")
	i := strings.LastIndexAny(local, ".-")
	if !ok || i <= 0 {
		t.Errorf("%s: %q is not an email replacement: no name, tag, and @example.com", where, got)
		return
	}
	name, tag := local[:i], local[i:]
	if !reCutTag.MatchString(tag) {
		t.Errorf("%s: %q has no tag of the email rule", where, got)
	}
	switch style {
	case Synthetic:
		if !strings.HasPrefix("user", name) || tag[0] != '-' {
			t.Errorf("%s: %q is not the synthetic form user-<tag> cut to fit", where, got)
		}
	default:
		if !reCutRealName.MatchString(name) || tag[0] != '.' {
			t.Errorf("%s: %q is not the realistic form given.last.<tag> cut to fit", where, got)
		}
	}
	for _, w := range vals {
		if w.Kind != KindEmail || w.Group != group {
			continue
		}
		wl := strings.TrimSuffix(w.Value, "@example.com")
		j := strings.LastIndexAny(wl, ".-")
		if j <= 0 || !strings.HasPrefix(tag, wl[j:]) || !strings.HasPrefix(wl[:j], name) {
			t.Errorf("%s: %q does not keep the tag and a prefix of the name of %q, the email of the same original (template line %d)",
				where, got, w.Value, w.Line)
		}
	}
}

// checkPhone checks a phone number of D-06 against its original.
func checkPhone(t testing.TB, where, got, orig string) {
	t.Helper()
	if len(got) != len(orig) {
		t.Errorf("%s: %q has %d bytes, want the %d of the original %q", where, got, len(got), len(orig), orig)
		return
	}
	if got == orig {
		t.Errorf("%s: %q is the original phone number", where, got)
	}
	for i := 0; i < len(orig); i++ {
		digit := orig[i] >= '0' && orig[i] <= '9'
		if digit && (got[i] < '0' || got[i] > '9') || !digit && got[i] != orig[i] {
			t.Errorf("%s: %q does not have the shape of the original %q at byte %d", where, got, orig, i)
			return
		}
	}
	intl, ok := strings.CutPrefix(orig, "+")
	if !ok {
		intl, ok = strings.CutPrefix(orig, "00")
	}
	if !ok {
		return
	}
	for _, cc := range countryCodes {
		if strings.HasPrefix(intl, cc) {
			if want := orig[:len(orig)-len(intl)+len(cc)]; !strings.HasPrefix(got, want) {
				t.Errorf("%s: %q does not keep the prefix and country code %q of the original", where, got, want)
			}
			return
		}
	}
	t.Errorf("%s: the original %q has no country code of D-05", where, orig)
}

// CheckSerializedValues checks every single-quoted string literal of a
// SQL dump whose decoded value WordPress reads as serialized
// (is_serialized, strict): it must unserialize whole, as PHP does, with
// each s: length equal to the byte count of its string, and so must
// each string inside it that WordPress reads as serialized (double
// serialization). Comments and quoted identifiers are skipped.
func CheckSerializedValues(t testing.TB, sql []byte) {
	t.Helper()
	for _, lit := range stringLiterals(sql) {
		if !isSerialized(lit.value) {
			continue
		}
		if err := unserializeWhole(lit.value, 0); err != nil {
			t.Errorf("output line %d: a serialized value does not read whole (%v): %q",
				lit.line, err, snippet([]byte(lit.value), 0))
		}
	}
}

type literal struct {
	value string
	line  int
}

// stringLiterals returns the decoded single-quoted string literals of a
// SQL text, skipping -- and # comments, /* */ comments that MySQL does
// not run, and backtick and double-quoted identifiers.
func stringLiterals(sql []byte) []literal {
	var out []literal
	for i := 0; i < len(sql); {
		c := sql[i]
		switch {
		case c == '-' && i+2 < len(sql) && sql[i+1] == '-' && (sql[i+2] == ' ' || sql[i+2] == '\t' || sql[i+2] == '\n'),
			c == '#':
			for i < len(sql) && sql[i] != '\n' {
				i++
			}
		case c == '/' && i+2 < len(sql) && sql[i+1] == '*' && sql[i+2] != '!':
			end := bytes.Index(sql[i+2:], []byte("*/"))
			if end < 0 {
				return out
			}
			i += end + 4
		case c == '`' || c == '"':
			end := bytes.IndexByte(sql[i+1:], c)
			if end < 0 {
				return out
			}
			i += end + 2
		case c == '\'':
			v, end, err := readStringLiteral(sql, i)
			if err != nil {
				return out
			}
			out = append(out, literal{value: v, line: lineAt(sql, i)})
			i = end
		default:
			i++
		}
	}
	return out
}

var (
	reSerArray = regexp.MustCompile(`^[aOE]:[0-9]+:`)
	reSerNum   = regexp.MustCompile(`^[bid]:[0-9.E+-]+;$`)
)

// isSerialized reports whether WordPress's is_serialized($data, true)
// reads data as serialized.
func isSerialized(data string) bool {
	data = strings.Trim(data, " \t\n\r\x00\x0b")
	if data == "N;" {
		return true
	}
	if len(data) < 4 || data[1] != ':' {
		return false
	}
	last := data[len(data)-1]
	if last != ';' && last != '}' {
		return false
	}
	switch data[0] {
	case 's':
		return data[len(data)-2] == '"'
	case 'a', 'O', 'E':
		return reSerArray.MatchString(data)
	case 'b', 'i', 'd':
		return reSerNum.MatchString(data)
	}
	return false
}

// unserializeWhole reads data as PHP's unserialize() does and fails
// unless it reads every byte; each string that WordPress reads as
// serialized is read whole too.
func unserializeWhole(data string, depth int) error {
	d := &serReader{s: strings.Trim(data, " \t\n\r\x00\x0b"), depth: depth}
	if err := d.value(); err != nil {
		return err
	}
	if d.i != len(d.s) {
		return fmt.Errorf("data after the end at byte %d", d.i)
	}
	return nil
}

type serReader struct {
	s     string
	i     int
	depth int
}

func (d *serReader) expect(p string) error {
	if !strings.HasPrefix(d.s[d.i:], p) {
		return fmt.Errorf("want %q at byte %d", p, d.i)
	}
	d.i += len(p)
	return nil
}

// until returns the text up to the byte c and moves past c.
func (d *serReader) until(c byte) (string, error) {
	j := strings.IndexByte(d.s[d.i:], c)
	if j < 0 {
		return "", fmt.Errorf("no %q after byte %d", c, d.i)
	}
	v := d.s[d.i : d.i+j]
	d.i += j + 1
	return v, nil
}

func (d *serReader) count(c byte) (int, error) {
	v, err := d.until(c)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("a bad count %q", v)
	}
	return n, nil
}

// str reads the "..." of a string of n bytes.
func (d *serReader) str(n int) (string, error) {
	if err := d.expect(`"`); err != nil {
		return "", err
	}
	if d.i+n+1 > len(d.s) || d.s[d.i+n] != '"' {
		return "", fmt.Errorf("a string of %d bytes at byte %d is not closed there", n, d.i)
	}
	v := d.s[d.i : d.i+n]
	d.i += n + 1
	return v, nil
}

func (d *serReader) value() error {
	if d.depth > 4096 {
		return fmt.Errorf("nested deeper than 4096")
	}
	if d.i+2 > len(d.s) {
		return fmt.Errorf("cut at byte %d", d.i)
	}
	tok := d.s[d.i]
	if tok == 'N' {
		return d.expect("N;")
	}
	d.i++
	if err := d.expect(":"); err != nil {
		return err
	}
	switch tok {
	case 'b', 'i', 'd', 'r', 'R':
		_, err := d.until(';')
		return err
	case 's':
		n, err := d.count(':')
		if err != nil {
			return err
		}
		v, err := d.str(n)
		if err != nil {
			return err
		}
		if err := d.expect(";"); err != nil {
			return err
		}
		if isSerialized(v) {
			if err := unserializeWhole(v, d.depth+1); err != nil {
				return fmt.Errorf("a serialized string inside: %w", err)
			}
		}
		return nil
	case 'E':
		n, err := d.count(':')
		if err != nil {
			return err
		}
		if _, err := d.str(n); err != nil {
			return err
		}
		return d.expect(";")
	case 'a':
		n, err := d.count(':')
		if err != nil {
			return err
		}
		return d.members(n)
	case 'O':
		n, err := d.count(':')
		if err != nil {
			return err
		}
		if _, err := d.str(n); err != nil {
			return err
		}
		if err := d.expect(":"); err != nil {
			return err
		}
		m, err := d.count(':')
		if err != nil {
			return err
		}
		return d.members(m)
	}
	return fmt.Errorf("an unknown token %q", tok)
}

// members reads {key value ...} with n pairs.
func (d *serReader) members(n int) error {
	if err := d.expect("{"); err != nil {
		return err
	}
	d.depth++
	for range n {
		if d.i >= len(d.s) || d.s[d.i] != 'i' && d.s[d.i] != 's' {
			return fmt.Errorf("a key that is not an integer or a string at byte %d", d.i)
		}
		if err := d.value(); err != nil {
			return err
		}
		if err := d.value(); err != nil {
			return err
		}
	}
	d.depth--
	return d.expect("}")
}
