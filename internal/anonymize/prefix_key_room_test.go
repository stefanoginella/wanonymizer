package anonymize_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-016.AC-03: under a key on the first character of a column, which has
// room for 32 fillers, an original keeps one filler in every row of its
// table, as on two sites of a key of two columns, and takes room once;
// and a copy made with CREATE TABLE ... LIKE has a room of its own. With
// more originals than the room holds, the run still gives each a filler
// of its own as a whole value.
func TestFillersUnderAPrefixKeyByTableAndRoom(t *testing.T) {
	const (
		create = "CREATE TABLE `wp_acme` (`site_id` int, `api_token` varchar(20), PRIMARY KEY (`site_id`,`api_token`(1)));\n"
		like   = "CREATE TABLE `wp_copy` LIKE `wp_acme`;\n"
	)
	insert := func(table string, site, from, n int) string {
		var rows []string
		for i := from; i < from+n; i++ {
			rows = append(rows, fmt.Sprintf("(%d, 'scnry-%d')", site, i))
		}
		return "INSERT INTO `" + table + "` (`site_id`, `api_token`) VALUES " + strings.Join(rows, ", ") + ";\n"
	}
	reToken := regexp.MustCompile(`\(\d, '([a-z0-9]{16})'\)`)
	fillers := func(t *testing.T, in string, want int) []string {
		t.Helper()
		var out, errb bytes.Buffer
		if err := runDump(t, anonymize.Options{Version: "test"}, in, &out, &errb, testutil.SeededReader("prefix room")); err != nil {
			t.Fatalf("run failed: %v", err)
		}
		var got []string
		for _, m := range reToken.FindAllStringSubmatch(out.String(), -1) {
			got = append(got, m[1])
		}
		if len(got) != want {
			t.Fatalf("%d fillers, want %d; the output:\n%s", len(got), want, out.String())
		}
		return got
	}
	// distinct checks that the first n characters of vals all differ.
	distinct := func(t *testing.T, what string, vals []string, n int) {
		t.Helper()
		seen := map[string]bool{}
		for _, v := range vals {
			if seen[v[:n]] {
				t.Errorf("%s: two fillers share their first %d characters, as %q", what, n, v)
			}
			seen[v[:n]] = true
		}
	}

	t.Run("one original on two sites", func(t *testing.T) {
		got := fillers(t, create+insert("wp_acme", 1, 0, 20)+insert("wp_acme", 2, 0, 20), 40)
		distinct(t, "site 1", got[:20], 1)
		for i, v := range got[:20] {
			if got[20+i] != v {
				t.Errorf("original %d = %q on site 1 and %q on site 2, want one filler", i, v, got[20+i])
			}
		}
	})
	t.Run("a copy of the table", func(t *testing.T) {
		got := fillers(t, create+insert("wp_acme", 1, 0, 20)+like+insert("wp_copy", 1, 20, 20), 40)
		distinct(t, "wp_acme", got[:20], 1)
		distinct(t, "wp_copy", got[20:], 1)
	})
	t.Run("more originals than the room holds", func(t *testing.T) {
		distinct(t, "wp_acme", fillers(t, create+insert("wp_acme", 1, 0, 40), 40), 16)
	})
}
