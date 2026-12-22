package main

import (
	"fmt"
	"testing"
)

// Q-010.AC-01 (supersedes Q-004.AC-02), edge (review findings F-12,
// F-17, F-18): a --prefix wp_2_
// run with a project config (--config, a rule of an unrelated plugin
// key) on a multisite dump still removes the secret rows of the options
// and sitemeta tables of another prefix, and keeps their other rows; the
// text report on stderr and the JSON report count those rows as removed
// from each table without a rule, and neither holds a secret's canary.
func TestQ004AC02PrefixRunWithConfigRemovesAndReportsTheSecretRows(t *testing.T) {
	const mainEmail = "scnry.q4.config@scnry-mail.it"
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\n"+
		"tables:\n"+
		"  - suffix: postmeta\n"+
		"    keys:\n"+
		"      rules:\n"+
		"        _acme_contact: email\n"))
	tables := []q004Table{
		{name: "wp_options", create: q004OptionsTable("wp_options"), rows: q004OptionsRows(mainEmail), keyCol: 1},
		{name: "wp_sitemeta", create: q004SitemetaTable, rows: q004SitemetaRows(), keyCol: 2},
	}
	r, rep, raw := anonymizeDump(t, q004Dump(tables, true), "--prefix", "wp_2_", "--config", cfg)
	assertNoCanary(t, "stdout", r.stdout, q004Canary)
	assertNoCanary(t, "stderr", r.stderr, q004Canary)
	assertNoCanary(t, "the JSON report", raw, q004Canary)
	removed := map[string]int{}
	for _, w := range rep.TablesWithoutRule {
		removed[w.Name] = w.RowsRemoved
	}
	for _, tb := range tables {
		secrets := 0
		for _, row := range tb.rows {
			if row.secret {
				secrets++
			}
		}
		rows := rowValues(t, r.stdout, tb.name)
		if len(rows) != len(tb.rows)-secrets {
			t.Errorf("%s: %d rows in the output, want the %d rows that are not secrets: %q",
				tb.name, len(rows), len(tb.rows)-secrets, rows)
		}
		for _, row := range rows {
			for _, k := range q004SecretKeys {
				if len(row) > tb.keyCol && row[tb.keyCol] == q004Quote(k) {
					t.Errorf("%s keeps the row of the secret %s: %q", tb.name, k, row)
				}
			}
		}
		if n, ok := removed[tb.name]; !ok || n != secrets {
			t.Errorf("tables_without_rule: %s with %d rows removed (listed %v), want %d", tb.name, n, ok, secrets)
		}
		if !hasLineWith(r.stderr, "table without a rule "+tb.name+":", fmt.Sprintf(": %d rows removed", secrets)) {
			t.Errorf("the text report has no line for %s with %d rows removed; stderr:\n%s", tb.name, secrets, r.stderr)
		}
	}
}
