package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-29 (AC-02): a public IP address before a number with a pixel
// size is replaced alone, and the image file name after it stays.
func TestSweepReplacesAnIPAddressBeforeAPixelSize(t *testing.T) {
	for _, c := range []struct{ before, ip, after string }{
		{"", "93.123.45.67", " 02-1024x1024.jpg"},
		{"", "93.40.22.19", " 02-1536x864.jpg"},
		{"2026/01/", "93.123.45.67", "_02-1024x1024.jpg"},
	} {
		v := c.before + c.ip + c.after
		t.Run(v, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Value(%q) panics: %v", v, r)
				}
			}()
			s, _ := newSweeper(t, pseudo.Realistic, "ip before a size")
			got, n := s.Value(v, "", 0)
			if strings.Contains(got, c.ip) || !strings.HasPrefix(got, c.before) || !strings.HasSuffix(got, c.after) || n != (sweep.Counts{IP: 1}) {
				t.Errorf("Value(%q) = %q, %+v; want only the IP address replaced", v, got, n)
			}
		})
	}
}

// Q-018 F-29 (AC-02, D-03): under a phone hint, a public IP address before
// a number with a pixel size is replaced as an address, and the hint
// covers the digits after it.
func TestSweepReplacesAnIPAddressBeforeAPixelSizeUnderAPhoneHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "ip before a size, hinted")
	const ip, after = "93.123.45.67", " 02-1024x1024.jpg"
	got, n := s.Value(ip+after, "acme_phone", 0)
	addr, rest, _ := strings.Cut(got, " ")
	if !strings.HasPrefix(addr, "24") || strings.Count(addr, ".") != 3 || " "+rest == after || len(rest) != len(after)-1 || n != (sweep.Counts{IP: 1}) {
		t.Errorf("Value(%q) = %q, %+v; want a new address and new digits", ip+after, got, n)
	}
}

// Q-018 F-29 (AC-02, D-03): a phone number in an image file name is
// replaced when an IP address splits the name.
func TestSweepReplacesAPhoneNumberNextToAnIPAddressInAnImageName(t *testing.T) {
	const phone, ip = "201-555-0123", "93.123.45.67"
	size := sweep.Field{Path: []string{"_wp_attachment_metadata", "sizes", "et--phone", "file"}, SizeName: 2}
	for _, c := range []struct {
		name  string
		field sweep.Field
	}{
		{phone + "-1_" + ip + "@2x-min.png", sweep.Field{}},
		{ip + "_" + phone + "-1@2x-min.png", sweep.Field{}},
		{phone + "-1_" + ip + "-480x212.jpg", size},
		{ip + "_" + phone + "-1-480x212.jpg", size},
	} {
		s, _ := newSweeper(t, pseudo.Realistic, "ip in a name")
		got, n := s.Sweep(c.name, c.field)
		if strings.Contains(got, phone) || strings.Contains(got, ip) || n != (sweep.Counts{IP: 1, Phone: 1}) {
			t.Errorf("Sweep(%q) = %q, %+v; want both replaced", c.name, got, n)
		}
	}
}
