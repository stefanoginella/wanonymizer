package main_test

import (
	"strings"
	"testing"
)

// A plugin can add a column to a core table. It has no rule, so it stays, and
// Adminer writes a bit, a point, or a vector in it as a call. The cells
// before and after it change.
//
// M-004.AC-02 (F-18)
func TestCallOfAdminerInAColumnWithoutARuleStaysInTheRow(t *testing.T) {
	cases := []struct{ name, kind, call string }{
		{"bit", "bit(1)", `CONVERT(b'1', UNSIGNED)`},
		{"point", "point", `ST_GeomFromText('POINT(1 2)', 0)`},
		{"point of MySQL 5.7", "point", `GeomFromText('POINT(1 2)', 4326)`},
		{"vector of MariaDB", "vector(2)", `VEC_FromText('[1,2]')`},
		{"vector of MySQL 9", "vector(2)", `STRING_TO_VECTOR('[1,2]')`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withCell := func(cell string) string {
				return dumpStart + createUsers("wp_users", "`plugin_value` "+c.kind+" DEFAULT NULL") +
					"INSERT INTO `wp_users` (`ID`, `user_login`, `plugin_value`, `user_email`) VALUES\n" +
					"(1,\t'vlasta',\t" + cell + ",\t'vlasta.odehnal@povidlo.test'),\n" +
					"(2,\t'ottokar-1951',\tNULL,\t'ottokar@hrncirna.test');\n" + dumpEnd
			}

			copied, _ := anonymize(t, withCell(c.call))

			// The reader of the tests does not know these function calls.
			before, after, ok := strings.Cut(copied, c.call)
			if !ok {
				t.Fatalf("the output does not have the call %s:\n%s", c.call, copied)
			}
			checkUsers(t, withCell("7"), before+"7"+after, "wp_users (2 rows)")
			checkRest(t, withCell("7"), before+"7"+after)
		})
	}
}
