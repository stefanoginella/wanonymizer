package rewrite_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// M-008.AC-05 (risk: a rewritten value breaks the dump, P×I 6): an All
// rule with the empty path takes every string of a serialized or JSON
// value, a form entry's, with the keys of its levels, a JSON array's
// index included (a Fluent Forms repeater cell, a WPForms value_raw
// file), so the run types each by where it sits; a rule whose path ends
// at a string still takes it first; and the value keeps its structure,
// its s: lengths and escapes written again.
func TestAnAllRuleWithTheEmptyPathTakesEveryStringWithItsKeys(t *testing.T) {
	for _, c := range []struct {
		name, in, want, keys string
		json                 bool
	}{
		{"JSON", `{"names":{"first":"Ann"},"kids":[["Kid","7"],["Bo","9"]],"n":3,"cap":"tok\/1"}`,
			`{"names":{"first":"ANN"},"kids":[["KID","7"],["BO","9"]],"n":3,"cap":"-"}`,
			"names/first kids/0/0 kids/0/1 kids/1/0 kids/1/1", true},
		{"serialized", `a:2:{s:3:"1.3";s:3:"Ann";s:4:"list";a:1:{i:0;a:1:{s:5:"Child";s:2:"Bo";}}}`,
			`a:2:{s:3:"1.3";s:3:"ANN";s:4:"list";a:1:{i:0;a:1:{s:5:"Child";s:2:"BO";}}}`,
			"1.3 list/0/Child", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var keys []string
			rules := []rewrite.Rule{
				{Path: "cap", Replace: func([]byte) []byte { return []byte("-") }},
				{All: true, Keys: func(k []string) { keys = append(keys, strings.Join(k, "/")) },
					Replace: func(old []byte) []byte { return []byte(strings.ToUpper(string(old))) }},
			}
			rw := rewrite.Rewrite
			if c.json {
				rw = rewrite.RewriteJSON
			}
			got, err := rw([]byte(c.in), rules)
			if err != nil || string(got) != c.want {
				t.Errorf("%s: %q, %v; want %q", c.in, got, err, c.want)
			}
			if k := strings.Join(keys, " "); k != c.keys {
				t.Errorf("the keys of the strings: %q, want %q", k, c.keys)
			}
		})
	}
}
