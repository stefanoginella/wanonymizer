package dump_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-60, D-36: past 4096 recorded user variables a new one is not
// recorded, so a restore of sql_mode from it stops, even when the SET
// saved it from the session's own sql_mode, a value that a restore
// from a recorded variable trusts.
func TestReaderStopsOnARestoreFromASessionModeSavedPastTheLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString(stopBase)
	for i := 1; i <= 4096; i++ {
		fmt.Fprintf(&b, "SET @v%d = '';\n", i)
	}
	b.WriteString("SET @v4097 = @@SESSION.sql_mode;\nSET sql_mode = @v4097;\n")
	res := readAll(t, []byte(b.String()))
	var e *dump.Error
	if !errors.As(res.err, &e) {
		t.Fatalf("error = %v, want a stop", res.err)
	}
	if e.Kind != "SET" || e.Line != 8+4097 {
		t.Errorf("stop at line %d kind %q, want line %d kind SET: %v", e.Line, e.Kind, 8+4097, e)
	}
}
