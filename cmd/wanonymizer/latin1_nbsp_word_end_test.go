package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-81, D-11: MySQL and MariaDB read byte 0xA0 as a space under latin1
// and most other single-byte charsets, and 0xFF under cp852, cp866, and
// keybcs2, where the reader would join it to a word. In a dump whose
// charset is not UTF-8, or that declares none, such a byte outside a
// string, a quoted name, or a comment, and not part of a UTF-8
// character when no charset is declared, stops the run.
func TestRunStopsOnASpaceByteOfTheCharsetOutsideAString(t *testing.T) {
	const dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
	hidden := "INSERT INTO `wp_users` VALUES (7921,'cnrya_login','$P$Bcnrya.hidden.pass'," +
		"'cnrya-hidden-nice','cnrya.hidden@mail.test','https://cnrya-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnrya-hidden-key',0,'Cnrya Hidden Display')"
	noBackslash := "SET sql_mode%s= 'NO_BACKSLASH_ESCAPES';\n" +
		"SET @x = 'a\\'; " + hidden + "; SELECT 1 /* ' */;\n"
	for _, c := range []struct {
		name   string
		header string
		sep    string
		tail   string
	}{
		{"latin1 sql_mode nbsp", "SET NAMES latin1", "\xa0", noBackslash},
		{"latin1 body END nbsp", "SET NAMES latin1", "\xa0", "DELIMITER ;;\nCREATE PROCEDURE p() BEGIN SELECT 1; END%s; " +
			hidden + ";;\nDELIMITER ;\n"},
		{"latin1 SET NAMES nbsp big5", "SET NAMES latin1", "\xa0", "SET NAMES%sbig5;\n" +
			"SET @x = '\xa4\\'; " + hidden + "; SELECT 1 /* ' */;\n"},
		{"cp852 sql_mode 0xFF", "SET NAMES cp852", "\xff", noBackslash},
		{"no charset sql_mode nbsp", "", "\xa0", noBackslash},
		{"latin1 restored after utf8mb4", "SET NAMES latin1 */;\n" +
			"/*!40101 SET @saved_cs_client = @@character_set_client */;\n" +
			"/*!50503 SET character_set_client = utf8mb4 */;\n" +
			"/*!40101 SET character_set_client = @saved_cs_client", "\xa0", noBackslash},
		{"latin1 saved in the SET of utf8mb4", "SET NAMES latin1 */;\n" +
			"/*!40101 SET NAMES utf8mb4, @saved_cs_client = @@character_set_client */;\n" +
			"/*!40101 SET character_set_client = @saved_cs_client", "\xa0", noBackslash},
		{"latin1 after a GLOBAL utf8mb4", "SET NAMES latin1 */;\n" +
			"/*!40101 SET GLOBAL character_set_client = utf8mb4", "\xa0", noBackslash},
		{"control latin1 sql_mode space", "SET NAMES latin1", " ", noBackslash},
		{"control latin1 body END space", "SET NAMES latin1", " ", "DELIMITER ;;\nCREATE PROCEDURE p() BEGIN SELECT 1; END%s; " +
			hidden + ";;\nDELIMITER ;\n"},
		{"control latin1 SET NAMES space big5", "SET NAMES latin1", " ", "SET NAMES%sbig5;\n" +
			"SET @x = '\xa4\\'; " + hidden + "; SELECT 1 /* ' */;\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			header := dumpLine
			if c.header != "" {
				header += "/*!40101 " + c.header + " */;\n"
			}
			dump := []byte(header + stopUsersTable + stopUsersRow + strings.Replace(c.tail, "%s", c.sep, 1))
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnrya.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}

// F-81: a valid UTF-8 name, such as città (C3 A0), passes in a UTF-8
// dump and in one that declares no charset, and stops in a latin1 dump,
// where the server reads its 0xA0 as a space.
func TestRunReadsAUTF8NameWithAnA0ByteByTheCharset(t *testing.T) {
	const (
		dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
		names    = "CREATE TABLE città (id int);\nINSERT INTO città VALUES (1);\n"
	)
	for _, c := range []struct {
		name, dump string
		stop       bool
	}{
		{"utf8mb4 passes", stopBase + names, false},
		{"no charset passes", dumpLine + stopUsersTable + stopUsersRow + names, false},
		{"latin1 stops", dumpLine + "/*!40101 SET NAMES latin1 */;\n" + stopUsersTable + stopUsersRow + names, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(c.dump), testutil.SeededReader("repro"))
			if c.stop {
				mustExit(t, r, 1)
				if !bytes.Contains(r.stderr, []byte("CREATE TABLE: a byte 0xA0 or 0xFF outside a string")) {
					t.Errorf("stderr lacks the stop:\n%s", r.stderr)
				}
				return
			}
			mustExit(t, r, 0)
			if !bytes.Contains(r.stdout, []byte("CREATE TABLE città (id int);")) {
				t.Errorf("the output lacks the table:\n%s", r.stdout)
			}
		})
	}
}
