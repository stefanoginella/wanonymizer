package pseudo

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// D-30 / AC-01: a row must never get back its own original display name.
// An accented original ("María Stewart") equals the unaccented draw
// ("Maria Stewart") under utf8mb4_unicode_520_ci; the redraw should catch it.
func TestAccentedOwnDisplayNameIsRedrawn(t *testing.T) {
	accent := map[string]string{"Maria": "María", "Jose": "José", "Chloe": "Chloé"}
	lengths := Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250}

	// Finding's probe.
	g, err := New(testutil.SeededReader("accent"), Realistic)
	if err != nil {
		t.Fatal(err)
	}
	u, err := g.User(Original{Login: "probe_168", Email: "probe.168@mail.test", DisplayName: "María Stewart"}, lengths)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("probe: own %q -> %q", "María Stewart", u.DisplayName)

	// Construct: find a row whose first draw has an accentable first name.
	for i := 0; i < 100000; i++ {
		g, _ := New(testutil.SeededReader("accent"), Realistic)
		email := "row" + strconv.Itoa(i) + "@mail.test"
		f, l := g.name(email)
		acc, ok := accent[firstNames[f]]
		if !ok {
			continue
		}
		own := acc + " " + lastNames[l]
		u, err := g.User(Original{Login: "row" + strconv.Itoa(i), Email: email, DisplayName: own}, lengths)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("constructed: own %q -> %q", own, u.DisplayName)
		if strings.EqualFold(u.DisplayName, firstNames[f]+" "+lastNames[l]) {
			t.Fatalf("row with display_name %q got %q back (equal under an accent-insensitive collation)", own, u.DisplayName)
		}
		return
	}
	t.Fatal("no accentable draw found")
}
