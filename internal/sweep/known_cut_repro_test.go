package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// A known user's email in a column shorter than its replacement keeps
// the shape of an email, as the email rule cuts it (M-002 D-31).
func TestKnownEmailInShortColumnStaysAnEmail(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "known cut")
	orig := pseudo.Original{Login: "jane", Email: "jane@realmail.org"}
	u, err := gen.User(orig, pseudo.Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	s.Know(orig.Email, u.Email)
	const limit = 20
	got, c := s.Value("jane@realmail.org", "contact", limit)
	t.Logf("user email %q (%d), swept %q, counts %+v", u.Email, len(u.Email), got, c)
	if len(u.Email) <= limit {
		t.Skipf("replacement %q fits %d", u.Email, limit)
	}
	if !strings.HasSuffix(got, "@example.com") || len(got) > limit {
		t.Errorf("known email in varchar(%d) = %q, want an @example.com email of at most %d characters", limit, got, limit)
	}
}
