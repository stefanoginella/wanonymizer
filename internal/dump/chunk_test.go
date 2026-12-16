package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-14: under a delimiter other than ";", a statement without rows that
// holds a top-level ";" followed by more than spaces and comments
// before the delimiter stops the run, so a second statement cannot pass
// as its bytes; a ";" inside the BEGIN ... END body of a trigger, a
// routine, or an event is the body's.
func TestReaderStopsOnASecondStatementInADelimiterChunk(t *testing.T) {
	const hidden = "INSERT INTO `wp_users` VALUES (2,'rcnry_hidden')"
	for _, c := range []struct {
		name, chunk, kind string
	}{
		{"SET", "SET @x = 1; " + hidden + ";;", "SET"},
		{"COMMIT", "COMMIT; " + hidden + ";;", "COMMIT"},
		{"LOCK TABLES", "LOCK TABLES `wp_users` WRITE;\n" + hidden + ";;", "LOCK TABLES"},
		{"TRUNCATE", "TRUNCATE TABLE `wp_users`; " + hidden + ";;", "TRUNCATE"},
		{"USE", "USE `db`;" + hidden + ";;", "USE"},
		{"DROP TABLE", "DROP TABLE IF EXISTS `x`; " + hidden + ";;", "DROP TABLE"},
		{"ALTER TABLE", "ALTER TABLE `x` ADD KEY (`a`); " + hidden + ";;", "ALTER TABLE"},
		{"CREATE TABLE", "CREATE TABLE `x` (`a` int); " + hidden + ";;", "CREATE TABLE"},
		{"CREATE VIEW", "CREATE VIEW `v` AS select 1; " + hidden + ";;", "CREATE VIEW"},
		{"a word after the ;", "SET @x = 1; rcnry;;", "SET"},
		{"a */ after the ;", "/*!50003 SET @x = 1; */;;", "SET"},
		{"a trigger without BEGIN", "CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET @y = 1; " + hidden + ";;",
			"CREATE TRIGGER"},
		{"a trigger in conditional comments", "/*!50003 CREATE*/ /*!50003 TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET @y = 1 */; " +
			hidden + ";;", "CREATE TRIGGER"},
		{"after the END of a body", "CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW BEGIN SET @y = 1; END; " + hidden + ";;",
			"CREATE TRIGGER"},
		{"after the */ of a body", "/*!50003 CREATE*/ /*!50003 TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW BEGIN SET @y = 1; */; " +
			hidden + ";;", "CREATE TRIGGER"},
		{"after a CASE expression's END", "CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW " +
			"SET @y = CASE WHEN 1 THEN 2 ELSE 3 END; " + hidden + ";;", "CREATE TRIGGER"},
		{"a $$ delimiter", "SET @x = 1; " + hidden + "$$", "SET"},
	} {
		t.Run(c.name, func(t *testing.T) {
			delim := ";;"
			if c.name == "a $$ delimiter" {
				delim = "$$"
			}
			res := readAll(t, []byte(stopBase+"DELIMITER "+delim+"\n"+c.chunk+"\nDELIMITER ;\n"))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != c.kind {
				t.Errorf("kind %q, want %q: %v", e.Kind, c.kind, e)
			}
		})
	}

	for _, chunk := range []string{
		"SET @x = 1;;",
		"SET @x = 1; -- a comment\n /* and another */ ;;",
		"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW BEGIN\n  IF NEW.a IS NULL THEN\n    SET NEW.a = 1;\n  END IF;\n" +
			"  l: LOOP\n    LEAVE l;\n  END LOOP l;\n  WHILE 0 DO SET @a = 1; END WHILE;\n  REPEAT SET @a = 1; UNTIL 1 END REPEAT;\n" +
			"  CASE NEW.a WHEN 1 THEN SET @b = 1; ELSE SET @b = 2; END CASE;\n" +
			"  SET @c = CASE WHEN NEW.a THEN 1 END;\n  BEGIN SET @d = 1; END;\nEND;;",
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW BEGIN\n" +
			"  SET NEW.a = 1;\nEND */;;",
		"CREATE PROCEDURE `p`() BEGIN SELECT 1; SELECT 2; END;;",
		"CREATE EVENT `e` ON SCHEDULE EVERY 1 DAY DO BEGIN DELETE FROM `x`; END;;",
		"CREATE FUNCTION `f`() RETURNS int DETERMINISTIC RETURN 1;;",
	} {
		t.Run("passes "+chunk, func(t *testing.T) {
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}
