package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// keylessTable is a CREATE TABLE with no key, as phpMyAdmin writes it.
func keylessTable(table string, cols ...string) string {
	return "CREATE TABLE `" + table + "` (\n  " + strings.Join(cols, ",\n  ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
}

// keylessUsersTable is the CREATE TABLE of wp_users (stopUsersTable) with
// no key and no AUTO_INCREMENT, as phpMyAdmin writes it, and with the
// column definitions cols added after display_name.
func keylessUsersTable(t *testing.T, cols ...string) string {
	t.Helper()
	const key = ",\n" + q003UsersPrimaryKey
	if !strings.Contains(stopUsersTable, key) || !strings.Contains(stopUsersTable, " AUTO_INCREMENT") {
		t.Fatalf("stopUsersTable has no %q or no AUTO_INCREMENT to replace", key)
	}
	table := strings.Replace(stopUsersTable, key, ",\n  "+strings.Join(cols, ",\n  ")+"\n", 1)
	return strings.Replace(table, " AUTO_INCREMENT", "", 1)
}

// insertColumns is an INSERT with a column list, as phpMyAdmin writes it.
func insertColumns(table string, cols []string, rows ...string) string {
	return "INSERT INTO `" + table + "` (`" + strings.Join(cols, "`, `") + "`) VALUES\n" + strings.Join(rows, ",\n") + ";\n"
}

// alterTable is one ALTER TABLE with the items, one a line, as phpMyAdmin
// writes the keys at the end of its export.
func alterTable(table string, items ...string) string {
	return "ALTER TABLE `" + table + "`\n  " + strings.Join(items, ",\n  ") + ";\n"
}

// checkDistinctFillers checks that each cell is a string filler of its
// own: 16 lowercase letters and digits cut to limit characters
// (docs/sweep.md), and no filler in two cells.
func checkDistinctFillers(t *testing.T, what string, cells []cell, limit int) {
	t.Helper()
	seen := map[string]int{}
	for i, c := range cells {
		want := min(fillerLength, limit)
		if c.typ != dump.TokString || utf8.RuneCountInString(c.val) != want || !reFiller.MatchString(c.val) {
			t.Errorf("%s, value %d = %s, want a filler of %d lowercase letters and digits", what, i+1, c.raw, want)
		}
		if j, dup := seen[c.val]; dup {
			t.Errorf("%s, values %d and %d = %q in both, want distinct values in a key column", what, j+1, i+1, c.val)
		}
		seen[c.val] = i
	}
}

// checkEmptied checks that each cell is an empty string, as in a column that no
// PRIMARY KEY or UNIQUE key holds.
func checkEmptied(t *testing.T, what string, cells []cell) {
	t.Helper()
	for i, c := range cells {
		if c.raw != "''" {
			t.Errorf("%s, value %d = %s, want '': no PRIMARY KEY or UNIQUE key holds the column", what, i+1, c.raw)
		}
	}
}

// columnCells returns the cells of column col of table in out, which must
// hold rows rows.
func columnCells(t *testing.T, out []byte, table string, col, rows int) []cell {
	t.Helper()
	got := rowCells(t, out, table)
	if len(got) != rows {
		t.Fatalf("%s: %d rows, want %d", table, len(got), rows)
	}
	var cells []cell
	for i, row := range got {
		if col >= len(row) {
			t.Fatalf("%s row %d: %d values, want more than %d", table, i+1, len(row), col)
		}
		cells = append(cells, row[col])
	}
	return cells
}

// checkImports imports an output into MariaDB, in a subtest that skips
// when importContainerEnv is unset.
func checkImports(t *testing.T, what string, out []byte) {
	t.Helper()
	t.Run("the output imports into MariaDB", func(t *testing.T) {
		if msg := importIntoMariaDB(t, importContainer(t), what, out); msg != "" {
			t.Errorf("the %s: the import into MariaDB failed: %s", what, msg)
		}
	})
}

// The columns of the plugin tables below: the names api_token and city
// hold a hint of a secret and of an address part, so the sweep empties
// their values where no key needs them distinct.
var (
	tokenColumns = []string{"id", "site_id", "api_token", "city"}
	tokenDefs    = []string{
		"`id` bigint(20) UNSIGNED NOT NULL", "`site_id` int(11) NOT NULL",
		"`api_token` char(10) NOT NULL", "`city` varchar(60) NOT NULL",
	}
)

const (
	tokenCol = 2
	cityCol  = 3
)

// tokenRows are n rows of tokenColumns, each of site 1 and with a token
// and a city of its own. The first two characters of the tokens differ up
// to 1,296 rows, and the first one up to 36, so that the rows also fit a
// key on a prefix.
func tokenRows(n int) []string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	var rows []string
	for i := 1; i <= n; i++ {
		rows = append(rows, fmt.Sprintf("(%d, 1, '%c%c-scnry', 'Scnryville %d')", i, digits[i%36], digits[i/36], i))
	}
	return rows
}

// Q-016.AC-01: without --strict, a swept column that would come out empty
// gets distinct fillers, cut to its 10 characters, when an ALTER TABLE
// after the rows adds the key that holds it: a UNIQUE key as phpMyAdmin
// writes it, with the AUTO_INCREMENT statement after it, a key of several
// columns, a PRIMARY KEY of several columns, a UNIQUE constraint, a UNIQUE
// index after a plain key, and one statement per key. The city column,
// which only a plain KEY of the same statements holds, is empty in each
// row. The output imports into MariaDB.
func TestMariaDBImportKeyAddedAfterTheRowsKeepsSweptValuesDistinct(t *testing.T) {
	const (
		table = "wp_acme_keys"
		rows  = 3
		id    = "ADD PRIMARY KEY (`id`)"
		city  = "ADD KEY `city` (`city`)"
	)
	for _, c := range []struct{ name, alters string }{
		{"phpMyAdmin", alterTable(table, id, "ADD UNIQUE KEY `api_token` (`api_token`)", city) +
			alterTable(table, "MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=4")},
		{"unique key of several columns", alterTable(table, id, "ADD UNIQUE KEY `site_token` (`site_id`,`api_token`)", city)},
		{"primary key of several columns", alterTable(table, "ADD PRIMARY KEY (`site_id`,`api_token`)", city)},
		{"unique constraint", alterTable(table, id, "ADD CONSTRAINT `one_token` UNIQUE (`api_token`)", city)},
		{"unique index after a plain key", alterTable(table, city, "ADD UNIQUE INDEX `api_token` (`api_token`)", id)},
		{"one statement per key", alterTable(table, "ADD UNIQUE KEY `api_token` (`api_token`)") + alterTable(table, id) + alterTable(table, city)},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, stopHeader+keylessTable(table, tokenDefs...)+
				insertColumns(table, tokenColumns, tokenRows(rows)...)+c.alters)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			checkDistinctFillers(t, "api_token", columnCells(t, r.stdout, table, tokenCol, rows), 10)
			checkEmptied(t, "city", columnCells(t, r.stdout, table, cityCol, rows))
			checkImports(t, importDefault, r.stdout)
		})
	}
}

// Q-016.AC-01: a key added after the rows counts for its own table only.
// Of two plugin tables with the same columns, whose keys follow the rows
// of all tables, the one with the UNIQUE key gets distinct fillers and the
// other one, with a plain KEY on the column, empty values; and a column
// with no rule in wp_users, a table with rules, gets distinct fillers
// under its UNIQUE key too. The output imports into MariaDB.
func TestMariaDBImportKeyAddedAfterTheRowsCountsForItsTableOnly(t *testing.T) {
	const rows = 3
	var users []string
	for i := 1; i <= rows; i++ {
		users = append(users, q003UserRow(i, fmt.Sprintf("'Scnry-user-token-%d'", i)))
	}
	in := stopHeader +
		keylessTable("wp_acme_keys", tokenDefs...) + insertColumns("wp_acme_keys", tokenColumns, tokenRows(rows)...) +
		keylessTable("wp_acme_old_keys", tokenDefs...) + insertColumns("wp_acme_old_keys", tokenColumns, tokenRows(rows)...) +
		keylessUsersTable(t, "`acme_token` varchar(64) NOT NULL") + insert("wp_users", users...) +
		alterTable("wp_acme_keys", "ADD PRIMARY KEY (`id`)", "ADD UNIQUE KEY `api_token` (`api_token`)") +
		alterTable("wp_acme_old_keys", "ADD PRIMARY KEY (`id`)", "ADD KEY `api_token` (`api_token`)") +
		alterTable("wp_users", "ADD PRIMARY KEY (`ID`)", "ADD UNIQUE KEY `acme_token` (`acme_token`)")

	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary, ruledCanary)
	checkDistinctFillers(t, "wp_acme_keys api_token", columnCells(t, r.stdout, "wp_acme_keys", tokenCol, rows), 10)
	checkEmptied(t, "wp_acme_old_keys api_token", columnCells(t, r.stdout, "wp_acme_old_keys", tokenCol, rows))
	checkDistinctFillers(t, "wp_users acme_token", columnCells(t, r.stdout, "wp_users", 10, rows), 64)
	checkImports(t, importDefault, r.stdout)
}

// Q-016.AC-01: 50 distinct two-digit phone numbers, whose replacements
// have only 100 values and so clash when each is drawn once, come out as
// 50 distinct numbers of the same shape when an ALTER TABLE after the rows
// adds the UNIQUE key on the column, and the output imports into MariaDB.
func TestMariaDBImportKeyAddedAfterTheRowsKeepsPhoneNumbersDistinct(t *testing.T) {
	const (
		table = "wp_acme_phones"
		rows  = 50
	)
	orig := func(i int) string { return fmt.Sprintf("%02d", 10+i) }
	var phones []string
	for i := range rows {
		phones = append(phones, fmt.Sprintf("(%d, '%s')", i+1, orig(i)))
	}
	r, _, _ := anonymizeDump(t, stopHeader+keylessTable(table, "`id` int(11) NOT NULL", "`billing_phone` varchar(20) NOT NULL")+
		insertColumns(table, []string{"id", "billing_phone"}, phones...)+
		alterTable(table, "ADD PRIMARY KEY (`id`)", "ADD UNIQUE KEY `billing_phone` (`billing_phone`)"))

	seen := map[string]int{}
	for i, c := range columnCells(t, r.stdout, table, 1, rows) {
		if why := samePhoneForm(c.val, orig(i)); why != "" {
			t.Errorf("row %d: billing_phone %q of %q is %s, want another number of its shape", i+1, c.val, orig(i), why)
		}
		if j, dup := seen[c.val]; dup {
			t.Errorf("rows %d and %d: billing_phone = %q in both, want distinct numbers in a UNIQUE column", j+1, i+1, c.val)
		}
		seen[c.val] = i
	}
	checkImports(t, importDefault, r.stdout)
}

// Q-016.AC-01: a column that holds a public IP address and, in a later
// row, the very address that the run gives it, which the sweep keeps as
// it is, comes out with distinct addresses when an ALTER TABLE after the
// rows adds the UNIQUE key on the column, for IPv4 and IPv6, and the
// output imports into MariaDB. A first run under the same seed, on the
// public addresses with no key, tells the addresses that the run gives.
func TestMariaDBImportKeyAddedAfterTheRowsKeepsIPAddressesDistinct(t *testing.T) {
	const table = "wp_acme_blocklist"
	public := []string{"93.184.216.34", "2a00:1450:4001:82a::200e"}
	anonymize := func(ips []string, alters string) result {
		var rows []string
		for i, ip := range ips {
			rows = append(rows, fmt.Sprintf("(%d, '%s')", i+1, ip))
		}
		in := stopHeader + keylessTable(table, "`id` int(11) NOT NULL", "`client_ip` varchar(45) NOT NULL") +
			insertColumns(table, []string{"id", "client_ip"}, rows...) + alters
		r := runDump(t, []string{"anonymize"}, []byte(in), testutil.SeededReader("ip key after the rows"))
		mustExit(t, r, 0)
		return r
	}

	ips := public
	for _, c := range columnCells(t, anonymize(public, "").stdout, table, 1, len(public)) {
		ips = append(ips, c.val)
	}
	r := anonymize(ips, alterTable(table, "ADD PRIMARY KEY (`id`)", "ADD UNIQUE KEY `client_ip` (`client_ip`)"))
	assertNoValue(t, "stdout", r.stdout, public)
	seen := map[string]int{}
	for i, c := range columnCells(t, r.stdout, table, 1, len(ips)) {
		if !inPrefixes(c.val, replacementPrefixes) {
			t.Errorf("row %d: client_ip = %q, want an address of 240.0.0.0/4 or 2001:db8::/32", i+1, c.val)
		}
		if j, dup := seen[c.val]; dup {
			t.Errorf("rows %d and %d: client_ip = %q in both, want distinct addresses in a UNIQUE column", j+1, i+1, c.val)
		}
		seen[c.val] = i
	}
	checkImports(t, importDefault, r.stdout)
}

// Q-016.AC-02: with --strict, each non-empty value of the columns
// external_ref (64 characters) and legacy_code (8 characters), which no
// rule names in wp_users, comes out as a filler of its own when an ALTER
// TABLE after the rows adds the key that holds the column: as phpMyAdmin
// writes it, with a PRIMARY KEY of two columns and the AUTO_INCREMENT
// statement after it, and as UNIQUE constraints. Rows 1 and 2 hold the
// same legacy_code and still get two fillers; an empty value and NULL stay
// as they are; shop_note, which only a plain KEY holds, is empty in each
// row; no original is in the output, stderr, or the report; and the output
// imports into MariaDB.
func TestStrictKeyAddedAfterTheRowsGetsAFillerPerValue(t *testing.T) {
	const (
		colRef    = 10
		colLegacy = 11
		colNote   = 12
		rows      = 5
		note      = "ADD KEY `shop_note` (`shop_note`)"
	)
	table := keylessUsersTable(t, "`external_ref` varchar(64) DEFAULT NULL",
		"`legacy_code` varchar(8) NOT NULL DEFAULT ''", "`shop_note` varchar(40) NOT NULL DEFAULT ''")
	users := insert("wp_users",
		q003UserRow(1, "'rcnry-ref-0001'", "'rcnryL01'", "'rcnry-note-1'"),
		q003UserRow(2, "'rcnry-ref-0002'", "'rcnryL01'", "'rcnry-note-2'"),
		q003UserRow(3, "'rcnry-ref-0003'", "'rcnryL03'", "'rcnry-note-3'"),
		q003UserRow(4, "''", "''", "'rcnry-note-4'"),
		q003UserRow(5, "NULL", "'rcnryL05'", "'rcnry-note-5'"))

	for _, c := range []struct{ name, alters string }{
		{"phpMyAdmin", alterTable("wp_users", "ADD PRIMARY KEY (`ID`,`legacy_code`)", "ADD UNIQUE KEY `external_ref` (`external_ref`)", note) +
			alterTable("wp_users", "MODIFY `ID` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=6")},
		{"unique constraints", alterTable("wp_users", "ADD PRIMARY KEY (`ID`)", note,
			"ADD CONSTRAINT `one_ref` UNIQUE (`external_ref`)", "ADD CONSTRAINT `one_code` UNIQUE KEY (`legacy_code`,`ID`)")},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, report := anonymizeDump(t, stopHeader+table+users+c.alters, "--strict")
			assertNoCanary(t, "stdout", r.stdout, ruledCanary)
			assertNoCanary(t, "stderr", r.stderr, ruledCanary)
			assertNoCanary(t, "the JSON report", report, ruledCanary)

			refs := columnCells(t, r.stdout, "wp_users", colRef, rows)
			codes := columnCells(t, r.stdout, "wp_users", colLegacy, rows)
			checkDistinctFillers(t, "external_ref of rows 1 to 3", refs[:3], 64)
			checkDistinctFillers(t, "legacy_code of rows 1, 2, 3, and 5", []cell{codes[0], codes[1], codes[2], codes[4]}, 8)
			if refs[3].raw != "''" || codes[3].raw != "''" || refs[4].typ != dump.TokNull {
				t.Errorf("row 4 external_ref, legacy_code = %s, %s, row 5 external_ref = %s; want '', '', and NULL as they were",
					refs[3].raw, codes[3].raw, refs[4].raw)
			}
			checkEmptied(t, "shop_note", columnCells(t, r.stdout, "wp_users", colNote, rows))
			checkImports(t, importStrict, r.stdout)
		})
	}
}

// Q-016.AC-02: with --strict, each column of q003StopCases, whose type,
// length, or key on a prefix leaves no room for a distinct filler, stops
// the run as checkKeyStop says when an ALTER TABLE after the rows adds the
// key, as a key in the CREATE TABLE does.
func TestStrictKeyAddedAfterTheRowsWithNoRoomForAFillerStopsTheRun(t *testing.T) {
	for _, c := range q003StopCases() {
		t.Run(c.name, func(t *testing.T) {
			keys := []string{"ADD " + c.key}
			if !strings.HasPrefix(c.key, "PRIMARY KEY") {
				keys = []string{"ADD PRIMARY KEY (`ID`)", "ADD " + c.key}
			}
			var rows []string
			for i, v := range c.values {
				rows = append(rows, q003UserRow(i+1, v))
			}
			checkKeyStop(t, c, stopHeader+keylessUsersTable(t, "`"+c.col+"` "+c.def)+insert("wp_users", rows...)+
				alterTable("wp_users", keys...))
		})
	}
}
