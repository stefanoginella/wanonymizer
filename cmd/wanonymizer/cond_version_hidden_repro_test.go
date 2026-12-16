package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Content of /*!99999 ... */ is skipped by MySQL 8.4 and 9.x, so the
// server runs the bytes after the comment. The reader must not read
// the skipped content as run.
func TestCondVersionHiddenRepro(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	anchor := []byte("--\n-- Table structure for table `wp_users`")
	i := bytes.Index(in, anchor)
	if i < 0 {
		t.Fatal("anchor not in fixture")
	}
	trigger := func(set string) []byte {
		s := set + "\n" +
			"DELIMITER ;;\n" +
			"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `acme_visits_slash` BEFORE INSERT ON `wp_acme_visits` FOR EACH ROW BEGIN\n" +
			"  SET NEW.visitor_email = REPLACE(NEW.visitor_email, '\\', '/');\n" +
			"END */;;\n" +
			"DELIMITER ;\n\n"
		return append(append(append([]byte(nil), in[:i]...), s...), in[i:]...)
	}
	users := []string{"rcnry_alice", "rcnry.alice@mail.test", "Rcnry Alice Display"}

	t.Run("control plain sql_mode", func(t *testing.T) {
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader(trigger("SET sql_mode = 'NO_BACKSLASH_ESCAPES';")), testutil.SeededReader("repro"))
		for _, v := range users {
			if bytes.Contains(r.stdout, []byte(v)) {
				t.Errorf("stdout holds %q", v)
			}
		}
	})
	t.Run("sql_mode hidden by /*!99999", func(t *testing.T) {
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader(trigger("SET sql_mode = /*!99999 'TRADITIONAL', @w = */ 'NO_BACKSLASH_ESCAPES';")), testutil.SeededReader("repro"))
		for _, v := range users {
			if bytes.Contains(r.stdout, []byte(v)) {
				t.Errorf("stdout holds the original users value %q", v)
			}
		}
	})
	t.Run("SET NAMES hidden by /*!99999", func(t *testing.T) {
		dump := append(append(append([]byte(nil), in[:i]...), "SET NAMES /*!99999 utf8mb4, @w = */ sjis;\n"...), in[i:]...)
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
		if r.code != 1 {
			t.Errorf("exit %d, want 1: the server runs SET NAMES sjis (D-11)", r.code)
		}
	})
	t.Run("DROP and CREATE TABLE skipped by /*!99999 at the head", func(t *testing.T) {
		// MySQL 8.4 skips both statements and keeps the first order, in
		// which the row's fifth value is user_email.
		create := "CREATE TABLE `wp_users` (`ID` bigint unsigned NOT NULL, `user_login` varchar(60) NOT NULL, `user_pass` varchar(255) NOT NULL, `user_nicename` varchar(50) NOT NULL, `user_email` varchar(100) NOT NULL, `acme_note` varchar(100) NOT NULL, `user_url` varchar(100) NOT NULL, `user_registered` datetime NOT NULL, `user_activation_key` varchar(255) NOT NULL, `user_status` int NOT NULL, `display_name` varchar(250) NOT NULL)"
		swapped := bytes.Replace(bytes.Replace([]byte(create), []byte("`user_email`"), []byte("`TMPX`"), 1), []byte("`acme_note`"), []byte("`user_email`"), 1)
		swapped = bytes.Replace(swapped, []byte("`TMPX`"), []byte("`acme_note`"), 1)
		dump := create + ";\n" +
			"/*!99999 DROP TABLE `wp_users` */;\n" +
			"/*!99999 " + string(swapped) + " */;\n" +
			"INSERT INTO `wp_users` VALUES (7,'cnryx_login','$P$Bcnryx','cnryx-nice','cnryx.head@mail.test','note','https://cnryx.test','2019-03-04 05:06:07','',0,'Cnryx Display');\n"
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("repro"))
		if bytes.Contains(r.stdout, []byte("cnryx.head@mail.test")) {
			t.Errorf("exit %d: stdout holds the original email, which MySQL 8.4 stores in user_email", r.code)
		}
	})
	t.Run("ALTER MODIFY FIRST hidden comma", func(t *testing.T) {
		dump := "CREATE TABLE `wp_users` (`ID` bigint unsigned NOT NULL, `user_login` varchar(60) NOT NULL, `user_pass` varchar(255) NOT NULL, `user_nicename` varchar(50) NOT NULL, `user_email` varchar(100) NOT NULL, `user_url` varchar(100) NOT NULL, `user_registered` datetime NOT NULL, `user_activation_key` varchar(255) NOT NULL, `user_status` int NOT NULL, `display_name` varchar(250) NOT NULL);\n" +
			"ALTER TABLE `wp_users` MODIFY `user_email` varchar(100) NOT NULL /*!99999 , ENGINE=InnoDB */ FIRST;\n" +
			"INSERT INTO `wp_users` VALUES ('cnryx.moved@mail.test',7,'cnryx_login','$P$Bcnryx','cnryx-nice','https://cnryx.test','2019-03-04 05:06:07','',0,'Cnryx Display');\n"
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("repro"))
		if bytes.Contains(r.stdout, []byte("cnryx.moved@mail.test")) {
			t.Errorf("stdout holds the original email, which the server stores in user_email")
		}
	})
}
