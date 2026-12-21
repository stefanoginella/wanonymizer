package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-006.AC-03 (F-01): the error of the users identity draw names a fixed
// WordPress column, such as user_login, in its own text, not through the
// column prefix that masks the outer name. A --config run whose local
// list holds a part of that name stops with a mask of that part, and
// stderr holds no entry in any ASCII case.
func TestStopErrorMasksAListEntryInTheIdentityDrawsColumn(t *testing.T) {
	const entry = "Login"
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - "+entry+"\n"))

	users := strings.Replace(stopUsersTable, "`user_login` varchar(60)", "`user_login` varchar(2)", 1)
	if users == stopUsersTable {
		t.Fatal("stopUsersTable has no user_login varchar(60) to replace")
	}
	r := runDump(t, []string{"anonymize", "--config", cfg}, []byte(stopHeader+users+stopUsersRow),
		testutil.SeededReader("stop inner name"))
	mustExit(t, r, 1)
	assertNoListWord(t, "stderr", r.stderr, []string{entry})
	if !strings.Contains(string(r.stderr), "user_*****") {
		t.Errorf("stderr names no user_***** column; stderr:\n%s", r.stderr)
	}
}
