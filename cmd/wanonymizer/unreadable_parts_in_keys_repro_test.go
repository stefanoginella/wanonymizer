package main

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"
)

// Q-016.AC-01 (Q-016 F-01, D-02): in a column that a UNIQUE key holds,
// different values stay different where the run cannot read what looks
// serialized in them: a swept value, a string inside a swept JSON value,
// and a value under a config rule for its fields or for the emails in its
// text. Each gets a filler where it would come out empty, and still counts
// as unreadable in both reports. The output imports into MariaDB.
func TestMariaDBImportUnreadableStringsInAUniqueKeyStayDistinctAndCounted(t *testing.T) {
	const (
		table  = "wp_acme_notes"
		rows   = 3
		filler = `[a-z2-7]{16}`
	)
	for _, c := range []struct {
		name, value string // %s: what differs in each row
		rule        string // the config's rule of the column, "" for no config
		want        string // the form of each value in the output
	}{
		{"a swept value", "a:1:{scnry-%s}", "", filler},
		{"a string inside a swept JSON value", `{"note":"a:1:{scnry-%s}"}`, "", `\{"note":"` + filler + `"\}`},
		{"a value with a rule for its fields", "a:1:{scnry-%s}", "{serialized: {mail: email}}", filler},
		{"a value with the rule emails-in-text", "a:1:{scnry-%s}", "emails-in-text", filler},
	} {
		t.Run(c.name, func(t *testing.T) {
			var values, args []string
			for i, s := range []string{"one", "two", "three"} {
				values = append(values, fmt.Sprintf("(%d, '%s')", i+1, fmt.Sprintf(c.value, s)))
			}
			if c.rule != "" {
				args = []string{"--config", writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n"+
					"  - suffix: acme_notes\n    match: [id, note]\n    columns:\n      id: keep\n      note: "+c.rule+"\n"))}
			}
			in := stopHeader + keylessTable(table, "`id` int(11) NOT NULL", "`note` varchar(191) NOT NULL") +
				insertColumns(table, []string{"id", "note"}, values...) +
				alterTable(table, "ADD PRIMARY KEY (`id`)", "ADD UNIQUE KEY `note` (`note`)")

			r, report, _ := anonymizeDump(t, in, args...)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			seen := map[string]bool{}
			for i, cell := range columnCells(t, r.stdout, table, 1, rows) {
				if !regexp.MustCompile(`^`+c.want+`$`).MatchString(cell.val) || seen[cell.val] {
					t.Errorf("row %d: note = %s, want a value of its own of the form %s", i+1, cell.raw, c.want)
				}
				seen[cell.val] = true
			}
			if u := report.UnreadableValues; len(u) != 1 || u[0].Table != table || u[0].Column != "note" || u[0].Values != rows {
				t.Errorf("unreadable_values = %+v, want %d values of %s, column note", u, rows, table)
			}
			if !bytes.Contains(r.stderr, []byte("wp_acme_notes, column note: 3 values")) {
				t.Errorf("the text report does not count the 3 unreadable values:\n%s", r.stderr)
			}
			checkImports(t, importDefault, r.stdout)
		})
	}
}
