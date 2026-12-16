package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-10, M-006.AC-07: a name of the dump that holds an always entry inside
// a longer word, such as the key zorblex_banner or the column
// zorblex_flag of a table of keys, reaches neither stderr nor the --report
// JSON, with and without --strict (whose line names the emptied columns
// of the tables of keys).
func TestReproAlwaysEntryInsideANameStaysOutOfTheReport(t *testing.T) {
	const options = "CREATE TABLE `wp_options` (\n" +
		"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
		"  `option_value` longtext NOT NULL,\n" +
		"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
		"  `zorblex_flag` varchar(20) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`option_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	in := []byte(stopHeader + options +
		"INSERT INTO `wp_options` VALUES (1,'blogname','Site','yes','on'),(2,'zorblex_banner','hello','yes','on');\n")
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Zorblex\n"))
	for _, extra := range [][]string{nil, {"--strict"}} {
		t.Run(func() string {
			if extra == nil {
				return "swept"
			}
			return "strict"
		}(), func(t *testing.T) {
			r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "name substring",
				append([]string{"--config", cfg}, extra...)...)
			mustExit(t, r, 0)
			assertNoListWord(t, "stderr", r.stderr, []string{"Zorblex"})
			assertNoListWord(t, "the --report JSON", rep, []string{"Zorblex"})
		})
	}
}
