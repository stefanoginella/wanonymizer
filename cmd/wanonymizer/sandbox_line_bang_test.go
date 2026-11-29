package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-96, D-06: mariadb-dump 11.4.2 and 10.11.8 write the sandbox line in
// its /*! form, which passes like the /*M! one, while other content
// after its \- still stops.
func TestReproSandboxLineBangFormPasses(t *testing.T) {
	const line = "/*!999999\\- enable the sandbox mode */ \n"
	fixture := readTestdata(t, "mariadb-dump-11.8.sql")
	i := bytes.IndexByte(fixture, '\n')
	if i < 0 {
		t.Fatal("the fixture has no line end")
	}
	dump := append([]byte(line), fixture[i+1:]...)
	r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("bang"))
	mustExit(t, r, 0)
	if !bytes.HasPrefix(r.stdout, []byte(line)) {
		t.Errorf("the output lacks the sandbox line:\n%.200s", r.stdout)
	}
	if !bytes.Contains(r.stdout, []byte("INSERT INTO `wp_users` VALUES")) {
		t.Errorf("the output lacks the wp_users rows")
	}
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
}

func TestSandboxLineBangFormWithACommandStops(t *testing.T) {
	dump := []byte("/*!999999\\- enable the sandbox mode \\C big5 */\n" + stopBase)
	r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("bang"))
	mustExit(t, r, 1)
	if !bytes.Contains(r.stderr, []byte("a backslash inside a /*!")) {
		t.Errorf("the stop names another reason:\n%s", r.stderr)
	}
}
