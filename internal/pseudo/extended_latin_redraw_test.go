package pseudo

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// F-58, D-40: the redraw compare also folds the letters of Latin
// Extended-B, Latin Extended Additional (Vietnamese), and the fullwidth
// Latin letters, which the WordPress collations can compare equal to
// ASCII letters, so such a spelling of the draw is drawn again.
func TestRedrawFoldsExtendedLatinAndFullwidthLetters(t *testing.T) {
	const email = "extended@mail.test"
	draw := firstDraw(t, email)
	fullwidth := func(s string) string {
		return strings.Map(func(r rune) rune {
			switch {
			case r >= 'a' && r <= 'z':
				return r - 'a' + 'ａ'
			case r >= 'A' && r <= 'Z':
				return r - 'A' + 'Ａ'
			}
			return r
		}, s)
	}
	for name, own := range map[string]string{
		"latin extended additional": strings.NewReplacer("a", "ạ", "e", "ễ", "i", "ị", "o", "ộ", "u", "ự",
			"y", "ỹ", "n", "ṅ", "s", "ṣ", "t", "ṭ", "h", "ḥ", "d", "ḍ", "r", "ṛ", "l", "ḷ", "m", "ṃ",
			"A", "Ặ", "E", "Ế", "O", "Ở", "M", "Ṃ", "S", "Ṡ", "T", "Ṭ", "B", "Ḃ", "D", "Ḍ").Replace(draw),
		"latin extended-b": strings.NewReplacer("a", "ǎ", "e", "ȩ", "i", "ǐ", "o", "ơ", "u", "ư",
			"n", "ǹ", "s", "ș", "t", "ț", "r", "ȑ", "l", "ƚ", "b", "ƀ", "d", "ƌ",
			"A", "Ǟ", "E", "Ȩ", "O", "Ơ", "S", "Ș", "T", "Ț", "B", "Ɓ", "D", "Ɗ").Replace(draw),
		"fullwidth": fullwidth(draw),
	} {
		t.Run(name, func(t *testing.T) {
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "extended", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}

// F-58: the finding's case, a row of "<first> Nguyễn" whose draw is
// "<first> Nguyen", gets another name; so does the other way round,
// when the en list spells the name as its Wikidata label does (M-010
// D-05).
func TestRedrawFoldsVietnameseLastName(t *testing.T) {
	other := map[string]string{"Nguyen": "Nguyễn", "Nguyễn": "Nguyen"}
	for i := range 100000 {
		email := "nguyen" + strconv.Itoa(i) + "@mail.test"
		draw := firstDraw(t, email)
		first, last, _ := strings.Cut(draw, " ")
		spelling, ok := other[last]
		if !ok {
			continue
		}
		own := first + " " + spelling
		g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
		if err != nil {
			t.Fatal(err)
		}
		u, err := g.User(Original{Login: "nguyen", Email: email, DisplayName: own}, redrawLengths)
		if err != nil {
			t.Fatal(err)
		}
		if u.DisplayName == draw {
			t.Fatalf("own display name %q got the equal draw %q back", own, u.DisplayName)
		}
		return
	}
	t.Fatal("no draw with the last name Nguyen")
}

// F-58, D-40: a synthetic display name in fullwidth letters equals
// User <tag> under the collations, so it takes the next form.
func TestSyntheticDisplayNameFoldsFullwidthLetters(t *testing.T) {
	orig := Original{Login: "wide", Email: "wide@mail.test"}
	g, err := New(bytes.NewReader(make([]byte, 32)), Synthetic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	first, err := g.User(orig, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	tag := strings.TrimPrefix(first.Login, "user-")
	orig.DisplayName = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'ａ'
		case r >= 'A' && r <= 'Z':
			return r - 'A' + 'Ａ'
		}
		return r
	}, "User "+tag)
	g, err = New(bytes.NewReader(make([]byte, 32)), Synthetic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	u, err := g.User(orig, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	if want := "U " + tag; u.DisplayName != want {
		t.Errorf("own display name %q: display name %q, want %q", orig.DisplayName, u.DisplayName, want)
	}
}

// F-58, D-40: a digraph letter folds to its two base letters, and a
// letter with no ASCII base is kept, so it never equals a draw.
func TestFoldNameDigraphsAndLettersWithoutABase(t *testing.T) {
	for in, want := range map[string]string{
		"ǅemal":  "dzemal",
		"ǈubica": "ljubica",
		"ǋego":   "njego",
		"STRAẞE": "strasse",
		"Ǝrik":   "erik",
		"ɓello":  "bello",
		"Əli":    "əli",
		"ǃxóõ":   "ǃxoo",
	} {
		if got := foldName(in); got != want {
			t.Errorf("foldName(%q) = %q, want %q", in, got, want)
		}
	}
}
