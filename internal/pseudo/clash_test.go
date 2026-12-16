package pseudo_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// isTag reports whether s is a tag of D-04: 4 or more characters of
// lowercase base32.
func isTag(s string) bool {
	if len(s) < 4 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < 'a' || c > 'z') && (c < '2' || c > '7') {
			return false
		}
	}
	return true
}

// F-18, M-004.AC-01 (supersedes M-003.AC-08), M-002.AC-02 (risk: a replacement that can be
// reversed): realistic users whose short columns cut the name part to a
// few letters, so that 4-character tags clash and take longer ones.
// Every value holds no original, and every email carries a tag of 4 or
// more characters after its name part: its login's tag, or its own when
// another email of the same login took the login's address.
func TestRealisticClashesKeepNoOriginalAndTagEveryEmail(t *testing.T) {
	const n = 60000
	lengths := pseudo.Lengths{Login: 9, Slug: 9, Email: 100, URL: 100, DisplayName: 250}
	g, err := pseudo.New(testutil.SeededReader("pseudo clashes"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	longTags, ownTags := 0, 0
	for i := range n {
		orig := pseudo.Original{
			Login: fmt.Sprintf("rcnry_user_%06d", i/2*2), // every login twice, with two emails
			Email: fmt.Sprintf("rcnry.user.%06d@mail.test", i),
		}
		u, err := g.User(orig, lengths)
		if err != nil {
			t.Fatalf("user %d: User: %v", i, err)
		}
		for what, v := range map[string]string{
			"login": u.Login, "slug": u.Slug, "email": u.Email, "url": u.URL, "display name": u.DisplayName,
		} {
			if strings.Contains(strings.ToLower(v), "rcnry") || strings.Contains(v, "mail.test") {
				t.Fatalf("user %d: the %s %q holds the original", i, what, v)
			}
		}

		cut := strings.LastIndexByte(u.Login, '.')
		if cut <= 0 || !isTag(u.Login[cut+1:]) {
			t.Fatalf("user %d: login %q has no name part and tag", i, u.Login)
		}
		if len(u.Login)-cut-1 > 4 {
			longTags++
		}
		loginName := u.Login[:cut]
		local, ok := strings.CutSuffix(u.Email, "@example.com")
		at := strings.LastIndexByte(local, '.')
		if !ok || at <= 0 || !isTag(local[at+1:]) || strings.HasPrefix(loginName, local) {
			t.Fatalf("user %d: email %q has no tag of 4 or more after its name part (login %q)", i, u.Email, u.Login)
		}
		if local != u.Login {
			ownTags++
		}
	}
	if longTags == 0 || ownTags == 0 {
		t.Fatalf("%d logins with a longer tag and %d emails with their own tag: the test forces neither", longTags, ownTags)
	}
	t.Logf("%d logins with a longer tag, %d emails with their own tag", longTags, ownTags)
}
