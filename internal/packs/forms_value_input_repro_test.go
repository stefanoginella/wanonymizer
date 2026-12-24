package packs_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-008 F-115: a WPForms type map whose only input is value, the input
// that the wpforms reader gives a wpforms_entry_fields row, loads like
// the same map with a second input.
func TestAFormsTypeMapOfTheValueInputAloneLoads(t *testing.T) {
	block := func(types string) string {
		return `format: 1
tables:
  - suffix: kcnry_entry_fields
    match: [id, form_id, entry_id, field_id, value]
    columns: {id: keep}
    forms:
      - {role: entries, reader: wpforms, form: form_id, entry: entry_id, field: field_id, value: value, types: ` + types + `}
`
	}
	if _, err := packs.Load([]byte(block(`{text: {value: name, "*": filler}}`))); err != nil {
		t.Fatalf("control with two inputs: %v", err)
	}
	if _, err := packs.Load([]byte(block(`{text: {value: name}}`))); err != nil {
		t.Errorf("type map of the value input alone: %v, want it to load", err)
	}
}
