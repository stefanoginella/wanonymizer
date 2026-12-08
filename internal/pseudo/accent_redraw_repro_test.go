package pseudo

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// accentVowel returns s with its first plain ASCII vowel in an accented
// form, and false when s has none.
func accentVowel(s string) (string, bool) {
	accent := map[byte]string{'a': "á", 'e': "é", 'i': "í", 'o': "ó", 'u': "ú", 'A': "Á", 'E': "É", 'I': "Í", 'O': "Ó", 'U': "Ú"}
	for i := 0; i < len(s); i++ {
		if a, ok := accent[s[i]]; ok {
			return s[:i] + a + s[i+1:], true
		}
	}
	return "", false
}

// D-30 / AC-01: a row must never get back its own original display name.
// An accented original ("María Stewart") equals the unaccented draw
// ("Maria Stewart") under utf8mb4_unicode_520_ci; the redraw should catch it.
func TestAccentedOwnDisplayNameIsRedrawn(t *testing.T) {
	for i := range 100 {
		email := "row" + strconv.Itoa(i) + "@mail.test"
		draw := firstDraw(t, email)
		own, ok := accentVowel(draw)
		if !ok {
			continue
		}
		g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
		if err != nil {
			t.Fatal(err)
		}
		u, err := g.User(Original{Login: "row" + strconv.Itoa(i), Email: email, DisplayName: own}, redrawLengths)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("constructed: own %q -> %q", own, u.DisplayName)
		if strings.EqualFold(u.DisplayName, draw) {
			t.Fatalf("row with display_name %q got %q back (equal under an accent-insensitive collation)", own, u.DisplayName)
		}
		return
	}
	t.Fatal("no draw with a plain vowel found")
}
