package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005.AC-04, edge "a postcode longer than its column": a dump that a
// MySQL server in a non-strict SQL mode wrote can hold a postcode longer
// than its column declares. With wc_customer_lookup's postcode declared
// varchar(5), each customer's postcode of more characters keeps its
// length, its tax rates and shipping zone (the reference matcher of
// R-009), and the output stays a dump that reads back row by row.
func TestWooCommerceAPostcodeLongerThanItsColumnKeepsItsLengthAndRules(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	create := createTableOf(t, in, "wp_wc_customer_lookup")
	short := strings.Replace(create, "`postcode` varchar(20)", "`postcode` varchar(5)", 1)
	if short == create {
		t.Fatal("the fixture's lookup postcode is not varchar(20)")
	}
	in = bytes.Replace(in, []byte(create), []byte(short), 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "postcode over its column")
	mustExit(t, r, 0)
	rulesIn, rulesOut := wooRulesOf(t, in), wooRulesOf(t, r.stdout)
	inAddr, outAddr := wooAddresses(t, in), wooAddresses(t, r.stdout)
	longer := 0
	for _, key := range sortedKeys(inAddr) {
		a := inAddr[key]
		if !strings.HasPrefix(key, "lookup ") || utf8.RuneCountInString(a.Postcode) <= 5 {
			continue
		}
		longer++
		b := outAddr[key]
		if utf8.RuneCountInString(b.Postcode) != utf8.RuneCountInString(a.Postcode) {
			t.Errorf("%s: postcode %q became %q, want its length kept", key, a.Postcode, b.Postcode)
		}
		if got, want := rulesOut.selection(b), rulesIn.selection(a); !sameSelection(got, want) {
			t.Errorf("%s: %q selects rates %v and zone %d, the original %q %v and %d",
				key, b.Postcode, got.rates, got.zone, a.Postcode, want.rates, want.zone)
		}
	}
	if longer == 0 {
		t.Fatal("no lookup postcode of the fixture is longer than 5 characters")
	}
}
