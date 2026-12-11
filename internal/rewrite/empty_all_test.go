package rewrite_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// str is s as PHP's serialize() writes a string: its byte length.
func str(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }

// A rule with All empties every string under its path, whatever the
// shape there (M-003 D-44, uat F-87): the keys, class names, numbers,
// booleans, nulls, enums, and references stay, no element is added or
// removed, and each changed s: length is written again; a rule without
// All still fails closed on a shape other than a string.
func TestRewriteAllEmptiesEveryStringUnderItsPath(t *testing.T) {
	inner := `a:1:{i:0;s:3:"Ann";}`
	cases := []struct{ name, in, want string }{
		{"a string", `a:2:{s:1:"p";s:5:"Alice";s:1:"k";s:4:"kept";}`, `a:2:{s:1:"p";s:0:"";s:1:"k";s:4:"kept";}`},
		{"a list of strings, S: included",
			`a:2:{s:1:"p";a:3:{i:0;s:5:"Alice";i:1;S:3:"B\6fb";i:2;s:4:"Zoë";}s:1:"k";s:4:"kept";}`,
			`a:2:{s:1:"p";a:3:{i:0;s:0:"";i:1;s:0:"";i:2;s:0:"";}s:1:"k";s:4:"kept";}`},
		{"nested arrays and scalars",
			`a:1:{s:1:"p";a:2:{i:0;a:2:{s:8:"position";s:3:"Ann";s:6:"person";s:3:"Bob";}` +
				`i:1;a:6:{i:0;i:7;i:1;d:1.5;i:2;b:1;i:3;N;i:4;E:11:"Suit:Hearts";i:5;a:1:{i:0;a:1:{i:0;s:3:"Cat";}}}}}`,
			`a:1:{s:1:"p";a:2:{i:0;a:2:{s:8:"position";s:0:"";s:6:"person";s:0:"";}` +
				`i:1;a:6:{i:0;i:7;i:1;d:1.5;i:2;b:1;i:3;N;i:4;E:11:"Suit:Hearts";i:5;a:1:{i:0;a:1:{i:0;s:0:"";}}}}}`},
		{"an object",
			`a:1:{s:1:"p";O:8:"stdClass":2:{s:4:"name";s:3:"Ann";s:3:"age";i:30;}}`,
			`a:1:{s:1:"p";O:8:"stdClass":2:{s:4:"name";s:0:"";s:3:"age";i:30;}}`},
		{"references to a string",
			`a:2:{s:1:"k";s:5:"Alice";s:1:"p";a:2:{i:0;R:2;i:1;r:2;}}`,
			`a:2:{s:1:"k";s:0:"";s:1:"p";a:2:{i:0;R:2;i:1;r:2;}}`},
		{"a reference to its own list",
			`a:1:{s:1:"p";a:2:{i:0;s:3:"Ann";i:1;R:2;}}`,
			`a:1:{s:1:"p";a:2:{i:0;s:0:"";i:1;R:2;}}`},
		{"a string that holds a serialized value",
			`a:1:{s:1:"p";a:1:{i:0;` + str(inner) + `}}`,
			`a:1:{s:1:"p";a:1:{i:0;s:0:"";}}`},
		{"a double-serialized value", str(`a:1:{s:1:"p";` + inner + `}`), str(`a:1:{s:1:"p";a:1:{i:0;s:0:"";}}`)},
		{"no string under the path", `a:1:{s:1:"p";a:2:{i:0;i:1;i:1;N;}}`, `a:1:{s:1:"p";a:2:{i:0;i:1;i:1;N;}}`},
	}
	all := []rewrite.Rule{{Path: "p", All: true, Replace: func([]byte) []byte { return nil }}}
	for _, c := range cases {
		got, err := rewrite.Rewrite([]byte(c.in), all)
		if err != nil || string(got) != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	strict := []rewrite.Rule{{Path: "p", Replace: func([]byte) []byte { return nil }}}
	for _, c := range cases[1:6] {
		if got, err := rewrite.Rewrite([]byte(c.in), strict); !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("%s without All: %q, %v; want ErrUnreadable", c.name, got, err)
		}
	}
}
