package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-02: an image file name that ends in a pixel size or holds a
// density mark stays and counts as nothing: alone, after a folder, in a
// URL, and in text, with each suffix that WordPress adds (-scaled, a
// number, -e and a time, a pixel size, a second extension).
func TestSweepKeepsAnImageNameWithAPixelSizeOrADensityMark(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "image names")
	for _, v := range []string{
		"made_up_02-1024x1024.jpg", "2026/01/made_up_02-1024x1024.jpg", "made_up_02-1024x1024.JPG",
		"made_up_02-1024x1024.jpg.webp", "made_up_02-1024x1024@2x.jpg",
		"made-up@2x-245x245.png", "made-up@0.5x2.png", "made-up@1.5x-300x300.png",
		"made-up@2x-scaled.png", "made-up@2x-1.png", "made-up@2x-e1700000000000.png",
		"made-up@3x-1-150x150.webp", "made-up@2x.png.webp",
		"https://kcnry-site.test/uploads/made_up_02-1024x1024.jpg?ver=2",
		"https://kcnry-site.test/uploads/made-up@2x-245x245.png",
		"See made_up_02-1024x1024.jpg and made-up@2x-245x245.png.",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018.AC-02 (D-03): a phone number in an image file name is replaced,
// and the rest of the name stays, its pixel size and density mark too.
func TestSweepReplacesAPhoneNumberInAnImageName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phones in image names")
	for _, c := range []struct{ phone, rest string }{
		{"333-1234567", ".jpg"},
		{"201-555-0123", ".jpg"},
		{"201-555-0123", "-scaled.jpg"},
		{"201-555-0123", "@2x.png"},
		{"201-555-0123", "@2x-245x245.png"},
		{"201-555-0123", "_made_up_02-1024x1024.jpg"},
		{"201-555-0123", "/made_up_02-1024x1024.jpg"},
		{"201 555 0123", " made_up_02-1024x1024.jpg"},
	} {
		v := c.phone + c.rest
		got, n := s.Value(v, "", 0)
		if len(got) != len(v) || !strings.HasSuffix(got, c.rest) {
			t.Errorf("Value(%q) = %q; want %q at its end as it is", v, got, c.rest)
			continue
		}
		if why := samePhoneShape(got[:len(c.phone)], c.phone); why != "" || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q (%s), %+v; want a phone replacement of %s", v, got, why, n, c.phone)
		}
	}
}

// Q-018.AC-02 (D-03): an email address in an image file name is
// replaced, and so is an address whose domain only starts like a density
// mark.
func TestSweepReplacesAnEmailAddressInAnImageName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "emails in image names")
	for _, v := range []string{
		"jane@scnry-mail.it.jpg", "jane@scnry-mail.it-1024x1024.jpg", "scnry@2x-studio.it",
	} {
		if got, c := s.Value(v, "", 0); strings.Contains(got, "scnry") || c != (sweep.Counts{Email: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want an email replacement", v, got, c)
		}
	}
	const email = "jane@scnry-mail.it"
	for _, rest := range []string{"@2x.png", "@2x-245x245.png", "-made_up_02-1024x1024.jpg", "/made-up@2x-245x245.png"} {
		want := emailRule(t, gen, email) + rest
		if got, c := s.Value(email+rest, "", 0); got != want || c != (sweep.Counts{Email: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q and one email", email+rest, got, c, want)
		}
	}
}
