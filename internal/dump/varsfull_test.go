package dump_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// D-23 fail-closed limit: once 4096 user variables are recorded, an
// unrecorded variable is unknown, not a never-set NULL, so a restore
// of sql_mode from it stops the run.
func TestReaderStopsOnAnUnrecordedVariableAfterTheLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString(stopBase)
	for i := 1; i <= 4096; i++ {
		fmt.Fprintf(&b, "SET @v%d = '';\n", i)
	}
	b.WriteString("SET @v4097 = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @v4097;\n")
	res := readAll(t, []byte(b.String()))
	var e *dump.Error
	if !errors.As(res.err, &e) {
		t.Fatalf("error = %v, want a stop", res.err)
	}
	if e.Kind != "SET" {
		t.Errorf("kind %q, want SET: %v", e.Kind, e)
	}
}

// D-23 fail-closed limit: a variable whose name is longer than MySQL's
// 64 characters is not followed, so a restore of sql_mode from it stops
// the run, even when the SET gave it a readable mode.
func TestReaderStopsOnARestoreFromAVariableWithATooLongName(t *testing.T) {
	long := strings.Repeat("v", 65)
	res := readAll(t, []byte(stopBase+"SET @"+long+" = '';\nSET sql_mode = @"+long+";\n"))
	var e *dump.Error
	if !errors.As(res.err, &e) {
		t.Fatalf("error = %v, want a stop", res.err)
	}
	if e.Kind != "SET" {
		t.Errorf("kind %q, want SET: %v", e.Kind, e)
	}
}
