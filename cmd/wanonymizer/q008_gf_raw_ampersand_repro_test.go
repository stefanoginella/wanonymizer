package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Gravity Forms saves a choice value with a raw & (sanitize_settings_choices
// encodes only the text), and stores a checkbox or radio entry value through
// wp_kses, which writes that & as &amp;. Such a value is a choice of its
// field, so it is kept byte for byte (Q-008.AC-02).
func TestAGravityFormsChoiceValueWithARawAmpersandIsKeptInItsKsesForm(t *testing.T) {
	choice := func(text, value, price string) map[string]any {
		return map[string]any{"text": text, "value": value, "price": price}
	}
	form := q008JSON(t, map[string]any{"title": "Kcnry", "id": 1, "fields": []any{
		map[string]any{"type": "checkbox", "id": 4, "enableChoiceValue": true, "choices": []any{
			choice("Snack", "Tea & Cake", ""), choice("Milk &amp; Honey", "Milk & Honey", "")}},
		map[string]any{"type": "radio", "id": 5, "enableChoiceValue": true, "choices": []any{choice("Lunch", "Fish & Chips", "")}},
		map[string]any{"type": "option", "inputType": "checkbox", "id": 9, "enablePrice": true, "enableChoiceValue": true,
			"choices": []any{choice("Wrap", "Bow & Card", "$1.50")}},
	}})
	cases := []struct{ key, value string }{
		{"4.1", "Tea & Cake"},         // control: the raw form
		{"4.2", "Milk &amp; Honey"},   // control: the text has the kses form
		{"4.1", "Tea &amp; Cake"},     // as wp_kses stores it
		{"5", "Fish &amp; Chips"},     // as wp_kses stores it
		{"9.1", "Bow &amp; Card|1.5"}, // as wp_kses stores it, with its price
	}
	var meta []string
	for i, c := range cases {
		meta = append(meta, fmt.Sprintf("(%d,1,%d,%s,%s,%s)", i+1, i+1, sqlStr(c.key), sqlStr(c.value), sqlStr("")))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(meta, ",")},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf raw amp "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				checkQ008Value(t, fmt.Sprintf("field %s", c.key), got[fmt.Sprint(i+1)][c.key], c.value, true)
			}
		})
	}
}
