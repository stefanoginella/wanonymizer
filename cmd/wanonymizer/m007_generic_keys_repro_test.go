package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007 F-05 (constitution: never silent; risk: a pack misses a key,
// P×I 9): the meta keys that Memberships shares with other plugins, such
// as _order_id and _start_date in postmeta and notified in commentmeta,
// keep the treatment of a key without a rule on a dump without
// Memberships: the report lists them, --strict removes their rows, and
// the run prints no line on kept gateway IDs and dates.
func TestSharedMetaKeysOfOtherPluginsStayKeysWithoutARule(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" +
		createTableOf(t, woo, "wp_postmeta") +
		"INSERT INTO `wp_postmeta` VALUES (1,5,'_order_id','42'),(2,5,'_start_date','2026-01-01 00:00:00');\n" +
		createTableOf(t, woo, "wp_commentmeta") +
		"INSERT INTO `wp_commentmeta` VALUES (1,7,'notified','1');\n")
	assertKeysWithoutRule(t, in, map[string][]string{
		"wp_postmeta": {"_order_id", "_start_date"}, "wp_commentmeta": {"notified"},
	}, nil)
}

// assertKeysWithoutRule runs dump by default and with --strict and fails
// unless each key of keys (by table) is a key without a rule: no row of
// it kept by a rule, the report's keys without a rule name it, --strict
// removes its rows, and no original of values is in the output or the
// reports; nor may the run print the line on kept gateway IDs and dates.
func assertKeysWithoutRule(t *testing.T, dump []byte, keys map[string][]string, values []string) {
	t.Helper()
	for _, c := range []struct {
		name   string
		strict bool
	}{{"default", false}, {"--strict", true}} {
		t.Run(c.name, func(t *testing.T) {
			var extra []string
			if c.strict {
				extra = []string{"--strict"}
			}
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "keys without a rule", extra...)
			mustExit(t, r, 0)
			for _, b := range [][]byte{r.stdout, r.stderr, raw} {
				for _, v := range values {
					if strings.Contains(string(b), v) {
						t.Errorf("the output or a report holds the original %q", v)
					}
				}
			}
			rep := decodeReport(t, raw)
			for _, table := range sortedKeys(keys) {
				i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == table })
				if i < 0 {
					t.Fatalf("the report has no key table %s", table)
				}
				kt := rep.KeyTables[i]
				if kt.RowsKept != 0 {
					t.Errorf("%s: %d rows kept by a rule, want none", table, kt.RowsKept)
				}
				if c.strict {
					if kt.RowsRemovedWithoutRule != len(keys[table]) {
						t.Errorf("%s: %d rows removed without a rule, want %d", table, kt.RowsRemovedWithoutRule, len(keys[table]))
					}
					for _, k := range keys[table] {
						if strings.Contains(string(r.stdout), "'"+k+"'") {
							t.Errorf("%s: the row of %s is still in the output of --strict", table, k)
						}
					}
					continue
				}
				var names []string
				for _, k := range kt.KeysWithoutRule {
					names = append(names, k.Name)
				}
				for _, k := range keys[table] {
					if !slices.Contains(names, k) {
						t.Errorf("%s: the keys without a rule %q do not name %s", table, names, k)
					}
				}
			}
			for _, l := range rep.NotChecked {
				if isKeptIDsLine(l) {
					t.Errorf("the report holds the line on kept gateway IDs and dates: %q", l)
				}
			}
		})
	}
}
