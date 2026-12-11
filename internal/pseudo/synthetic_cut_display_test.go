package pseudo

import (
	"bytes"
	"strings"
	"testing"
)

// M-002.AC-02 (D-31) with D-04's synthetic look: when a later, shorter
// column cuts the synthetic login user-<tag>, the display name stays
// "User <tag>".
func TestSyntheticCutLoginKeepsDisplayNameTag(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Synthetic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	orig := Original{Login: "alice", Email: "alice@corp.test", DisplayName: "Alice"}
	wide, err := g.User(orig, Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	tag := strings.TrimPrefix(wide.Login, "user-")
	limit := len(wide.Login) - 1
	cut, err := g.User(orig, Lengths{Login: limit, Slug: limit, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("wide login %q display %q; cut login %q display %q", wide.Login, wide.DisplayName, cut.Login, cut.DisplayName)
	if cut.Login == wide.Login || !strings.HasSuffix(cut.Login, "-"+tag) {
		t.Fatalf("setup: cut login %q, want a cut of %q with tag %q", cut.Login, wide.Login, tag)
	}
	if want := "User " + tag; cut.DisplayName != want {
		t.Errorf("display name after cut login %q = %q, want %q", cut.Login, cut.DisplayName, want)
	}
}
