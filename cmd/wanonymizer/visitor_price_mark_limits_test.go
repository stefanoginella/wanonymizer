package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-04 (D-03, D-12; Q-022 F-15): the limits of 9 digits before the
// decimal mark and of 2 decimals hold for each thousands mark.
func TestAVisitorsPriceKeepsItsLimitsForEachThousandsMark(t *testing.T) {
	var cases []q008GFCase
	for _, v := range []string{
		"4.111.111.111", "4.111.111.111.111", "4'111'111'111", "4'111'111'111'111",
		"12.345,678", "12.345,6789012", "12 345,678", "12 345,6789012", "12'345.678", "12'345.6789012",
	} {
		cases = append(cases, q008GFCase{"3", "3", v, false})
	}
	dump := gfCasesDump(t, gfPriceForm, cases)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf visitor price marks "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			checkGFCases(t, cases, gfCaseValues(t, r.stdout, cases))
		})
	}
}
