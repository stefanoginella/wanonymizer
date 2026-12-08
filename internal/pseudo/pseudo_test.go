package pseudo_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-002.AC-02 (edge): 200,000 distinct users from one seeded run key, so
// that 4-character tags clash: every login, slug, and email stays
// distinct (compared without case) and every value fits its declared
// length, in both styles and with the core and with shorter lengths.
func TestUsersStayDistinctAndFitTheirLengths(t *testing.T) {
	const n = 200000
	core := pseudo.Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250}
	short := pseudo.Lengths{Login: 20, Slug: 20, Email: 40, URL: 40, DisplayName: 250}
	for _, c := range []struct {
		name  string
		style pseudo.Style
		max   pseudo.Lengths
	}{
		{"realistic, core lengths", pseudo.Realistic, core},
		{"synthetic, core lengths", pseudo.Synthetic, core},
		{"realistic, short lengths", pseudo.Realistic, short},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, err := pseudo.New(testutil.SeededReader("pseudo "+c.name), c.style, pseudo.LocaleEN)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			seen := map[string]map[string]int{"login": {}, "slug": {}, "email": {}}
			for i := range n {
				orig := pseudo.Original{
					Login: fmt.Sprintf("rcnry_user_%06d", i),
					Email: fmt.Sprintf("rcnry.user.%06d@mail.test", i),
				}
				u, err := g.User(orig, c.max)
				if err != nil {
					t.Fatalf("user %d: User: %v", i, err)
				}
				for _, f := range []struct {
					name  string
					value string
					max   int
				}{
					{"login", u.Login, c.max.Login},
					{"slug", u.Slug, c.max.Slug},
					{"email", u.Email, c.max.Email},
					{"url", u.URL, c.max.URL},
					{"display name", u.DisplayName, c.max.DisplayName},
				} {
					if f.value == "" || len(f.value) > f.max {
						t.Fatalf("user %d: %s %q has %d characters, want 1 to %d", i, f.name, f.value, len(f.value), f.max)
					}
					if m, ok := seen[f.name]; ok {
						key := strings.ToLower(f.value)
						if j, dup := m[key]; dup {
							t.Fatalf("users %d and %d share the %s %q", j, i, f.name, f.value)
						}
						m[key] = i
					}
				}
			}
		})
	}
}
