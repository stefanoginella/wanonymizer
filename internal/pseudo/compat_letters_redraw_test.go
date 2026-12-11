package pseudo

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// drawWith returns an email whose first draw holds each of subs, in any
// case, and that draw.
func drawWith(t *testing.T, subs ...string) (email, draw string) {
	t.Helper()
	for i := range 200000 {
		email = "with" + strconv.Itoa(i) + "@mail.test"
		d := firstDraw(t, email)
		holds := true
		for _, sub := range subs {
			holds = holds && strings.Contains(strings.ToLower(d), sub)
		}
		if holds {
			return email, d
		}
	}
	t.Fatalf("no draw with %q", subs)
	return "", ""
}

// mapLetters returns s with each ASCII letter at its offset from the
// upper-case and the lower-case code point of an alphabet.
func mapLetters(s string, upper, lower rune) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'A' && r <= 'Z':
			return upper + r - 'A'
		case r >= 'a' && r <= 'z':
			return lower + r - 'a'
		}
		return r
	}, s)
}

// replaceFold returns s with the first sub, matched in any case,
// replaced with repl.
func replaceFold(s, sub, repl string) string {
	i := strings.Index(strings.ToLower(s), sub)
	return s[:i] + repl + s[i+len(sub):]
}

// F-58, D-46: the unicode collations give a compatibility letter, which
// decomposes to ASCII letters (NFKD), the primary weights of those
// letters, give an enclosing mark none, and read the letters and the
// characters that the MariaDB cross-check found, such as a combining
// Latin letter or an Arabic tatweel, as the draw reads; such an own
// display name gets another name.
func TestRedrawFoldsCompatibilityLettersAndMarks(t *testing.T) {
	roman := strings.NewReplacer("I", "Ⅰ", "V", "Ⅴ", "X", "Ⅹ", "L", "Ⅼ", "C", "Ⅽ", "D", "Ⅾ", "M", "Ⅿ",
		"i", "ⅰ", "v", "ⅴ", "x", "ⅹ", "l", "ⅼ", "c", "ⅽ", "d", "ⅾ", "m", "ⅿ")
	for _, c := range []struct {
		name, sub string
		own       func(draw string) string
	}{
		{"circled letters", "", func(d string) string { return mapLetters(d, 'Ⓐ', 'ⓐ') }},
		{"math bold letters", "", func(d string) string { return mapLetters(d, '𝐀', '𝐚') }},
		{"Roman numerals", "l", roman.Replace},
		{"letterlike script l", "l", func(d string) string {
			return strings.NewReplacer("L", "ℒ", "l", "ℓ").Replace(d)
		}},
		{"ordinal a", "a", func(d string) string { return replaceFold(d, "a", "ª") }},
		{"modifier letters", "th", func(d string) string { return replaceFold(d, "th", "ᵗʰ") }},
		{"ligature st", "st", func(d string) string { return replaceFold(d, "st", "ﬆ") }},
		{"ligature ffi", "ffi", func(d string) string { return replaceFold(d, "ffi", "ﬃ") }},
		{"enclosing circle", "", func(d string) string { return d[:1] + "⃝" + d[1:] }},
		{"combining small letter a", "a", func(d string) string { return replaceFold(d, "a", "ͣ") }},
		{"insular d", "d", func(d string) string { return replaceFold(d, "d", "ꝺ") }},
		{"Arabic tatweel", "", func(d string) string { return d[:1] + "ـ" + d[1:] }},
	} {
		t.Run(c.name, func(t *testing.T) {
			email, draw := drawWith(t, c.sub)
			own := c.own(draw)
			if own == draw {
				t.Fatalf("own %q is the draw", own)
			}
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "compat", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}

// F-58, D-46: the decimal digits of every script compare as the ASCII
// digits, so a synthetic display name is not the own name with other
// digits for the digits of its tag.
func TestSyntheticDisplayNameFoldsDigitsOfEveryScript(t *testing.T) {
	user := func(login, own string) User {
		t.Helper()
		g, err := New(bytes.NewReader(make([]byte, 32)), Synthetic, LocaleEN)
		if err != nil {
			t.Fatal(err)
		}
		u, err := g.User(Original{Login: login, Email: login + "@corp.test", DisplayName: own}, redrawLengths)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	var login, name string
	for i := range 1000 {
		login = "digits" + strconv.Itoa(i)
		if name = user(login, "Other").DisplayName; strings.ContainsAny(name, "234567") {
			break
		}
	}
	own := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '٠' + r - '0' // the Arabic-Indic digits
		}
		return r
	}, name)
	if own == name {
		t.Fatal("no synthetic display name with a digit")
	}
	if u := user(login, own); u.DisplayName == name {
		t.Errorf("own display name %q got the equal %q back", own, u.DisplayName)
	}
}
