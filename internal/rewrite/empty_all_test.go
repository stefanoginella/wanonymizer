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

// M-007 record D-16 (F-12), risk "a rewritten value breaks the dump": an
// All rule on a recursive path takes each value of its property at any
// depth, in a serialized and in a JSON value: a string, or each string
// of a whole object or array there, a private property's and one inside
// a serialized string too, with each changed s: length written again.
// Keys, class names, and numbers stay, a number at the property makes
// nothing unreadable, and a string inside that another rule's path ends
// at takes that rule, though the All rule comes first.
func TestRewriteAllOnARecursivePathTakesEachValueOfItsProperty(t *testing.T) {
	rules := []rewrite.Rule{
		{Path: "**.pm", All: true, Replace: func([]byte) []byte { return nil }},
		{Path: "**.name", Replace: func([]byte) []byte { return []byte("Zoë Q") }},
	}
	inner := `a:1:{s:2:"pm";s:5:"pm_04";}`
	in := `a:4:{s:2:"pm";s:5:"pm_01";s:4:"data";a:3:{` +
		`s:2:"pm";O:8:"stdClass":3:{s:2:"id";s:5:"pm_02";s:4:"name";s:3:"Ann";s:3:"exp";i:12;}` +
		`s:4:"keep";s:3:"Bob";` +
		"s:4:\"more\";O:3:\"Foo\":1:{s:7:\"\x00Foo\x00pm\";a:2:{s:2:\"id\";s:5:\"pm_03\";i:0;i:5;}}}" +
		`s:1:"n";a:1:{s:2:"pm";i:5;}s:3:"ser";` + str(inner) + `}`
	want := `a:4:{s:2:"pm";s:0:"";s:4:"data";a:3:{` +
		`s:2:"pm";O:8:"stdClass":3:{s:2:"id";s:0:"";s:4:"name";s:6:"Zoë Q";s:3:"exp";i:12;}` +
		`s:4:"keep";s:3:"Bob";` +
		"s:4:\"more\";O:3:\"Foo\":1:{s:7:\"\x00Foo\x00pm\";a:2:{s:2:\"id\";s:0:\"\";i:0;i:5;}}}" +
		`s:1:"n";a:1:{s:2:"pm";i:5;}s:3:"ser";` + str(`a:1:{s:2:"pm";s:0:"";}`) + `}`
	got, err := rewrite.Rewrite([]byte(in), rules)
	if err != nil || string(got) != want {
		t.Errorf("serialized: %q, %v; want %q", got, err, want)
	}
	jin := `{"pm":"pm_01","data":{"pm":{"id":"pm_02","name":"Ann","exp":12,"cards":["c1",{"x":"y"}]},"keep":"Bob"},` +
		`"list":[{"pm":["pm_03",7,null]}],"n":{"pm":5}}`
	jwant := `{"pm":"","data":{"pm":{"id":"","name":"Zoë Q","exp":12,"cards":["",{"x":""}]},"keep":"Bob"},` +
		`"list":[{"pm":["",7,null]}],"n":{"pm":5}}`
	got, err = rewrite.RewriteJSON([]byte(jin), rules)
	if err != nil || string(got) != jwant {
		t.Errorf("JSON: %s, %v; want %s", got, err, jwant)
	}
}
