package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// M-004.AC-05 (F-05): the string keys of a serialized array and the
// property names of a JSON object are swept too, and the value keeps
// its structure: a new key that equals another key of its level, or
// that PHP would read as an integer key, takes a suffix ~2, ~3, and so
// on; integer keys and the properties of an object stay; each changed
// key's s: length is written again; and the leaves under a key keep its
// old name in their path.
func TestWalkKeepsTheKeysOfALevelDistinctWhenItChangesThem(t *testing.T) {
	repl := map[string]string{"jo@a.io": "x", "8.8.4.4": "x", "c": "7", "é": "x"}
	key := func(old []byte) []byte {
		if v, ok := repl[string(old)]; ok {
			return []byte(v)
		}
		return old
	}
	var paths [][]string
	leaf := func(path []string, old []byte) []byte {
		paths = append(paths, append([]string(nil), path...))
		return old
	}
	for _, c := range []struct {
		name, in, want string
		json           bool
	}{
		{"serialized", `a:4:{s:7:"jo@a.io";i:1;s:7:"8.8.4.4";s:1:"v";s:1:"c";i:3;i:9;s:1:"w";}`,
			`a:4:{s:1:"x";i:1;s:3:"x~2";s:1:"v";s:3:"7~2";i:3;i:9;s:1:"w";}`, false},
		{"serialized, an unchanged key of the new name", `a:2:{s:1:"x";i:1;s:7:"jo@a.io";i:2;}`,
			`a:2:{s:1:"x";i:1;s:3:"x~2";i:2;}`, false},
		{"serialized object properties", `O:1:"A":1:{s:7:"jo@a.io";i:1;}`, `O:1:"A":1:{s:7:"jo@a.io";i:1;}`, false},
		{"JSON", `{"jo@a.io":1, "8.8.4.4":{"v":"s"},"c":2}`, `{"x":1, "x~2":{"v":"s"},"7~2":2}`, true},
		{"JSON with escapes", `{"é":1,"k":"s"}`, `{"x":1,"k":"s"}`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			paths = nil
			walk := rewrite.WalkWith
			if c.json {
				walk = rewrite.WalkJSONWith
			}
			got, err := walk([]byte(c.in), rewrite.Visitor{Leaf: leaf, Key: key})
			if err != nil || string(got) != c.want {
				t.Errorf("%s: %q, %v; want %q", c.in, got, err, c.want)
			}
		})
	}
	paths = nil
	if _, err := rewrite.WalkJSONWith([]byte(`{"8.8.4.4":{"v":"s"}}`), rewrite.Visitor{Leaf: leaf, Key: key}); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || len(paths[0]) != 2 || paths[0][0] != "8.8.4.4" || paths[0][1] != "v" {
		t.Errorf("leaf paths %q, want [[8.8.4.4 v]]: a leaf keeps its key's old name", paths)
	}
}
