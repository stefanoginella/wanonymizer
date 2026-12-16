package pseudo

import (
	"bytes"
	"strings"
	"testing"
)

// A login that took a 5-character tag after a clash keeps that tag when a
// later, shorter column cuts it (D-19: same name and tag).
func TestCutAfterClashKeepsTag(t *testing.T) {
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	orig := Original{Login: "alice", Email: "alice@corp.test"}
	// Build the 4-character login that the original would get, and
	// reserve it for another original, as a clash would.
	sum := g.sum(kindLogin, orig.Login)
	tags := tagEncoding.EncodeToString(sum[:])
	// The name part of that login: the first login of the original from
	// another generator of the same key, which has no clash.
	probe, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	first, err := probe.User(orig, Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	name, ok := strings.CutSuffix(first.Login, "."+tags[:4])
	if !ok {
		t.Fatalf("setup: the first login %q has not the tag %q", first.Login, tags[:4])
	}
	g.issued[name+"."+tags[:4]] = digest{0xff}

	wide, err := g.User(orig, Lengths{Login: 60, Slug: 50, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(wide.Login, "."+tags[:5]) {
		t.Fatalf("setup: wide login %q, want tag %q", wide.Login, tags[:5])
	}
	limit := len(name) // shorter than name + "." + tag
	cut, err := g.User(orig, Lengths{Login: limit, Slug: limit, Email: 100, URL: 100, DisplayName: 250})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("wide login %q email %q; cut login %q email %q", wide.Login, wide.Email, cut.Login, cut.Email)
	if !strings.HasSuffix(cut.Login, "."+tags[:5]) {
		t.Errorf("cut login %q lost the tag %q of the memo login %q", cut.Login, tags[:5], wide.Login)
	}
}
