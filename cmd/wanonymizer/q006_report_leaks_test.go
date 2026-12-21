package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-006.AC-01 (D-01): in the name of a key without a rule, each dotted
// IPv4 address, whatever its digit count, and each run of 8 or more
// ASCII letters and digits that holds a digit or is not camelCase shows
// as * in the text and the JSON report, so a base62 gateway ID or a
// short IPv4 address never reaches a report. A camelCase run
// (lastLoginDate, WooCommerce), a lowercase run of 8 or more, a run of
// 7 (with a digit, or not camelCase), and two digit groups that are no
// IPv4 address (ver_12.345, tel_12-345) stay as they are. Neither
// report holds the hidden runs.
func TestQ006ReportMasksIPv4AndIDRunsInKeyNames(t *testing.T) {
	const usermeta = "CREATE TABLE `wp_usermeta` (\n" +
		"  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  `meta_key` varchar(255) DEFAULT NULL,\n" +
		"  `meta_value` longtext,\n" +
		"  PRIMARY KEY (`umeta_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	keys := []string{
		"llar_blocked_10.0.0.1",       // an IPv4 address of 4 digits
		"llar_lockout_1.2.3.4",        // another one, under its own prefix
		"_stripe_cus_NffrFeUfNVHib",   // base62, no digit, not camelCase
		"_stripe_pi_3MtwBwLkdIwHu7ix", // base62 with a digit
		"acme_getHTTPResponse",        // not camelCase: HTTP
		"acme_k7m2q9zx",               // 8 characters with a digit
		"acme_lastLoginDate",          // camelCase
		"acme_WooCommerce_notice",     // camelCase
		"acme_subscription_renewal",   // lowercase runs of 8 or more
		"acme_k7m2q9z",                // 7 characters with a digit
		"acme_XyZqWvK",                // 7 characters, not camelCase
		"ver_12.345",                  // two digit groups, no IPv4 address
		"tel_12-345",
	}
	wantNames := map[string]int{
		"llar_blocked_*":            1,
		"llar_lockout_*":            1,
		"_stripe_cus_*":             1,
		"_stripe_pi_*":              1,
		"acme_*":                    2,
		"acme_lastLoginDate":        1,
		"acme_WooCommerce_notice":   1,
		"acme_subscription_renewal": 1,
		"acme_k7m2q9z":              1,
		"acme_XyZqWvK":              1,
		"ver_12.345":                1,
		"tel_12-345":                1,
	}
	raw := []string{"10.0.0.1", "1.2.3.4", "NffrFeUfNVHib", "3MtwBwLkdIwHu7ix", "getHTTPResponse", "k7m2q9zx"}
	var rows []string
	for i, k := range keys {
		rows = append(rows, fmt.Sprintf("(%d,1,'%s','xcnry-value-%d')", i+1, k, i+1))
	}
	in := stopHeader + usermeta + "INSERT INTO `wp_usermeta` VALUES " + strings.Join(rows, ",") + ";\n"

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runDump(t, []string{"anonymize", "--report", reportFile}, []byte(in), testutil.SeededReader("q006 key names"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)
	for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": data} {
		assertNoValue(t, what, b, raw)
	}
	rep := decodeReport(t, data)
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_usermeta" })
	if i < 0 {
		t.Fatalf("key_tables does not list wp_usermeta: %+v", rep.KeyTables)
	}
	got := rep.KeyTables[i]
	names := map[string]int{}
	for _, k := range got.KeysWithoutRule {
		names[k.Name] += k.Rows
	}
	if len(got.KeysWithoutRule) != len(wantNames) || fmt.Sprint(names) != fmt.Sprint(wantNames) {
		t.Errorf("keys_without_rule = %v (%d entries), want %v", names, len(got.KeysWithoutRule), wantNames)
	}
	stderr := string(r.stderr)
	var missing []string
	for _, name := range sortedKeys(wantNames) {
		if !word(name).MatchString(stderr) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Errorf("the text report does not name the keys without a rule %q; stderr:\n%s", missing, stderr)
	}
}

// q006Always and q006Never are the entries of the local file of the
// Q-006 config runs: synthetic words that no fixed text of a report
// holds.
const (
	q006Always = "Zorblex"
	q006Never  = "Quillon"
)

// q006Config writes a committed config and its local file, with
// q006Always in always and q006Never in never, into a new folder, and
// returns the committed file's path. The committed file's tables, if
// any, are tables.
func q006Config(t *testing.T, tables string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"+tables))
	writeFile(t, dir, "wanonymizer.local.yaml",
		[]byte("format: 1\nalways:\n  - "+q006Always+"\nnever:\n  - "+q006Never+"\n"))
	return cfg
}

// q006Occurrences returns where each entry of entries is in name, in
// any ASCII case, whole word or not, left to right, none overlapping.
func q006Occurrences(name string, entries []string) [][2]int {
	var out [][2]int
	lower := foldASCII(name)
	for i := 0; i < len(name); {
		found := false
		for _, e := range entries {
			if strings.HasPrefix(lower[i:], foldASCII(e)) {
				out = append(out, [2]int{i, i + len(e)})
				i, found = i+len(e), true
				break
			}
		}
		if !found {
			i++
		}
	}
	return out
}

// q006MaskByte reports whether c can be a byte of a mask: printable
// ASCII that is no letter or digit, and no quote or backslash, which
// JSON would escape.
func q006MaskByte(c byte) bool {
	return c > ' ' && c < 0x7f && c != '"' && c != '\\' && !asciiLetter(rune(c)) && (c < '0' || c > '9')
}

// q006Masked reports whether got is name with each occurrence of an
// entry (q006Occurrences) as a mask of its length, the bytes of one mask
// byte (q006MaskByte), and every other byte kept.
func q006Masked(got, name string, entries []string) bool {
	if len(got) != len(name) {
		return false
	}
	at := 0
	for _, o := range q006Occurrences(name, entries) {
		if got[at:o[0]] != name[at:o[0]] || !q006MaskByte(got[o[0]]) ||
			got[o[0]:o[1]] != strings.Repeat(got[o[0]:o[0]+1], o[1]-o[0]) {
			return false
		}
		at = o[1]
	}
	return got[at:] == name[at:]
}

// q006HasMasked reports whether b holds name as q006Masked shows it.
func q006HasMasked(b []byte, name string, entries []string) bool {
	s := string(b)
	for i := 0; i+len(name) <= len(s); i++ {
		if q006Masked(s[i:i+len(name)], name, entries) {
			return true
		}
	}
	return false
}

// Q-006.AC-02 (risk: an original in a log or error): on a --config run
// whose local file holds an always and a never entry, each occurrence of
// either entry in a name that the text or the JSON report prints shows
// as a mask of the entry's length: in the names of two tables without a
// rule, of three keys without a rule (one with both entries), of two
// plugin columns of wp_users, and of two built-in tables that a config
// table takes (the replaced rules). Neither report holds an entry in
// any ASCII case, nor the filler that the run gave the always entry in
// the output's values.
func TestQ006ReportMasksAlwaysAndNeverEntriesInNames(t *testing.T) {
	cfg := q006Config(t, "tables:\n"+
		"  - suffix: zorblex_users\n    action: keep\n"+
		"  - suffix: quillon_comments\n    action: keep\n")
	users := q003UsersDDL(t, []string{"`zorblex_score` varchar(64) DEFAULT NULL", "`acme_quillon_note` varchar(64) DEFAULT NULL"},
		"PRIMARY KEY (`ID`)")
	body := func(table string) string {
		return ddl(table, []string{"`id` bigint unsigned NOT NULL", "`body` text NOT NULL"}) +
			insert(table, "(1,'kcnry item body')")
	}
	in := stopHeader + users + insert("wp_users", q003UserRow(1, "'kcnry score'", "'kcnry note'")) +
		optionsDDL("wp_options") + insert("wp_options",
		"(1,'zorblex_banner','Visit Zorblex today','yes')",
		"(2,'acme_quillon_flag','kcnry flag','yes')",
		"(3,'ZORBLEX_quillon_ref','kcnry ref','yes')") +
		body("wp_zorblex_items") + body("wp_acme_QUILLON_items")

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runDump(t, []string{"anonymize", "--config", cfg, "--report", reportFile}, []byte(in),
		testutil.SeededReader("q006 names"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)

	banner := keyValues(t, r.stdout, "wp_options", 1, 2)["zorblex_banner"]
	const before, after = "Visit ", " today"
	if len(banner) != len(before+q006Always+after) || !strings.HasPrefix(banner, before) || !strings.HasSuffix(banner, after) {
		t.Fatalf("the value of zorblex_banner is %q, want %q with a filler in place of %s", banner, before+q006Always+after, q006Always)
	}
	filler := strings.TrimSuffix(strings.TrimPrefix(banner, before), after)
	if foldASCII(filler) == foldASCII(q006Always) {
		t.Fatalf("the value of zorblex_banner %q keeps %s", banner, q006Always)
	}

	entries := []string{q006Always, q006Never}
	names := []string{
		"wp_zorblex_items", "wp_acme_QUILLON_items",
		"zorblex_banner", "acme_quillon_flag", "ZORBLEX_quillon_ref",
		"zorblex_score", "acme_quillon_note",
		"zorblex_users", "quillon_comments",
	}
	for what, b := range map[string][]byte{"stderr": r.stderr, "the --report JSON": data} {
		assertNoListWord(t, what, b, entries)
		assertNoListWord(t, what, b, []string{filler})
		var missing []string
		for _, name := range names {
			if !q006HasMasked(b, name, entries) {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			t.Errorf("%s does not name %q with each list entry as a mask of its length:\n%s", what, missing, b)
		}
	}
}

// q006CheckStop checks a run that a statement error stopped: exit code
// 1, no entry of entries on stderr in any ASCII case, and an error line
// that gives name with each occurrence of an entry as a mask of its
// length.
func q006CheckStop(t *testing.T, r result, name string, entries []string) {
	t.Helper()
	mustExit(t, r, 1)
	assertNoListWord(t, "stderr", r.stderr, entries)
	named := false
	for _, l := range strings.Split(string(r.stderr), "\n") {
		named = named || strings.HasPrefix(l, "wanonymizer: ") && q006HasMasked([]byte(l), name, entries)
	}
	if !named {
		t.Errorf("no error line names %q with each list entry as a mask of its length; stderr:\n%s", name, r.stderr)
	}
}

// Q-006.AC-03 (risk: an original in a log or error): an error that
// stops a --config run gives the table or column that it names with each
// occurrence of an always or never entry as a mask of its length, and
// holds no entry in any ASCII case: a column of a PRIMARY KEY or UNIQUE
// key with no room for a key filler under --strict (Q-003 D-03), whose
// name holds the always or the never entry, and a shop's tax-rate
// locations table, whose INSERT leaves out a column that the rules read
// (M-005 D-42), whose name holds either entry.
func TestQ006StopErrorMasksAlwaysAndNeverEntriesInNames(t *testing.T) {
	entries := []string{q006Always, q006Never}
	cfg := q006Config(t, "")

	// The subtests are named by the list, not by the name: the input's
	// path, which the error gives, holds the subtest's name.
	for _, c := range []struct{ list, col string }{{"always", "acme_zorblex_flag"}, {"never", "acme_Quillon_flag"}} {
		col := c.col
		t.Run("a column with the "+c.list+" entry", func(t *testing.T) {
			users := q003UsersDDL(t, []string{"`" + col + "` bit(8) DEFAULT NULL"},
				"PRIMARY KEY (`ID`)", "UNIQUE KEY `acme_flag` (`"+col+"`)")
			in := stopHeader + users + insert("wp_users", q003UserRow(1, "b'1'"), q003UserRow(2, "b'10'"))
			r := runDump(t, []string{"anonymize", "--strict", "--config", cfg}, []byte(in), testutil.SeededReader("q006 stop column"))
			q006CheckStop(t, r, col, entries)
		})
	}

	for _, c := range []struct{ list, table string }{
		{"always", "zorblex_woocommerce_tax_rate_locations"},
		{"never", "QUILLON_woocommerce_tax_rate_locations"},
	} {
		table := c.table
		t.Run("a table with the "+c.list+" entry", func(t *testing.T) {
			in := stopHeader + "CREATE TABLE `" + table + "` (\n" +
				"  `location_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
				"  `location_code` varchar(200) NOT NULL,\n" +
				"  `tax_rate_id` bigint unsigned NOT NULL,\n" +
				"  `location_type` varchar(40) NOT NULL,\n" +
				"  PRIMARY KEY (`location_id`)\n" +
				") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
				"INSERT INTO `" + table + "` (`location_id`,`location_code`,`tax_rate_id`) VALUES (1,'75001',1);\n"
			r := runDump(t, []string{"anonymize", "--config", cfg}, []byte(in), testutil.SeededReader("q006 stop table"))
			q006CheckStop(t, r, table, entries)
		})
	}
}
