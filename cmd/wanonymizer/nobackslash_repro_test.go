package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A trigger that mysqldump dumps under its own sql_mode with
// NO_BACKSLASH_ESCAPES: the server reads '\' as a one-byte string. The
// output must hold no original value of a users column, also on a
// failed run.
func TestNoBackslashEscapesTriggerRepro(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	anchor := []byte("--\n-- Table structure for table `wp_users`")
	i := bytes.Index(in, anchor)
	if i < 0 {
		t.Fatal("anchor not in fixture")
	}
	trigger := "/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;\n" +
		"/*!50003 SET sql_mode              = 'NO_BACKSLASH_ESCAPES' */ ;\n" +
		"DELIMITER ;;\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `acme_visits_slash` BEFORE INSERT ON `wp_acme_visits` FOR EACH ROW BEGIN\n" +
		"  SET NEW.visitor_email = REPLACE(NEW.visitor_email, '\\', '/');\n" +
		"END */;;\n" +
		"DELIMITER ;\n" +
		"/*!50003 SET sql_mode              = @saved_sql_mode */ ;\n\n"
	dump := append(append(append([]byte(nil), in[:i]...), trigger...), in[i:]...)
	t.Logf("trigger line: %q", "REPLACE(NEW.visitor_email, '\\', '/')")

	r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
	t.Logf("exit code: %d", r.code)
	t.Logf("stderr: %s", r.stderr)
	if j := bytes.Index(r.stdout, []byte("INSERT INTO `wp_users`")); j >= 0 {
		t.Logf("stdout at wp_users INSERT: %q", r.stdout[j:min(len(r.stdout), j+160)])
	}
	lines := strings.Split(strings.TrimRight(string(r.stdout), "\n"), "\n")
	t.Logf("last stdout line: %q", lines[len(lines)-1])
	for _, v := range []string{"rcnry_alice", "$P$Brcnry.alice.pass/01", "rcnry.alice@mail.test", "Rcnry Alice Display"} {
		if bytes.Contains(r.stdout, []byte(v)) {
			t.Errorf("stdout holds the original users value %q", v)
		}
	}
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
}
