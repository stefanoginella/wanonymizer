package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// checkFillerPrefixes checks that each cell is a string filler of
// lowercase letters and digits (docs/sweep.md) and that no two cells share
// their first n characters. It names the first cell that fails each check,
// and how many do.
func checkFillerPrefixes(t *testing.T, what string, cells []cell, n int) {
	t.Helper()
	seen := map[string]int{}
	var noFiller, shared []string
	for i, c := range cells {
		if c.typ != dump.TokString || len(c.val) < n || !reFiller.MatchString(c.val) {
			noFiller = append(noFiller, fmt.Sprintf("row %d = %s", i+1, c.raw))
			continue
		}
		if j, dup := seen[c.val[:n]]; dup {
			shared = append(shared, fmt.Sprintf("rows %d and %d = %q and %q", j+1, i+1, cells[j].val, c.val))
		}
		seen[c.val[:n]] = i
	}
	if len(noFiller) > 0 {
		t.Errorf("%s: %d of %d values are no filler of at least %d lowercase letters and digits; the first: %s",
			what, len(noFiller), len(cells), n, noFiller[0])
	}
	if len(shared) > 0 {
		t.Errorf("%s: %d of %d fillers share their first %d characters, all that the key holds, with an earlier one; the first: %s",
			what, len(shared), len(cells), n, shared[0])
	}
}

// tokenDefsOf are tokenDefs with api_token of the type typ.
func tokenDefsOf(typ string) []string {
	return []string{tokenDefs[0], tokenDefs[1], "`api_token` " + typ + " NOT NULL", tokenDefs[3]}
}

// Q-016.AC-03: without --strict, the 300 fillers of a swept column differ
// within the first 2 characters, which have room for 1,024, when a key
// holds only these: a UNIQUE key and a PRIMARY KEY of two columns, each in
// the CREATE TABLE and added after the rows; and a key on 2 characters
// added after the rows to a column whose CREATE TABLE has a key on 8. The
// output imports into MariaDB.
func TestMariaDBImportPrefixKeyFillersDifferWithinThePrefix(t *testing.T) {
	const (
		table   = "wp_acme_keys"
		rows    = 300
		prefix  = 2
		id      = "PRIMARY KEY (`id`)"
		unique  = "UNIQUE KEY `api_token` (`api_token`(2))"
		primary = "PRIMARY KEY (`site_id`,`api_token`(2))"
		longer  = "UNIQUE KEY `long_token` (`api_token`(8))"
	)
	for _, c := range []struct {
		name, typ   string
		keys, added []string // in the CREATE TABLE, and after the rows
	}{
		{"unique key in the CREATE TABLE", "varchar(64)", []string{id, unique}, nil},
		{"unique key after the rows", "text", nil, []string{id, unique}},
		{"primary key in the CREATE TABLE", "text", []string{primary}, nil},
		{"primary key after the rows", "varchar(64)", nil, []string{primary}},
		{"shorter prefix after the rows", "varchar(64)", []string{id, longer}, []string{unique}},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := stopHeader + keylessTable(table, append(tokenDefsOf(c.typ), c.keys...)...) +
				insertColumns(table, tokenColumns, tokenRows(rows)...)
			if len(c.added) > 0 {
				in += alterTable(table, "ADD "+strings.Join(c.added, ",\n  ADD "))
			}
			r, _, _ := anonymizeDump(t, in)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			checkFillerPrefixes(t, "api_token", columnCells(t, r.stdout, table, tokenCol, rows), prefix)
			checkImports(t, importDefault, r.stdout)
		})
	}
}

// Q-016.AC-03: the room of a prefix is each column's own. Two tables have
// 20 values each in a column whose UNIQUE key holds its first character,
// one key in the CREATE TABLE and one added after the rows: a character
// has room for 32 fillers, so for the 20 of each column, though not for
// the 40 of both. The fillers of each column differ in their first
// character, and the output imports into MariaDB.
func TestMariaDBImportPrefixKeysOfTwoColumnsEachHaveTheirOwnRoom(t *testing.T) {
	const (
		rows   = 20
		id     = "PRIMARY KEY (`id`)"
		unique = "UNIQUE KEY `api_token` (`api_token`(1))"
	)
	in := stopHeader +
		keylessTable("wp_acme_keys", append(tokenDefsOf("varchar(64)"), id, unique)...) +
		insertColumns("wp_acme_keys", tokenColumns, tokenRows(rows)...) +
		keylessTable("wp_acme_new_keys", tokenDefsOf("varchar(64)")...) +
		insertColumns("wp_acme_new_keys", tokenColumns, tokenRows(rows)...) +
		alterTable("wp_acme_new_keys", "ADD "+id, "ADD "+unique)

	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	for _, table := range []string{"wp_acme_keys", "wp_acme_new_keys"} {
		checkFillerPrefixes(t, table+" api_token", columnCells(t, r.stdout, table, tokenCol, rows), 1)
	}
	checkImports(t, importDefault, r.stdout)
}

// prefixKeyCase is a column api_token of the type typ and the keys that
// hold its first characters: those of the CREATE TABLE, and those that an
// ALTER TABLE adds after the rows.
type prefixKeyCase struct {
	name, typ   string
	keys, added []string
}

// prefixKeyCases are a UNIQUE key and a PRIMARY KEY of two columns on the
// first n characters, each in the CREATE TABLE and after the rows, and a
// UNIQUE key on n characters after the rows where the CREATE TABLE has one
// on 8.
func prefixKeyCases(n int) []prefixKeyCase {
	const (
		id     = "PRIMARY KEY (`id`)"
		longer = "UNIQUE KEY `long_token` (`api_token`(8))"
	)
	unique := fmt.Sprintf("UNIQUE KEY `api_token` (`api_token`(%d))", n)
	primary := fmt.Sprintf("PRIMARY KEY (`site_id`,`api_token`(%d))", n)
	return []prefixKeyCase{
		{"unique key in the CREATE TABLE", "varchar(64)", []string{id, unique}, nil},
		{"unique key after the rows", "text", nil, []string{id, unique}},
		{"primary key in the CREATE TABLE", "text", []string{primary}, nil},
		{"primary key after the rows", "varchar(64)", nil, []string{primary}},
		{"shorter prefix after the rows", "varchar(64)", []string{id, longer}, []string{unique}},
	}
}

// checkPrefixKeyCase runs a default run on a table of c with rows rows and
// checks that the fillers of api_token differ within their first n
// characters and that the output imports into MariaDB.
func checkPrefixKeyCase(t *testing.T, c prefixKeyCase, rows, n int) {
	t.Helper()
	const table = "wp_acme_keys"
	in := stopHeader + keylessTable(table, append(tokenDefsOf(c.typ), c.keys...)...) +
		insertColumns(table, tokenColumns, tokenRows(rows)...)
	if len(c.added) > 0 {
		in += alterTable(table, "ADD "+strings.Join(c.added, ",\n  ADD "))
	}
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	checkFillerPrefixes(t, "api_token", columnCells(t, r.stdout, table, tokenCol, rows), n)
	checkImports(t, importDefault, r.stdout)
}

// Q-016.AC-03 (Q-016 F-12): the 1,200 fillers of a swept column differ
// within the first 3 characters, which have room for 32,768, when a key
// holds only these, and the output imports into MariaDB.
func TestMariaDBImportPrefixKeyOnThreeCharactersKeepsFillersDistinct(t *testing.T) {
	for _, c := range prefixKeyCases(3) {
		t.Run(c.name, func(t *testing.T) { checkPrefixKeyCase(t, c, 1200, 3) })
	}
}

// Q-016.AC-03 (Q-016 F-11): when two keys hold a prefix of one swept
// column, its 300 fillers differ within the shorter, of 2 characters, also
// when the longer, of 8, comes last: in the CREATE TABLE, after the rows,
// or in one ALTER TABLE. The output imports into MariaDB.
func TestMariaDBImportPrefixKeyFillersDifferWithinTheShorterOfTwoPrefixes(t *testing.T) {
	const (
		id      = "PRIMARY KEY (`id`)"
		shorter = "UNIQUE KEY `short_token` (`api_token`(2))"
		longer  = "UNIQUE KEY `long_token` (`api_token`(8))"
	)
	for _, c := range []prefixKeyCase{
		{"both in the CREATE TABLE", "varchar(64)", []string{id, shorter, longer}, nil},
		{"longer after the rows", "varchar(64)", []string{id, shorter}, []string{longer}},
		{"both after the rows", "varchar(64)", []string{id}, []string{shorter, longer}},
	} {
		t.Run(c.name, func(t *testing.T) { checkPrefixKeyCase(t, c, 300, 2) })
	}
}

// Q-016.AC-03 (Q-016 F-10): the 20 fillers of a column with no rule in
// wp_users, a table with rules, differ in the one character that its
// UNIQUE key holds, and the output imports into MariaDB.
func TestMariaDBImportPrefixKeyOnASweptColumnOfATableWithRules(t *testing.T) {
	const rows = 20
	var users []string
	for i := range rows {
		users = append(users, q003UserRow(i+1, fmt.Sprintf("'%c-scnry-token'", 'a'+i)))
	}
	in := stopHeader + keylessUsersTable(t, "`acme_token` varchar(64) NOT NULL") + insert("wp_users", users...) +
		alterTable("wp_users", "ADD PRIMARY KEY (`ID`)", "ADD UNIQUE KEY `acme_token` (`acme_token`(1))")

	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary, ruledCanary)
	checkFillerPrefixes(t, "wp_users acme_token", columnCells(t, r.stdout, "wp_users", 10, rows), 1)
	checkImports(t, importDefault, r.stdout)
}

// Q-016.AC-03 (Q-016 F-10): with --prefix wp_2_, the 20 values of
// wp_options, an options table of another prefix, whose keys have no rule
// and a name with a secret hint come out as fillers that differ in the one
// character that a UNIQUE key on option_value holds, and the output
// imports into MariaDB.
func TestMariaDBImportPrefixKeyOnTheOptionsOfAnotherPrefix(t *testing.T) {
	const rows = 20
	options := otherPrefixTable{name: "wp_options"}
	for i := range rows {
		options.keys = append(options.keys, otherPrefixKey{
			key:   fmt.Sprintf("acme_api_key_%d", i+1),
			value: sqlStr(fmt.Sprintf("%c-%s", 'a'+i, otherPrefixCanary)),
		})
	}
	in := otherPrefixDump([]otherPrefixTable{options}) +
		alterTable(options.name, "ADD UNIQUE KEY `option_value` (`option_value`(1))")

	r, _, _ := anonymizeDump(t, in, "--prefix", "wp_2_")
	assertNoCanary(t, "stdout", r.stdout, otherPrefixCanary)
	checkFillerPrefixes(t, "wp_options option_value", columnCells(t, r.stdout, options.name, 2, rows), 1)
	checkImports(t, importDefault, r.stdout)
}
