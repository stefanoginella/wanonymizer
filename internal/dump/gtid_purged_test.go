package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-67, D-41: the conditional comment of mysqldump's GTID_PURGED line
// passes inside a SET only in that form; any other conditional comment
// inside a SET still stops.
func TestReaderPassesOnlyTheGTIDPurgedFormOfAConditionalCommentInASet(t *testing.T) {
	for _, stmt := range []string{
		"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '', sql_mode='NO_BACKSLASH_ESCAPES';\n",
		"SET @@GLOBAL.GTID_PURGED=/*!80000 '+', @x = */ '';\n",
		"SET @@GLOBAL.GTID_PURGED=/*!99999 '+'*/ '';\n",
		"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ @x;\n",
		"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '' 'x';\n",
		"SET @@SESSION.GTID_PURGED=/*!80000 '+'*/ '';\n",
		"SET @x=/*!80000 '+'*/ '';\n",
		"SET sql_mode=/*!80000 '+'*/ 'NO_BACKSLASH_ESCAPES';\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			if e.Kind != "SET" || e.Line != 8 {
				t.Errorf("stop at line %d kind %q, want line 8 kind SET: %v", e.Line, e.Kind, e)
			}
		})
	}
	for _, stmt := range []string{
		"SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '3e11fa47-71ca-11e1-9e33-c80aa9429562:1-5';\n",
		"set @@global.gtid_purged = /*!80000 '+'*/ '';\n",
	} {
		t.Run("passes "+stmt, func(t *testing.T) {
			mustRead(t, []byte(stopBase+stmt))
		})
	}
}
