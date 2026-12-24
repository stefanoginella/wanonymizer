package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-02: the edges of the rule for image file names. A name stays
// when its last pixel size comes after another one and an edit of the
// image. A number that reads into the pixel size is replaced without it
// (D-03), and a number that is no part of an image file name, or whose
// end is no pixel size, is replaced whole.
func TestSweepEndsAnImageNameAtItsPixelSize(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "image name edges")
	for _, c := range []struct{ before, phone, after string }{
		{"made_up_02-1024x1024-e1700000000000-150x150.jpg", "", ""},
		{"made_up_02-4000x3000-scaled-300x200.jpg", "", ""},
		{"", "030-1234567", "-1024x768.jpg"},
		{"", "030-1234567", "-1024x768@2x.jpg"},
		{"", "201-555-0123x1024", ".jpg"}, // no size starts with 0
		{"", "+1-201-555-1234x1024", ".jpg"},
		{"", "(201) 555-1234x1024", ".jpg"},
		{"", "201-555-1234x1024", ".pdf"},
		{"", "201-555-1234x1024", ""},
	} {
		v := c.before + c.phone + c.after
		got, n := s.Value(v, "", 0)
		if c.phone == "" {
			if got != v || n != (sweep.Counts{}) {
				t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, n)
			}
			continue
		}
		if len(got) != len(v) || !strings.HasSuffix(got, c.after) || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want one phone number replaced and %q as it is", v, got, n, c.after)
			continue
		}
		if why := samePhoneShape(got[:len(c.phone)], c.phone); why != "" {
			t.Errorf("Value(%q) = %q: %s", v, got, why)
		}
	}
}

// Q-018.AC-02: the end of a name decides whether it is an image file
// name, also when the sweep read the same digits, with the same text
// next to them, in another name before.
func TestSweepReadsTheEndOfEachImageName(t *testing.T) {
	const image, document = "made_up_02-1024x1024-e1700000000000-150x150.jpg", "made_up_02-1024x1024-e1700000000000-150x150.pdf"
	for _, order := range [][]string{{image, document, image}, {document, image, document}} {
		s, _ := newSweeper(t, pseudo.Realistic, "image name ends")
		for _, v := range order {
			if got, _ := s.Value(v, "", 0); (got == v) != (v == image) {
				t.Errorf("in the order %q: Value(%q) = %q; want only the image file name as it is", order, v, got)
			}
		}
	}
}
