package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// WordPress's maybe_unserialize() unserializes trim($data) once
// is_serialized() takes the trimmed data, so whitespace around a
// serialized value is read fine by get_option/get_site_option.
func TestRewriteReadsWhitespaceAroundSerializedValue(t *testing.T) {
	cases := map[string]struct{ value, path string }{
		"inner trailing newline": {"s:23:\"a:1:{i:0;s:5:\"admin\";}\n\";", "*"},
		"outer trailing newline": {"a:1:{i:0;s:5:\"admin\";}\n", "*"},
		"outer leading space":    {" a:1:{i:0;s:5:\"admin\";}", "*"},
	}
	for name, c := range cases {
		rules := []rewrite.Rule{{Path: c.path, Replace: func(old []byte) []byte { return []byte("x") }}}
		_, err := rewrite.Rewrite([]byte(c.value), rules)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
