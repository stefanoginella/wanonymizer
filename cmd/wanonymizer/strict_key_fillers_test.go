package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The key lines of stopUsersTable, which q003UsersDDL replaces.
const q003UsersPrimaryKey = "  PRIMARY KEY (`ID`)\n"

// q003UsersDDL is the CREATE TABLE of wp_users (stopUsersTable) with the
// column definitions cols added after display_name, and the key lines
// keys in place of its PRIMARY KEY (`ID`).
func q003UsersDDL(t *testing.T, cols []string, keys ...string) string {
	t.Helper()
	if !strings.Contains(stopUsersTable, q003UsersPrimaryKey) {
		t.Fatalf("stopUsersTable has no line %q to replace", q003UsersPrimaryKey)
	}
	var b strings.Builder
	for _, c := range cols {
		b.WriteString("  " + c + ",\n")
	}
	b.WriteString("  " + strings.Join(keys, ",\n  ") + "\n")
	return strings.Replace(stopUsersTable, q003UsersPrimaryKey, b.String(), 1)
}

// q003UserRow is row n of a q003UsersDDL table: a canary in every ruled
// column, then the SQL literals extra of the added columns.
func q003UserRow(n int, extra ...string) string {
	return fmt.Sprintf("(%d,'rcnry_q3k_login%d','$P$Brcnry.q3k.pass%d','rcnry-q3k-nice%d','rcnry.q3k.%d@mail.test',"+
		"'https://rcnry-q3k-%d.test','2019-03-04 05:06:07','1700000000:rcnry-q3k-key%d',0,'Rcnry Qthreek %d',%s)",
		n, n, n, n, n, n, n, n, strings.Join(extra, ","))
}

// Q-003.AC-01 (D-03, F-04): with --strict, a filler of a key column with
// no rule is drawn per value, not per original. Rows 1 and 2 hold the
// same original in legacy_code (in the PRIMARY KEY with ID, 8
// characters), and row 3 holds it in external_ref (a UNIQUE key of its
// own, 64 characters): the three values come out as three fillers of 16
// lowercase letters and digits cut to their column (docs/sweep.md),
// none equal to another or a prefix of another, so no two rows
// are linked by their filler; no original reaches the output, stderr,
// or the report; and the output imports into MariaDB.
func TestStrictKeyFillerIsDrawnPerValueSoEqualOriginalsShareNoFiller(t *testing.T) {
	const (
		colRef    = 10
		colLegacy = 11
		original  = "rcnryD01"
	)
	table := q003UsersDDL(t, []string{
		"`external_ref` varchar(64) DEFAULT NULL",
		"`legacy_code` varchar(8) NOT NULL DEFAULT ''",
	}, "PRIMARY KEY (`ID`,`legacy_code`)", "UNIQUE KEY `external_ref` (`external_ref`)")
	lit := "'" + original + "'"
	in := stopHeader + table + insert("wp_users",
		q003UserRow(1, "NULL", lit),
		q003UserRow(2, "NULL", lit),
		q003UserRow(3, lit, "''"),
	)

	r, _, report := anonymizeDump(t, in, "--strict")
	for _, out := range []struct {
		what string
		b    []byte
	}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the JSON report", report}} {
		assertNoCanary(t, out.what, out.b, ruledCanary)
	}

	got := rowCells(t, r.stdout, "wp_users")
	if len(got) != 3 {
		t.Fatalf("wp_users: %d rows, want 3", len(got))
	}
	fillers := []struct {
		what  string
		c     cell
		limit int
	}{
		{"row 1 legacy_code", got[0][colLegacy], 8},
		{"row 2 legacy_code", got[1][colLegacy], 8},
		{"row 3 external_ref", got[2][colRef], 64},
	}
	for _, f := range fillers {
		if f.c.typ != dump.TokString {
			t.Errorf("%s = %s, want a string filler", f.what, f.c.raw)
			continue
		}
		if want := min(fillerLength, f.limit); utf8.RuneCountInString(f.c.val) != want || !reFiller.MatchString(f.c.val) {
			t.Errorf("%s = %q, want a filler of %d lowercase letters and digits", f.what, f.c.val, want)
		}
		if strings.Contains(strings.ToLower(f.c.val), strings.ToLower(original)) {
			t.Errorf("%s = %q holds the original %q", f.what, f.c.val, original)
		}
	}
	for i, a := range fillers {
		for _, b := range fillers[i+1:] {
			if strings.HasPrefix(a.c.val, b.c.val) || strings.HasPrefix(b.c.val, a.c.val) {
				t.Errorf("%s = %q and %s = %q: one is a prefix of the other, want fillers drawn per value that no other value shares",
					a.what, a.c.val, b.what, b.c.val)
			}
		}
	}

	t.Run("the output imports into MariaDB", func(t *testing.T) {
		container := importContainer(t)
		if msg := importIntoMariaDB(t, container, importStrict, r.stdout); msg != "" {
			t.Errorf("the --strict output: the import into MariaDB failed: %s", msg)
		}
	})
}

// q003StopCase is a column with no rule in wp_users whose type or key
// leaves no room for a distinct filler that imports (Q-003.AC-01).
type q003StopCase struct {
	name    string
	col     string
	def     string   // the column's type and options
	key     string   // the key line that holds the column
	values  []string // one SQL literal per row, distinct and not empty
	secrets []string // the original values, as an error could print them
}

// q003StopCases are the stops of Q-003.AC-01 (D-03; F-01, F-02, F-05,
// F-06): a bit, date, time, year, enum, set, and number type (the
// number's values quoted), a key on a column prefix, and a column too
// short for its values.
func q003StopCases() []q003StopCase {
	unique := func(col string) string { return "UNIQUE KEY `" + col + "` (`" + col + "`)" }
	var codeLits []string
	for _, r := range "abcdefghijklmnopqrstuvwxyz0123456789-_.+" {
		codeLits = append(codeLits, "'"+string(r)+"'")
	}
	return []q003StopCase{
		{name: "bit(8)", col: "acme_flag", def: "bit(8) DEFAULT NULL", key: unique("acme_flag"),
			values: []string{"b'1'", "b'10'", "b'11'"}, secrets: []string{"b'1'", "b'10'", "b'11'"}},
		{name: "date", col: "acme_day", def: "date NOT NULL", key: "PRIMARY KEY (`ID`,`acme_day`)",
			values:  []string{"'1987-06-05'", "'1987-06-06'", "'1987-06-07'"},
			secrets: []string{"1987-06-05", "1987-06-06", "1987-06-07"}},
		{name: "datetime", col: "acme_at", def: "datetime DEFAULT NULL", key: unique("acme_at"),
			values:  []string{"'1987-06-05 04:03:02'", "'1987-06-06 04:03:02'", "'1987-06-07 04:03:02'"},
			secrets: []string{"1987-06-05", "1987-06-06", "1987-06-07"}},
		{name: "time", col: "acme_clock", def: "time DEFAULT NULL", key: unique("acme_clock"),
			values:  []string{"'04:13:52'", "'05:13:52'", "'06:13:52'"},
			secrets: []string{"04:13:52", "05:13:52", "06:13:52"}},
		{name: "year", col: "acme_year", def: "year DEFAULT NULL", key: unique("acme_year"),
			values:  []string{"'2151'", "'2152'", "'2153'"},
			secrets: []string{"2151", "2152", "2153"}},
		{name: "enum", col: "acme_shade", def: "enum('kq-ecru','kq-teal','kq-plum') NOT NULL",
			key:     "PRIMARY KEY (`ID`,`acme_shade`)",
			values:  []string{"'kq-ecru'", "'kq-teal'", "'kq-plum'"},
			secrets: []string{"kq-ecru", "kq-teal", "kq-plum"}},
		{name: "set", col: "acme_tags", def: "set('kq-ecru','kq-teal','kq-plum') DEFAULT NULL", key: unique("acme_tags"),
			values:  []string{"'kq-ecru'", "'kq-teal,kq-plum'", "'kq-plum'"},
			secrets: []string{"kq-ecru", "kq-teal", "kq-plum"}},
		{name: "int quoted", col: "acme_num", def: "int DEFAULT NULL", key: unique("acme_num"),
			values:  []string{"'73519'", "'73520'", "'73521'"},
			secrets: []string{"73519", "73520", "73521"}},
		{name: "decimal quoted", col: "acme_amount", def: "decimal(10,2) DEFAULT NULL", key: unique("acme_amount"),
			values:  []string{"'7351.25'", "'7352.25'", "'7353.25'"},
			secrets: []string{"7351.25", "7352.25", "7353.25"}},
		{name: "key on a column prefix", col: "acme_ref", def: "varchar(64) DEFAULT NULL",
			key:     "UNIQUE KEY `acme_ref` (`acme_ref`(2))",
			values:  []string{"'a1-rcnry-ref'", "'b2-rcnry-ref'", "'c3-rcnry-ref'"},
			secrets: []string{"a1-rcnry-ref", "b2-rcnry-ref", "c3-rcnry-ref"}},
		// 40 distinct one-character values: more than a filler of one
		// lowercase letter or digit can hold, and each of those is an
		// original. One character is no secret that stderr could be
		// searched for; the ruled canaries still are.
		{name: "char(1) with 40 values", col: "acme_code", def: "char(1) DEFAULT NULL", key: unique("acme_code"),
			values: codeLits},
	}
}

// q003StopDump is a --strict input: wp_users with the case's column,
// held by the case's key when keyed (else by no key), one row per value.
func q003StopDump(t *testing.T, c q003StopCase, keyed bool) string {
	t.Helper()
	keys := []string{"PRIMARY KEY (`ID`)"}
	switch {
	case keyed && strings.HasPrefix(c.key, "PRIMARY KEY"):
		keys = []string{c.key}
	case keyed:
		keys = append(keys, c.key)
	}
	table := q003UsersDDL(t, []string{"`" + c.col + "` " + c.def}, keys...)
	var rows []string
	for i, v := range c.values {
		rows = append(rows, q003UserRow(i+1, v))
	}
	return stopHeader + table + insert("wp_users", rows...)
}

// checkKeyStop runs --strict on the dump in, whose key on the column of c
// leaves no room for a distinct filler, and checks that the run stops:
// exit code 1, the failure line at the end of stdout, no original value
// and no ruled canary on stderr, no report file, and a statement error
// that names wp_users and the column.
func checkKeyStop(t *testing.T, c q003StopCase, in string) {
	t.Helper()
	file := writeFile(t, t.TempDir(), "dump.sql", []byte(in))
	reportDir := t.TempDir()
	r := runCLI(t, []string{"anonymize", "--strict", "--report", filepath.Join(reportDir, "report.json"), file},
		nil, testutil.SeededReader(c.name))
	checkFailedRun(t, r, ";")
	assertNoValue(t, "stderr", r.stderr, c.secrets)
	assertEmptyDir(t, reportDir)

	errLine := regexp.MustCompile(`^wanonymizer: ` + regexp.QuoteMeta(file) + `:\d+: `)
	named := false
	for _, l := range strings.Split(string(r.stderr), "\n") {
		if errLine.MatchString(l) && strings.Contains(l, "wp_users") && strings.Contains(l, c.col) {
			named = true
		}
	}
	if !named {
		t.Errorf("stderr has no error line %q<line>: … that names wp_users and %s; stderr:\n%s",
			"wanonymizer: "+file+":", c.col, r.stderr)
	}
}

// Q-003.AC-01 (D-03; F-01, F-02, F-05, F-06): with --strict, a column
// with no rule in a PRIMARY KEY or UNIQUE key of the ruled wp_users,
// whose type or key leaves no room for a distinct filler that imports (a
// bit, date, datetime, time, year, enum, or set type, a number type whose
// values the dump quotes, a key on a column prefix, or a char(1) column
// with more distinct values than a one-character filler can hold), and
// whose rows hold distinct non-empty values, stops the run: exit code 1,
// a statement error (wanonymizer: <input>:<line>: …, architecture.md)
// that names the table and the column, no original value and no ruled
// canary on stderr, the failure line at the end of stdout, and no report
// file. The same column held by no key does not stop the run: the stop
// is tied to the key.
func TestStrictKeyColumnWithNoRoomForADistinctFillerStopsTheRun(t *testing.T) {
	for _, c := range q003StopCases() {
		t.Run(c.name+" in a key stops the run", func(t *testing.T) {
			checkKeyStop(t, c, q003StopDump(t, c, true))
		})
		t.Run(c.name+" in no key does not stop the run", func(t *testing.T) {
			r, _, report := anonymizeDump(t, q003StopDump(t, c, false), "--strict")
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the JSON report", report}} {
				assertNoCanary(t, out.what, out.b, ruledCanary)
			}
		})
	}
}

// Q-003.AC-01 (F-07): with --strict, two distinct non-empty hex values,
// one written 0x… and one X'…', of a varbinary column with no rule in a
// UNIQUE key of wp_users come out as two distinct non-empty fillers that
// hold neither original, and the output imports into MariaDB.
func TestStrictKeyFillersOfHexValuesInAUniqueVarbinaryColumnAreDistinct(t *testing.T) {
	const colBlob = 10
	originals := []string{"rcnry-hex-0001", "rcnry-hex-0002"}
	hexOf := func(s string) string { return fmt.Sprintf("%x", s) }
	table := q003UsersDDL(t, []string{"`acme_blob` varbinary(64) DEFAULT NULL"},
		"PRIMARY KEY (`ID`)", "UNIQUE KEY `acme_blob` (`acme_blob`)")
	in := stopHeader + table + insert("wp_users",
		q003UserRow(1, "0x"+hexOf(originals[0])),
		q003UserRow(2, "X'"+hexOf(originals[1])+"'"),
	)

	r, _, report := anonymizeDump(t, in, "--strict")
	for _, out := range []struct {
		what string
		b    []byte
	}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the JSON report", report}} {
		assertNoCanary(t, out.what, out.b, ruledCanary)
		for _, o := range originals {
			if strings.Contains(strings.ToLower(string(out.b)), hexOf(o)) {
				t.Errorf("%s holds the hex digits of the original %q", out.what, o)
			}
		}
	}

	got := rowCells(t, r.stdout, "wp_users")
	if len(got) != 2 {
		t.Fatalf("wp_users: %d rows, want 2", len(got))
	}
	var values [2]string
	for i, row := range got {
		c := row[colBlob]
		tok := dump.Token{Type: c.typ, Raw: []byte(c.raw)}
		switch {
		case c.typ != dump.TokString && c.typ != dump.TokHex:
			t.Errorf("row %d: acme_blob = %s, want a filler as a string or hex literal", i+1, c.raw)
		case tok.Empty():
			t.Errorf("row %d: acme_blob = %s, want a non-empty filler", i+1, c.raw)
		}
		values[i] = string(tok.Decode())
		for _, o := range originals {
			if strings.Contains(strings.ToLower(values[i]), strings.ToLower(o)) {
				t.Errorf("row %d: acme_blob = %s holds the original %q", i+1, c.raw, o)
			}
		}
	}
	if values[0] == values[1] {
		t.Errorf("rows 1 and 2: acme_blob = %q in both, want distinct fillers in a UNIQUE column", values[0])
	}

	t.Run("the output imports into MariaDB", func(t *testing.T) {
		container := importContainer(t)
		if msg := importIntoMariaDB(t, container, importStrict, r.stdout); msg != "" {
			t.Errorf("the --strict output: the import into MariaDB failed: %s", msg)
		}
	})
}
