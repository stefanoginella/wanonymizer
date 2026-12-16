package phonenumbers_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	published "github.com/nyaruka/phonenumbers/v2"

	"github.com/stefanoginella/wanonymizer/internal/phonenumbers"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// regions are the regions of M-004 D-05 that the sweep runs the matcher
// for (phoneRegions of internal/sweep/phone.go), in their order.
var regions = []string{"US", "CA", "GB", "IE", "DE", "FR", "IT", "ES", "NL", "BE", "CH", "AT", "AU", "BR", "IN"}

// generatedStrings is how many phone-like strings of testutil.PhoneLike
// the differential tests read, besides the strings of the fixtures.
const generatedStrings = 1500

// match is what a test compares of one match of the matcher: where it
// sits, its raw text, and the number that it read.
type match struct {
	Region      string
	Start, End  int
	Raw         string
	CallingCode int32
	National    uint64
	Extension   string
}

func (m match) String() string {
	return fmt.Sprintf("%s [%d,%d) %q +%d %d ext %q", m.Region, m.Start, m.End, m.Raw, m.CallingCode, m.National, m.Extension)
}

func ofPublished(region string, m *published.PhoneNumberMatch) match {
	n := m.Number()
	return match{region, m.Start(), m.End(), m.RawString(), n.GetCountryCode(), n.GetNationalNumber(), n.GetExtension()}
}

func ofCopy(region string, m *phonenumbers.PhoneNumberMatch) match {
	n := m.Number()
	return match{region, m.Start(), m.End(), m.RawString(), n.GetCountryCode(), n.GetNationalNumber(), n.GetExtension()}
}

// texts returns the strings that the differential tests read: every
// string literal of the input dumps of cmd/wanonymizer/testdata/ (the
// golden fixtures), and generated phone-like strings.
func texts(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join("..", "..", "cmd", "wanonymizer", "testdata")
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	inputs := 0
	for _, f := range files {
		if strings.HasSuffix(f, ".want.sql") {
			continue
		}
		b, err := os.ReadFile(f) //nolint:gosec // G304: a fixture of cmd/wanonymizer/testdata
		if err != nil {
			t.Fatal(err)
		}
		inputs++
		out = append(out, testutil.StringLiterals(b)...)
	}
	if inputs < 10 {
		t.Fatalf("read %d fixture dumps in %s, want the 10 inputs of the golden fixtures", inputs, dir)
	}
	return append(out, testutil.PhoneLike(9, generatedStrings)...)
}

// M-010.AC-06 (supersedes M-009.AC-01) (risk: the patched phone library finds other numbers than
// the published matcher, P×I 6; I-001 D-14): on every string of the
// golden fixtures and on generated phone-like strings, the copy in
// internal/phonenumbers, with its carried changes, finds in each region
// of M-004 D-05 at VALID the same matches as the published
// github.com/nyaruka/phonenumbers/v2 v2.1.0: the same offsets, raw
// strings, calling codes, national numbers, and extensions, in the same
// order.
func TestCopyFindsTheNumbersOfThePublishedMatcherInEachRegion(t *testing.T) {
	differ := 0
	found := 0
	for _, text := range texts(t) {
		for _, region := range regions {
			var want, got []match
			for m := range published.FindNumbersWithLeniency(text, region, published.VALID, math.MaxInt) {
				want = append(want, ofPublished(region, m))
			}
			for m := range phonenumbers.FindNumbersWithLeniency(text, region, phonenumbers.VALID, math.MaxInt) {
				got = append(got, ofCopy(region, m))
			}
			found += len(want)
			if !slices.Equal(want, got) {
				differ++
				if differ <= 20 {
					t.Errorf("%s in %q: the copy finds %v, the published matcher %v", region, text, got, want)
				}
			}
		}
	}
	if differ > 20 {
		t.Errorf("and %d more texts and regions where they differ", differ-20)
	}
	if found == 0 {
		t.Fatal("the published matcher finds no number in the texts: the test reads no phone number")
	}
}

// M-010.AC-06 (supersedes M-009.AC-01) (risk: the patched phone library finds other numbers than
// the published matcher, P×I 6; upstream #287): FindNumbersInRegions
// yields, region after region in the order given, each region's matches
// as the published v2.1.0 FindNumbersWithLeniency finds them alone at
// VALID, on every string of the golden fixtures and on generated
// phone-like strings.
func TestFindNumbersInRegionsYieldsWhatThePublishedMatcherFindsPerRegion(t *testing.T) {
	differ := 0
	for _, text := range texts(t) {
		var want, got []match
		for _, region := range regions {
			for m := range published.FindNumbersWithLeniency(text, region, published.VALID, math.MaxInt) {
				want = append(want, ofPublished(region, m))
			}
		}
		for region, m := range phonenumbers.FindNumbersInRegions(text, regions, phonenumbers.VALID, math.MaxInt) {
			got = append(got, ofCopy(region, m))
		}
		if !slices.Equal(want, got) {
			differ++
			if differ <= 20 {
				t.Errorf("in %q: FindNumbersInRegions yields %v, the published matcher per region %v", text, got, want)
			}
		}
	}
	if differ > 20 {
		t.Errorf("and %d more texts where they differ", differ-20)
	}
}
