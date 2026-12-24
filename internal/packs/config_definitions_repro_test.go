package packs_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-008 F-20 (D-27): a config entries block of another reader on keys
// whose keys meet a built-in definitions key replaces that definitions
// block, and the override list names it (docs/packs.md, Changing a
// built-in rule).
func TestConfigEntriesOfAnotherReaderReplaceBuiltinDefinitions(t *testing.T) {
	config := "format: 1\ntables:\n  - suffix: postmeta\n    forms:\n      - {role: entries, reader: ninja-forms, entry: post_id, keys: [\"_f*\"], types: {email: email}}\n"
	p, overrides, err := packs.BuiltinWithConfig([]byte(config))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	table, _ := p.Match("wp_postmeta", "", []string{"meta_id", "post_id", "meta_key", "meta_value"})
	for _, f := range table.Forms() {
		if f.Role == packs.FormDefinitions {
			t.Errorf("a %s definitions block stays beside the config's block on _f*", f.Reader)
		}
	}
	listed := false
	for _, o := range overrides {
		listed = listed || o.Suffix == "postmeta" && o.What == "forms contact-form-7 definitions"
	}
	if !listed {
		t.Errorf("overrides %+v do not name forms contact-form-7 definitions", overrides)
	}
}
