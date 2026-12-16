package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-14, D-38: a word spelled begin that is not a BEGIN in keyword
// position, and an IF or a REPEAT that is a function, open no block, so a ";" after it still ends the body and a
// second statement in the DELIMITER chunk stops the run.
func TestReaderStopsOnAHiddenStatementAfterAWordBegin(t *testing.T) {
	const hidden = " INSERT INTO `wp_users` VALUES (2,'rcnry_hidden');;"
	for name, c := range map[string]struct{ chunk, kind string }{
		"a variable @begin": {"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET @begin = 1;" + hidden, "CREATE TRIGGER"},
		"a trigger named begin": {"CREATE TRIGGER begin BEFORE INSERT ON `x` FOR EACH ROW SET @y = 1;" + hidden,
			"CREATE TRIGGER"},
		"a column NEW.begin":      {"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET NEW.begin = 1;" + hidden, "CREATE TRIGGER"},
		"a parameter named begin": {"CREATE PROCEDURE `p`(IN begin INT) SELECT begin;" + hidden, "CREATE PROCEDURE"},
		"an event named begin":    {"CREATE EVENT begin ON SCHEDULE EVERY 1 DAY DO SET @y = 1;" + hidden, "CREATE EVENT"},
		"a function that returns begin": {"CREATE FUNCTION `f`() RETURNS int RETURN begin;" + hidden,
			"CREATE FUNCTION"},
		"a label named begin after its END": {"CREATE PROCEDURE `p`() begin: BEGIN SELECT 1; END begin;" + hidden,
			"CREATE PROCEDURE"},
		"an IF() function": {"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET NEW.a = IF(1, 2, 3);" + hidden,
			"CREATE TRIGGER"},
		"a REPEAT() function": {"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET NEW.a = REPEAT('x', 2);" + hidden,
			"CREATE TRIGGER"},
		"after a bare IF's END IF": {"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW IF 1 THEN SET NEW.a = 1; END IF;" + hidden,
			"CREATE TRIGGER"},
	} {
		t.Run(name, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+"DELIMITER ;;\n"+c.chunk+"\nDELIMITER ;\n"))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != c.kind {
				t.Errorf("kind %q, want %q: %v", e.Kind, c.kind, e)
			}
		})
	}
}
