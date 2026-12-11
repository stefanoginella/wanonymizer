package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// handlerHeads holds a DECLARE ... HANDLER FOR head of each condition
// form and each handler kind.
var handlerHeads = []string{
	"DECLARE CONTINUE HANDLER FOR SQLSTATE '23000'",
	"DECLARE CONTINUE HANDLER FOR SQLSTATE VALUE '23000'",
	"DECLARE CONTINUE HANDLER FOR 1062",
	"DECLARE CONTINUE HANDLER FOR 0x426",
	"DECLARE CONTINUE HANDLER FOR +1062",
	"DECLARE CONTINUE HANDLER FOR `dup_key`",
	"DECLARE CONTINUE HANDLER FOR dup_key",
	"DECLARE CONTINUE HANDLER FOR NOT FOUND",
	"DECLARE CONTINUE HANDLER FOR 1062, SQLWARNING",
	"DECLARE CONTINUE HANDLER FOR 0x426, 1062",
	"DECLARE CONTINUE HANDLER FOR 1062, 0x427",
	"DECLARE CONTINUE HANDLER FOR +1062, SQLEXCEPTION",
	"DECLARE EXIT HANDLER FOR SQLEXCEPTION",
	"DECLARE UNDO HANDLER FOR SQLWARNING",
}

// F-74, F-68, D-38: each condition form of a handler head must be read,
// so that the handler's BEGIN ... END action does not close the outer
// BEGIN.
func TestReaderPassesHandlerConditionForms(t *testing.T) {
	for _, head := range handlerHeads {
		t.Run(head, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN " + head + " BEGIN END; SELECT 1; END;;"
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}

// F-74, F-72, D-38: a handler's action is a statement, so each compound
// statement as the action opens a block that its END form closes.
func TestReaderPassesHandlerCompoundActions(t *testing.T) {
	for _, action := range []string{
		"CASE 1 WHEN 1 THEN SET @x = 1; END CASE;",
		"LOOP SET @x = 1; END LOOP;",
		"WHILE 0 DO SET @x = 1; END WHILE;",
		"REPEAT SET @x = 1; UNTIL 1 END REPEAT;",
		"h: BEGIN SET @x = 1; END h;",
	} {
		t.Run(action, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR SQLEXCEPTION " + action + " SELECT 1; END;;"
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}

// F-74, F-72, D-38: after a body whose handler of any condition form
// has a CASE action, a hidden statement before the delimiter stops.
func TestReaderStopsOnAStatementAfterAHandlerOfEachConditionForm(t *testing.T) {
	const hidden = "INSERT INTO `wp_users` VALUES (2,'rcnrc_hidden')"
	for _, head := range handlerHeads {
		t.Run(head, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN " + head + " CASE 1 WHEN 1 THEN SET @x = 1; END CASE; END; " + hidden + ";;"
			res := readAll(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "CREATE PROCEDURE" || e.Reason != "a second statement before the delimiter" {
				t.Errorf("stop kind %q reason %q, want the chunk stop of CREATE PROCEDURE", e.Kind, e.Reason)
			}
		})
	}
}
