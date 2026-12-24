package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-30 (AC-02, D-03): a phone number next to a date, or to a date
// with a time, in an image file name is replaced.
func TestSweepReplacesAPhoneNumberNextToADateInAnImageName(t *testing.T) {
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "et--phone", "file"}, SizeName: 2}
	for _, c := range []struct {
		name, phone string
		field       sweep.Field
	}{
		{"20180401_084412_201-555-0123-480x212.jpg", "201-555-0123", f},
		{"2018-04-01-08-44-12_201-555-0123-300x300.jpg", "201-555-0123", f},
		{"2018-04-01_0844_201-555-0123-480x212.jpg", "201-555-0123", f},
		{"2018-04-01_0151-23456789-480x212.jpg", "0151-23456789", f},
		{"2026-01-02-0151-769-5076@2x-min.png", "0151-769-5076", sweep.Field{}},
		{"2026-01-02-0039-333-123-4567@2x-min.png", "333-123-4567", sweep.Field{}},
		{"201-555-1900-02-01-2026@2x-min.png", "201-555-1900", sweep.Field{}},
	} {
		s, _ := newSweeper(t, pseudo.Realistic, "phones next to dates")
		if got, n := s.Sweep(c.name, c.field); strings.Contains(got, c.phone) || n == (sweep.Counts{}) {
			t.Errorf("Sweep(%q) = %q, %+v; want %s replaced", c.name, got, n, c.phone)
		}
	}
}
