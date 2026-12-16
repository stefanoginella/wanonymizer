package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-01, F-12, F-13, F-63, D-35: MariaDB 11.4 and 11.8 skip a /*! whose
// five-digit version is 50700 or more, which MySQL 8.4 and 9.x run, so
// a statement in one reads differently on each server and the run
// stops. Here MySQL drops and recreates wp_users with user_email in the
// sixth place, and MariaDB keeps the first table, whose fifth column is
// user_email.
func TestRunStopsOnAVersionGatedStatementThatMariaDBSkips(t *testing.T) {
	first := strings.Replace(stopUsersTable, "  `user_url`", "  `acme_note` varchar(100) NOT NULL DEFAULT '',\n  `user_url`", 1)
	swapped := strings.Replace(strings.Replace(first, "`user_email`", "`TMPX`", 1), "`acme_note`", "`user_email`", 1)
	swapped = strings.Replace(swapped, "`TMPX`", "`acme_note`", 1)
	swapped = strings.Replace(swapped, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)
	row := "INSERT INTO `wp_users` VALUES (7912,'cnryv_login','$P$Bcnryv.pass','cnryv-nice'," +
		"'cnryv.gated@mail.test','cnryv.other@mail.test','https://cnryv.test','2019-03-04 05:06:07'," +
		"'1700000000:cnryv-key',0,'Cnryv Display');\n"
	for name, dump := range map[string]string{
		"DROP TABLE": stopHeader + first + "/*!80000 DROP TABLE `wp_users` */;\n" + swapped + row,
		"SET of a restored variable": stopHeader + first + "SET @m = 'ANSI_QUOTES';\n" +
			"/*!80000 SET @m = @@SESSION.sql_mode */;\nSET sql_mode = @m;\n" + row,
	} {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(dump), testutil.SeededReader("gate"))
			if r.code != 1 {
				t.Errorf("exit %d, want 1; stderr:\n%s", r.code, r.stderr)
			}
			if bytes.Contains(r.stdout, []byte("cnryv.gated@mail.test")) {
				t.Errorf("stdout holds the email that MariaDB stores in user_email")
			}
		})
	}
}

// D-35: the /*!80016 DEFAULT ENCRYPTION='N' */ that mysqldump 8.0.16 and
// later writes in the CREATE DATABASE of --databases or --all-databases
// passes, though MariaDB skips it: it changes no table.
func TestRunPassesTheCreateDatabaseLineOfMysqldumpDatabases(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	anchor := []byte("--\n-- Table structure for table `wp2_users`")
	i := bytes.Index(in, anchor)
	if i < 0 {
		t.Fatal("anchor not in fixture")
	}
	create := "CREATE DATABASE /*!32312 IF NOT EXISTS*/ `wordpress` /*!40100 DEFAULT CHARACTER SET utf8mb4 " +
		"COLLATE utf8mb4_0900_ai_ci */ /*!80016 DEFAULT ENCRYPTION='N' */;\n"
	head := "--\n-- Current Database: `wordpress`\n--\n\n" + create + "\nUSE `wordpress`;\n\n"
	dump := append(append(append([]byte(nil), in[:i]...), head...), in[i:]...)
	r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("gate"))
	if r.code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", r.code, r.stderr)
	}
	if !bytes.Contains(r.stdout, []byte(create)) {
		t.Errorf("stdout lacks the CREATE DATABASE line")
	}
	for _, v := range []string{"rcnry_alice", "rcnry.alice@mail.test", "Rcnry Alice Display"} {
		if bytes.Contains(r.stdout, []byte(v)) {
			t.Errorf("stdout holds the original users value %q", v)
		}
	}
}
