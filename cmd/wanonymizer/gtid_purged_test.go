package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-67: mysqldump 8.4 with its default --set-gtid-purged=AUTO, on a server
// whose gtid_mode is not OFF, writes these lines (mysqldump.cc
// set_session_binlog and add_set_gtid_purged): after the header SETs
// it disables the session binlog and sets GTID_PURGED, and before the
// footer restores it restores the binlog. wp db export passes no
// --set-gtid-purged, so it writes the same. The run must read this
// D-06 input and keep these bytes (AC-01).
func TestRunKeepsTheGTIDPurgedLineOfAGTIDServerDump(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	head := []byte("/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;\n")
	foot := []byte("/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;\n")
	if bytes.Count(in, head) != 1 || bytes.Count(in, foot) != 1 {
		t.Fatal("anchors not in fixture")
	}
	gtid := func(set string) []byte {
		start := "SET @MYSQLDUMP_TEMP_LOG_BIN = @@SESSION.SQL_LOG_BIN;\n" +
			"SET @@SESSION.SQL_LOG_BIN= 0;\n" +
			"\n--\n-- GTID state at the beginning of the backup \n--\n\n" +
			"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '" + set + "';\n"
		end := "SET @@SESSION.SQL_LOG_BIN = @MYSQLDUMP_TEMP_LOG_BIN;\n"
		d := bytes.Replace(in, head, append(append([]byte(nil), head...), start...), 1)
		return bytes.Replace(d, foot, append([]byte(end), foot...), 1)
	}
	users := []string{"rcnry_alice", "rcnry.alice@mail.test"}
	for _, tc := range []struct{ name, set string }{
		{"gtid_mode ON", "3e11fa47-71ca-11e1-9e33-c80aa9429562:1-5"},
		{"gtid_mode OFF_PERMISSIVE, empty set", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dump := gtid(tc.set)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			if r.code != 0 {
				t.Fatalf("exit %d, want 0 on a default mysqldump 8.4 dump; stderr:\n%s", r.code, r.stderr)
			}
			line := "SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '" + tc.set + "';\n"
			if !bytes.Contains(r.stdout, []byte(line)) {
				t.Errorf("stdout lacks the GTID_PURGED line %q", line)
			}
			for _, v := range users {
				if bytes.Contains(r.stdout, []byte(v)) {
					t.Errorf("stdout holds the original users value %q", v)
				}
			}
		})
	}
}
