package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-94, D-53: the mariadb client runs backslash commands inside a /*!
// or /*M! comment, as its sandbox line \- shows, and the mysql client
// inside a /*+ optimizer hint, so \C there switches the charset unseen.
// A backslash inside such a comment stops the run, except in
// mariadb-dump's exact sandbox line.
func TestReproBackslashCommandInAnExecutableComment(t *testing.T) {
	hidden := "INSERT INTO wp_users VALUES (7936,'cmtbs_login','$P$Bcmtbs.hidden.pass'," +
		"'cmtbs-hidden-nice','cmtbs.hidden@mail.test','https://cmtbs-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cmtbs-hidden-key',0,'Cmtbs Hidden Display')"
	// In big5, 0xA1 joins the backslash after it to one character, so
	// the string ends at the quote after it.
	big5 := "SET @x = '\xa1\\'; " + hidden + "; SELECT 1 /* ' */;\n"
	for name, smuggle := range map[string]string{
		"/*! sandbox form":        "/*!99999\\- \\C big5 */\n",
		"/*M! sandbox form":       "/*M!99999\\- \\C big5 */\n",
		"/*M! sandbox line and C": "/*M!999999\\- enable the sandbox mode \\C big5 */\n",
		"/*! no version":          "/*!\\C big5 */\n",
		"/*+ hint":                "/*+ \\C big5 */\n",
		"/*+ hint in an INSERT":   "INSERT /*+ \\C big5 */ INTO t VALUES (1);\n",
		"/*+ hint in a SET":       "SET @z /*+ \\C big5 */ = 1;\n",
	} {
		t.Run(name, func(t *testing.T) {
			dump := []byte(stopBase + smuggle + big5)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cmtbs.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
			mustExit(t, r, 1)
		})
	}
}

// F-94: mariadb-dump's sandbox line passes as it is, and a backslash in
// a plain /* */ comment, where no client runs it, passes too.
func TestSandboxLineAndPlainCommentBackslashPass(t *testing.T) {
	for name, line := range map[string]string{
		"sandbox line":  "/*M!999999\\- enable the sandbox mode */ \n",
		"plain comment": "/* a \\C note */\n",
	} {
		t.Run(name, func(t *testing.T) {
			dump := []byte(line + stopBase)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			mustExit(t, r, 0)
			if !bytes.HasPrefix(r.stdout, []byte(line)) {
				t.Errorf("the output lacks the line:\n%s", r.stdout)
			}
		})
	}
}
