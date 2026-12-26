package rewrite_test

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// Q-022.AC-01 (D-13; risk: personal data stays in the output, P×I 9): with
// Ruled, the walk after the rules hands over the leaves and keys inside
// the top-level elements that the first part of a path names, and no other
// one: by its name, by a pattern, by * for each, and in a list by its
// index; none for a recursive path. The keys of the top level stay, and so
// does a string that a rule names. It is the same in JSON and in
// serialized data, also where a string holds the serialized value.
func TestRuledHandsOverOnlyTheElementsThatAPathNames(t *testing.T) {
	const json = `{"ab":{"x":"old","old":"old"},"ac":["old",{"old":1}],"old":"old"}`
	const php = `a:3:{s:2:"ab";a:2:{s:1:"x";s:3:"old";s:3:"old";s:3:"old";}s:2:"ac";a:2:{i:0;s:3:"old";i:1;a:1:{s:3:"old";i:1;}}s:3:"old";s:3:"old";}`
	const list = `["old",{"x":"old","y":"old"}]`
	const phpList = `a:2:{i:0;s:3:"old";i:1;a:2:{s:1:"x";s:3:"old";s:1:"y";s:3:"old";}}`
	change := func(old []byte) []byte { return bytes.ReplaceAll(old, []byte("old"), []byte("new")) }
	for _, c := range []struct{ name, path, in, want string }{
		{"a name", "ab.x", json, `{"ab":{"x":"rule","new":"new"},"ac":["old",{"old":1}],"old":"old"}`},
		{"a name, serialized", "ab.x", php, `a:3:{s:2:"ab";a:2:{s:1:"x";s:4:"rule";s:3:"new";s:3:"new";}s:2:"ac";a:2:{i:0;s:3:"old";i:1;a:1:{s:3:"old";i:1;}}s:3:"old";s:3:"old";}`},
		{"a name that the value lacks", "zz.x", json, json},
		{"a path that ends in no string of its element", "ac.7.x", json, `{"ab":{"x":"old","old":"old"},"ac":["new",{"new":1}],"old":"old"}`},
		{"a pattern", "a*.x", `{"ab":{"x":"old","y":"old"},"b":["old"]}`, `{"ab":{"x":"rule","y":"new"},"b":["old"]}`},
		{"a pattern, serialized", "a*.x", `a:2:{s:2:"ab";a:1:{s:1:"y";s:3:"old";}s:1:"b";s:3:"old";}`, `a:2:{s:2:"ab";a:1:{s:1:"y";s:3:"new";}s:1:"b";s:3:"old";}`},
		{"each element", "*.x", `{"ab":{"x":"old","y":"old"},"old":["old"]}`, `{"ab":{"x":"rule","y":"new"},"old":["new"]}`},
		{"each element, serialized", "*.x", `a:1:{s:3:"old";a:1:{s:1:"y";s:3:"old";}}`, `a:1:{s:3:"old";a:1:{s:1:"y";s:3:"new";}}`},
		{"an index of a list", "1.x", list, `["old",{"x":"rule","y":"new"}]`},
		{"an index of a list, serialized", "1.x", phpList, `a:2:{i:0;s:3:"old";i:1;a:2:{s:1:"x";s:4:"rule";s:1:"y";s:3:"new";}}`},
		{"a recursive path", "**.x", json, `{"ab":{"x":"rule","old":"old"},"ac":["old",{"old":1}],"old":"old"}`},
		{"a value that a string holds", "ab.x", `s:57:"a:2:{s:2:"ab";a:1:{s:1:"y";s:3:"old";}s:1:"b";s:3:"old";}";`,
			`s:57:"a:2:{s:2:"ab";a:1:{s:1:"y";s:3:"new";}s:1:"b";s:3:"old";}";`},
	} {
		t.Run(c.name, func(t *testing.T) {
			rw := rewrite.RewriteWith
			if c.in[0] == '{' || c.in[0] == '[' {
				rw = rewrite.RewriteJSONWith
			}
			got, err := rw([]byte(c.in), []rewrite.Rule{{Path: c.path, Replace: func([]byte) []byte { return []byte("rule") }}},
				rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte { return change(old) }, Key: change, Ruled: true})
			if err != nil || string(got) != c.want {
				t.Errorf("got  %s, %v\nwant %s", got, err, c.want)
			}
		})
	}
}
