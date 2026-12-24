package dump_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// M-004 D-29 (AC-08: the output imports): a CREATE TABLE names the
// columns of its PRIMARY KEY and UNIQUE keys, on a column or as an item,
// with a name, a prefix length, or after CONSTRAINT, and each column of
// a key of several; a plain KEY, a FOREIGN KEY, and a CHECK name none.
func TestReaderNamesTheColumnsOfTheUniqueKeysOfACreateTable(t *testing.T) {
	input := "CREATE TABLE `wp_acme` (\n" +
		"  `id` int NOT NULL AUTO_INCREMENT PRIMARY KEY,\n" +
		"  `code` varchar(20) UNIQUE,\n" +
		"  `slug` varchar(20) NOT NULL UNIQUE KEY,\n" +
		"  `a` varchar(255), `b` int, `c` varchar(20), `d` int, `e` int, `f` int, `g` int,\n" +
		"  PRIMARY KEY (`a`(191)),\n" +
		"  UNIQUE KEY `b_c` (`b`, `c` DESC),\n" +
		"  CONSTRAINT `u_d` UNIQUE (d),\n" +
		"  KEY `e` (`e`),\n" +
		"  CONSTRAINT `fk` FOREIGN KEY (`f`) REFERENCES `wp_other` (`g`),\n" +
		"  CONSTRAINT `chk` CHECK (`g` > 0)\n" +
		") ENGINE=InnoDB;\n"
	res := mustRead(t, []byte(input))
	end := res.tokens[len(res.tokens)-2]
	if end.Type != dump.TokDelimiter || end.Stmt.Class != dump.ClassCreateTable {
		t.Fatalf("last statement = %+v, want the CREATE TABLE", end.Stmt)
	}
	got := slices.Compact(slices.Sorted(slices.Values(end.Stmt.Unique)))
	if want := []string{"a", "b", "c", "code", "d", "id", "slug"}; !slices.Equal(got, want) {
		t.Errorf("Unique = %q, want %q", got, want)
	}
}

// Q-003 D-03 (F-06): of those columns, a CREATE TABLE names the ones
// that a key holds by a prefix of their values only, on a key of one
// column or of several, but not one with a type length, an order, or an
// expression; and the length of each prefix (Q-016.AC-03).
func TestReaderNamesTheColumnsOfAKeyOnAPrefix(t *testing.T) {
	input := "CREATE TABLE `wp_acme` (\n" +
		"  `id` int NOT NULL AUTO_INCREMENT,\n" +
		"  `a` varchar(255), `b` varchar(64), `c` varchar(20), `d` varchar(20), `e` varchar(20),\n" +
		"  PRIMARY KEY (`id`, `a`(191)),\n" +
		"  UNIQUE KEY `b_c` (`c` DESC, b(2)),\n" +
		"  UNIQUE KEY `d` (`d`),\n" +
		"  UNIQUE KEY `e` ((lower(`e`)))\n" +
		") ENGINE=InnoDB;\n"
	res := mustRead(t, []byte(input))
	end := res.tokens[len(res.tokens)-2]
	if end.Type != dump.TokDelimiter || end.Stmt.Class != dump.ClassCreateTable {
		t.Fatalf("last statement = %+v, want the CREATE TABLE", end.Stmt)
	}
	want := []dump.KeyPrefix{{Column: "a", Length: 191}, {Column: "b", Length: 2}}
	if got := end.Stmt.Prefix; !slices.Equal(got, want) {
		t.Errorf("Prefix = %+v, want %+v", got, want)
	}
}
