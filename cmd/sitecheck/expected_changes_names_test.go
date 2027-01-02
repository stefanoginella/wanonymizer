//go:build sites

package main

import (
	"strconv"
	"strings"
	"testing"
)

// M-004.AC-11 (F-25)
func TestMissingAndNewTableFailTheCheckOfTheExpectedChanges(t *testing.T) {
	t.Parallel()
	const export = "mysql-mysqldump"
	old := readExport(t, export)
	takeSlot(t)

	r := sitecheck(t, "-build", buildOf(export), coreSite,
		writeFile(t, "unchanged.sql", old+formTable+"-- end\n"), writeFile(t, "changed.sql", old+sessionTable+"-- end\n"))

	checkFailed(t, parseReport(t, "changed.sql", r), r, "expected changes", "structure")
	checkLine(t, r, `^failed: expected changes: form-data: .*\bmissing\b`)
	checkLine(t, r, `^failed: expected changes: shop_sessions: .*\bnew\b`)
}

// A plugin can make the name of an option from a phone number or an address,
// with any of these signs between the parts. A date says nothing about a
// person. One run for all names, because a run is expensive.
//
// M-004.AC-11 (F-29)
func TestNumberWithSeparatorsInANameIsShownAsAStar(t *testing.T) {
	t.Parallel()
	const export = "mysql-mysqldump"
	changed := editExport(t, export)
	hidden := []string{"420-555-0142", "420_555_0142", "203_0_113_61", "203-0-113-61", "00-00-5e-00-53-af", "00:00:5e:00:53:af"}
	rows := "\n"
	for i, part := range append(hidden, "2026-12-31", "2_1_3") {
		rows += insert("wp_options", strconv.Itoa(90000+i), "acme_"+part, "made-up", "off")
	}
	const next = "DROP TABLE IF EXISTS `wp_posts`;"
	changed.replace("\n"+next, rows+next)

	r := checkSite(t, coreSite, export, changed.save())

	checkFailed(t, parseReport(t, "changed.sql", r), r, "expected changes")
	for _, name := range []string{`acme_\*\): new rows: 6`, `acme_2026-12-31\): new rows: 1`, `acme_2_1_3\): new rows: 1`} {
		checkLine(t, r, `^failed: expected changes: options \(`+name)
	}
	for _, part := range hidden {
		if strings.Contains(r.stdout+r.stderr, part) {
			t.Errorf("the output holds %s:\n%s%s", part, r.stdout, r.stderr)
		}
	}
}
