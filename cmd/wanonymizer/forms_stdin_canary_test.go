package main

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-10 (AC-01, AC-04; risk: an original in a report, P×I 6): run
// on stdin, by default and with --strict, the forms fixture leaves no
// canary marker and no original phone, IP address, postcode, card value,
// or task payload in the output, on stderr, or in the --report JSON, as
// it does from a FILE.
func TestFormsDumpOnStdinLeavesNoCanaryInTheOutputOrTheReports(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	values := append(slices.Clone(formValues), wooRowByID(t, in, "wp_wpforms_tasks_meta", "1")[2])
	for _, c := range []struct {
		name  string
		extra []string
	}{{"default", nil}, {"--strict", []string{"--strict"}}} {
		t.Run(c.name, func(t *testing.T) {
			r, rep := wooRun(t, in, testutil.Realistic, testutil.StdinInput, "forms stdin canaries "+c.name, c.extra...)
			mustExit(t, r, 0)
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
				assertNoCanary(t, out.what, out.b, ruledCanary, removedCanary, sweptCanary)
				assertNoWords(t, out.what, out.b, values)
			}
		})
	}
}
