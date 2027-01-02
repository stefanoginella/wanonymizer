package dump_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// eachRow gives each table the same rule.
func eachRow(change func(row *dump.Row) error) dump.Rules {
	return func([]dump.Column) *dump.TableRules { return &dump.TableRules{Change: change} }
}

func withoutARule([]dump.Column) *dump.TableRules { return nil }

func copied(text string, rules dump.Rules) (string, dump.Report, error) {
	var out strings.Builder
	report, err := dump.Copy(&out, strings.NewReader(text), rules)
	return out.String(), report, err
}

// A file changed by hand can have an INSERT in a comment that only some
// servers read. When only a part of this comment stays, the output does not
// import. The value r marks a row that goes.
//
// M-004.AC-02
func TestInsertInAConditionalCommentIsCompleteAfterSomeOfItsRowsAreGone(t *testing.T) {
	const create, end = "CREATE TABLE `t` (`a` varchar(9));\n", "UNLOCK TABLES;\n"
	cases := []struct{ name, insert, want string }{
		{"all rows go", "/*!40000 INSERT INTO `t` VALUES ('r'),('r') */;\n", ""},
		{"all rows go from a comment of MariaDB", "/*M!100100 INSERT INTO `t` VALUES ('r')*/;\r\n", ""},
		{"all rows go from a comment around them", "INSERT INTO `t` VALUES /*!40000 ('r') */;\n", ""},
		{"all rows go and the next statement is on the same line", "INSERT INTO `t` VALUES ('r'); INSERT INTO `t` VALUES ('k');\n", " INSERT INTO `t` VALUES ('k');\n"},
		{"the first row goes", "/*!40000 INSERT INTO `t` VALUES ('r'),('k') */;\n", "/*!40000 INSERT INTO `t` VALUES ('k') */;\n"},
		{"the last row goes", "INSERT INTO `t` VALUES /*!40000 ('k'),('r') */;\n", "INSERT INTO `t` VALUES /*!40000 ('k') */;\n"},
		{"each row has a comment", "INSERT INTO `t` VALUES\n-- one\n('k'),\n-- two\n('r'),\n-- three\n('k');\n", "INSERT INTO `t` VALUES\n-- one\n('k'),\n-- three\n('k');\n"},
	}
	remove := eachRow(func(row *dump.Row) error {
		if value, _ := row.Value(0); value == "r" {
			row.Remove()
		}
		return nil
	})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, _, err := copied(create+c.insert+end, remove)
			if err != nil {
				t.Fatal(err)
			}
			if got != create+c.want+end {
				t.Errorf("the output is\n%q\nwant\n%q", got, create+c.want+end)
			}
		})
	}
}

// With each of these, a value of a removed or changed row could stay, or the
// output would have only one end of a comment.
//
// M-004.AC-01, M-004.AC-02
func TestInsertThatHidesAPartOfItsRowsStopsTheRun(t *testing.T) {
	for name, insert := range map[string]string{
		"column named twice":              "INSERT INTO `t` (`a`, `b`, `A`) VALUES ('x','y','z');\n",
		"comment around the second row":   "INSERT INTO `t` VALUES ('x','y',1) /*!40000 ,('x','y',1) */;\n",
		"comment from one row to another": "INSERT INTO `t` VALUES ('x','y', /*!40000 1),('x', */ 'y',1);\n",
		"comment around a text":           "INSERT INTO `t` VALUES (_binary /*!40000 'x' */,'y',1);\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := copied("CREATE TABLE `t` (`a` text, `b` text, `c` text);\n"+insert,
				eachRow(func(*dump.Row) error { return nil }))

			if want := "line 2: unknown statement"; err == nil || err.Error() != want {
				t.Errorf("the error is %v, want %s", err, want)
			}
		})
	}
}

// The other bytes of a value that changes in one place stay right only with
// the character set that the cell names.
//
// Risk: the output does not import, or a serialized value breaks.
//
// M-004.AC-04
func TestChangedCellKeepsItsCharacterSet(t *testing.T) {
	const start = "SET NAMES utf8mb4;\nCREATE TABLE `t` (`a` longtext) CHARSET=latin1;\nINSERT INTO `t` VALUES ("
	for cell, want := range map[string]string{
		`'Zoë a'`:            `'Zoë b'`,
		`_utf8mb4'Zoë a'`:    `_utf8mb4 'Zoë b'`,
		"_binary 'Zo\xeb a'": "_binary 'Zo\xeb b'",
		"0x5a6feb2061":       "_binary 'Zo\xeb b'",
		"X'5A6FEB2061'":      "_binary 'Zo\xeb b'",
	} {
		got, _, err := copied(start+cell+");\n", eachRow(func(row *dump.Row) error {
			value, _ := row.Value(0)
			row.Set(0, strings.TrimSuffix(value, "a")+"b")
			return nil
		}))
		if err != nil {
			t.Errorf("%s: %v", cell, err)
		} else if got != start+want+");\n" {
			t.Errorf("%s: the output is %q, want the cell %s", cell, got, want)
		}
	}
}

// mysqldump sets another character set for the CREATE TABLE, and then sets
// the one of the rows back.
//
// M-004.AC-04
func TestBytesOfACellAreCharactersOnlyInAOneByteColumnOfAUTF8Dump(t *testing.T) {
	const table = "CREATE TABLE `t` (`a` longtext) ENGINE=InnoDB DEFAULT CHARSET=latin1;\n"
	const saved = "/*!40101 SET @saved_cs_client = @@character_set_client */;\n/*!50503 SET character_set_client = utf8mb4 */;\n" +
		table + "/*!40101 SET character_set_client = @saved_cs_client */;\n"
	column := func(text string) string { return strings.Replace(table, "longtext", text, 1) }
	cases := []struct {
		name, before, cell string
		want               bool
	}{
		{"UTF-8", "SET NAMES utf8mb4;\n" + table, "'a'", true},
		{"no connection named", table, "'a'", true},
		{"latin1 connection", "SET NAMES latin1;\n" + table, "'a'", false},
		{"UTF-8 connection set back after the table", "SET NAMES utf8;\n" + saved, "'a'", true},
		{"latin1 connection set back after the table", "SET NAMES latin1;\n" + saved, "'a'", false},
		{"connection changed after the table", "SET NAMES latin1;\n" + table + "SET NAMES utf8mb4;\n", "'a'", true},
		{"other one-byte table", strings.Replace(table, "latin1", "cp1251 COLLATE=cp1251_bin", 1), "'a'", true},
		{"table with only a collation", strings.Replace(table, "CHARSET=latin1", "COLLATE latin1_bin", 1), "'a'", true},
		{"UTF-8 table", strings.Replace(table, "latin1", "utf8mb4 COMMENT='CHARSET=latin1'", 1), "'a'", false},
		{"UTF-8 column in a latin1 table", column("longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL"), "'a'", false},
		{"latin1 column in a UTF-8 table", strings.Replace(column("varchar(20) CHARACTER SET latin1"), "CHARSET=latin1", "CHARSET=utf8mb4", 1), "'a'", true},
		{"binary column", column("longblob"), "'a'", false},
		{"text with its own character set", table, "_binary 'a'", false},
		{"text in hex", table, "0x61", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []bool

			_, _, err := copied(c.before+"INSERT INTO `t` VALUES ("+c.cell+");\n", eachRow(func(row *dump.Row) error {
				got = append(got, row.OneByte(0))
				return nil
			}))

			if err != nil || !slices.Equal(got, []bool{c.want}) {
				t.Errorf("OneByte = %v with the error %v, want %v", got, err, c.want)
			}
		})
	}
}

// Risk: the output does not import, because a new value is too long.
//
// M-004.AC-01
func TestRulesGetTheLimitOfEachTextColumn(t *testing.T) {
	var got []string

	_, _, err := copied("CREATE TABLE `t` (\n  `a` varchar(60) NOT NULL,\n  `b` tinytext CHARACTER SET latin1,\n  `c` text,\n"+
		"  `d` mediumtext,\n  `e` longtext,\n  PRIMARY KEY (`a`(10))\n);\n", func(columns []dump.Column) *dump.TableRules {
		for _, c := range columns {
			got = append(got, fmt.Sprintf("%s %d %d", c.Name, c.Length, c.Bytes))
		}
		return nil
	})

	if want := []string{"a 60 0", "b 0 255", "c 0 65535", "d 0 16777215", "e 0 0"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("the columns are %q with the error %v, want %q", got, err, want)
	}
}

// Rules that change nothing keep each byte. A table that loses all rows by
// its rules is the same as a table without a rule, and a part of the rows can
// be read again.
//
// Risk: the output does not import, or harmless data changes.
//
// M-004.AC-02, M-004.AC-05
func FuzzRowsThatStayKeepTheirBytesAndTheOthersLeaveNothing(f *testing.F) {
	for _, text := range seeds(f) {
		f.Add(text)
	}
	f.Add("CREATE TABLE `t` (`a` text);\nINSERT INTO `t` VALUES ('a');\nDROP TABLE `t`;\nCREATE VIEW `t` AS SELECT 1 AS `a`;\n")
	f.Add("CREATE TABLE `t` (`a` text);\n/*!40000 INSERT INTO `t` VALUES (_utf8'a'), -- b\n(0xa) /* c */ */;\r\n")
	f.Fuzz(func(t *testing.T, text string) {
		same, _, err := copied(text, func(columns []dump.Column) *dump.TableRules {
			return &dump.TableRules{Change: func(row *dump.Row) error {
				for i := range columns {
					if value, ok := row.Value(i); ok {
						row.Set(i, value)
					}
				}
				return nil
			}}
		})
		if err == nil && same != text {
			t.Errorf("without a change, %q became %q", text, same)
		}

		removed, _, err := copied(text, eachRow(func(row *dump.Row) error { row.Remove(); return nil }))
		emptied, _, emptiedErr := copied(text, withoutARule)
		if err == nil && (emptiedErr != nil || removed != emptied) {
			t.Errorf("%q without its rows is %q, and without a rule %q with the error %v", text, removed, emptied, emptiedErr)
		}

		rows := 0
		part, report, err := copied(text, eachRow(func(row *dump.Row) error {
			if rows++; rows%3 != 0 {
				row.Remove()
			}
			return nil
		}))
		if err != nil {
			return
		}
		_, again, err := copied(part, nil)
		if err != nil {
			t.Fatalf("%q without some rows is %q, which cannot be read again: %v", text, part, err)
		}
		if got, want := rowsIn(again), rowsIn(report); !slices.Equal(got, want) {
			t.Errorf("%q without some rows is %q with the rows %q, want %q", text, part, got, want)
		}
	})
}

// rowsIn returns the number of rows that each table of the output has. It
// leaves out a table without rows: a view can take its place in the report.
func rowsIn(report dump.Report) []string {
	var rows []string
	for _, object := range report.Objects {
		if n := object.Rows - object.Removed; n > 0 {
			rows = append(rows, fmt.Sprintf("%s: %d", object.Name, n))
		}
	}
	return rows
}
