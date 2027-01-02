package main_test

import (
	"slices"
	"strings"
	"testing"
)

// inDatabase writes the lines of "mysqldump --databases" before the tables of
// a database.
func inDatabase(name string, statements ...string) string {
	return "--\n-- Current Database: `" + name + "`\n--\n\n" +
		"CREATE DATABASE /*!32312 IF NOT EXISTS*/ `" + name + "` /*!40100 DEFAULT CHARACTER SET utf8mb4 */;\n\n" +
		"USE `" + name + "`;\n\n" + strings.Join(statements, "")
}

const oneView = "/*!50001 CREATE VIEW `wp_open` AS SELECT 1 AS `one` */;\n"

// shopSite has a fact for each of the six lists of the JSON, except the values
// that cannot be read.
func shopSite() string {
	return createUsers("wp_users", "`user_phone` varchar(20) DEFAULT NULL") +
		"INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (1,'vlasta'),(2,'ottokar-1951');\n" +
		createCore("options", "wp_options") + insertCore("options", "wp_options",
		option("acme_color", "blue"), option("blogname", "News"), option("_transient_acme", "1")) +
		createCore("postmeta", "wp_postmeta") + insertCore("postmeta", "wp_postmeta", meta("acme_note", "a note")) +
		createNotes + "INSERT INTO `wp_notes` VALUES (1,'a note');\n" +
		"DELIMITER ;;\nCREATE TRIGGER `acme_log` BEFORE INSERT ON `wp_notes` FOR EACH ROW SET NEW.id = 1 ;;\nDELIMITER ;\n" +
		oneView
}

func checkList[entry comparable](t *testing.T, name string, got, want []entry) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("the list %s of the report is\n%+v\nwant\n%+v", name, got, want)
	}
}

// checkTables compares the tables with rules, without their columns and keys.
func checkTables(t *testing.T, report jsonReport, want ...countedName) {
	t.Helper()
	var got []countedName
	for _, table := range report.Tables {
		got = append(got, countedName{table.Database, table.Name, table.Rows})
	}
	checkList(t, "tables", got, want)
}

// Both databases have most tables with the same names.
//
// M-004.AC-06, M-004.AC-08 (D-16, F-06)
func TestReportSaysWhichDatabaseATableBelongsTo(t *testing.T) {
	blog := createUsers("wp_users", "`user_phone` varchar(20) DEFAULT NULL") +
		"INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (1,'bozena');\n" +
		createCore("options", "wp_options") + insertCore("options", "wp_options", option("acme_color", "red")) +
		createCore("postmeta", "wp_postmeta") + insertCore("postmeta", "wp_postmeta", meta("_wp_attachment_metadata", "a:1:{broken")) +
		createCore("usermeta", "wp_usermeta") + insertCore("usermeta", "wp_usermeta", meta("acme_level", "3")) +
		createNotes + "INSERT INTO `wp_notes` VALUES (1,'a note'),(2,'a note');\n" + oneView

	_, printed, text := anonymizeWithReport(t, dumpStart+inDatabase("shop", shopSite())+inDatabase("blog", blog)+dumpEnd)

	checkText(t, printed, "changed: shop.wp_users (2 rows)\n"+
		"changed: shop.wp_options (3 rows, 1 removed)\n"+
		"changed: blog.wp_users (1 row)\n"+
		"changed: blog.wp_postmeta (1 row)\n"+
		"kept by its rules: shop.wp_postmeta (1 row)\n"+
		"kept by its rules: blog.wp_options (1 row)\n"+
		"kept by its rules: blog.wp_usermeta (1 row)\n"+
		"emptied, no rule: shop.wp_notes (1 row removed)\n"+
		"emptied, no rule: blog.wp_notes (2 rows removed)\n"+
		"not changed, no rule: column shop.wp_users.user_phone\n"+
		"not changed, no rule: column blog.wp_users.user_phone\n"+
		"not changed, no rule: option acme_color in shop.wp_options\n"+
		"not changed, no rule: option acme_color in blog.wp_options\n"+
		"not changed, no rule: postmeta key acme_note in shop.wp_postmeta (1 row)\n"+
		"not changed, no rule: usermeta key acme_level (1 row)\n"+ // the only usermeta table
		"not changed: trigger shop.acme_log\n"+
		"not changed: view shop.wp_open\n"+
		"not changed: view blog.wp_open\n"+
		"emptied, not readable: postmeta key _wp_attachment_metadata in blog.wp_postmeta (1 value)\n"+
		endWarning+
		"check: 2 columns, 2 options, 2 keys, 1 trigger, 2 views, 1 value that was not readable\n")
	report := readReport(t, text)
	checkTables(t, report,
		countedName{"shop", "wp_users", 2}, countedName{"shop", "wp_options", 3}, countedName{"shop", "wp_postmeta", 1},
		countedName{"blog", "wp_users", 1}, countedName{"blog", "wp_options", 1}, countedName{"blog", "wp_postmeta", 1},
		countedName{"blog", "wp_usermeta", 1})
	checkList(t, "emptied_tables", report.EmptiedTables, []countedName{{"shop", "wp_notes", 1}, {"blog", "wp_notes", 2}})
	checkList(t, "columns_without_rule", report.ColumnsWithoutRule, []nameInTable{
		{"shop", "wp_users", "user_phone", 0}, {"blog", "wp_users", "user_phone", 0},
	})
	checkList(t, "keys_without_rule", report.KeysWithoutRule, []nameInTable{
		{"shop", "wp_options", "acme_color", 1}, {"shop", "wp_postmeta", "acme_note", 1},
		{"blog", "wp_options", "acme_color", 1}, {"blog", "wp_usermeta", "acme_level", 1},
	})
	checkList(t, "not_readable", report.NotReadable, []unreadableValues{{"blog", "wp_postmeta", "_wp_attachment_metadata", 1}})
	checkList(t, "objects", report.Objects, []otherObject{
		{"shop", "trigger", "acme_log"}, {"shop", "view", "wp_open"}, {"blog", "view", "wp_open"},
	})
}

// "mysqldump --databases" also writes a USE for a single database. Its name
// says nothing new then.
//
// M-004.AC-06, M-004.AC-08 (D-16)
func TestReportDoesNotNameTheOnlyDatabaseOfADump(t *testing.T) {
	_, printed, text := anonymizeWithReport(t, dumpStart+inDatabase("shop", shopSite())+dumpEnd)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"changed: wp_options (3 rows, 1 removed)\n"+
		"kept by its rules: wp_postmeta (1 row)\n"+
		"emptied, no rule: wp_notes (1 row removed)\n"+
		"not changed, no rule: column wp_users.user_phone\n"+
		"not changed, no rule: option acme_color\n"+
		"not changed, no rule: postmeta key acme_note (1 row)\n"+
		"not changed: trigger acme_log\n"+
		"not changed: view wp_open\n"+
		endWarning+
		"check: 1 column, 1 option, 1 key, 1 trigger, 1 view\n")
	if strings.Contains(text, `"database"`) {
		t.Errorf("the report has the field database:\n%s", text)
	}
}

// The user chooses the database for the tables before the first USE, so the
// dump does not say its name.
//
// M-004.AC-06, M-004.AC-08 (D-16)
func TestTableBeforeTheFirstUseStaysWithoutADatabase(t *testing.T) {
	options := createCore("options", "wp_options") + insertCore("options", "wp_options", option("acme_color", "blue"))
	first := createUsers("wp_users", "`user_phone` varchar(20) DEFAULT NULL") +
		"INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (1,'vlasta');\n" +
		createCore("options", "wp_options") + insertCore("options", "wp_options", option("acme_color", "red"), option("widget_rss", "no list")) +
		createNotes + "INSERT INTO `wp_notes` VALUES (1,'a note');\n" + oneView

	_, printed, text := anonymizeWithReport(t, dumpStart+first+inDatabase("shop", options)+inDatabase("blog", options)+dumpEnd)

	checkText(t, printed, "changed: wp_users (1 row)\n"+
		"changed: wp_options (2 rows)\n"+
		"kept by its rules: shop.wp_options (1 row)\n"+
		"kept by its rules: blog.wp_options (1 row)\n"+
		"emptied, no rule: wp_notes (1 row removed)\n"+
		"not changed, no rule: column wp_users.user_phone\n"+
		"not changed, no rule: option acme_color in wp_options\n"+
		"not changed, no rule: option acme_color in shop.wp_options\n"+
		"not changed, no rule: option acme_color in blog.wp_options\n"+
		"not changed: view wp_open\n"+
		"emptied, not readable: option widget_rss in wp_options (1 value)\n"+
		endWarning+
		"check: 1 column, 3 options, 1 view, 1 value that was not readable\n")
	report := readReport(t, text) // It refuses an empty field database.
	checkTables(t, report, countedName{"", "wp_users", 1}, countedName{"", "wp_options", 2},
		countedName{"shop", "wp_options", 1}, countedName{"blog", "wp_options", 1})
	checkList(t, "emptied_tables", report.EmptiedTables, []countedName{{"", "wp_notes", 1}})
	checkList(t, "columns_without_rule", report.ColumnsWithoutRule, []nameInTable{{"", "wp_users", "user_phone", 0}})
	checkList(t, "keys_without_rule", report.KeysWithoutRule, []nameInTable{
		{"", "wp_options", "acme_color", 1}, {"shop", "wp_options", "acme_color", 1}, {"blog", "wp_options", "acme_color", 1},
	})
	checkList(t, "not_readable", report.NotReadable, []unreadableValues{{"", "wp_options", "widget_rss", 1}})
	checkList(t, "objects", report.Objects, []otherObject{{"", "view", "wp_open"}})
}
