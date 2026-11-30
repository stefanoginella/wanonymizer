package rewrite

import (
	"bytes"
	"errors"
	"testing"
)

// A ruled field path that meets its data in another shape than a string
// makes the value unreadable (D-05 fails closed), so the caller empties
// it; N and b hold no data and stay, as does a path the value lacks.
func TestImageMetaNonStringShapesRepro(t *testing.T) {
	empty := func([]byte) []byte { return nil }
	rules := []Rule{
		{Path: "image_meta.credit", Replace: empty},
		{Path: "image_meta.copyright", Replace: empty},
		{Path: "image_meta.caption", Replace: empty},
		{Path: "image_meta.title", Replace: empty},
		{Path: "image_meta.keywords.*", Replace: empty},
	}
	//nolint:gosec // G101: synthetic serialized values with canaries, not credentials
	shapes := map[string]string{
		"all three":        `a:1:{s:10:"image_meta";a:3:{s:6:"credit";a:1:{i:0;s:13:"CANARY-CREDIT";}s:8:"keywords";s:14:"CANARY-KEYWORD";s:5:"title";i:5551234567;}}`,
		"an array":         `a:1:{s:10:"image_meta";a:1:{s:6:"credit";a:1:{i:0;s:13:"CANARY-CREDIT";}}}`,
		"a plain string":   `a:1:{s:10:"image_meta";a:1:{s:8:"keywords";s:14:"CANARY-KEYWORD";}}`,
		"an int":           `a:1:{s:10:"image_meta";a:1:{s:5:"title";i:5551234567;}}`,
		"a float":          `a:1:{s:10:"image_meta";a:1:{s:5:"title";d:5551234567.5;}}`,
		"an int keyword":   `a:1:{s:10:"image_meta";a:1:{s:8:"keywords";a:1:{i:0;i:5551234567;}}}`,
		"an object credit": `a:1:{s:10:"image_meta";a:1:{s:6:"credit";O:8:"stdClass":1:{s:1:"n";s:13:"CANARY-CREDIT";}}}`,
	}
	for name, in := range shapes {
		out, err := Rewrite([]byte(in), rules)
		if !errors.Is(err, ErrUnreadable) {
			t.Errorf("%s: err %v, want ErrUnreadable; out %q", name, err, out)
		}
	}
	readable := map[string]string{
		"N and b":      `a:1:{s:10:"image_meta";a:2:{s:6:"credit";N;s:5:"title";b:0;}}`,
		"missing":      `a:1:{s:4:"file";s:5:"a.jpg";}`,
		"empty string": `a:1:{s:10:"image_meta";a:1:{s:8:"keywords";s:0:"";}}`,
	}
	for name, in := range readable {
		out, err := Rewrite([]byte(in), rules)
		if err != nil || !bytes.Equal(out, []byte(in)) {
			t.Errorf("%s: %q, %v; want the value as it is", name, out, err)
		}
	}
}
