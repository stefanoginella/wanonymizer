package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-07 (review finding F-05): in a run whose always list
// replaced an entry in siteurl, the report does not say that the site
// domain was kept, nor give the search-replace advice of the old URL,
// in the text or the JSON report; it says that the domain changed.
func TestTheReportSaysTheAlwaysListChangedTheSiteDomain(t *testing.T) {
	r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "domain line", "--config", fixtureConfig)
	mustExit(t, r, 0)
	lines := decodeReport(t, rep).NotChecked
	for _, l := range append(lines, strings.Split(string(r.stderr), "\n")...) {
		if strings.Contains(l, "site domain was kept everywhere") || strings.Contains(l, "<old-url>") {
			t.Errorf("a report line says the site domain was kept: %q", l)
		}
	}
	if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "changed the site domain") }) {
		t.Errorf("no not_checked line says that the always list changed the site domain: %q", lines)
	}
}

// M-011.AC-03 (supersedes M-006.AC-01; review finding F-07): with
// --config, the not-checked line
// on the tables without a rule names the project config among the
// sources of rules, in the text and the JSON report.
func TestTheNotCheckedLineNamesTheProjectConfig(t *testing.T) {
	r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "config line", "--config", fixtureConfig)
	mustExit(t, r, 0)
	lines := decodeReport(t, rep).NotChecked
	if len(lines) == 0 || !strings.Contains(lines[0], "WooCommerce packs and of the project config have rules") {
		t.Errorf("the first not_checked line does not name the project config: %q", lines)
	}
	if len(reportLines(r.stderr, "of the project config have rules")) != 1 {
		t.Errorf("no line of the text report names the project config as a source of rules:\n%s", r.stderr)
	}
}
