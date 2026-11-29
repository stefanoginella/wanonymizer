package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-70, D-37: a CREATE TEMPORARY TABLE hides the table of its name with
// columns that the run does not follow, so the run stops on it.
func TestReaderStopsOnACreateTemporaryTable(t *testing.T) {
	for _, stmt := range []string{
		"CREATE TEMPORARY TABLE `wp_users` (`user_email` varchar(100), `ID` bigint);\n",
		"create temporary table if not exists `x` (`a` int);\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "CREATE TABLE" || e.Line != 8 {
				t.Errorf("stop at line %d kind %q, want line 8 kind CREATE TABLE: %v", e.Line, e.Kind, e)
			}
		})
	}
}
