package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// D-23: a sql_mode restored from a user variable that the reader did not
// see assigned must not let original users values through.
func TestUnseenVariableSQLModeLeakRepro(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	anchor := []byte("--\n-- Table structure for table `wp_users`")
	i := bytes.Index(in, anchor)
	if i < 0 {
		t.Fatal("anchor not in fixture")
	}
	for name, set := range map[string]string{
		"quoted name": "SET @'m' = 'NO_BACKSLASH_ESCAPES';\n",
		"nested :=":   "SET @a = (@m := 'NO_BACKSLASH_ESCAPES');\n",
	} {
		t.Run(name, func(t *testing.T) {
			trigger := "/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;\n" + set +
				"/*!50003 SET sql_mode              = @m */ ;\n" +
				"DELIMITER ;;\n" +
				"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `acme_visits_slash` BEFORE INSERT ON `wp_acme_visits` FOR EACH ROW BEGIN\n" +
				"  SET NEW.visitor_email = REPLACE(NEW.visitor_email, '\\', '/');\n" +
				"END */;;\n" +
				"DELIMITER ;\n" +
				"/*!50003 SET sql_mode              = @saved_sql_mode */ ;\n\n"
			dump := append(append(append([]byte(nil), in[:i]...), trigger...), in[i:]...)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			t.Logf("exit code: %d", r.code)
			for _, v := range []string{"rcnry_alice", "rcnry.alice@mail.test", "Rcnry Alice Display"} {
				if bytes.Contains(r.stdout, []byte(v)) {
					t.Errorf("stdout holds the original users value %q", v)
				}
			}
		})
	}
}
