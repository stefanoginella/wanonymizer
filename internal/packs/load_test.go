// These tests use one function of the package:
//
//	func Load(file string, text []byte) (*Pack, error)
//
// Load reads the text of a pack, and refuses each mistake in it. The file is
// only for the errors: an error names it, and the line of the mistake as
// "line 7". The tests of the command show what the rules of a pack do.
package packs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// goodPack has each part of the format and each of the nine rules.
const goodPack = `format: 1
name: Made-up plugin
tables:
  - table: leads
    match: [id, email, kind]
    columns:
      id: keep
      email: email
      kind: keep
      agent: browser # a column that not each version of the plugin has
      address: ip
    when:
      - column: kind
        is: secret
        columns: {email: empty}
  - table: settings
    match: [name, value]
    columns: {name: keep}
    keys:
      name: name
      value: value
      rules:
        owner: name
        "cache_*": remove
        feed:
          serialized:
            "*.url": url
  - table: pages
    match: [id, title]
    columns: {id: keep, title: keep, secret: password}
`

// M-004.AC-01
func TestPackWithEachPartOfTheFormatLoads(t *testing.T) {
	if pack, err := packs.Load("made-up.yaml", []byte(goodPack)); err != nil || pack == nil {
		t.Errorf("Load returned %v and the error %v, want a pack", pack, err)
	}
}

// M-004.AC-01
func TestBuiltInPackLoads(t *testing.T) {
	path := filepath.Join("..", "..", "packs", "wordpress.yaml")
	text, err := os.ReadFile(path) //nolint:gosec // a file of the project
	if err != nil {
		t.Fatal(err)
	}
	if pack, err := packs.Load(path, text); err != nil || pack == nil {
		t.Errorf("Load returned %v and the error %v, want a pack", pack, err)
	}
}

// A rule that the loader drops in silence would let a personal value through.
//
// M-004.AC-01
func TestMistakeInAPackIsRefusedWithItsFileAndLine(t *testing.T) {
	cases := []struct{ name, old, changed, line string }{
		{"unknown field of the pack", "name: Made-up plugin", "title: Made-up plugin", "2"},
		{"unknown field of a table", "    when:\n", "    wenn:\n", "12"},
		{"unknown field of the keys", "      value: value\n", "      values: value\n", "21"},
		{"unknown field of a condition", "        is: secret\n", "        not: secret\n", "14"},
		{"unknown field of a key", "          serialized:\n", "          json:\n", "26"},
		{"unknown rule of a column", "email: email", "email: mail", "8"},
		{"unknown rule of a condition", "{email: empty}", "{email: hide}", "15"},
		{"unknown rule of a key", "owner: name", "owner: person", "23"},
		{"unknown rule of a field", `"*.url": url`, `"*.url": link`, "27"},
		{"column twice", "      id: keep\n", "      id: keep\n      id: empty\n", "8"},
		{"key twice", "        owner: name\n", "        owner: name\n        owner: keep\n", "24"},
		{"field twice", "name: Made-up plugin\n", "name: Made-up plugin\nname: Another one\n", "3"},
		{"column of the table without a rule", "[id, email, kind]", "[id, email, kind, phone]", "[4-6]"},
		{"row that a column removes", "email: email", "email: remove", "8"},
		{"row that a field removes", `"*.url": url`, `"*.url": remove`, "27"},
		{
			"two tables with the same columns", "  - table: settings\n",
			"  - table: people\n    match: [kind, id, email]\n    columns: {id: keep, email: keep, kind: keep}\n  - table: settings\n",
			"([45]|1[678])",
		},
		{"text that is no YAML", "[name, value]", "[name, value", "1[78]"},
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
			// The YAML library writes line 17 as L17 in some of its errors.
			if !strings.Contains(err.Error(), "made-up.yaml") || !regexp.MustCompile(`\b(line |L)`+c.line+`\b`).MatchString(err.Error()) {
				t.Errorf("the error is %q, want it to name the file and the line %s", err, c.line)
			}
		})
	}
}
