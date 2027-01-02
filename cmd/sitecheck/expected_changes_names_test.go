//go:build sites

package main

import (
	"regexp"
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
// with any of these signs between the parts. A date from 2000 on says nothing
// about a person. One run for all names, because a run is expensive.
//
// M-004.AC-11 (F-29)
func TestNumberWithSeparatorsInANameIsShownAsAStar(t *testing.T) {
	t.Parallel()
	const export = "mysql-mysqldump"
	changed := editExport(t, export)
	hidden := []string{
		"420-555-0142", "420_555_0142", "420/555/0142", `420\555\0142`, "0661/12345",
		"203_0_113_61", "203-0-113-61", "10.0.0.7",
		"2001-db8-85a3-8d3-1319-8a2e-ab-cd", "2001_db8_4a_9__17", "2001_db8__8a2e_370_7334", "2001:db8::17", "fe80--1",
		"00-00-5e-00-53-af", "00:00:5e:00:53:af", "0000.5e00.53af", "dead.beef.53af", "ab_cd_ef_ab_cd_e1",
		"2026-12-31_00-00-5e-ab-cd-ef", "2026-12-31_00-00-ab-cd-ef-ab", "1_00-00-5e-ab-cd-ef",
		"9f86d081884c7d659a2feaa0c55ad015", "550e8400-e29b-41d4-a716-446655440000",
	}
	shown := []string{"2026-12-31", "feed_2026-12-31", "2026/12/31", "2_1_3", "cache_settings", "feed_2", "dead_beef_cafe"}
	rows := "\n"
	for i, part := range append(hidden, shown...) {
		rows += insert("wp_options", strconv.Itoa(90000+i), "acme_"+part, "made-up", "off")
	}
	const next = "DROP TABLE IF EXISTS `wp_posts`;"
	changed.replace("\n"+next, rows+next)

	r := checkSite(t, coreSite, export, changed.save())

	checkFailed(t, parseReport(t, "changed.sql", r), r, "expected changes")
	checkLine(t, r, `^failed: expected changes: options \(acme_\*\): new rows: `+strconv.Itoa(len(hidden)))
	for _, part := range shown {
		checkLine(t, r, `^failed: expected changes: options \(acme_`+regexp.QuoteMeta(part)+`\): new rows: 1`)
	}
	for _, part := range hidden {
		if strings.Contains(r.stdout+r.stderr, part) {
			t.Errorf("the output holds %s:\n%s%s", part, r.stdout, r.stderr)
		}
	}
}
