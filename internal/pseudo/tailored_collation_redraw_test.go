package pseudo

import (
	"bytes"
	"testing"
)

// F-58, D-46: a collation other than the unicode base can read a letter
// as other ASCII than its base letter, or two ASCII spellings as one; an
// own display name that one of them reads as the draw gets another
// name. The readings are those of MariaDB 11.8 and of the collations
// that MySQL shares with it.
func TestRedrawFoldsTailoredCollationReadings(t *testing.T) {
	for _, c := range []struct {
		name  string
		pairs []string // a letter sequence of the draw and its spelling in the own name, in turn
	}{
		{"swedish ü as y", []string{"y", "ü"}},
		{"swedish ü as y and ű as u", []string{"y", "ü", "u", "ű"}},
		// A collation that composes a letter and its combining mark, as
		// MySQL's 0900 tailorings may (not checked), reads u + U+0308 as ü.
		{"swedish u and a combining diaeresis as y", []string{"y", "u\u0308"}},
		{"danish ű as y", []string{"y", "ű"}},
		{"danish å as aa", []string{"aa", "Å"}},
		{"german2 ä as ae", []string{"ae", "ä"}},
		{"german2 ö as oe", []string{"oe", "ö"}},
		{"german2 ü as ue", []string{"ue", "ü"}},
		{"latin1_german1 æ as a", []string{"a", "æ"}},
		{"lithuanian y as i", []string{"i", "y"}},
		{"lithuanian c as ch", []string{"ch", "c"}},
		{"roman v as u", []string{"u", "v"}},
		{"roman j as i", []string{"i", "j"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var subs []string
			for i := 0; i < len(c.pairs); i += 2 {
				subs = append(subs, c.pairs[i])
			}
			email, draw := drawWith(t, subs...)
			own := draw
			for i := 0; i < len(c.pairs); i += 2 {
				own = replaceFold(own, c.pairs[i], c.pairs[i+1])
			}
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "tailored", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}
