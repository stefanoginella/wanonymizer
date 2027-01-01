package main_test

import (
	"strings"
	"testing"
)

// mariadb-dump of MariaDB 11.8 writes this for a table with a vector index.
// The table has no rule, so it loses its row.
//
// M-003.AC-01, M-004.AC-02 (M-003 F-23)
func TestTableWithAVectorKeyIsCopied(t *testing.T) {
	dump := smallDump + "CREATE TABLE `wp_vec` (\n" +
		"  `id` int(11) NOT NULL,\n" +
		"  `e` vector(3) NOT NULL,\n" +
		"  PRIMARY KEY (`id`),\n" +
		"  VECTOR KEY `e` (`e`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;\n" +
		"INSERT INTO `wp_vec` VALUES\n(1,0x0000803F0000004000004040);\n" + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}

// mariadb-dump 11.8.10 writes the first two lines for a sequence, and
// mysqldump 8.4.13 the last one for a column with a histogram.
//
// M-004.AC-02 (M-003 F-01)
func TestNumberOfASequenceAndHistogramOfAColumnAreCopied(t *testing.T) {
	dump := smallDump + "CREATE SEQUENCE `wp_ticket` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 2 cache 1000 nocycle ENGINE=InnoDB;\n" +
		"DO SETVAL(`wp_ticket`, 2005, 0);\n" +
		"/*!80002 ANALYZE TABLE `wp_users` UPDATE HISTOGRAM ON `user_status` WITH 4 BUCKETS */;\n" + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}

// The export form of phpMyAdmin has options for both words, and one of them
// makes REPLACE from INSERT.
//
// M-003.AC-01, M-004.AC-02 (M-003 F-24)
func TestInsertDelayedOfPhpMyAdminIsCopied(t *testing.T) {
	for _, verb := range []string{"INSERT DELAYED", "INSERT DELAYED IGNORE", "REPLACE DELAYED"} {
		t.Run(verb, func(t *testing.T) {
			copied, _ := anonymize(t, strings.Replace(smallDump, "INSERT INTO", verb+" INTO", 1))

			if !strings.Contains(copied, verb+" INTO `wp_users`") {
				t.Errorf("the output does not have the words %s", verb)
			}
			// The reader of the tests does not know DELAYED.
			copied = strings.Replace(copied, verb+" INTO", "INSERT INTO", 1)
			checkUsers(t, smallDump, copied, "wp_users (2 rows)")
			checkRest(t, smallDump, copied)
		})
	}
}
