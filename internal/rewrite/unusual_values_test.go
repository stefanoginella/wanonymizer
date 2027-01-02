package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// For PHP, a reference and its target are the same thing. So a field that is
// a reference would still show its text when only the field itself changes.
//
// M-004.AC-04
func TestFieldWithAnUnusualFormChangesToo(t *testing.T) {
	cases := []struct{ name, path, value, want string }{
		{
			"reference to a text", "b",
			`a:3:{s:1:"a";s:6:"Vlasta";s:1:"b";R:2;s:1:"c";s:1:"x";}`,
			`a:3:{s:1:"a";s:5:"Rosé";s:1:"b";R:2;s:1:"c";s:1:"x";}`,
		},
		{
			"the same object again", "b.name",
			`a:2:{s:1:"a";O:8:"stdClass":2:{s:4:"name";s:6:"Vlasta";s:3:"job";s:1:"x";}s:1:"b";r:2;}`,
			`a:2:{s:1:"a";O:8:"stdClass":2:{s:4:"name";s:5:"Rosé";s:3:"job";s:1:"x";}s:1:"b";r:2;}`,
		},
		{
			"object that holds itself", "a",
			`a:2:{s:1:"a";O:8:"stdClass":2:{s:4:"self";r:2;s:4:"name";s:6:"Vlasta";}s:1:"b";s:1:"x";}`,
			`a:2:{s:1:"a";O:8:"stdClass":2:{s:4:"self";r:2;s:4:"name";s:5:"Rosé";}s:1:"b";s:1:"x";}`,
		},
		{
			"key that comes two times", "url",
			`a:2:{s:3:"url";s:1:"a";s:3:"url";s:1:"b";}`,
			`a:2:{s:3:"url";s:5:"Rosé";s:3:"url";s:5:"Rosé";}`,
		},
		{
			"texts with escapes", "a",
			`a:2:{S:1:"\61";S:6:"Vl\61sta";s:1:"b";S:1:"\5c";}`,
			`a:2:{S:1:"\61";s:5:"Rosé";s:1:"b";S:1:"\5c";}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := rewrite.Serialized(c.value, false, []rewrite.Field{{Path: c.path, Change: rose}})
			if err != nil || got != c.want {
				t.Errorf("the new value is\n%q with the error %v, want\n%q", got, err, c.want)
			}
		})
	}
}

// M-004.AC-04
func TestListsInsideEachOtherAreReadUpToTheLimitOfPHP(t *testing.T) {
	lists := func(n int) string { return strings.Repeat(`a:1:{i:0;`, n) + `N;` + strings.Repeat(`}`, n) }

	if got, err := rewrite.Serialized(lists(4096), false, nil); err != nil || got != lists(4096) {
		t.Errorf("4096 lists became %.50q with the error %v, want them unchanged", got, err)
	}
	if _, err := rewrite.Serialized(lists(4097), false, nil); !errors.Is(err, rewrite.ErrNotReadable) {
		t.Errorf("4097 lists: the error is %v, want %v", err, rewrite.ErrNotReadable)
	}
}
