package pseudo

import (
	"bytes"
	"testing"
)

// D-46 with D-40 in the synthetic style: an own display name that only
// the utf8mb4_general_ci reading of ß ("s") equates with the cut form
// "Us" of "User <tag>" must not get that form back.
func TestSyntheticDisplayNameSharpSAsSGeneralCI(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Synthetic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	own := "Uß"
	u, err := g.User(Original{Login: "alice", Email: "alice@corp.test", DisplayName: own},
		Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 2})
	if err != nil {
		t.Fatal(err)
	}
	if foldNames(own, len(u.DisplayName)).same(u.DisplayName) {
		t.Errorf("own display name %q got %q back, equal under a collation reading", own, u.DisplayName)
	}
}
