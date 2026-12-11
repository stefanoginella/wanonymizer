package pseudo_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-004.AC-01 (supersedes M-003.AC-08): for display_name, never the row's own original, in the
// synthetic style too.
func TestSyntheticDisplayNameNeverOwnOriginal(t *testing.T) {
	g, err := pseudo.New(testutil.SeededReader("synthetic own"), pseudo.Synthetic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	lengths := pseudo.Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 4}
	u, err := g.User(pseudo.Original{Login: "alice", Email: "alice@mail.test", DisplayName: "User"}, lengths)
	if err != nil {
		t.Fatalf("User: %v", err)
	}
	if strings.EqualFold(u.DisplayName, "User") {
		t.Fatalf("display_name %q equals the row's own original %q", u.DisplayName, "User")
	}
}
