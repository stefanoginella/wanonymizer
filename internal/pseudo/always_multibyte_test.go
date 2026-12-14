package pseudo_test

import (
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-20: the always filler of an entry with a 3-byte or a
// 4-byte UTF-8 letter keeps each letter's UTF-8 byte length, so the
// filler has the entry's length in bytes.
func TestAlwaysFillerKeepsMultiByteLetterLengths(t *testing.T) {
	g, err := pseudo.New(testutil.SeededReader("always multibyte"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, entry := range []string{"Phở Lunora", "Ấn Lunora", "𐐀𐐨 Lunora", "Lunora 𐐨x"} {
		for n := 0; n < 3; n++ {
			f := g.Always(entry, n)
			if len(f) != len(entry) || utf8.RuneCountInString(f) != utf8.RuneCountInString(entry) {
				t.Errorf("Always(%q, %d) = %q: %d bytes, %d characters; want %d and %d", entry, n, f, len(f), utf8.RuneCountInString(f), len(entry), utf8.RuneCountInString(entry))
				continue
			}
			got := []rune(f)
			for i, e := range []rune(entry) {
				if e >= utf8.RuneSelf && unicode.IsLetter(e) && (!unicode.IsLetter(got[i]) || utf8.RuneLen(got[i]) != utf8.RuneLen(e)) {
					t.Errorf("Always(%q, %d) = %q: letter %q of %d bytes became %q of %d", entry, n, f, e, utf8.RuneLen(e), got[i], utf8.RuneLen(got[i]))
				}
			}
		}
	}
}
