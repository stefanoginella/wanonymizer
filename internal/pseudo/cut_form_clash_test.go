package pseudo

import (
	"bytes"
	"strings"
	"testing"
)

// When another original holds the longest cut form of a memo login, the
// cut takes a shorter prefix with the same tag (D-34), not a longer tag.
func TestCutFormClashKeepsTagWithShorterPrefix(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	orig := Original{Login: "alice", Email: "alice@corp.test"}
	wide, err := g.User(orig, Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	i := strings.LastIndexAny(wide.Login, ".-")
	name, tag := wide.Login[:i], wide.Login[i:]
	limit := len(wide.Login) - 2
	longest := strings.TrimSuffix(name[:limit-len(tag)], ".") + tag
	g.issued[longest] = digest{0xff}

	cut, err := g.User(orig, Lengths{Login: limit, Slug: limit, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("wide %q, taken %q, cut %q", wide.Login, longest, cut.Login)
	if cut.Login == longest {
		t.Fatalf("cut login %q is held by another original", cut.Login)
	}
	if !strings.HasSuffix(cut.Login, tag) || !strings.HasPrefix(name, strings.TrimSuffix(cut.Login, tag)) {
		t.Errorf("cut login %q is not a shorter prefix of %q with tag %q", cut.Login, name, tag)
	}
}
