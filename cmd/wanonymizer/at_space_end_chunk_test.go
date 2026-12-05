package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-85, D-48: the name after a single @ is the run of alnum, ".", "_",
// and "$" bytes right after it, as MySQL and MariaDB lex it; a space or a
// comment after the @ or after that run ends the name, and the next word
// is a keyword again. So UNTIL @ END REPEAT closes the REPEAT, and the
// users INSERT after it is a second statement that must stop the run.
func TestReproAtThenSpaceThenEndClosesTheBlock(t *testing.T) {
	row := "INSERT INTO wp_users VALUES (7932,'atspc_login','$P$Batspc.hidden.pass'," +
		"'atspc-hidden-nice','atspc.hidden@mail.test','https://atspc-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:atspc-hidden-key',0,'Atspc Hidden Display')"
	for name, until := range map[string]string{
		"@ space END":        "@ END",
		"@ tab END":          "@\tEND",
		"@ newline END":      "@\nEND",
		"@ comment END":      "@/**/END",
		"@x dot space END":   "@x. END",
		"@x dot comment END": "@x./**/END",
		"control 1 END":      "1 END",
		"control @x END":     "@x END",
	} {
		t.Run(name, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() REPEAT SELECT 1; UNTIL " + until + " REPEAT; " + row +
				"; CREATE PROCEDURE q() REPEAT SELECT 1; UNTIL 1 END REPEAT;;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("atspc.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
	// After the "." of a qualified name, the next word stays an identifier
	// on both servers, also after a space.
	for _, body := range []string{"SELECT t. end FROM t;", "SELECT @x.end, @x.y.end;", "SELECT @@case;", "SELECT @@end;"} {
		t.Run("passes "+body, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() BEGIN " + body + " END;;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			mustExit(t, r, 0)
			if !bytes.Contains(r.stdout, []byte(chunk)) {
				t.Errorf("the output lacks the body:\n%s", r.stdout)
			}
		})
	}
}

// F-85, D-36: in a SET, an @ followed by a space or a comment has an
// empty name to the server, which then fails on the word after it, so a
// SET @ m = ... assigns no @m that a restore can trust, and a restore
// from @ c reads no saved charset: each stops the run.
func TestReproSetReadsNoVariableNameAcrossASpaceAfterAt(t *testing.T) {
	hidden := "SET @y = 'a\\'; INSERT INTO `wp_users` VALUES (7933,\"atspc_set_login\"," +
		"\"$P$Batspc.set.pass\",\"atspc-set-nice\",\"atspc.set@mail.test\",\"https://atspc-set.test\"," +
		"\"2019-03-04 05:06:07\",\"\",0,\"Atspc Set Display\"); SELECT 1 /* ' */;\n"
	body := "DELIMITER ;;\nCREATE PROCEDURE p() REPEAT SELECT 1; UNTIL x\xc2\xa0END REPEAT; " +
		"INSERT INTO `wp_users` VALUES (7934,'atspc_cs_login','$P$Batspc.cs.pass','atspc-cs-nice'," +
		"'atspc.set@mail.test','https://atspc-cs.test','2019-03-04 05:06:07','',0,'Atspc Cs Display')" +
		"; CREATE PROCEDURE q() REPEAT SELECT 1; UNTIL 1 END REPEAT;;\nDELIMITER ;\n"
	for name, tail := range map[string]string{
		"SET @ m":          "SET @m = 'NO_BACKSLASH_ESCAPES';\nSET @ m = '';\nSET sql_mode = @m;\n" + hidden,
		"SET @/**/m":       "SET @m = 'NO_BACKSLASH_ESCAPES';\nSET @/**/m = '';\nSET sql_mode = @m;\n" + hidden,
		"restore from @ c": "SET @c = 'utf8mb4';\nSET NAMES latin1;\nSET character_set_client = @ c;\n" + body,
	} {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+tail)), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("atspc.set@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			mustExit(t, r, 1)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
		})
	}
}
