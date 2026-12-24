package forms_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// Q-005 F-02 (Q-005.AC-01): Gravity Forms trims a posted value
// (forms_model.php maybe_trim_input)
// but keeps the spaces of a choice value in display_meta, so the entry
// holds the trimmed bytes of a real choice. With choice values off, kses
// stores a choice's text with its & as &amp; in display_meta, and the
// browser posts it back decoded, so the entry holds a plain &.
func TestRadioChoiceWithSpacesIsKept(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte("{\"fields\":[{\"type\":\"radio\",\"id\":3,\"choices\":[{\"text\":\"Kcnry evening\",\"value\":\"kcnry-eve \"},{\"text\":\"Fish &amp; Chips\",\"value\":\"\"}]}]}")}))
	runLookups(t, table, []lookupCase{
		{"trimmed choice value", "1", forms.Where{Key: "3", Value: "kcnry-eve"}, forms.Field{Key: "3", Type: "radio"}, forms.Found},
		{"choice text with its entity decoded", "1", forms.Where{Key: "3", Value: "Fish & Chips"}, forms.Field{Key: "3", Type: "radio"}, forms.Found},
	})
}
