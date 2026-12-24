package anonymize_test

import (
	"bytes"
	"regexp"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-016.AC-01 (Q-016 F-05): on a server that compares table names with
// case, `wp_Acme` and `wp_acme` are two tables. A UNIQUE key that an ALTER
// TABLE adds to one of them after the rows of both reaches the rows of
// that table only, as a key in its CREATE TABLE does, whether or not the
// dump drops the tables first. A key of a table that no CREATE TABLE names
// with the same case goes to the last one whose name differs in case only.
func TestKeyAddedAfterTheRowsReachesTheTableOfItsExactName(t *testing.T) {
	const (
		dropA   = "DROP TABLE IF EXISTS `wp_Acme`;\n"
		dropB   = "DROP TABLE IF EXISTS `wp_acme`;\n"
		createA = "CREATE TABLE `wp_Acme` (`id` int, `api_token` varchar(20));\n"
		createB = "CREATE TABLE `wp_acme` (`id` int, `api_token` varchar(20));\n"
		keyedA  = "CREATE TABLE `wp_Acme` (`id` int, `api_token` varchar(20), UNIQUE KEY `t` (`api_token`));\n"
		rowsA   = "INSERT INTO `wp_Acme` (`id`, `api_token`) VALUES (1, 'scnry-one'), (2, 'scnry-two');\n"
		rowsB   = "INSERT INTO `wp_acme` (`id`, `api_token`) VALUES (3, 'scnry-three'), (4, 'scnry-four');\n"
		alterA  = "ALTER TABLE `wp_Acme` ADD UNIQUE KEY `t` (`api_token`);\n"
		alterB  = "ALTER TABLE `wp_acme` ADD UNIQUE KEY `t` (`api_token`);\n"
		alterC  = "ALTER TABLE `WP_ACME` ADD UNIQUE KEY `t` (`api_token`);\n"
	)
	reToken := regexp.MustCompile(`\(\d, '([^']*)'\)`)
	for _, c := range []struct {
		name, in string
		filler   []bool // per row: a filler, else an empty value
	}{
		{"key in the CREATE TABLE", dropA + keyedA + rowsA + dropB + createB + rowsB, []bool{true, true, false, false}},
		{"key on the later table", dropA + createA + rowsA + dropB + createB + rowsB + alterB, []bool{false, false, true, true}},
		{"key on the earlier table", dropA + createA + rowsA + dropB + createB + rowsB + alterA, []bool{true, true, false, false}},
		{"key on the earlier table, no DROPs", createA + rowsA + createB + rowsB + alterA, []bool{true, true, false, false}},
		// The run does not know the columns of the later table (B-123), and
		// its key is not one of the earlier table.
		{"key on the later table, no DROPs", createA + rowsA + createB + rowsB + alterB, []bool{false, false, false, false}},
		{"key on neither name", dropA + createA + rowsA + dropB + createB + rowsB + alterC, []bool{false, false, true, true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if err := runDump(t, anonymize.Options{Version: "test"}, c.in, &out, &errb, testutil.SeededReader("key case")); err != nil {
				t.Fatalf("run failed: %v", err)
			}
			var got []bool
			for _, m := range reToken.FindAllStringSubmatch(out.String(), -1) {
				got = append(got, m[1] != "")
			}
			if !slices.Equal(got, c.filler) {
				t.Errorf("api_token is a filler per row: %v, want %v; the output:\n%s", got, c.filler, out.String())
			}
		})
	}
}
