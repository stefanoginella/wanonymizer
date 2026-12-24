package sweep

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-018 F-29 (AC-02): no value stops the run, whatever stands side by side
// in it: the detectors' spans are in order with no overlap. The sweep of a
// value is the same with an Ahead. The values are the same in each run of
// the test.
func TestSweepTakesAnyNeighborsInAnImageName(t *testing.T) {
	parts := []string{
		// The first two also read as Spanish numbers.
		"93.123.45.67", "93.40.22.19", "81.2.69.143", "10.0.0.7", "2a01:4f8:7::21", "fe80::1",
		"sk" + "_live_" + strings.Repeat("a1B2c3", 4), "jane@mail.com",
		"201-555-0123", "(201) 555-0123", "+39 333 1234567", "0033-1-43-63-04-28", "333_1234567", "2015550123",
		"2018-04-01", "20180401_084412", "01-04-18-08-44-12", "order-apr-01-2018-0844-pm",
		"333.1234567", "43.3625659,13.3453276", "2026/01/", "made_up_02",
		"-1024x768.jpg", "02-1024x1024.jpg", "02-1536x864.jpg", "02-1024x1024-scaled.jpg",
		"@2x.png", "@2x-min.png", "-1@2x-300x300.jpg",
	}
	gaps := []string{"", "", " ", "_", "_", "-", "-", ".", "/", ",", "+", "(", "x", "\n"}
	fields := []Field{
		{Path: []string{"acme_note"}},
		{Path: []string{"acme_phone"}},
		{Path: []string{"acme_email"}},
		{Path: []string{"_wp_attachment_metadata", "sizes", "et--phone", "file"}, SizeName: 2},
	}
	newSweeper := func() *Sweeper {
		gen, err := pseudo.New(testutil.SeededReader("random neighbors"), pseudo.Realistic, pseudo.LocaleEN)
		if err != nil {
			t.Fatal(err)
		}
		return New(gen)
	}
	alone, helped := newSweeper(), newSweeper()
	r := rand.New(rand.NewPCG(18, 29)) //nolint:gosec // G404: test values drawn from a seed, no secret
	for range 600 {
		var b strings.Builder
		for range 2 + r.IntN(4) {
			b.WriteString(parts[r.IntN(len(parts))] + gaps[r.IntN(len(gaps))])
		}
		v := b.String()
		f := fields[r.IntN(len(fields))]
		f.Unique = r.IntN(4) == 0
		if r.IntN(4) == 0 {
			f.Limit = len(v)
		}
		end := 0
		for _, sp := range detect(v, f.Path, alone.phones) {
			if sp.start < end || sp.end <= sp.start || sp.end > len(v) {
				t.Fatalf("detect(%q) gives the span %+v after one that ends at %d", v, sp, end)
			}
			end = sp.end
		}
		a := NewAhead()
		helped.Detect(a, []byte(v))
		helped.UseAhead(a, nil)
		want, wantCounts := alone.Sweep(v, f)
		if got, c := helped.Sweep(v, f); got != want || c != wantCounts {
			t.Fatalf("Sweep(%q, %+v) with an Ahead = %q, %+v; want %q, %+v", v, f, got, c, want, wantCounts)
		}
	}
}
