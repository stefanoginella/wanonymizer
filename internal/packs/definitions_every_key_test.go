package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// everyKeyPack is a table of field settings whose definitions block
// reads keys, with rules as its key rules.
func everyKeyPack(rules, keys string) string {
	return `format: 1
tables:
  - suffix: kcnry_field_meta
    match: [id, parent_id, meta_key, meta_value]
    columns: {id: keep, parent_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules: {` + rules + `}
    forms:
      - {role: definitions, reader: ninja-forms, field: parent_id, keys: ` + keys + `}
`
}

// M-008 D-31 (AC-03): a definitions block can read every key of its
// table (keys: ["*"]), so every setting is kept byte for byte; beside a
// key rule other than keep, or with another pattern, it fails the load.
func TestADefinitionsBlockCanReadEveryKey(t *testing.T) {
	p, err := packs.Load([]byte(everyKeyPack(`"*": keep`, `["*"]`)))
	if err != nil {
		t.Fatalf("keys [*]: %v", err)
	}
	tbl, _ := p.Match("wp_kcnry_field_meta", "", []string{"id", "parent_id", "meta_key", "meta_value"})
	if tbl == nil || len(tbl.Forms()) != 1 || !tbl.Forms()[0].ReadsKey("wp_kcnry_field_meta", "placeholder") {
		t.Errorf("keys [*]: the block does not read the key placeholder")
	}
	for _, c := range []struct{ rules, keys, word string }{
		{`"*": keep, label: empty`, `["*"]`, "every key rule"},
		{`"*": keep`, `["place*"]`, "named exactly, or *"},
	} {
		if _, err := packs.Load([]byte(everyKeyPack(c.rules, c.keys))); err == nil || !strings.Contains(err.Error(), c.word) {
			t.Errorf("rules {%s} keys %s: %v, want an error naming %q", c.rules, c.keys, err, c.word)
		}
	}
}
