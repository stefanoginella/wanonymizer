package main

import (
	"fmt"
	"testing"
)

// The characters of the short tokens below: 36, and 26 in each case, so
// that the tokens of two tables differ.
const (
	tokenDigits  = "0123456789abcdefghijklmnopqrstuvwxyz"
	tokenLetters = "abcdefghijklmnopqrstuvwxyz"
	tokenCapital = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

// fullColumns is the number of columns whose room of 32 fillers a test
// fills: a search that draws a filler at random 64 times misses the last
// free one in about 1 column of 7, so one column proves little.
const fullColumns = 30

// shortTokens are n different tokens: length characters of chars, 1 or 2,
// and then the suffix.
func shortTokens(chars string, length, n int, suffix string) []string {
	var tokens []string
	for i := range n {
		tokens = append(tokens, string([]byte{chars[i%len(chars)], chars[i/len(chars)]})[:length]+suffix)
	}
	return tokens
}

// tokenTable is a table of tokenColumns with a row for each of the tokens
// in api_token, a column of the type typ. The key that holds it is in the
// CREATE TABLE or, with after, in an ALTER TABLE after the rows.
func tokenTable(table, typ, key string, tokens []string, after bool) string {
	var rows []string
	for i, token := range tokens {
		rows = append(rows, fmt.Sprintf("(%d, 1, '%s', 'Scnryville %d')", i+1, token, i+1))
	}
	defs := tokenDefsOf(typ)
	if after {
		return keylessTable(table, defs...) + insertColumns(table, tokenColumns, rows...) + alterTable(table, "ADD "+key)
	}
	return keylessTable(table, append(defs, key)...) + insertColumns(table, tokenColumns, rows...)
}

const (
	wholeColumnKey  = "UNIQUE KEY `api_token` (`api_token`)"
	oneCharacterKey = "UNIQUE KEY `api_token` (`api_token`(1))"
)

// Q-016.AC-01 (Q-016 F-04): the fillers of one column take no room from
// another. Two tables each have 20 different values in a char(1) column,
// which has room for 32 fillers, under a UNIQUE key: the fillers of each
// table are distinct, and the output imports into MariaDB.
func TestMariaDBImportKeysOfTwoShortColumnsEachHaveTheirOwnRoom(t *testing.T) {
	const rows = 20
	for _, c := range []struct {
		name  string
		after bool
	}{
		{"keys after the rows", true},
		{"keys in the CREATE TABLE", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := stopHeader +
				tokenTable("wp_acme_a", "char(1)", wholeColumnKey, shortTokens(tokenLetters, 1, rows, ""), c.after) +
				tokenTable("wp_acme_b", "char(1)", wholeColumnKey, shortTokens(tokenCapital, 1, rows, ""), c.after)
			r, _, _ := anonymizeDump(t, in)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			for _, table := range []string{"wp_acme_a", "wp_acme_b"} {
				checkDistinctFillers(t, table+" api_token", columnCells(t, r.stdout, table, tokenCol, rows), 1)
			}
			checkImports(t, importDefault, r.stdout)
		})
	}
}

// Q-016.AC-01 (Q-016 D-01): a column whose UNIQUE key an ALTER TABLE adds
// after the rows keeps its values distinct up to the last filler that its
// length has room for, 32 for each character: 32 values in the char(1)
// column of each of fullColumns tables, and 1,024 in a char(2) column. The
// output imports into MariaDB.
func TestMariaDBImportKeyAddedAfterTheRowsFillsTheRoomOfAShortColumn(t *testing.T) {
	for _, c := range []struct{ length, rows, tables int }{{1, 32, fullColumns}, {2, 1024, 1}} {
		t.Run(fmt.Sprintf("char(%d) with %d values", c.length, c.rows), func(t *testing.T) {
			name := func(i int) string { return fmt.Sprintf("wp_acme_keys_%d", i) }
			in := stopHeader
			for i := range c.tables {
				// Each table starts at another character, so that the tables
				// differ in their values and in the order of these.
				tokens := shortTokens(tokenDigits[i:]+tokenDigits[:i], c.length, c.rows, "")
				in += tokenTable(name(i), fmt.Sprintf("char(%d)", c.length), wholeColumnKey, tokens, true)
			}
			r, _, _ := anonymizeDump(t, in)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			for i := range c.tables {
				checkDistinctFillers(t, name(i)+" api_token", columnCells(t, r.stdout, name(i), tokenCol, c.rows), c.length)
			}
			checkImports(t, importDefault, r.stdout)
		})
	}
}

// Q-016.AC-03 (Q-016 F-02): the fillers of a swept column fill the room of
// a key prefix, 32 for each character: 1,000 and 1,024 values under a key
// on 2 characters share none of the characters that the key holds, for
// each of prefixKeyCases. The output imports into MariaDB.
func TestMariaDBImportPrefixKeyFillersFillTheRoomOfThePrefix(t *testing.T) {
	const prefix = 2
	for _, rows := range []int{1000, 1024} {
		for _, c := range prefixKeyCases(prefix) {
			t.Run(fmt.Sprintf("%d values, %s", rows, c.name), func(t *testing.T) {
				checkPrefixKeyCase(t, c, rows, prefix)
			})
		}
	}
}

// Q-016.AC-03 (Q-016 F-02): 32 fillers fill the room of a key on 1
// character: in each of fullColumns tables, half of them with the key in
// the CREATE TABLE and half with it after the rows, the 32 fillers differ
// in their first character. The output imports into MariaDB.
func TestMariaDBImportPrefixKeyFillersFillTheRoomOfOneCharacter(t *testing.T) {
	const rows = 32
	name := func(i int) string { return fmt.Sprintf("wp_acme_keys_%d", i) }
	in := stopHeader
	for i := range fullColumns {
		tokens := shortTokens(tokenDigits, 1, rows, fmt.Sprintf("-scnry-%d", i))
		in += tokenTable(name(i), "varchar(64)", oneCharacterKey, tokens, i%2 == 1)
	}
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	for i := range fullColumns {
		checkFillerPrefixes(t, name(i)+" api_token", columnCells(t, r.stdout, name(i), tokenCol, rows), 1)
	}
	checkImports(t, importDefault, r.stdout)
}
