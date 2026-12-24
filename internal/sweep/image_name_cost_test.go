package sweep_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-08: the cost of the rule for image file names grows with the
// length of the value, not with its square. A value of 40 KB with a chain
// of pixel sizes takes milliseconds when each part of it is read once,
// and seconds when each size reads on to the end of the value.
func TestSweepReadsALongChainOfImageSizesInLinearTime(t *testing.T) {
	const part, limit = "-02-1024x1024-scaled", time.Second
	for _, kb := range []int{5, 10, 20, 40} {
		s, _ := newSweeper(t, pseudo.Realistic, "long chain of image sizes")
		v := "made_up" + strings.Repeat(part, kb*1000/len(part)) + ".jpg"
		start := time.Now()
		s.Value(v, "", 0)
		if d := time.Since(start); d > limit {
			t.Errorf("Value of %d bytes took %v; want at most %v", len(v), d, limit)
		}
	}
}

// Q-018 F-10: an image file name that ends in many numbers, under a size
// name with a hint word, takes time that grows with its length only.
func TestSweepReadsAnImageNameOfManyNumbersFast(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "many numbers")
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "x--phone", "file"}, SizeName: 2}
	s.Sweep("made-up-1-2-3-4-5-6-7-8.jpg", f) // the patterns compile once
	v := "a" + strings.Repeat("-1", 1000) + ".jpg"
	start := time.Now()
	got, _ := s.Sweep(v, f)
	if d := time.Since(start); d > time.Second {
		t.Errorf("a name of %d bytes took %v; want 1s at most", len(v), d)
	}
	if got != v {
		t.Errorf("the name changed")
	}
}

// Q-018 F-21: a value of many phone numbers under a size name with a hint
// word takes time that grows with its length only.
func TestSweepReadsAnImageNameOfManyPhoneNumbersFast(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "many phone numbers")
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "x--phone", "file"}, SizeName: 2}
	const phone = "201-555-0123_"
	v := strings.Repeat(phone, 1<<20/len(phone)) + ".jpg"
	start := time.Now()
	got, _ := s.Sweep(v, f)
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("a name of %d bytes took %v; want 3s at most", len(v), d)
	}
	if strings.Contains(got, phone) {
		t.Errorf("a phone number stays")
	}
}

// Q-018 F-08, F-10: a name longer than a file system allows is read as
// before the rules for image file names, so what it holds is replaced: as
// an email address with a density mark, and by the hint of a size name.
func TestSweepReplacesAnImageNameTooLongForAFile(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "long names")
	long := strings.Repeat("a", 300) + "-201-555-0123-1@2x-min.png"
	if got, c := s.Value(long, "", 0); strings.Contains(got, "201-555-0123") || c != (sweep.Counts{Email: 1}) {
		t.Errorf("Value of a name of %d bytes = %q, %+v; want an email replacement", len(long), got, c)
	}
	f := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "x--phone", "file"}, SizeName: 2}
	const digits = "2015550123"
	long = strings.Repeat("a", 5000) + digits + ".jpg"
	if got, c := s.Sweep(long, f); strings.Contains(got, digits) || c != (sweep.Counts{NameHint: 1}) {
		t.Errorf("Sweep of a name of %d bytes keeps its digits, %+v; want the hint of the size name", len(long), c)
	}
}
