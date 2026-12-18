package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-73, D-11: MariaDB's SET STATEMENT ... FOR runs the statement after
// FOR, so an INSERT there carries users rows that the run does not
// read, and an ALTER TABLE there changes columns unseen: the run stops
// with a D-15 error that holds no value of the dump.
func TestRunStopsOnASetStatementFor(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7913,'cnrys_login','$P$Bcnrys.pass','cnrys-nice'," +
		"'cnrys.for@mail.test','https://cnrys.test','2019-03-04 05:06:07','1700000000:cnrys-key',0,'Cnrys Display');\n"
	for name, stmt := range map[string]string{
		"INSERT":      "SET STATEMENT max_statement_time=60 FOR " + row,
		"ALTER TABLE": "set statement sql_mode='' for ALTER TABLE `wp_users` MODIFY `user_email` varchar(100) FIRST;\n" + row,
	} {
		t.Run(name, func(t *testing.T) {
			before := stopBase
			file := dumpFile(t, []byte(before+stmt))
			r := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader("setstmt"))
			if r.code != 1 {
				t.Fatalf("exit %d, want 1; stderr:\n%s", r.code, r.stderr)
			}
			if bytes.Contains(r.stdout, []byte("cnrys.for@mail.test")) {
				t.Errorf("stdout holds the original email of the row after FOR")
			}
			line := strings.Count(before, "\n") + 1
			want := "wanonymizer: " + file + ":" + strconv.Itoa(line) + ": SET STATEMENT: "
			if !bytes.HasPrefix(r.stderr, []byte(want)) {
				t.Errorf("stderr %q, want it to start with %q", r.stderr, want)
			}
			if bytes.Contains(r.stderr, []byte("cnrys")) || bytes.Contains(r.stderr, []byte("max_statement_time")) {
				t.Errorf("stderr holds a value of the dump: %q", r.stderr)
			}
		})
	}
}
