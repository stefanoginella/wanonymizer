package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-06: a date and time in an image file name under a size name with
// a hint word is no phone number, so the name stays as its main file does.
func TestSweepKeepsADateAndTimeInAnImageNameUnderASizeName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "image name dates")
	sized := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "et-pb-image--responsive--phone", "file"}, SizeName: 2}
	for _, name := range []string{
		"Foto-01-04-18-08-44-12", "Foto-05-11-2018-08-44-12", "Foto-2018-04-01-08-44-12",
		"Foto-20180401-084412", "Foto-2018-04-01-at-08-44-12",
		"Foto-2018-04-01-at-08.44.12-2026", "PXL_20180401_084412123", "order-apr-01-2018-0844-pm",
		"2026/01/2018-0844", // a folder is no part of a number
	} {
		v := name + "-480x212.jpg"
		if got, c := s.Sweep(v, sized); got != v || c != (sweep.Counts{}) {
			t.Errorf("Sweep(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018 F-05, F-06 (AC-02, D-03): the end of a phone number and the
// numbers after it are no date with a time, so the number is replaced.
func TestSweepReplacesAPhoneNumberThatEndsLikeADateInAnImageName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phones like dates")
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "et--phone", "file"}, SizeName: 2}
	for _, phone := range []string{"0033-1-43-63-04-28", "01-04-18-08-44"} {
		v := phone + "-2026-2026-480x212.jpg"
		if got, c := s.Sweep(v, f); strings.Contains(got, phone) || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("Sweep(%q) = %q, %+v; want %s replaced", v, got, c, phone)
		}
	}
}
