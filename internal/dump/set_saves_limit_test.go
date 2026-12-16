package dump_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-87, D-36 fail-closed limit: the user variables of one SET take their
// values at its end, and past 4096 assignments in one SET no restore
// from any variable passes, so the reader holds no more of them.
func TestReaderStopsOnARestoreAfterASetOfTooManyVariables(t *testing.T) {
	var b strings.Builder
	b.WriteString(stopBase + "SET @v0 = ''")
	for i := 1; i <= 4096; i++ {
		fmt.Fprintf(&b, ", @v%d = ''", i)
	}
	b.WriteString(";\nSET sql_mode = @v0;\n")
	res := readAll(t, []byte(b.String()))
	var e *dump.Error
	if !errors.As(res.err, &e) {
		t.Fatalf("error = %v, want a stop", res.err)
	}
	if e.Kind != "SET" || e.Line != 9 {
		t.Errorf("stop at line %d kind %q, want line 9 kind SET: %v", e.Line, e.Kind, e)
	}
}
