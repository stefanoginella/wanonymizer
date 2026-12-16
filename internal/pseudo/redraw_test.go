package pseudo

import (
	"bytes"
	"strings"
	"testing"
)

var redrawLengths = Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250}

// firstUser returns the replacement that a new login with email gets
// from a generator of the zero key and the locale when its row has no
// display name of its own, so that nothing is drawn again: its login
// and display name are those of the first draw of email.
func firstUser(t *testing.T, locale Locale, email string) User {
	t.Helper()
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, locale)
	if err != nil {
		t.Fatal(err)
	}
	u, err := g.User(Original{Login: "first-draw", Email: email}, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// firstDraw returns the realistic display name that a new login with
// email would get before any redraw, from a generator of the zero key.
func firstDraw(t *testing.T, email string) string {
	t.Helper()
	return firstUser(t, LocaleEN, email).DisplayName
}

// namePart returns a realistic login, or the local part of an email,
// without its tag.
func namePart(login string) string {
	return login[:max(strings.LastIndexByte(login, '.'), 0)]
}

// F-56, D-33: a new login whose first draw equals the row's own display
// name is drawn again before its login is built, so the display name is
// the first redraw of its seed (D-30), and the login and the email carry
// that name: their name part is the login form of the redrawn given
// name, a dot, and the login form of its surname, or for es of its two
// surnames joined by a hyphen (M-010 D-06, D-09).
func TestRedrawnNameOfANewLoginBuildsItsLoginAndEmail(t *testing.T) {
	const email = "redraw@mail.test"
	for _, locale := range []Locale{LocaleEN, LocaleFR, LocaleES} {
		t.Run(string(locale), func(t *testing.T) {
			own := firstUser(t, locale, email).DisplayName
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, locale)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "redraw", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if strings.EqualFold(u.DisplayName, own) {
				t.Fatalf("display name %q equals the row's own %q", u.DisplayName, own)
			}
			n := g.names.nameOf(g.sum(kindNameAgain, email+"\x00"+"1"))
			given, surnames := g.names.given[n.first], []string{g.names.surnames[n.last]}
			if locale == LocaleES {
				surnames = append(surnames, g.names.surnames[n.last2])
			}
			if redrawn := given + " " + strings.Join(surnames, " "); u.DisplayName != redrawn {
				t.Fatalf("display name %q is not %q, the first redraw of the row's own %q", u.DisplayName, redrawn, own)
			}
			lasts := make([]string, len(surnames))
			for i, s := range surnames {
				lasts[i] = loginForm(s)
			}
			want := loginForm(given) + "." + strings.Join(lasts, "-")
			if namePart(u.Login) != want {
				t.Errorf("login %q is not %q and a tag, built from the redrawn name %q", u.Login, want, u.DisplayName)
			}
			local, ok := strings.CutSuffix(u.Email, "@example.com")
			if !ok || namePart(local) != want {
				t.Errorf("email %q is not %q, a tag, and @example.com, built from the redrawn name %q", u.Email, want, u.DisplayName)
			}
		})
	}
}

// F-56, D-33: for a login seen before, a row whose own display name
// equals the memo name gets its display name drawn again, and keeps the
// memo login and email (AC-02).
func TestSeenLoginRedrawsOnlyThatRowsDisplayName(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	first, err := g.User(Original{Login: "seen", Email: "seen@mail.test", DisplayName: "Seen Original"}, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	again, err := g.User(Original{Login: "seen", Email: "seen@mail.test", DisplayName: first.DisplayName}, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	if strings.EqualFold(again.DisplayName, first.DisplayName) {
		t.Fatalf("display name %q equals the row's own %q", again.DisplayName, first.DisplayName)
	}
	if again.Login != first.Login || again.Email != first.Email {
		t.Errorf("login and email %q %q, want the memo %q %q", again.Login, again.Email, first.Login, first.Email)
	}
}

// F-57, D-33: the compare with the row's own display name ignores case
// and the spaces around it.
func TestRedrawComparesWithoutCaseAndSpaces(t *testing.T) {
	const email = "variant@mail.test"
	draw := firstDraw(t, email)
	for name, own := range map[string]string{
		"upper case":    strings.ToUpper(draw),
		"lower case":    strings.ToLower(draw),
		"spaces around": "  " + draw + "\t ",
	} {
		t.Run(name, func(t *testing.T) {
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "variant", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}

// F-58, D-40: the compare folds accented Latin letters, precomposed or
// with a combining accent, to their base letters, as the WordPress
// collations do, so an accented spelling of the draw is drawn again.
func TestRedrawComparesWithoutAccents(t *testing.T) {
	const email = "accent@mail.test"
	draw := firstDraw(t, email)
	precomposed := strings.NewReplacer("a", "á", "e", "ë", "i", "î", "o", "ø", "u", "ű", "n", "ñ", "c", "č",
		"s", "ş", "z", "ž", "l", "ł", "y", "ÿ", "A", "Å", "E", "É", "O", "Ö", "S", "Š", "C", "Ç", "D", "Ď")
	for name, own := range map[string]string{
		"precomposed":        precomposed.Replace(draw),
		"combining":          strings.NewReplacer("a", "a\u0301", "e", "e\u0300", "o", "o\u0308").Replace(draw),
		"upper and accented": strings.ToUpper(precomposed.Replace(draw)),
	} {
		t.Run(name, func(t *testing.T) {
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "accent", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}
