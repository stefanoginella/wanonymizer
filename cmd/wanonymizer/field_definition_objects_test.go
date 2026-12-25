package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-019.AC-03 (Q-019 F-11): a form field definition that PHP stored as a
// serialized object keeps its settings under a name hint of each kind, as
// an array does: with public properties, as json_decode() makes them, and
// with protected and private ones, whose names PHP writes behind \0*\0
// and \0Class\0. Its default value, and a property that is not listed,
// still get the replacement of the hint.
func TestAnonymizeKeepsTheSettingsOfAFieldDefinitionInASerializedObject(t *testing.T) {
	kinds := []struct{ name, class, prefix string }{
		{"public", "stdClass", ""},
		{"protected", "Acme_Field", "\x00*\x00"},
		{"private", "Acme_Field", "\x00Acme_Field\x00"},
	}
	option := func(kind string, hint int) string { return fmt.Sprintf("acme_%s_%d", kind, hint) }
	var rows []string
	for _, k := range kinds {
		var obj strings.Builder
		fmt.Fprintf(&obj, "O:%d:\"%s\":%d:{", len(k.class), k.class, len(checkout()))
		for _, f := range checkout() {
			obj.WriteString(phpStr(k.prefix+f.key) + phpStr(f.val.(string)))
		}
		obj.WriteString("}")
		for i, h := range hintNames {
			value := phpArr([]phpElem{{h[1], obj.String()}})
			rows = append(rows, fmt.Sprintf("(%d,'%s',%s,'no')", len(rows)+1, option(k.name, i), sqlStrNUL(value)))
		}
	}
	r, _, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options", rows...))
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for _, k := range kinds {
		for i, h := range hintNames {
			checkDefinition(t, k.name+" properties", h[0], h[1], checkout(), checkoutSettings,
				plainLeaves(t, "an option", opts[option(k.name, i)]))
		}
	}
}
