package pseudo

import (
	"bytes"
	"strings"
	"testing"
)

var redrawLengths = Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250}

// firstDraw returns the realistic display name that a new login with
// email would get before any redraw, from a generator of the zero key.
func firstDraw(t *testing.T, email string) string {
	t.Helper()
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic)
	if err != nil {
		t.Fatal(err)
	}
	f, l := g.name(email)
	return firstNames[f] + " " + lastNames[l]
}

// F-56, D-33: a new login whose first draw equals the row's own display
// name is drawn again before its login is built, so the login and the
// email carry the redrawn name, not the original's.
func TestRedrawnNameOfANewLoginBuildsItsLoginAndEmail(t *testing.T) {
	const email = "redraw@mail.test"
	own := firstDraw(t, email)
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic)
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
	name := strings.ToLower(strings.ReplaceAll(u.DisplayName, " ", "."))
	if !strings.HasPrefix(u.Login, name+".") {
		t.Errorf("login %q is not built from the redrawn name %q", u.Login, u.DisplayName)
	}
	if !strings.HasPrefix(u.Email, name+".") {
		t.Errorf("email %q is not built from the redrawn name %q", u.Email, u.DisplayName)
	}
}

// F-56, D-33: for a login seen before, a row whose own display name
// equals the memo name gets its display name drawn again, and keeps the
// memo login and email (AC-02).
func TestSeenLoginRedrawsOnlyThatRowsDisplayName(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic)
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
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic)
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
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic)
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
