package main_test

import (
	"strings"
	"testing"
)

// Two exports in one file make each table a second time, after a DROP TABLE.
// Adminer writes the same for two databases, when "Database" is set to empty.
// The rows of the first tables stay in the output, so the report names what
// they have without a rule too.
//
// M-004.AC-06, M-004.AC-08 (F-05)
func TestReportNamesTheDataOfATableThatTheDumpMakesAgain(t *testing.T) {
	dropped := func(table, rest string) string { return "DROP TABLE IF EXISTS `" + table + "`;\n" + rest }
	first := dropped("wp_users", createUsers("wp_users", "`acme_note` varchar(20) DEFAULT NULL")) +
		dropped("wp_options", createCore("options", "wp_options")+insertCore("options", "wp_options",
			option("acme_contact", "Ottokar Ryvola"), option("widget_rss", "no list"), option("_transient_acme", "1"))) +
		dropped("wp_postmeta", createCore("postmeta", "wp_postmeta")+insertCore("postmeta", "wp_postmeta",
			meta("acme_owner", "Vlasta Odehnal"))) +
		dropped("wp_acme_leads", "CREATE TABLE `wp_acme_leads` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n"+
			"INSERT INTO `wp_acme_leads` VALUES (1),(2),(3);\n")
	second := dropped("wp_users", createUsers("wp_users")+insertUsers("wp_users", vlasta)) +
		dropped("wp_options", createCore("options", "wp_options")+insertCore("options", "wp_options", option("blogname", "News"))) +
		dropped("wp_postmeta", createCore("postmeta", "wp_postmeta")) +
		dropped("wp_acme_leads", "CREATE TABLE `wp_acme_leads` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n")

	for _, tt := range []struct{ name, between string }{
		{"two joined exports", dumpEnd + dumpStart},
		{"two databases without USE", ""},
		{"two databases with USE", "USE `second`;\n"}, // passes today
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			copied, printed, report := anonymizeWithReport(t, dumpStart+first+tt.between+second+dumpEnd)

			for _, value := range []string{"'acme_contact','Ottokar Ryvola'", "'acme_owner','Vlasta Odehnal'", "`acme_note`"} {
				if !strings.Contains(copied, value) {
					t.Fatalf("the output does not hold %s, so the case tests nothing", value)
				}
			}
			for _, want := range []string{
				"column wp_users.acme_note", "option acme_contact", "postmeta key acme_owner", "emptied, not readable: option widget_rss",
				"1 removed)", "wp_acme_leads (3 rows removed)",
			} {
				if !strings.Contains(printed, want) {
					t.Errorf("the text does not have %q", want)
				}
			}
			for _, want := range []string{`"acme_note"`, `"acme_contact"`, `"acme_owner"`, `"values": 1`, `"removed": 1`, `"rows": 3`} {
				if !strings.Contains(report, want) {
					t.Errorf("the JSON does not have %s", want)
				}
			}
			if t.Failed() {
				t.Logf("the text:\n%s", printed)
			}
		})
	}
}
