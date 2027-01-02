//go:build sites

package main

import (
	"fmt"
	"strings"
	"testing"
)

// A table that a plugin makes can have a name that SQL reads only between
// backticks, a text as its primary key, or no primary key.
const (
	formTable    = "\nCREATE TABLE `wp_form-data` (`id` bigint NOT NULL, `value` longtext, PRIMARY KEY (`id`));\n"
	quoteTable   = "\nCREATE TABLE `wp_odd``name` (`id` bigint NOT NULL, `the``value` longtext, PRIMARY KEY (`id`));\n"
	sessionTable = "\nCREATE TABLE `wp_shop_sessions` (`session_key` varchar(100) NOT NULL, `session_value` longtext NOT NULL, PRIMARY KEY (`session_key`));\n"
	visitTable   = "\nCREATE TABLE `wp_visit_log` (`visited` datetime NOT NULL, `note` text, KEY `visited` (`visited`));\n"
	doorTable    = "\nCREATE TABLE `wp_door_log` (`opened` datetime NOT NULL, `note` text, KEY `opened` (`opened`));\n"

	listValue    = `a:1:{i:0;s:4:"door";}`
	cutListValue = `a:1:{i:0;s:4:"door";`
)

func insert(table string, cells ...string) string {
	for i, cell := range cells {
		cells[i] = quoted(cell)
	}
	return "INSERT INTO `" + table + "` VALUES (" + strings.Join(cells, ", ") + ");\n"
}

// One run for all cases, because a run is expensive:
//
//   - tables with names that need backticks
//   - tables without a primary key: the tool empties a table that has no
//     rule (D-05 of I-001), and then nothing in it can be broken. The list of
//     expected changes names this table.
//   - revisions with 40 MB of text. PHP has 128 MB of memory, and
//     two checks compare the texts of all posts in both exports.
//
// M-002.AC-08 (F-08, F-25, F-26, F-30)
func TestLargeSiteWithUnusualTablesHasNoFailedCheck(t *testing.T) {
	t.Parallel()
	const export = "mysql-mysqldump"
	old := readExport(t, export)
	date := "2026-11-01 10:00:00"
	paragraph := "<!-- wp:paragraph -->\n<p>" + strings.Repeat("A made-up sentence of a page. ", 32) + "</p>\n<!-- /wp:paragraph -->\n\n"
	content := strings.Repeat(paragraph, 20)
	var same strings.Builder
	same.WriteString(formTable + insert("wp_form-data", "1", listValue))
	same.WriteString(quoteTable + insert("wp_odd``name", "1", listValue))
	same.WriteString(doorTable)
	for i := range 2000 { // with 20 KB each
		same.WriteString("INSERT INTO `wp_posts` (`ID`, `post_author`, `post_date`, `post_date_gmt`, `post_content`, `post_title`, `post_excerpt`, `post_status`, `post_name`, `to_ping`, `pinged`, `post_modified`, `post_modified_gmt`, `post_content_filtered`, `post_parent`, `post_type`) VALUES (" +
			fmt.Sprint(100000+i) + ", 1, " + quoted(date) + ", " + quoted(date) + ", " + quoted(content) + ", 'A page', '', 'inherit', '10-revision-v1', '', '', " +
			quoted(date) + ", " + quoted(date) + ", '', 10, 'revision');\n")
	}
	unchanged := writeFile(t, "unchanged.sql", old+visitTable+insert("wp_visit_log", date, listValue)+same.String())
	changed := writeFile(t, "changed.sql", old+visitTable+same.String())
	site := copySite(t, coreSite)
	expect(t, site, ``, `{ "table": "visit_log" }`)
	takeSlot(t)

	r := sitecheck(t, "-build", buildOf(export), site, unchanged, changed)

	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r)
	if got.failed != "0" {
		t.Errorf("failed checks: %s, want 0\n%s", got.failed, strings.Join(got.detailsOf("failed", "not measured"), "\n"))
	}
	// With 2, a check would have no result. It is not 0, because the users
	// table is unchanged, and it holds planted values without an open mark.
	checkCode(t, r, 1)
}

// One run for all cases, because a run is expensive:
//
//   - a broken value in a table with a name that needs backticks
//   - a broken value in a table with a text as its primary key, which can be
//     an email: the output may name the table and the column, but no text
//   - rows that nothing can compare, in a table without a primary key: this
//     hides no broken value and no other change of another table
//   - a site without an approved comment, which a PHP file of sitecheck
//     needs: its error is no error of the copy
//
// M-002.AC-09, M-002.AC-11 (F-01, F-08, F-25, F-30, D-12), M-004.AC-11
func TestBrokenValueInAnUnusualTableIsNamedWithoutATextOfTheRow(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	const key = "olga.brandtova@shop.example"
	old := editExport(t, export)
	old.change("comments", map[string]string{"comment_ID": "2"}, "comment_approved", func(string) string { return "0" })
	tables := func(value string) string {
		return old.text + visitTable + insert("wp_visit_log", "2026-12-01 10:00:00", listValue) +
			formTable + insert("wp_form-data", "7", value) +
			sessionTable + insert("wp_shop_sessions", key, value) + "-- end\n"
	}
	takeSlot(t)

	r := sitecheck(t, "-build", buildOf(export), coreSite,
		writeFile(t, "unchanged.sql", tables(listValue)), writeFile(t, "changed.sql", tables(cutListValue)))

	checkCode(t, r, 2)
	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r, "expected changes", "readable values")
	checkLine(t, r, `^failed: readable values: form-data 7 \(value\): .*\bserialized\b`)
	checkLine(t, r, `^failed: readable values: shop_sessions \(session_value\): .*\bserialized\b`)
	checkLine(t, r, `^not measured: readable values: .*: visit_log$`)
	checkLine(t, r, `^failed: expected changes: .*\bform-data\.value\b`)
	checkLine(t, r, `^failed: expected changes: .*\bshop_sessions\.session_value\b`)
	checkLine(t, r, `^not measured: expected changes: .*\bvisit_log\b`)
	checkLine(t, r, `^not measured: pages: \S`)
	if want := "2, not measured: 7"; got.failed != want {
		t.Errorf("failed checks: %s, want %s\n%s", got.failed, want, r.stdout)
	}
	if strings.Contains(r.stdout+r.stderr, key) {
		t.Errorf("the output holds the text key of a row:\n%s%s", r.stdout, r.stderr)
	}
}
