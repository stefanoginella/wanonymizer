package rewrite_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// Q-022.AC-01, Q-022.AC-03 (D-11; risk: personal data stays in the
// output, P×I 9): by default, a number of any kind at the end of a rule's
// path makes the value unreadable; WholeNumber keeps one that is written
// in digits only, and AnyNumber each one, in a serialized and in a JSON
// value. A kept number keeps its bytes, and Replace still takes the
// strings of the path. An enum is no number.
func TestANumberAtTheEndOfAPathStaysOnlyWhereItsRuleAsksForIt(t *testing.T) {
	const none, whole, anyNum = rewrite.NoNumber, rewrite.WholeNumber, rewrite.AnyNumber
	for _, c := range []struct {
		number string
		json   bool
		from   rewrite.Numbers // the first Numbers that keeps it
	}{
		{"i:6;", false, whole},
		{"i:0;", false, whole},
		{"i:2015550142;", false, whole},
		{"d:6;", false, whole},
		{"i:-6;", false, anyNum},
		{"i:+6;", false, anyNum},
		{"d:6.5;", false, anyNum},
		{"d:.5;", false, anyNum},
		{"d:1.0E+25;", false, anyNum},
		{"d:NAN;", false, anyNum},
		{"d:-INF;", false, anyNum},
		{`E:7:"A:Rcnry";`, false, anyNum + 1},
		{"6", true, whole},
		{"0", true, whole},
		{"2015550142", true, whole},
		{"-6", true, anyNum},
		{"6.0", true, anyNum},
		{"6e2", true, anyNum},
	} {
		value := func(text string) string { return `a:2:{i:0;` + c.number + `i:1;s:3:"` + text + `";}` }
		rw := rewrite.Rewrite
		if c.json {
			value = func(text string) string { return `[ ` + c.number + ` ,"` + text + `"]` }
			rw = rewrite.RewriteJSON
		}
		for _, n := range []rewrite.Numbers{none, whole, anyNum} {
			got, err := rw([]byte(value("Ann")), []rewrite.Rule{{Path: "*", Numbers: n,
				Replace: func([]byte) []byte { return []byte("new") }}})
			switch {
			case n < c.from:
				if !errors.Is(err, rewrite.ErrUnreadable) {
					t.Errorf("%s with Numbers %d: %q, %v; want ErrUnreadable", c.number, n, got, err)
				}
			case err != nil || string(got) != value("new"):
				t.Errorf("%s with Numbers %d: %q, %v; want %q", c.number, n, got, err, value("new"))
			}
		}
	}
}

// Q-022.AC-01, Q-022.AC-03 (risk: personal data stays in the output, P×I
// 9): a rule that keeps numbers keeps no other shape: a path that goes on
// through a number, or that ends at an array or an object, still makes
// the value unreadable, and so does a number that a second rule, which
// does not ask for it, names too.
func TestARuleThatKeepsNumbersKeepsNoOtherShape(t *testing.T) {
	keep := func(old []byte) []byte { return old }
	any := func(path string) rewrite.Rule {
		return rewrite.Rule{Path: path, Numbers: rewrite.AnyNumber, Replace: keep}
	}
	for _, c := range []struct {
		name, php, json string
		rules           []rewrite.Rule
	}{
		{"through a number", `a:1:{s:1:"a";i:6;}`, `{"a":6}`, []rewrite.Rule{any("a.b")}},
		{"at an array", `a:1:{s:1:"a";a:1:{i:0;i:6;}}`, `{"a":[6]}`, []rewrite.Rule{any("a")}},
		{"at an object", `a:1:{s:1:"a";O:8:"stdClass":1:{s:1:"b";i:6;}}`, `{"a":{"b":6}}`, []rewrite.Rule{any("a")}},
		{"named by a second rule", `a:1:{s:1:"a";i:6;}`, `{"a":6}`, []rewrite.Rule{any("a"), {Path: "a", Replace: keep}}},
	} {
		if got, err := rewrite.Rewrite([]byte(c.php), c.rules); !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("%s, serialized: %q, %v; want ErrUnreadable", c.name, got, err)
		}
		if got, err := rewrite.RewriteJSON([]byte(c.json), c.rules); !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("%s, JSON: %q, %v; want ErrUnreadable", c.name, got, err)
		}
	}
}
