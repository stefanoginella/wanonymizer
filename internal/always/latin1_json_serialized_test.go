package always_test

import (
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/always"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-20: in a latin1 value, an entry inside a JSON value is
// read in UTF-8, and one inside a serialized value in its cp1252 bytes.
func TestReproAlwaysEntryInJSONAndSerializedInALatin1Value(t *testing.T) {
	g, err := pseudo.New(testutil.SeededReader("repro latin1"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("pseudo.New: %v", err)
	}
	r := always.New([]string{"Maison Éclat"}, g.Always)
	fUTF8, n := r.Replace([]byte("Maison Éclat"))
	if n != 1 {
		t.Fatalf("plain UTF-8: %d replaced", n)
	}
	fCP, n := r.ReplaceIn([]byte("Maison \xc9clat"), true)
	if n != 1 {
		t.Fatalf("plain latin1: %d replaced", n)
	}
	cases := []struct{ name, in, want string }{
		{"JSON in a latin1 value", `{"by":"Maison Éclat"}`, `{"by":"` + string(fUTF8) + `"}`},
		{"serialized in a latin1 value",
			fmt.Sprintf(`a:1:{s:1:"k";s:%d:"%s";}`, len("Maison \xc9clat"), "Maison \xc9clat"),
			fmt.Sprintf(`a:1:{s:1:"k";s:%d:"%s";}`, len(fCP), fCP)},
	}
	for _, c := range cases {
		got, n := r.ReplaceIn([]byte(c.in), true)
		if string(got) != c.want || n != 1 {
			t.Errorf("%s: got %q (%d), want %q (1)", c.name, got, n, c.want)
		}
	}
}
