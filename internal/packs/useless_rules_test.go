package packs_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// Each of these packs has a rule that would never act, or two rules for one
// value. Without an error, the author would think that the value changes.
//
// M-004.AC-01
func TestPackWithARuleThatCannotActIsRefused(t *testing.T) {
	cases := []struct{ name, old, changed, line string }{
		{"missing field", "    match: [id, email, kind]\n", "", "4"},
		{"table without a column in match", "match: [id, email, kind]", "match: []", "5"},
		{"rules that are no map", "{name: keep}", "name", "18"},
		{"column without a name for its rule", "email: email", "email:", "8"},
		{"the same column with other letters", "      id: keep\n", "      id: keep\n      ID: keep\n", "8"},
		{"the same key with other letters", "        owner: name\n", "        owner: name\n        Owner: keep\n", "24"},
		{"key column that a table can lack", "      name: name\n", "      name: title\n", "20"},
		{"value column that a table can lack", "      value: value\n", "      value: text\n", "21"},
		{"two rules for the value of a key", "{name: keep}", "{name: keep, value: keep}", "21"},
		{"condition on a column that a table can lack", "- column: kind", "- column: agent", "13"},
		{"column with a rule only in some rows", "{email: empty}", "{phone: empty}", "15"},
		{"path with an empty part", `"*.url": url`, `"*..url": url`, "27"},
		{"unknown format", "format: 1", "format: 2", "1"},
		{"link to another part", "email: email", "email: &a email\n      phone: *a", "9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text := strings.Replace(goodPack, c.old, c.changed, 1)
			if text == goodPack {
				t.Fatalf("the pack does not hold %q", c.old)
			}

			pack, err := packs.Load("made-up.yaml", []byte(text))

			if err == nil || pack != nil {
				t.Fatalf("Load returned %v and the error %v, want only an error", pack, err)
			}
			if !regexp.MustCompile(`^made-up\.yaml: line ` + c.line + `: `).MatchString(err.Error()) {
				t.Errorf("the error is %q, want it to name the line %s", err, c.line)
			}
		})
	}
	for _, text := range []string{"", "# nothing\n", "---\n", goodPack + "---\n" + goodPack} {
		if pack, err := packs.Load("made-up.yaml", []byte(text)); err == nil || pack != nil {
			t.Errorf("Load(%.20q) returned %v and the error %v, want only an error", text, pack, err)
		}
	}
}
