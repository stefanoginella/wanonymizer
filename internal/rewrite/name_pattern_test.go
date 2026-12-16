package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// M-008 D-26: a path whose last part is a key-name pattern (*_license)
// names each string key or property of its level whose name fits, in a
// serialized and in a JSON value; a key that does not fit, and a list's
// integer key, keep their strings.
func TestAKeyNamePatternNamesEachKeyThatFits(t *testing.T) {
	gone := func([]byte) []byte { return []byte("") }
	for _, c := range []struct{ name, in, want string }{
		{"serialized",
			`a:4:{s:9:"a_license";s:1:"x";s:9:"b_license";s:1:"y";s:9:"license_c";s:1:"z";i:7;s:1:"w";}`,
			`a:4:{s:9:"a_license";s:0:"";s:9:"b_license";s:0:"";s:9:"license_c";s:1:"z";i:7;s:1:"w";}`},
	} {
		got, err := rewrite.Rewrite([]byte(c.in), []rewrite.Rule{{Path: "*_license", Replace: gone}})
		if err != nil || string(got) != c.want {
			t.Errorf("%s: %s, %v; want %s", c.name, got, err, c.want)
		}
	}
	in := `{"s":{"a_license":"x","license_c":"z"},"l":["q"]}`
	got, err := rewrite.RewriteJSON([]byte(in), []rewrite.Rule{{Path: "s.*_license", Replace: gone}})
	if want := `{"s":{"a_license":"","license_c":"z"},"l":["q"]}`; err != nil || string(got) != want {
		t.Errorf("json: %s, %v; want %s", got, err, want)
	}
}
