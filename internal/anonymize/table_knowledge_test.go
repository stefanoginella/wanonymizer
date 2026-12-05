package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// knowledgeCreate is a users table whose fifth column is user_email, and
// knowledgeRow a row in its order.
const (
	knowledgeCreate = "CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `acme_note` varchar(100), `user_url` varchar(100), " +
		"`user_registered` datetime, `user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250));\n"
	knowledgeRow = "INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','secret.alice@corp.test','note'," +
		"'https://a.test','2020-01-01 00:00:00','',0,'Alice Real');\n"
)

// knowledgeSwapped is knowledgeCreate with user_email and acme_note
// swapped, as kw writes it: "CREATE TABLE", "CREATE TABLE IF NOT EXISTS".
func knowledgeSwapped(kw string) string {
	s := strings.Replace(knowledgeCreate, "`user_email` varchar(100), `acme_note`", "`acme_note` varchar(100), `user_email`", 1)
	return strings.Replace(s, "CREATE TABLE", kw, 1)
}

// D-37: wherever the server may keep another table under a users
// table's name, the columns are unknown, so a row in the server's order stops instead of passing its
// original email as a kept column.
func TestTableKnowledgeFailsClosedWhereTheServerMayKeepAnotherTable(t *testing.T) {
	ifNotExists := knowledgeSwapped("CREATE TABLE IF NOT EXISTS")
	for name, in := range map[string]string{
		"IF NOT EXISTS after an ALTER RENAME": "CREATE TABLE `x` (`a` int);\nDROP TABLE IF EXISTS `wp_users`;\n" +
			"ALTER TABLE `x` RENAME TO `wp_users`;\n" + ifNotExists + knowledgeRow,
		"IF NOT EXISTS after a CREATE VIEW": "DROP TABLE IF EXISTS `wp_users`;\nCREATE VIEW `wp_users` AS SELECT 1;\n" +
			ifNotExists + knowledgeRow,
		"IF NOT EXISTS after a DROP of another database's table": "DROP TABLE IF EXISTS `db2`.`wp_users`;\n" + ifNotExists + knowledgeRow,
		"IF NOT EXISTS after a DROP TEMPORARY":                   "DROP TEMPORARY TABLE IF EXISTS `wp_users`;\n" + ifNotExists + knowledgeRow,
		"IF NOT EXISTS after an INSERT":                          "INSERT INTO `wp_users` (`ID`) VALUES (2);\n" + ifNotExists + knowledgeRow,
		"a second plain CREATE TABLE":                            knowledgeCreate + knowledgeSwapped("CREATE TABLE") + knowledgeRow,
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
			if err == nil && strings.Contains(out.String(), "secret.alice@corp.test") {
				t.Errorf("run exited 0 and the output holds the original email:\n%s", out.String())
			}
		})
	}
}

// D-37: the forms that the dump tools write keep their columns: a DROP
// TABLE IF EXISTS and a CREATE TABLE after a USE, as mysqldump
// --databases writes them, and a plain CREATE TABLE in a new database.
func TestTableKnowledgeKeepsTheColumnsOfTheDumpToolForms(t *testing.T) {
	for name, in := range map[string]string{
		"DROP and CREATE after USE": "USE `db1`;\nDROP TABLE IF EXISTS `wp_users`;\n" + knowledgeCreate + knowledgeRow,
		"CREATE after USE":          knowledgeSwapped("CREATE TABLE") + "USE `db1`;\n" + knowledgeCreate + knowledgeRow,
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
			if err != nil {
				t.Fatalf("run failed: %v", err)
			}
			if strings.Contains(out.String(), "secret.alice@corp.test") {
				t.Errorf("the output holds the original email:\n%s", out.String())
			}
		})
	}
}
