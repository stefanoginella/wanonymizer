package rewrite_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// A * path part names the elements of a list, which WordPress writes
// with integer keys. An element of a string key holds data in its key,
// which no rule reads: the value is unreadable, so the caller empties
// it (F-82, D-05 fails closed).
func TestRewriteStarOverStringKeyIsUnreadable(t *testing.T) {
	empty := func([]byte) []byte { return nil }
	cases := map[string]struct {
		path, value string
	}{
		"site_admins keyed by login": {"*", `a:1:{s:12:"CANARY-ADMN3";s:3:"yes";}`},
		"S: key":                     {"*", `a:1:{S:12:"CANARY-ADMN3";s:3:"yes";}`},
		"string key after an int":    {"*", `a:2:{i:0;s:5:"admin";s:12:"CANARY-ADMN3";s:3:"yes";}`},
		"keywords keyed by word": {"image_meta.keywords.*",
			`a:1:{s:10:"image_meta";a:1:{s:8:"keywords";a:1:{s:14:"CANARY-KEYWORD";b:1;}}}`},
		"object under *": {"*", `O:8:"stdClass":1:{s:12:"CANARY-ADMN3";s:3:"yes";}`},
		"double-serialized": {"*",
			`s:36:"a:1:{s:12:"CANARY-ADMN3";s:3:"yes";}";`},
	}
	for name, c := range cases {
		rules := []rewrite.Rule{{Path: c.path, Replace: empty}}
		out, err := rewrite.Rewrite([]byte(c.value), rules)
		if !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("%s: err %v, want ErrUnreadable; out %q", name, err, out)
		}
	}
	// A list of integer keys stays readable, and a named part matches a
	// string key as before.
	readable := map[string]struct{ path, value, want string }{
		"integer keys": {"*", `a:2:{i:0;s:5:"admin";i:1;s:4:"root";}`, `a:2:{i:0;s:0:"";i:1;s:0:"";}`},
		"named key":    {"a.b", `a:1:{s:1:"a";a:1:{s:1:"b";s:1:"x";}}`, `a:1:{s:1:"a";a:1:{s:1:"b";s:0:"";}}`},
		"empty list":   {"*", `a:0:{}`, `a:0:{}`},
	}
	for name, c := range readable {
		out, err := rewrite.Rewrite([]byte(c.value), []rewrite.Rule{{Path: c.path, Replace: empty}})
		if err != nil || !bytes.Equal(out, []byte(c.want)) {
			t.Errorf("%s: %q, %v; want %q", name, out, err, c.want)
		}
	}
}
