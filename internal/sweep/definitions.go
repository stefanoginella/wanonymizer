package sweep

import "slices"

// The settings of a form field definition (Q-019 AC-03). A plugin that
// edits the fields of a checkout, a registration, or a form stores each
// field as an array of settings under the field's name, such as
// billing_email or account_password. The name hint of that name replaced
// the settings too, so the form broke in the copy.

// fieldSettings are the names of the settings that stay in a definition,
// under every name hint (Q-019 D-03). docs/sweep.md prints the same list.
// They come from the definitions of WooCommerce, Checkout Field Editor,
// FunnelKit, CartFlows, Ultimate Member, and ACF. A name is on the list
// only when its value is never what a visitor typed, nor a secret, also
// when an entry of a form holds the definition next to the answer: so no
// value, default, key, options, choices, or content; and no name, id,
// title, description, or instructions, which can hold a person's data in
// another array of this shape. A setting that is always a flag needs no
// entry, as a flag stays under every hint.
var fieldSettings = [...]string{
	// What the field is.
	"type", "metakey",
	// The texts around it.
	"label", "placeholder", "help", "prepend", "append",
	// What the form checks.
	"required", "is_required", "isRequired", "validate", "validation",
	"validation_rules", "minlength", "maxlength", "min_chars",
	"max_chars",
	// Its place and its look.
	"position", "priority", "in_row", "in_sub_row", "in_column",
	"in_group", "class", "label_class", "input_class", "cssready",
	"layout", "icon",
	// How the browser fills it, and how the site prints its value.
	"autocomplete", "display_format", "return_format",
}

// FieldSettings returns the names of the settings of a form field
// definition that stay under every name hint (Q-019 AC-03).
// docs/sweep.md prints the same list.
func FieldSettings() []string { return slices.Clone(fieldSettings[:]) }

// The marks of a name of an array or object (NameMarks).
const (
	markSetting uint8 = 1 << iota // a name of fieldSettings
	markField                     // a type or a label
	markInput                     // a required flag, a placeholder, or a validation
)

// nameMarks holds the marks of each name that has one.
var nameMarks = func() map[string]uint8 {
	m := make(map[string]uint8, len(fieldSettings))
	for _, n := range fieldSettings {
		m[n] = markSetting
	}
	for _, n := range []string{"type", "label"} {
		m[n] |= markField
	}
	for _, n := range []string{
		"required", "is_required", "isRequired", "placeholder",
		"validate", "validation", "validation_rules",
	} {
		m[n] |= markInput
	}
	return m
}()

// NameMarks returns the marks of name, a name of an array or object,
// which FieldSetting reads. Names are compared as they are written.
func NameMarks(name []byte) uint8 { return nameMarks[string(name)] }

// FieldSetting reports whether a string is a setting of a form field
// definition: own is the marks of its name, or of the name of the list
// that holds it (Q-019 D-09), and group those of all the names of the
// array or object that holds this name. A group is a definition when it
// has a type or a label, and also a required flag, a placeholder, or a
// validation.
func FieldSetting(own, group uint8) bool {
	return own&markSetting != 0 && group&markField != 0 && group&markInput != 0
}
