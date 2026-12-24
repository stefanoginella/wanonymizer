package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// keysPack is a pack with a table of keys whose meta key rules a field
// of its serialized value with empty-all; each case of the test below
// moves the rule to one other place.
const keysPack = `format: 1
tables:
  - suffix: postmeta
    match: [meta_key, meta_value, note]
    columns:
      meta_key: keep
      note: empty
    when:
      - column: meta_key
        value: lock
        columns:
          note: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        meta:
          serialized:
            people: empty-all
        other: empty
`

// M-003 D-44 (uat F-87), risk "a pack misses a column": empty-all is a
// rule of a field of a serialized value only, so a column, a when
// block, or a key that names it fails the load.
func TestLoadTakesEmptyAllForASerializedFieldOnly(t *testing.T) {
	p, err := packs.Load([]byte(keysPack))
	if err != nil {
		t.Fatalf("Load of the pack: %v", err)
	}
	table, _ := p.Match("wp_postmeta", "", []string{"meta_key", "meta_value", "note"})
	if table == nil {
		t.Fatalf("the pack does not match its own table")
	}
	rule, ok := table.Keys().Rule("wp_postmeta", "meta")
	if !ok || len(rule.Fields) != 1 || rule.Fields[0] != (packs.Field{Path: "people", Rule: packs.EmptyAll}) {
		t.Errorf("key meta: rule %+v, %v; want the field people under empty-all", rule, ok)
	}
	for _, c := range []struct{ name, old, new string }{
		{"a column", "note: empty\n", "note: empty-all\n"},
		{"a when block", "note: keep\n", "note: empty-all\n"},
		{"a key", "other: empty\n", "other: empty-all\n"},
	} {
		data := strings.Replace(keysPack, c.old, c.new, 1)
		if data == keysPack {
			t.Fatalf("%s: the case does not change the pack", c.name)
		}
		if _, err := packs.Load([]byte(data)); err == nil || !strings.Contains(err.Error(), "empty-all") {
			t.Errorf("%s: Load error %v, want one that names empty-all", c.name, err)
		}
	}
}
