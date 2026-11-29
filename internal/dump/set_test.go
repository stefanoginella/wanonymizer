package dump_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-01, D-23: a SET of sql_mode that turns on NO_BACKSLASH_ESCAPES or
// ANSI_QUOTES, in any spelling of the variable, or whose value is not a
// plain string or a saved mode, stops the run with kind SET and no
// value; the saves and restores that the dump tools write pass.
func TestReaderStopsOnASQLModeThatMovesStringEnds(t *testing.T) {
	stops := []string{
		"SET sql_mode = 'NO_BACKSLASH_ESCAPES';\n",
		"/*!50003 SET sql_mode = 'STRICT_TRANS_TABLES,no_backslash_escapes' */ ;\n",
		"SET @@sql_mode = 'ANSI_QUOTES';\n",
		"SET @@session.sql_mode := 'ANSI';\n",
		"SET SESSION SQL_MODE = \"POSTGRESQL\";\n",
		"SET GLOBAL sql_mode = 'ORACLE';\n",
		"SET sql_mode = 'NO_BACKSLASH_ESCAPES', @a = 1;\n",
		"SET @x = 1, sql_mode = 'ANSI_QUOTES';\n",
		// Not a plain string or a saved mode.
		"SET sql_mode = 4;\n",
		"SET sql_mode = ANSI;\n",
		"SET sql_mode = DEFAULT;\n",
		"SET sql_mode = _utf8mb4'ANSI_QUOTES';\n",
		"SET sql_mode = X'414e5349';\n",
		"SET sql_mode = 'ANSI' '_QUOTES';\n",
		"SET sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES');\n",
		"SET sql_mode = @@GLOBAL.sql_mode;\n",
		"SET sql_mode = 'NO\\_BACKSLASH_ESCAPES';\n",
		"SET sql_mode =;\n",
		// A user variable that holds a denied mode.
		"SET @m = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @m;\n",
		"SET @m = @@sql_mode;\nSET @m = CONCAT('ANSI', '_QUOTES');\nSET sql_mode = @M;\n",
		"SET @`m` = @@global.sql_mode;\nSET sql_mode = @m;\n",
		// D-36: a variable that the reader did not see assigned by a
		// top-level SET of a plain name, or saw assigned where it cannot
		// evaluate it.
		"SET sql_mode = @never_set;\n",
		"SET @`m` = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @m;\n",
		"SET @m = @@sql_mode;\nSET sql_mode = @`m`;\n",
		"SET @m = @@sql_mode;\nSET sql_mode = @'m';\n",
		"SET @m = @@sql_mode, @x.y = 'ANSI';\nSET sql_mode = @m;\n",
		"SET foreign_key_checks = (@m := 'NO_BACKSLASH_ESCAPES');\nSET sql_mode = @m;\n",
		"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET @m = 'ANSI_QUOTES';\n" +
			"SET @m = @@sql_mode;\nSET sql_mode = @m;\n",
		"DELIMITER ;;\nCREATE PROCEDURE `p`() BEGIN SELECT 'NO_BACKSLASH_ESCAPES' INTO @m; END;;\nDELIMITER ;\n" +
			"SET @m = @@sql_mode;\nSET sql_mode = @m;\n",
		"DELIMITER ;;\nCREATE PROCEDURE `p`() BEGIN PREPARE s FROM 'SET @m = 1'; EXECUTE s; END;;\nDELIMITER ;\n" +
			"SET @m = @@sql_mode;\nSET sql_mode = @m;\n",
	}
	for _, stmt := range stops {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "SET" {
				t.Errorf("kind %q, want SET: %v", e.Kind, e)
			}
			for _, w := range []string{"'", "@", "sql_mode ="} {
				if strings.Contains(e.Reason, w) {
					t.Errorf("reason %q holds a byte of the statement", e.Reason)
				}
			}
		})
	}

	passes := []string{
		"/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;\n" +
			"/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;\n",
		"/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;\n" +
			"/*!50003 SET sql_mode              = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES' */ ;\n" +
			"/*!50003 SET sql_mode              = @saved_sql_mode */ ;\n",
		"SET SQL_MODE = \"NO_AUTO_VALUE_ON_ZERO\";\n",
		"SET @@session.sql_mode = '';\n",
		"SET @m = @@SESSION.sql_mode;\nSET sql_mode = @m;\n",
		"SET @m := @@sql_mode;\nSET sql_mode = @m;\n",
	}
	for _, stmt := range passes {
		t.Run("passes "+stmt, func(t *testing.T) {
			mustRead(t, []byte(stopBase+stmt))
		})
	}
}

// F-13, D-11: a value of NAMES, CHARSET, CHARACTER SET, or
// character_set_client that is not one plain name, quoted name, plain
// string, or a saved charset stops the run, and so does DEFAULT, the
// server's global charset (F-86); the forms that the dump tools write
// pass.
func TestReaderStopsOnACharsetValueItCannotRead(t *testing.T) {
	for _, stmt := range []string{
		"SET CHARSET sjis;\n",
		"SET NAMES utf8mb4 COLLATE;\n",
		"SET NAMES utf8mb4 utf8mb4_bin;\n",
		"SET NAMES @c;\n",
		"SET character_set_client = @@character_set_results;\n",
		"SET @c = 'sjis';\nSET character_set_client = @c;\n",
		"SET @c = 0x736a6973;\nSET character_set_client = @c;\n",
		"SET NAMES DEFAULT;\n",
		"SET character_set_client = DEFAULT;\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if !strings.HasPrefix(e.Kind, "SET") {
				t.Errorf("kind %q, want a SET kind: %v", e.Kind, e)
			}
		})
	}
	for _, stmt := range []string{
		"SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;\n",
		"SET NAMES 'utf8mb4' COLLATE 'utf8mb4_bin', @a = 1;\n",
		"SET CHARSET `latin1`;\n",
		"/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;\n" +
			"/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;\n",
		"SET @c = 'utf8mb4';\nSET character_set_client = @c;\n",
	} {
		t.Run("passes "+stmt, func(t *testing.T) {
			mustRead(t, []byte(stopBase+stmt))
		})
	}
}
