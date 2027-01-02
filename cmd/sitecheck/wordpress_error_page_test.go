//go:build sites

package main

import "testing"

// The changed export has no address of the site, so WordPress runs, but
// answers each request with an error page.
//
// M-002.AC-11 (F-21)
func TestWordPressThatAnswersWithAnErrorIsNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	changed := editExport(t, export)
	changed.remove("options", map[string]string{"option_name": "siteurl"})

	r := checkSite(t, coreSite, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r, "expected changes", "harmless values", "start")
	checkLine(t, r, "^failed: start: .*\\b500$")
	for _, name := range []string{
		"pages", "links and images", "login", "admin pages", "rest api", "writing", "blocks",
	} {
		checkLine(t, r, "^not measured: "+name+": \\S")
	}
}
