package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A column of a table of keys that the pack does not name is swept, so
// its email hint replaces the value (M-004 D-01, D-04, D-24), and it is
// named in the text report and in the --report JSON, never silently kept
// (M-003 Scope; constitution: never silent).
func TestKeyTableColumnWithoutRuleIsSweptAndReported(t *testing.T) {
	const canary = "owner-canary@example.org"
	const options = "CREATE TABLE `wp_options` (\n" +
		"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
		"  `option_value` longtext NOT NULL,\n" +
		"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
		"  `acme_owner_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`option_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	in := stopHeader + options +
		"INSERT INTO `wp_options` VALUES (1,'blogname','Site','yes','" + canary + "');\n"

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(in)),
		testutil.SeededReader("key table column"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)

	row := regexp.MustCompile("INSERT INTO `wp_options` VALUES \\(1,'blogname','Site','yes','[^'@]+@[^'@]+'\\);")
	if !row.Match(r.stdout) {
		t.Errorf("the row is not kept with an email in place of the unnamed column's value:\n%s", r.stdout)
	}
	for name, out := range map[string][]byte{"stdout": r.stdout, "stderr": r.stderr, "the --report JSON": data} {
		if bytes.Contains(out, []byte(canary)) {
			t.Errorf("%s holds the original value of the unnamed column", name)
		}
	}
	if !strings.Contains(string(r.stderr), "acme_owner_email") {
		t.Errorf("the text report does not name the column acme_owner_email that no rule names")
	}
	if !bytes.Contains(data, []byte("acme_owner_email")) {
		t.Errorf("the --report JSON does not name the column acme_owner_email that no rule names")
	}
}
