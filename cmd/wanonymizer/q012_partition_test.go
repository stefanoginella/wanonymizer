package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// partitionVisitsTable is the CREATE TABLE of a plugin table that each
// rule of partitionRules can partition, up to its table options.
const partitionVisitsTable = "CREATE TABLE `wp_acme_visits` (\n" +
	"  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `visit_year` int NOT NULL,\n" +
	"  `visit_day` date NOT NULL,\n" +
	"  `country` varchar(8) NOT NULL DEFAULT '',\n" +
	"  `visitor_email` varchar(100) NOT NULL DEFAULT '',\n" +
	"  PRIMARY KEY (`id`,`visit_year`,`visit_day`,`country`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"

// partitionedDump is a dump of the plugin table and wp_users, each with
// its rows and the partition rule at the end of its CREATE TABLE, "" for
// none.
func partitionedDump(visitsRule, usersRule string) string {
	return stopHeader + partitionVisitsTable + visitsRule + ";\n" +
		insert("wp_acme_visits",
			"(1,2019,'2019-05-06','IT','scnry.visit.one@scnry-mail.it')",
			"(2,2026,'2026-05-06','US','scnry.visit.two@scnry-mail.it')") +
		strings.TrimSuffix(stopUsersTable, ";\n") + usersRule + ";\n" + stopUsersRow
}

// partitionRules are the partition rules as mysqldump of MySQL 5.7, 8.0,
// and 8.4 wrote them for tables of each partitioning type (5.7 writes a
// column in an expression with no quotes): /*!50500 for the COLUMNS
// types, /*!50100 for the others.
var partitionRules = []struct{ name, rule string }{
	{"RANGE", "\n/*!50100 PARTITION BY RANGE (`visit_year`)\n" +
		"(PARTITION p0 VALUES LESS THAN (2020) ENGINE = InnoDB,\n" +
		" PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE = InnoDB) */"},
	{"RANGE with a comment that holds the delimiter and a comment's end", "\n/*!50100 PARTITION BY RANGE (visit_year)\n" +
		"(PARTITION p0 VALUES LESS THAN (2020) COMMENT = 'it\\'s; old */ select' ENGINE = InnoDB,\n" +
		" PARTITION `p;max` VALUES LESS THAN MAXVALUE ENGINE = InnoDB) */"},
	{"RANGE COLUMNS", "\n/*!50500 PARTITION BY RANGE  COLUMNS(visit_day)\n" +
		"(PARTITION p0 VALUES LESS THAN ('2024-01-01') ENGINE = InnoDB,\n" +
		" PARTITION pmax VALUES LESS THAN (MAXVALUE) ENGINE = InnoDB) */"},
	{"LIST", "\n/*!50100 PARTITION BY LIST (`visit_year`)\n" +
		"(PARTITION a VALUES IN (2018,2019) ENGINE = InnoDB,\n" +
		" PARTITION b VALUES IN (NULL,2026) ENGINE = InnoDB) */"},
	{"LIST COLUMNS", "\n/*!50500 PARTITION BY LIST  COLUMNS(country)\n" +
		"(PARTITION eu VALUES IN ('IT','FR') ENGINE = InnoDB,\n" +
		" PARTITION us VALUES IN ('US') ENGINE = InnoDB) */"},
	{"HASH", "\n/*!50100 PARTITION BY HASH (year(`visit_day`))\nPARTITIONS 4 */"},
	{"LINEAR HASH", "\n/*!50100 PARTITION BY LINEAR HASH (`id`)\nPARTITIONS 4 */"},
	{"KEY", "\n/*!50100 PARTITION BY KEY (id)\nPARTITIONS 4 */"},
	{"KEY of the primary key", "\n/*!50100 PARTITION BY KEY ()\nPARTITIONS 2 */"},
	{"SUBPARTITION BY HASH", "\n/*!50100 PARTITION BY RANGE (`visit_year`)\n" +
		"SUBPARTITION BY HASH (`id`)\nSUBPARTITIONS 2\n" +
		"(PARTITION p0 VALUES LESS THAN (2020) ENGINE = InnoDB,\n" +
		" PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE = InnoDB) */"},
	{"SUBPARTITION BY KEY with named subpartitions", "\n/*!50100 PARTITION BY RANGE (`visit_year`)\n" +
		"SUBPARTITION BY KEY (id)\n" +
		"(PARTITION p0 VALUES LESS THAN (2020)\n" +
		" (SUBPARTITION s0 ENGINE = InnoDB,\n  SUBPARTITION s1 ENGINE = InnoDB),\n" +
		" PARTITION pmax VALUES LESS THAN MAXVALUE\n" +
		" (SUBPARTITION s2 ENGINE = InnoDB,\n  SUBPARTITION s3 ENGINE = InnoDB)) */"},
}

// Q-012.AC-03 (D-01, which replaces M-002 D-41 for the partition rule):
// a CREATE TABLE that ends with its partition rule in one conditional
// comment, /*!50100 or /*!50500, in each form that mysqldump writes,
// passes byte for byte, and its rows change as those of any other table:
// under one run key, a default and a --strict run write the dump and the
// report that they write with no rule there, but for the rule itself,
// and no original value. The same for a partitioned core table, wp_users,
// with a partitioned plugin table before it.
func TestQ012APartitionedTableKeepsItsRuleAndItsRowsChange(t *testing.T) {
	type tables struct{ name, visits, users string }
	var cases []tables
	for _, p := range partitionRules {
		cases = append(cases, tables{name: p.name, visits: p.rule})
	}
	cases = append(cases,
		tables{name: "a core table, 50100", visits: partitionRules[0].rule,
			users: "\n/*!50100 PARTITION BY HASH (`ID`)\nPARTITIONS 4 */"},
		tables{name: "a core table, 50500", visits: partitionRules[0].rule,
			users: "\n/*!50500 PARTITION BY RANGE  COLUMNS(ID)\n" +
				"(PARTITION p0 VALUES LESS THAN (5000) ENGINE = InnoDB,\n" +
				" PARTITION pmax VALUES LESS THAN (MAXVALUE) ENGINE = InnoDB) */"})

	usersTable := strings.TrimSuffix(stopUsersTable, ";\n")
	for _, mode := range []string{defaultMode, strictMode} {
		var args []string
		visitRows := 2
		if mode == strictMode {
			args, visitRows = []string{"--strict"}, 0
		}
		for _, c := range cases {
			t.Run(c.name+"/"+mode, func(t *testing.T) {
				plain, _, plainReport := anonymizeDump(t, partitionedDump("", ""), args...)
				got, _, report := anonymizeDump(t, partitionedDump(c.visits, c.users), args...)

				want := strings.Replace(string(plain.stdout), partitionVisitsTable, partitionVisitsTable+c.visits, 1)
				want = strings.Replace(want, usersTable, usersTable+c.users, 1)
				assertSameBytes(t, "the partitioned dump", []byte(want), got.stdout)
				assertSameBytes(t, "the report on stderr", plain.stderr, got.stderr)
				assertSameBytes(t, "the JSON report", plainReport, report)
				assertNoCanary(t, "stdout", got.stdout, ruledCanary, sweptCanary)
				for table, n := range map[string]int{"wp_acme_visits": visitRows, "wp_users": 1} {
					if rows := len(rowCells(t, got.stdout, table)); rows != n {
						t.Errorf("the output holds %d rows of %s, want %d", rows, table, n)
					}
				}
			})
		}
	}
}

// Q-012.AC-03 (D-01): any other conditional comment inside a CREATE
// TABLE stops the run with exit code 1, and the error names the
// statement and holds no value of it: another version gate, content that
// is not a partition rule, anything between the comment and the
// delimiter, a second conditional comment, the comment inside or before
// the column list, a query that copies rows, and a comment that the
// delimiter cuts; and a partition rule in a conditional comment inside an
// ALTER TABLE.
func TestQ012AnyOtherConditionalCommentInACreateTableStops(t *testing.T) {
	const (
		table = "CREATE TABLE `wp_acme_x` (`a` int NOT NULL, `b` varchar(9) DEFAULT 'kcnry') ENGINE=InnoDB"
		rule  = "PARTITION BY KEY (`a`)"
	)
	for _, c := range []struct{ name, stmt string }{
		{"no version", table + " /*! " + rule + " */"},
		{"version 40101", table + " /*!40101 " + rule + " */"},
		{"version 50000", table + " /*!50000 " + rule + " */"},
		{"version 50501", table + " /*!50501 " + rule + " */"},
		{"version 50611", table + " /*!50611 " + rule + " */"},
		{"version 80013", table + " /*!80013 " + rule + " */"},
		{"version 050100", table + " /*!050100 " + rule + " */"},
		{"MariaDB's gate", table + " /*M!100100 " + rule + " */"},

		{"TABLESPACE", table + " /*!50100 TABLESPACE `ts` */"},
		{"INVISIBLE", table + " /*!50100 INVISIBLE */"},
		{"COMMENT", table + " /*!50500 COMMENT='kcnry' */"},
		{"nothing", table + " /*!50100 */"},
		{"a table option before the rule", table + " /*!50100 COMMENT='kcnry' " + rule + " */"},
		{"PARTITIONS alone", table + " /*!50100 PARTITIONS 4 */"},
		{"the first word of the rule alone", table + " /*!50100 PARTITION */ BY KEY (`a`)"},
		{"the rule without its first word", table + " PARTITION /*!50100 BY KEY (`a`) */"},

		{"an option after the comment", table + " /*!50100 " + rule + " */ COMMENT='kcnry'"},
		{"the rest of the rule after the comment", table + " /*!50100 " + rule + " */ PARTITIONS 4"},

		{"the ALGORITHM of a KEY, as mysqldump writes it",
			table + "\n/*!50100 PARTITION BY LINEAR KEY */ /*!50611 ALGORITHM = 1 */ /*!50100 (a)\nPARTITIONS 2 */"},
		{"a second comment after the rule", table + " /*!50100 " + rule + " */ /*!50100 PARTITIONS 4 */"},
		{"a second rule", table + " /*!50100 " + rule + " */ /*!50100 " + rule + " */"},
		{"a TABLESPACE before the rule", "CREATE TABLE `wp_acme_x` (`a` int, `b` varchar(9) DEFAULT 'kcnry') " +
			"/*!50100 TABLESPACE `ts` */ ENGINE=InnoDB\n/*!50100 " + rule + " */"},
		{"a comment inside the rule's comment", table + " /*!50100 PARTITION BY KEY /*!50611 ALGORITHM = 1 */ (`a`) */"},
		{"a comment around the statement", "/*!40101 " + table + " /*!50100 " + rule + " */ */"},

		{"the rule inside the column list", "CREATE TABLE `wp_acme_x` (`b` varchar(9) DEFAULT 'kcnry', `a` int /*!50100 " + rule + " */)"},
		{"the rule before the column list", "CREATE TABLE `wp_acme_x` /*!50100 " + rule + " */ (`a` int, `b` varchar(9) DEFAULT 'kcnry')"},
		{"an invisible column, as mysqldump writes it",
			"CREATE TABLE `wp_acme_x` (\n  `b` varchar(9) DEFAULT 'kcnry',\n  `a` int DEFAULT NULL /*!80023 INVISIBLE */\n) ENGINE=InnoDB"},
		{"an invisible index, as mysqldump writes it",
			"CREATE TABLE `wp_acme_x` (\n  `b` varchar(9) DEFAULT 'kcnry',\n  KEY `b` (`b`) /*!80000 INVISIBLE */\n) ENGINE=InnoDB"},

		{"SELECT in the comment", table + " /*!50100 " + rule + " SELECT * FROM `wp_users` WHERE `user_login` = 'kcnry' */"},
		{"AS SELECT in the comment", table + " /*!50100 " + rule + " AS SELECT 1 AS `a`, 'kcnry' AS `b` */"},
		{"REPLACE SELECT after a list of partitions", table + " /*!50500 PARTITION BY RANGE  COLUMNS(a)\n" +
			"(PARTITION p0 VALUES LESS THAN (MAXVALUE) ENGINE = InnoDB) REPLACE SELECT * FROM `wp_users` */"},
		{"a SELECT in parentheses in the comment", table + " /*!50100 " + rule + " (SELECT * FROM `wp_users`) */"},
		{"TABLE in the comment", table + " /*!50100 " + rule + " TABLE `wp_users` */"},
		{"SELECT after the comment", table + " /*!50100 " + rule + " */ SELECT * FROM `wp_users`"},

		{"the delimiter in the comment", table + " /*!50100 " + rule + "; */"},
	} {
		t.Run(c.name, func(t *testing.T) { checkConditionalCommentStops(t, c.stmt, "CREATE TABLE") })
	}
	t.Run("an ALTER TABLE", func(t *testing.T) {
		checkConditionalCommentStops(t, "ALTER TABLE `wp_acme_x` COMMENT='kcnry' /*!50100 "+rule+" */", "ALTER TABLE")
	})
}

// checkConditionalCommentStops checks that a run on a valid dump and
// stmt fails with exit code 1 and an error that names the line and kind
// of stmt and holds no value.
func checkConditionalCommentStops(t *testing.T, stmt, kind string) {
	t.Helper()
	file := dumpFile(t, []byte(stopBase+stmt+";\n"))
	r := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader(t.Name()))
	checkFailedRun(t, r, ";")
	checkStatementError(t, r.stderr, file, strings.Count(stopBase, "\n")+1, kind)
	assertNoCanary(t, "stderr", r.stderr, keptCanary)
}
