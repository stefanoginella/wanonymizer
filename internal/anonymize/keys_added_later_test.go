package anonymize_test

import (
	"bytes"
	"regexp"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-016.AC-01: a UNIQUE key that an ALTER TABLE adds reaches the rows of
// the table that the statement changes, before and after it, and not those
// of an earlier or later table of the same name, of a table of the same
// name in another database, or of a copy made before the key. The secret
// api_token of each INSERT comes out as a filler where a key holds it,
// and empty where none does.
func TestKeyAddedByAnAlterTableReachesTheRowsOfItsTableOnly(t *testing.T) {
	const (
		create = "CREATE TABLE `wp_acme` (`id` int, `api_token` varchar(20));\n"
		row    = "INSERT INTO `wp_acme` (`id`, `api_token`) VALUES (1, 'scnry-one');\n"
		drop   = "DROP TABLE IF EXISTS `wp_acme`;\n"
		key    = "ALTER TABLE `wp_acme` ADD UNIQUE KEY `t` (`api_token`);\n"
		modify = "ALTER TABLE `wp_acme` MODIFY `id` int NOT NULL AUTO_INCREMENT;\n"

		likeCreate = "CREATE TABLE `wp_copy` LIKE `wp_acme`;\n"
		likeRow    = "INSERT INTO `wp_copy` (`id`, `api_token`) VALUES (1, 'scnry-two');\n"
	)
	reToken := regexp.MustCompile(`VALUES \(1, '([^']*)'\)`)
	reFiller := regexp.MustCompile(`^[a-z0-9]{16}$`)
	for _, c := range []struct {
		name, in string
		filler   []bool // per INSERT: a filler, else an empty value
	}{
		{"rows on both sides", create + row + key + row, []bool{true, true}},
		{"rows after the key only", create + key + row, []bool{true}},
		{"rows under the name in another case", create + "INSERT INTO `WP_Acme` (`id`, `api_token`) VALUES (1, 'scnry-one');\n" + key, []bool{true}},
		{"after a MODIFY", create + row + modify + key, []bool{true}},
		{"named with its database", create + row + "ALTER TABLE `db`.`wp_acme` ADD UNIQUE KEY `t` (`api_token`);\n", []bool{true}},
		{"in another case", create + row + "ALTER TABLE `WP_Acme` ADD UNIQUE KEY `t` (`API_Token`);\n", []bool{true}},
		{"on the earlier table", create + row + key + drop + create + row, []bool{true, false}},
		{"on the later table", create + row + drop + create + row + key, []bool{false, true}},
		{"in the first database", create + row + key + "USE `b`;\n" + create + row, []bool{true, false}},
		{"in the second database", create + row + "USE `b`;\n" + create + row + key, []bool{false, true}},
		{"in a database without the table", create + row + "USE `b`;\n" + key, []bool{false}},
		{"after a CREATE TABLE IF NOT EXISTS that the table outlives", create + row + "CREATE TABLE IF NOT EXISTS `wp_acme` (`id` int);\n" + key, []bool{true}},
		{"after a second CREATE TABLE with no DROP", create + row + create + row + key, []bool{false, false}},
		{"before a copy", create + row + key + likeCreate + likeRow, []bool{true, true}},
		{"after a copy", create + row + likeCreate + key + likeRow, []bool{true, false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if err := runDump(t, anonymize.Options{Version: "test"}, c.in, &out, &errb, testutil.SeededReader("later key")); err != nil {
				t.Fatalf("run failed: %v", err)
			}
			var got []bool
			for _, m := range reToken.FindAllStringSubmatch(out.String(), -1) {
				if m[1] != "" && !reFiller.MatchString(m[1]) {
					t.Errorf("api_token = %q, want a filler or an empty value", m[1])
				}
				got = append(got, m[1] != "")
			}
			if !slices.Equal(got, c.filler) {
				t.Errorf("api_token is a filler per INSERT: %v, want %v; the output:\n%s", got, c.filler, out.String())
			}
		})
	}
}
