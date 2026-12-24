package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-03 (AC-02, D-03): a phone number right before the density mark
// of an image file name is still replaced when a dated folder, a number,
// or a pixel size is next to it.
func TestSweepReplacesAPhoneNumberNextToOtherDigitsBeforeADensityMark(t *testing.T) {
	const phone = "201-555-0123"
	for _, v := range []string{
		"https://kcnry-site.test/wp-content/uploads/2026/01/" + phone + "@2x-300x300.png",
		"2026/01/" + phone + "@2x-scaled.png",
		"2026/01/" + phone + "@2x-1.png",
		phone + "-1@2x-300x300.png",
		phone + "-300x300@2x-150x150.png",
		phone + "-1@0.5x2.png",
		phone + "-1@2x-scaled.png",
	} {
		s, _ := newSweeper(t, pseudo.Realistic, "phones before density marks")
		if got, c := s.Value(v, "", 0); strings.Contains(got, phone) || c == (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want %s replaced", v, got, c, phone)
		}
	}
}

// Q-018 F-11, Q-018.AC-02 (D-03): of two phone numbers in one run of
// digits before a pixel size, each is replaced once, and the text between
// them and the pixel size stay.
func TestSweepReplacesTwoPhoneNumbersBeforeAPixelSize(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "two phones before a pixel size")
	const first, second, size = "201-555-0123", "030-1234567", "-1024x768.jpg"
	for _, between := range []string{" ", "  "} {
		v := first + between + second + size
		got, n := s.Value(v, "", 0)
		if len(got) != len(v) || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want the same length and a phone count", v, got, n)
			continue
		}
		at := len(first) + len(between)
		if why := samePhoneShape(got[:len(first)], first); why != "" {
			t.Errorf("Value(%q) = %q: first number: %s", v, got, why)
		}
		if got[len(first):at] != between {
			t.Errorf("Value(%q) = %q; want %q between the numbers", v, got, between)
		}
		if why := samePhoneShape(got[at:at+len(second)], second); why != "" {
			t.Errorf("Value(%q) = %q: second number: %s", v, got, why)
		}
		if got[at+len(second):] != size {
			t.Errorf("Value(%q) = %q; want %q at its end as it is", v, got, size)
		}
	}
}

// Q-018.AC-02 (D-03, D-04), Q-018 F-12: under the name of an image size
// with a hint word, a phone number at the start of the file name is
// replaced, also after a folder, in a URL, and before the number of a
// taken name, and the rest stays. A number written as digits only stays.
func TestSweepReadsAPhoneNumberUnderAnImageSizeName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phones under size names")
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "et--phone", "file"}, SizeName: 2}
	for _, c := range []struct{ before, phone, after string }{
		{"", "201-555-0123", "-480x212.jpg"},
		{"2026/01/", "201-555-0123", "-480x212.jpg"},
		{"https://kcnry-site.test/uploads/", "201-555-0123", "-480x212.jpg"},
		{"", "201-555-0123", "-1-480x212.jpg"},
	} {
		v := c.before + c.phone + c.after
		got, n := s.Sweep(v, f)
		if len(got) != len(v) || !strings.HasPrefix(got, c.before) || !strings.HasSuffix(got, c.after) || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Sweep(%q) = %q, %+v; want only the phone number replaced", v, got, n)
			continue
		}
		if why := samePhoneShape(got[len(c.before):len(v)-len(c.after)], c.phone); why != "" {
			t.Errorf("Sweep(%q) = %q: %s", v, got, why)
		}
	}
	const digits = "2015550123-480x212.jpg"
	if got, n := s.Sweep(digits, f); got != digits || n != (sweep.Counts{}) {
		t.Errorf("Sweep(%q) = %q, %+v; want it as it is", digits, got, n)
	}
}

// Q-018 F-03 (AC-02, D-03): a phone number that starts before what an
// email address can hold, a space or a bracket, is replaced before a
// density mark too.
func TestSweepReplacesAPhoneNumberWithSpacesBeforeADensityMark(t *testing.T) {
	for _, phone := range []string{"201 555 0123", "(201) 555-0123"} {
		s, _ := newSweeper(t, pseudo.Realistic, "spaces before density marks")
		v := "made up " + phone + "-1@2x-300x300.png"
		if got, c := s.Value(v, "", 0); strings.Contains(got, phone) || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %s replaced", v, got, c, phone)
		}
	}
}

// Q-018 F-29 (AC-02, D-03): a + or a bracket that is no part of the phone
// number after it does not hide the number.
func TestSweepReplacesAPhoneNumberAfterAStraySignInAnImageName(t *testing.T) {
	for _, c := range []struct{ before, phone string }{
		{"made-up+", "0412-345-678"}, {"made-up(", "[201] 555-0123"},
	} {
		s, _ := newSweeper(t, pseudo.Realistic, "stray signs")
		v := c.before + c.phone + "-1@2x-min.png"
		if got, n := s.Value(v, "", 0); strings.Contains(got, c.phone) || !strings.HasPrefix(got, c.before) || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %s replaced", v, got, n, c.phone)
		}
	}
}
