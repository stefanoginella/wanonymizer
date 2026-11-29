package dump_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-68, D-38: a handler whose condition is a hex error code or MariaDB's
// +<code> and whose action is a BEGIN ... END block is valid; its END
// must not close the outer BEGIN.
func TestReaderPassesAHandlerWithACodeConditionAndABeginAction(t *testing.T) {
	for _, cond := range []string{"0x426", "+1062", "0x426, 1062", "1062, 0x427"} {
		t.Run(cond, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR " + cond + " BEGIN END; SELECT 1; END;;"
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}

// F-72, D-38: once DECLARE ... HANDLER FOR is read, a token of the
// condition list that is no condition form stops the run, with no value
// of the dump in the error, instead of a reading that can lose a block.
// Spaces and comments between the tokens of a condition stay allowed.
func TestReaderStopsOnAHandlerConditionItDoesNotRead(t *testing.T) {
	for _, cond := range []string{
		"'cnrhb'", "b'1'", "(1062)", "SQLSTATE 23000", "SQLSTATE VALUE cnrhb", "NOT cnrhb",
		"+ 0x426", "+cnrhb", "1062, ;", "-1062",
	} {
		t.Run(cond, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR " + cond + " BEGIN END; SELECT 1; END;;"
			res := readAll(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "CREATE PROCEDURE" || e.Reason != "a handler condition that the run does not read" {
				t.Errorf("stop kind %q reason %q, want the handler condition stop of CREATE PROCEDURE", e.Kind, e.Reason)
			}
			if strings.Contains(e.Error(), "cnrhb") {
				t.Errorf("the error holds a value of the dump: %v", e)
			}
		})
	}
	for _, cond := range []string{
		"/* a */ SQLSTATE -- b\n VALUE /* c */ '23000'", "+ /* a */ 1062", "NOT\tFOUND , 0x426",
	} {
		t.Run("passes "+cond, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR " + cond + " BEGIN END; SELECT 1; END;;"
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}
