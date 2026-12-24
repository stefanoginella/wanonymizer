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
