package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-13 (AC-02): an image file name stays with each part that
// WordPress adds next to its pixel size or density mark, and with each
// image type.
func TestSweepKeepsEachFormOfAnImageName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "image name forms")
	names := []string{
		"made-up@2x-rotated.png", "made-up@2x-12.png", "made-up@0.5x12.png",
		"made_up_02-1024x1024-scaled@2x.jpg", "made_up_02-1024x1024@2x-300x300.jpg",
	}
	for _, ext := range []string{
		"png", "jpg", "jpeg", "gif", "webp", "avif", "svg", "bmp", "ico", "tif", "tiff", "heic",
	} {
		names = append(names, "made_up_02-1024x1024."+ext, "made-up@2x-245x245."+ext)
	}
	for _, v := range names {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018 F-04, F-22 (AC-02): each other image type, a pixel size of 5
// digits, and a density mark with a capital X stay too.
func TestSweepKeepsAnImageNameOfARareForm(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "rare image names")
	for _, v := range []string{
		"made_up_02-1024x1024.jpe", "made_up_02-1024x1024.jfif", "made_up_02-1024x1024.heif", "made_up_02-1024x1024.svgz",
		"made-up@2x-245x245.jpe", "made-up@2x-245x245.jfif", "made-up@2x-245x245.heif", "made-up@2x-245x245.svgz",
		"made_up_02-12000x9000.jpg", "made_up_02-1024x1024@2X.jpg",
		"made-up-12-0123-2026@2x.png", // digits next to digits, as before
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018 F-16, F-22 (D-03): a phone number is replaced with its extension
// when it has square brackets, when its extension is no pixel size, and
// when no image type ends the name.
func TestSweepReplacesAPhoneNumberWhoseExtensionIsNoPixelSize(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "extensions")
	for _, c := range []struct{ phone, after string }{
		{"[201] 555-1234x1024", ".jpg"},
		{"201-555-1234x0768", ".jpg"},
		{"201-555-1234x1024", ".jpgx"},
		{"201-555-1234x1024", ".jpg.pdf"},
		{"201-555-1234x1024", ", made-up.jpg"},
		{"201-555-1234x1024", "-" + strings.Repeat("a", 250) + ".jpgx"}, // the type ends at 255 bytes
	} {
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

// Q-018 F-22 (AC-02): only the name of the image size gives no hint: a
// hint word in a name inside the size keeps its hint.
func TestSweepKeepsTheHintOfANameInsideAnImageSize(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "hints inside a size")
	const digits = "2015550123"
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "thumb", "phone"}, SizeName: 2}
	if got, c := s.Sweep(digits+"-480x212.jpg", f); strings.Contains(got, digits) || c == (sweep.Counts{}) {
		t.Errorf("Sweep = %q, %+v; want the digits replaced", got, c)
	}
}
