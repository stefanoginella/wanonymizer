package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// Q-012.AC-03: a CREATE TABLE that fills its table from a query stops
// also when the query starts with TABLE, VALUES, or WITH, or stands in
// parentheses: in the place of the column list, after it, and after a
// partition rule, inside its conditional comment and outside it. MySQL
// 8.0 runs these forms with TABLE and VALUES ROW(1), MariaDB those with
// VALUES (1), and the table then holds rows that no INSERT of the dump
// shows. A partition comment with no column list before it stops too.
// The words of a partition rule and the options in parentheses pass.
func TestReaderStopsOnEachQueryOfACreateTable(t *testing.T) {
	const (
		query = "a CREATE TABLE ... SELECT copies rows that the run cannot see"
		cond  = "a conditional comment inside a statement that sets a mode, a charset, or a variable, or that changes a table"
		list  = "PARTITION BY RANGE (a) (PARTITION p VALUES LESS THAN MAXVALUE)"
	)
	for _, c := range []struct{ stmt, reason string }{
		{"CREATE TABLE x (a int) (TABLE y);\n", query},
		{"CREATE TABLE x (a int) ((TABLE y));\n", query},
		{"CREATE TABLE x (a int) (VALUES ROW(1));\n", query},
		{"CREATE TABLE x (a int) (VALUES (1));\n", query},
		{"CREATE TABLE x (a int) ( /* a comment */\n((values (1))));\n", query},
		{"CREATE TABLE x (a int) ENGINE=InnoDB IGNORE (VALUES (1));\n", query},
		{"CREATE TABLE x (a int) " + list + " (TABLE y);\n", query},
		{"CREATE TABLE x (a int) " + list + " (VALUES ROW(1));\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " (TABLE y) */;\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " ((TABLE y)) */;\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " (VALUES ROW(1)) */;\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " ( (VALUES (1))) */;\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " TABLE y */;\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " SELECT 1 AS a */;\n", query},

		{"CREATE TABLE x (SELECT * FROM y);\n", query},
		{"CREATE TABLE x ((SELECT * FROM y));\n", query},
		{"CREATE TABLE x (TABLE y);\n", query},
		{"CREATE TABLE x ( /* a comment */ (TABLE y));\n", query},
		{"CREATE TABLE x (VALUES ROW(1));\n", query},
		{"CREATE TABLE x ((VALUES (1)));\n", query},
		{"CREATE TABLE x (WITH c AS (SELECT 1 AS a) SELECT * FROM c);\n", query},

		// The query inside a WITH also stops the run, so only a WITH with
		// no such query, which no server runs, shows its own stop.
		{"CREATE TABLE x (a int) (WITH c AS (TABLE y) TABLE c);\n", query},
		{"CREATE TABLE x (WITH c);\n", query},
		{"CREATE TABLE x (a int) (WITH c);\n", query},
		{"CREATE TABLE x (a int) " + list + " (WITH c);\n", query},
		{"CREATE TABLE x (a int) /*!50100 " + list + " (WITH c) */;\n", query},

		{"CREATE TABLE x ENGINE=InnoDB /*!50100 PARTITION BY KEY (a) */;\n", cond},
		{"CREATE TABLE x LIKE y /*!50100 PARTITION BY KEY (a) */;\n", cond},
		{"CREATE TABLE x (LIKE y) /*!50100 PARTITION BY KEY (a) */;\n", cond},
	} {
		t.Run(c.stmt, func(t *testing.T) {
			// The CREATE TABLE before it leaves the reader with a finished
			// column list.
			res := readAll(t, []byte(stopBase+"CREATE TABLE y (a int);\n"+c.stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "CREATE TABLE" || e.Reason != c.reason {
				t.Errorf("stop = %q: %q, want \"CREATE TABLE\": %q", e.Kind, e.Reason, c.reason)
			}
		})
	}
	for _, stmt := range []string{
		"CREATE TABLE x (a int) " + list + ";\n",
		"CREATE TABLE x (a int) PARTITION BY LIST (a) (PARTITION `values` VALUES IN (1,2), PARTITION `table` VALUES IN (3));\n",
		"CREATE TABLE x (a int) /*!50100 PARTITION BY LIST (a) (PARTITION `values` VALUES IN (1,2), PARTITION `table` VALUES IN (3)) */;\n",
		"CREATE TABLE x (`values` int, `table` int, PRIMARY KEY (`values`), KEY `select` (`table`));\n",
		"CREATE TABLE x (a int) ENGINE=MERGE UNION=(t1,t2);\n",
		"CREATE TABLE x (a int) ENGINE=MERGE UNION=(`table`,`values`);\n",
		"CREATE TABLE x (a int) ENGINE=MERGE UNION=(db.table);\n",
		"CREATE TABLE x LIKE y;\n",
		"CREATE TABLE x (LIKE y);\n",
	} {
		t.Run("passes "+stmt, func(t *testing.T) {
			mustRead(t, []byte(stopBase+stmt))
		})
	}
}
