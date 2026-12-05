package main

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A column of a table of keys that the pack does not name stays and is
// reported as not checked (M-003 Scope; constitution: never silent).
func TestKeyTableColumnWithoutRuleIsReportedAsNotChecked(t *testing.T) {
	const options = "CREATE TABLE `wp_options` (\n" +
		"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
		"  `option_value` longtext NOT NULL,\n" +
		"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
		"  `acme_owner_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`option_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	in := stopHeader + options +
		"INSERT INTO `wp_options` VALUES (1,'blogname','Site','yes','owner-canary@example.org');\n"

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(in)),
		testutil.SeededReader("key table column"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)

	if !bytes.Contains(r.stdout, []byte("owner-canary@example.org")) {
		t.Fatalf("precondition: the unnamed column's value is not kept in the output")
	}
	if !strings.Contains(string(r.stderr), "acme_owner_email") {
		t.Errorf("the text report does not name the column acme_owner_email that no rule names")
	}
	if !bytes.Contains(data, []byte("acme_owner_email")) {
		t.Errorf("the --report JSON does not name the column acme_owner_email that no rule names")
	}
	rep := decodeReport(t, data)
	if !slices.ContainsFunc(rep.NotChecked, func(l string) bool { return strings.Contains(l, "no rule names were kept") }) {
		t.Errorf("not_checked has no line on kept columns that no rule names: %q", rep.NotChecked)
	}
}
