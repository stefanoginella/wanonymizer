package dump_test

import (
	"reflect"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// lastStatement returns the statement of the last delimiter of input.
func lastStatement(t *testing.T, input string) *dump.Statement {
	t.Helper()
	res := mustRead(t, []byte(input))
	var st *dump.Statement
	for _, tok := range res.tokens {
		if tok.Type == dump.TokDelimiter && tok.Stmt != nil {
			st = tok.Stmt
		}
	}
	if st == nil {
		t.Fatalf("no statement in %q", input)
	}
	return st
}

// F-12, D-25: an ALTER TABLE that adds, drops, renames, or moves a
// column, or that the reader cannot classify, and a DROP TABLE, name the
// tables whose columns a later INSERT without a column list can no
// longer take from the CREATE TABLE; the key and option forms that the
// dump tools write keep them.
func TestReaderNamesTheTablesWhoseColumnsAStatementChanges(t *testing.T) {
	for _, c := range []struct {
		stmt   string
		forget []string
		all    bool
	}{
		// Forget.
		{"ALTER TABLE `wp_users` MODIFY `user_email` varchar(100) NOT NULL DEFAULT '' AFTER `user_registered`;", []string{"wp_users"}, false},
		{"ALTER TABLE wp_users MODIFY COLUMN `ID` bigint FIRST;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` ADD `x` int;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` ADD COLUMN `x` int, ADD KEY (`x`);", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` ADD (`x` int, `y` int);", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` ADD KEY (`ID`), DROP `user_url`;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` DROP COLUMN `user_url`;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` CHANGE `user_url` `url` varchar(100);", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` RENAME COLUMN `user_url` TO `url`;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` RENAME TO `wp_old_users`;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` ALTER COLUMN `user_url` SET INVISIBLE;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` PARTITION BY HASH(`ID`);", []string{"wp_users"}, false},
		{"ALTER TABLE `db`.`wp_users` DROP `user_url`;", []string{"wp_users"}, false},
		{"/*!40000 ALTER TABLE `wp_users` FROBNICATE */;", []string{"wp_users"}, false},
		{"ALTER TABLE ;", nil, true},
		// D-37: every MODIFY or CHANGE, and ALTER TABLE IF EXISTS.
		{"ALTER TABLE `wp_users`\n  MODIFY `ID` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=7504;", []string{"wp_users"}, false},
		{"ALTER TABLE `wp_users` MODIFY `user_login` varchar(8) NOT NULL DEFAULT '';", []string{"wp_users"}, false},
		{"ALTER TABLE IF EXISTS `wp_users` MODIFY `user_email` varchar(100) FIRST;", []string{"wp_users"}, false},
		{"ALTER TABLE IF EXISTS wp_users ENGINE=InnoDB;", []string{"wp_users"}, false},
		{"ALTER TABLE IF `wp_users` ENGINE=InnoDB;", nil, true},
		{"DROP TABLE IF EXISTS `wp_users`;", []string{"wp_users"}, false},
		{"DROP TABLE `a`, `db`.`b` CASCADE;", []string{"a", "b"}, false},
		{"DROP TEMPORARY TABLE IF EXISTS a;", []string{"a"}, false},
		{"DROP TABLE IF EXISTS (a);", nil, true},
		// Keep.
		{"/*!40000 ALTER TABLE `wp_users` DISABLE KEYS */;", nil, false},
		{"/*!40000 ALTER TABLE `wp_users` ENABLE KEYS */;", nil, false},
		{"ALTER TABLE `wp_users`\n  ADD PRIMARY KEY (`ID`),\n  ADD KEY `user_login_key` (`user_login`),\n" +
			"  ADD UNIQUE KEY `u` (`user_email`), ADD CONSTRAINT `c` FOREIGN KEY (`ID`) REFERENCES `x` (`id`);", nil, false},
		{"ALTER TABLE `wp_users` DROP PRIMARY KEY, DROP INDEX `i`, RENAME INDEX `a` TO `b`, " +
			"ALTER COLUMN `user_url` SET DEFAULT '', ENGINE=InnoDB, DEFAULT CHARSET=utf8mb4;", nil, false},
	} {
		t.Run(c.stmt, func(t *testing.T) {
			st := lastStatement(t, c.stmt+"\n")
			if !reflect.DeepEqual(st.Forget, c.forget) || st.ForgetAll != c.all {
				t.Errorf("Forget = %q, ForgetAll = %v; want %q, %v", st.Forget, st.ForgetAll, c.forget, c.all)
			}
		})
	}
}

// F-09, D-25: a CREATE TABLE ... LIKE gives its source table, in both
// forms, and none for a table of another database; a CREATE TABLE IF
// NOT EXISTS says so.
func TestReaderGivesTheSourceOfCreateTableLike(t *testing.T) {
	for _, c := range []struct {
		stmt        string
		like        bool
		source      string
		ifNotExists bool
	}{
		{"CREATE TABLE `b` LIKE `a`;", true, "a", false},
		{"CREATE TABLE IF NOT EXISTS b LIKE a;", true, "a", true},
		{"CREATE TABLE `b` (LIKE `a`);", true, "a", false},
		{"CREATE TABLE `b` LIKE `db`.`a`;", true, "", false},
		{"CREATE TABLE `b` (LIKE db.a);", true, "", false},
		{"CREATE TABLE IF NOT EXISTS `b` (`a` int);", false, "", true},
	} {
		t.Run(c.stmt, func(t *testing.T) {
			st := lastStatement(t, c.stmt+"\n")
			if st.Like != c.like || st.LikeTable != c.source || st.IfNotExists != c.ifNotExists {
				t.Errorf("Like %v %q, IfNotExists %v; want %v %q, %v", st.Like, st.LikeTable, st.IfNotExists, c.like, c.source, c.ifNotExists)
			}
		})
	}
}
