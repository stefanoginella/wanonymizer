package main_test

import "testing"

// mysqldump writes these lines by default when the server has GTIDs. They
// come from mysqldump 8.4.13 with gtid_mode=ON.
const gtidLines = "SET @MYSQLDUMP_TEMP_LOG_BIN = @@SESSION.SQL_LOG_BIN;\n" +
	"SET @@SESSION.SQL_LOG_BIN= 0;\n" +
	"\n--\n-- GTID state at the beginning of the backup \n--\n\n" +
	"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ 'a3770d5b-0532-11f2-b0f7-c234be1c5143:1-8';\n\n"

// M-003.AC-01, M-004.AC-02 (M-003 F-14)
func TestDumpOfAServerWithGTIDsIsCopied(t *testing.T) {
	dump := dumpStart + gtidLines + createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) +
		"SET @@SESSION.SQL_LOG_BIN = @MYSQLDUMP_TEMP_LOG_BIN;\n" + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}
