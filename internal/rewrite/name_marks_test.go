package rewrite_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// Q-019.AC-03 (risk: personal data stays in the output): a walk tells the
// visitor, before each string, the mark of the string's name and the marks
// of all the names around it, those after it included, the same in a
// serialized and a JSON value. A string of a list gets those of the list,
// and one of a list inside a list, or in an array of its own, does not. A
// string that a rule names is no leaf, but its name counts.
func TestWalkGivesEachStringTheMarksOfItsNameAndItsGroup(t *testing.T) {
	bits := map[string]uint8{"a": 1, "b": 2, "c": 4, "ruled": 8}
	ruled := []rewrite.Rule{{Path: "ruled", Replace: func([]byte) []byte { return []byte("new") }}}
	for _, c := range []struct {
		name, serialized, json string
		rules                  []rewrite.Rule
		want                   map[string]string // own/group by the string
	}{
		{"the names after a string count", `a:3:{s:1:"a";s:1:"x";s:1:"z";s:1:"y";s:1:"b";i:1;}`,
			`{"a":"x","z":"y","b":1}`, nil, map[string]string{"x": "1/3", "y": "0/3"}},
		{"a group inside a group is one of its own", `a:3:{s:1:"a";a:1:{s:1:"b";s:1:"x";}s:1:"z";a:1:{s:1:"z";s:1:"y";}s:1:"c";s:1:"w";}`,
			`{"a":{"b":"x"},"z":{"z":"y"},"c":"w"}`, nil, map[string]string{"x": "2/2", "y": "0/0", "w": "4/5"}},
		{"a list", `a:2:{s:1:"a";a:3:{i:0;s:1:"x";i:1;a:1:{i:0;s:1:"y";}i:2;s:1:"w";}s:1:"b";s:1:"v";}`,
			`{"a":["x",["y"],"w"],"b":"v"}`, nil, map[string]string{"x": "1/3", "y": "0/0", "w": "1/3", "v": "2/3"}},
		{"a list whose keys have a gap", `a:2:{s:1:"a";a:2:{i:3;s:1:"x";i:7;s:1:"y";}s:1:"b";i:1;}`,
			`{"a":{"3":"x","7":"y"},"b":1}`, nil, map[string]string{"x": "1/3", "y": "1/3"}},
		{"integer keys beside a name are no list", `a:2:{s:1:"a";a:2:{i:0;s:1:"x";s:1:"c";s:1:"y";}s:1:"b";i:1;}`,
			`{"a":{"0":"x","c":"y"},"b":1}`, nil, map[string]string{"x": "0/4", "y": "4/4"}},
		{"a list of groups", `a:2:{i:0;a:2:{s:1:"a";s:1:"x";s:1:"b";i:1;}i:1;s:1:"y";}`,
			`[{"a":"x","b":1},"y"]`, nil, map[string]string{"x": "1/3", "y": "0/0"}},
		{"a ruled string", `a:2:{s:1:"a";s:1:"x";s:5:"ruled";s:1:"r";}`,
			`{"a":"x","ruled":"r"}`, ruled, map[string]string{"x": "1/9"}},
	} {
		for form, value := range map[string]string{"serialized": c.serialized, "JSON": c.json} {
			got := map[string]string{}
			var own, group uint8
			v := rewrite.Visitor{
				Mark:   func(name []byte) uint8 { return bits[string(name)] },
				Marked: func(h rewrite.Holder) { own, group = h.Own, h.Group },
				Leaf: func(_ []string, old []byte) []byte {
					got[string(old)] = fmt.Sprintf("%d/%d", own, group)
					return old
				},
			}
			rewriteWith := rewrite.RewriteWith
			if form == "JSON" {
				rewriteWith = rewrite.RewriteJSONWith
			}
			if _, err := rewriteWith([]byte(value), c.rules, v); err != nil {
				t.Fatalf("%s, %s: %v", c.name, form, err)
			}
			if !maps.Equal(got, c.want) {
				t.Errorf("%s, %s: marks %v, want %v", c.name, form, got, c.want)
			}
		}
	}
}
