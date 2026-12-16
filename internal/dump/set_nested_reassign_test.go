package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-69, D-36, D-41: a nested := in a SET's value taints every variable,
// so a variable saved from the session's sql_mode or charset, then
// reassigned through a nested :=, no longer restores it.
func TestReaderStopsOnARestoreAfterANestedReassign(t *testing.T) {
	for name, stmt := range map[string]string{
		"sql_mode": "SET @OLD_SQL_MODE=@@SQL_MODE;\nSET @x = (@OLD_SQL_MODE := 'ANSI_QUOTES');\nSET SQL_MODE=@OLD_SQL_MODE;\n",
		"charset":  "SET @c = @@character_set_client;\nSET @x = (@c := 'sjis');\nSET character_set_client = @c;\n",
	} {
		t.Run(name, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "SET" || e.Line != 10 {
				t.Errorf("stop at line %d kind %q, want line 10 kind SET: %v", e.Line, e.Kind, e)
			}
		})
	}
}
