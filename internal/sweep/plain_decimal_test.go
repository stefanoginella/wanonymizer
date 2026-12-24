package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-01 (D-01, D-02): a value that is one plain decimal number, or
// a list of them with commas between, stays and counts as nothing: any
// number of decimals, a minus sign, and also the numbers next to the
// phone form (6 or 8 decimals, 4 digits before the point, a minus sign).
func TestSweepKeepsAPlainDecimalNumberAndAListOfThem(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "plain decimals")
	for _, v := range []string{
		"0.703279", "120.491803", "312.491803", "49.991803", "1250.703279",
		"0.12345678", "0.95238095238095",
		"43.3625659", "122.4194155", "-122.4194155", "151.2092955",
		"333.123456", "333.12345678", "612.345678", "1201.5550123", "-333.1234567",
		"43.3625659,13.3453276", "43.3625659, 13.3453276", "37.7749295,-122.4194155",
		"43.3625659,13.3453276,0.703279", "-333.1234567,43.3625659",
	} {
		for _, name := range []string{"", "acme_amount"} {
			if got, c := s.Value(v, name, 0); got != v || c != (sweep.Counts{}) {
				t.Errorf("Value(%q, %q) = %q, %+v; want it as it is", v, name, got, c)
			}
		}
	}
}

// Q-018.AC-01 (D-01): a number from 200 to 999 with exactly 7 decimals
// and no minus sign is replaced as a phone number. So is a number with a
// leading zero or a plus sign, which is no plain decimal, a decimal
// inside text, which is no whole value (D-02), and a decimal in a field
// whose name holds a phone hint. In a list of decimals, a number of the
// phone form is replaced, and the other numbers stay.
func TestSweepReplacesThePhoneNumbersThatHoldOnePoint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "one point phones")
	for _, v := range []string{
		"333.1234567", "201.5550123", "612.3456789", "989.5550123",
		"02.1234567", "0171.1234567", "+39.3331234567",
		"Call 612.345678 today",
	} {
		got, c := s.Value(v, "", 0)
		if why := samePhoneShape(got, v); why != "" || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q (%s), %+v; want a phone replacement", v, got, why, c)
		}
	}
	for _, v := range []string{"0.703279", "43.3625659,13.3453276"} {
		got, _ := s.Value(v, "billing_phone", 0)
		if why := samePhoneShape(got, v); why != "" {
			t.Errorf("Value(%q, billing_phone) = %q (%s); want other digits", v, got, why)
		}
	}
	const phone = "333.1234567"
	for _, c := range []struct{ before, after string }{
		{"43.3625659,", ""}, {"43.3625659, ", ""}, {"", ",43.3625659"}, {"0.703279,", ",-122.4194155"},
	} {
		v := c.before + phone + c.after
		got, n := s.Value(v, "", 0)
		if !strings.HasPrefix(got, c.before) || !strings.HasSuffix(got, c.after) || len(got) != len(v) {
			t.Errorf("Value(%q) = %q; want the numbers around %s as they are", v, got, phone)
			continue
		}
		if why := samePhoneShape(got[len(c.before):len(got)-len(c.after)], phone); why != "" || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q (%s), %+v; want a phone replacement of %s", v, got, why, n, phone)
		}
	}
}
