package forms_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/packs"
)

// Q-022.AC-04 (D-03; risk: personal data stays in the output, P×I 9), the
// edge cases of a visitor's price that the golden tests do not reach: the
// spaces at its ends, its HTML entities, and the second reading of a
// latin1 value; the marks of a number; and two currencies.
func TestLookupTellsAPlainAmountInAVisitorsPriceField(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(
		`{"fields":[{"type":"Product","inputType":"Price","id":3}]}`)}))
	for _, tc := range []struct {
		name, value, alt string
		amount           bool
	}{
		{"spaces at its ends", " \t$25.00\r\n", "", true},
		{"an entity", "&#163; 1,234.50", "", true},
		{"an entity at its end", "25&nbsp;", "", false},
		{"an entity that writes a letter", "&#65;nn 5", "", false},
		{"the second reading", "25 \u00e2\u201a\u00ac", "25 \u20ac", true},
		{"a typed text in both readings", "M\u00c3\u00bcller 5", "M\u00fcller 5", false},
		{"one mark for thousands and decimals", "1.234.50", "", false},
		{"thousands with two marks", "1,234.567,00", "", false},
		{"a group of two digits", "1,23,456.00", "", false},
		{"six digits in two groups with a comma", "$123,456.00", "", true},
		{"six digits in two groups with a point", "123.456,00 \u20ac", "", true},
		{"six digits in two groups with a space", "123 456,00 K\u010d", "", true},
		{"six digits in two groups with an apostrophe", "CHF 123'456.00", "", true},
		{"ten digits in groups", "1 234 567 890", "", false},
		{"a mark with no decimals", "25.", "", false},
		{"a line after it", "25\nRcnry", "", false},
		{"digits of another script", "\u0662\u0665", "", false},
		{"two currency signs", "\u20ac 25 $", "", false},
		{"a symbol and another code", "$ 25.00 USD", "", false},
		{"a code in lower case", "25 usd", "", false},
	} {
		want := forms.Field{Key: "3", Type: "Product", Amount: tc.amount}
		if !tc.amount {
			want.Input = forms.OtherInput
		}
		runLookups(t, table, []lookupCase{{tc.name, "1", forms.Where{Key: "3", Value: tc.value, Alt: tc.alt}, want, forms.Found}})
	}
}

// Q-022.AC-04 (D-03; Q-022 F-16): an amount with each currency code of
// Gravity Forms 3.2.3.1 (R-021, currency.php) is a plain amount, and one
// with another code is none.
func TestLookupKnowsEachCurrencyCodeOfGravityForms(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(
		`{"fields":[{"type":"product","inputType":"price","id":3}]}`)}))
	for _, code := range []string{
		"AUD", "BRL", "CAD", "CHF", "CZK", "DKK", "EUR", "GBP", "HKD", "HUF", "ILS", "JPY", "MXN", "MYR", "NOK", "NZD", "PHP", "PLN",
		"RUB", "SEK", "SGD", "THB", "TWD", "USD", "ZAR",
	} {
		runLookups(t, table, []lookupCase{{code, "1", forms.Where{Key: "3", Value: "25.00 " + code},
			forms.Field{Key: "3", Type: "product", Amount: true}, forms.Found}})
	}
	runLookups(t, table, []lookupCase{{"another code", "1", forms.Where{Key: "3", Value: "25.00 ANN"},
		forms.Field{Key: "3", Type: "product", Input: forms.OtherInput}, forms.Found}})
}
