package anonymize

import (
	"encoding/json"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-11: one string leaf inside a swept JSON value that looks serialized
// but cannot be read must not empty the whole JSON value (AC-05: every
// swept JSON value parses to the same structure with only the detected
// strings changed).
func TestSweepJSONWithUnreadableSerializedLeafKeepsJSON(t *testing.T) {
	gen, err := pseudo.New(testutil.SeededReader("f11"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	sw := sweep.New(gen)
	in := []byte(`{"msg":"a:1:{}","mail":"bob@realmail.org"}`)
	out, _, ok := sweepValue(sw, in, place{name: "note"})
	if !ok {
		t.Fatalf("sweepValue(%s) ok=false: the whole JSON value is emptied", in)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("output %q is not JSON: %v", out, err)
	}
	if len(m) != 2 {
		t.Fatalf("structure changed: %q", out)
	}
}
