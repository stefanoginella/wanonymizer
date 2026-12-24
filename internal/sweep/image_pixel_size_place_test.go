package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-02 (Q-018.AC-02): an image file name that ends in a pixel size
// stays, also when an earlier pixel size in it is followed by a word: the
// thumbnail of an uploaded file whose own name already holds a size.
func TestSweepKeepsAnImageNameWithAnEarlierPixelSizeAndAWord(t *testing.T) {
	for _, v := range []string{
		"made_up_02-1024x1024-copy-150x150.jpg",
		"made_up_02-1024x1024-min-300x300.png",
		"made_up_02-1024x1024-edited-300x300.jpg",
		"2026/01/made_up_02-1024x1024-copy-150x150.jpg",
	} {
		t.Run(v, func(t *testing.T) {
			s, _ := newSweeper(t, pseudo.Realistic, "earlier pixel size")
			if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
				t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
			}
		})
	}
}

// Q-018 F-07: the main file of a scaled, turned, or edited image stays when
// its uploaded name ends in a pixel size, as its thumbnails do.
func TestSweepKeepsAnEditedImageNameAfterItsPixelSize(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "edited image names")
	for _, v := range []string{
		"made_up_02-1920x1080.jpg", "made_up_02-1920x1080-300x169.jpg",
		"made_up_02-1920x1080-scaled.jpg", "2026/01/made_up_02-1920x1080-scaled.jpg",
		"made_up_02-1024x1024-rotated.jpg", "made_up_02-1024x1024-e1700000000000.jpg",
		"made_up_02-1024x1024-1.jpg", "banner-1920x1080-scaled.jpg",
		"banner-2-1920x1080-scaled.jpg", "made_up_2026-1920x1080-scaled.jpg",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018 F-02 (AC-02, D-03): a phone number in an image file name is
// replaced when a word stands between it and the pixel size, and when the
// phone matcher reads its last digits, a number after it, and the pixel
// size as one number.
func TestSweepReplacesAPhoneNumberSomeTextBeforeAPixelSize(t *testing.T) {
	for _, c := range []struct{ phone, after string }{
		{"201-555-0123", "-copy-150x150.jpg"},
		{"201 555 0171", "-12-1024x1024.jpg"},
		{"201_555_0171", "-12-1024x1024.jpg"},
		{"030/1234567", "-1024x768.jpg"},
	} {
		s, _ := newSweeper(t, pseudo.Realistic, "text before a pixel size")
		v := c.phone + c.after
		got, n := s.Value(v, "", 0)
		if len(got) != len(v) || !strings.HasSuffix(got, c.after) || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want only the phone number replaced", v, got, n)
			continue
		}
		if why := samePhoneShape(got[:len(c.phone)], c.phone); why != "" {
			t.Errorf("Value(%q) = %q: %s", v, got, why)
		}
	}
}
