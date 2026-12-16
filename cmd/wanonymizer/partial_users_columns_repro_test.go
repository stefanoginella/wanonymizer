package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const partialUsermeta = "CREATE TABLE `wp_usermeta` (\n" +
	"  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  PRIMARY KEY (`umeta_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
	"INSERT INTO `wp_usermeta` VALUES (1,7,'nickname','janed'),(2,7,'first_name','Jane');\n"

// A users INSERT with a column list that leaves out display_name: on a
// FILE input, nickname must hold the user's new login (M-004.AC-01 (supersedes M-003.AC-01)).
func TestReproPartialUsersColumnsLinksUsermeta(t *testing.T) {
	cases := map[string]string{
		"full list":    "INSERT INTO `wp_users` (`ID`,`user_login`,`user_pass`,`user_email`,`display_name`) VALUES (7,'janed','$P$Bx','jane@mail.test','Jane Doe');\n",
		"partial list": "INSERT INTO `wp_users` (`ID`,`user_login`,`user_pass`,`user_email`) VALUES (7,'janed','$P$Bx','jane@mail.test');\n",
	}
	for name, ins := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dump := stopHeader + stopUsersTable + ins + partialUsermeta
			rep := filepath.Join(dir, "r.json")
			r := runCLI(t, []string{"anonymize", "--report", rep, writeFile(t, dir, "in.sql", []byte(dump))},
				nil, testutil.SeededReader("seed"))
			mustExit(t, r, 0)
			out := string(r.stdout)
			login := regexp.MustCompile(`VALUES \(7,'([^']*)'`).FindStringSubmatch(out)
			nick := regexp.MustCompile(`\(1,7,'nickname','([^']*)'\)`).FindStringSubmatch(out)
			if login == nil || nick == nil {
				t.Fatalf("rows not found:\n%s", out)
			}
			t.Logf("login %q nickname %q", login[1], nick[1])
			t.Logf("stderr:\n%s", r.stderr)
			if strings.Count(string(r.stderr), "wp_users") > 1 {
				t.Errorf("wp_users listed more than once in the text report")
			}
			if login[1] != nick[1] {
				t.Errorf("nickname %q, want the new login %q", nick[1], login[1])
			}
		})
	}
}
