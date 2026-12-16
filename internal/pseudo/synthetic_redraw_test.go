package pseudo_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-55, M-002 D-40, M-004.AC-01 (supersedes M-003.AC-08): a synthetic display name that equals the
// row's own original takes the next form that keeps the tag as far as
// the length allows: U <tag>, then <tag>, cut to fit.
func TestSyntheticDisplayNameTakesAShorterFormOfItsTag(t *testing.T) {
	orig := pseudo.Original{Login: "bob", Email: "bob@mail.test"}
	lengths := pseudo.Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250}
	first, err := newSynthetic(t).User(orig, lengths)
	if err != nil {
		t.Fatal(err)
	}
	tag := strings.TrimPrefix(first.Login, "user-")
	for _, c := range []struct {
		name, own string
		limit     int
		want      string
	}{
		{"the whole name in another case", " user " + strings.ToUpper(tag) + " ", 250, "U " + tag},
		{"a one-character column", "u", 1, tag[:1]},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := orig
			o.DisplayName = c.own
			l := lengths
			l.DisplayName = c.limit
			u, err := newSynthetic(t).User(o, l)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName != c.want {
				t.Errorf("display name %q, want %q", u.DisplayName, c.want)
			}
		})
	}
}

func newSynthetic(t *testing.T) *pseudo.Generator {
	t.Helper()
	g, err := pseudo.New(testutil.SeededReader("synthetic redraw"), pseudo.Synthetic, pseudo.LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
