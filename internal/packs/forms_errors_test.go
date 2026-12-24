package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-008 F-70: a literal rule as a forms type's rule fails the load with
// an error that quotes no word of its text (M-007 D-07).
func TestALiteralFormsTypeFailsWithoutItsText(t *testing.T) {
	data := `format: 1
tables:
  - suffix: kcnry_entries
    match: [id, form_id, entry_id, meta_key, meta_value]
    columns: {id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value, rules: {}}
    forms:
      - {role: entries, reader: gravity-forms, form: form_id, entry: entry_id, keys: ["*"], types: {text: {value: "Rcnry Secret Text"}}}
`
	_, err := packs.Load([]byte(data))
	if err == nil || !strings.Contains(err.Error(), "literal") || strings.Contains(err.Error(), "Rcnry") || strings.Contains(err.Error(), "Secret") {
		t.Errorf("error %v, want one on the literal rule that quotes no word of its text", err)
	}
}

// M-008 F-71: a project config's forms block that fails the load is
// named by its number in the config's table, not in the list that it
// joins after the packs' blocks.
func TestAConfigFormsBlockErrorNamesItsNumberInTheConfig(t *testing.T) {
	cfg := "format: 1\ntables:\n  - suffix: posts\n    forms:\n" +
		"      - {role: entries, reader: wpforms, entry: ID, user: kcnry_author}\n"
	_, _, err := packs.BuiltinWithConfig([]byte(cfg))
	if err == nil || !strings.Contains(err.Error(), "config forms 1") {
		t.Errorf("error %v, want one that names config forms 1", err)
	}
}
