package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfPriceForm is a form 1 with a product field whose price the visitor
// enters (field 3), another one with a list of choices that stayed in the
// form (field 5), and the product fields whose values the site's admin
// or the plugin writes: a single and a hidden product and a calculation.
const gfPriceForm = `{"title":"Kcnry","id":1,"fields":[` +
	`{"type":"product","inputType":"price","id":3,"label":"Your gift","choices":null,"inputs":null},` +
	`{"type":"product","inputType":"price","id":5,"label":"Your gift","choices":[{"text":"Kcnry","value":"kcnry","price":"$5.00"}]},` +
	`{"type":"product","inputType":"singleproduct","id":14,"label":"Kcnry mug","inputs":[{"id":"14.1"},{"id":"14.2"},{"id":"14.3"}]},` +
	`{"type":"product","inputType":"hiddenproduct","id":15,"label":"Kcnry fee","inputs":[{"id":"15.1"},{"id":"15.2"},{"id":"15.3"}]},` +
	`{"type":"product","inputType":"calculation","id":16,"label":"Kcnry sum","inputs":[{"id":"16.1"},{"id":"16.2"},{"id":"16.3"}]}]}`

// gfPlainAmounts are plain amounts (D-03, D-12, D-14), in the formats that
// Gravity Forms writes for its currencies (R-021) and beside them.
var gfPlainAmounts = []string{
	// A number alone.
	"0", "25", "1234.50", "1234,50", "1,234.50", "1.234,50", "1 234,50", "1'234.50",
	// 8 digits before the decimal mark, the most (D-14), with no thousands
	// marks and with each one.
	"12345678", "$12,345,678.00", "12.345.678,00 €", "12 345 678,50 Kč", "CHF 12'345'678.50",
	// , for thousands, . for decimals.
	"$25.00", "$1,234.50", "HK$1,234.50", "R1,234.50", "£ 1,234.50", "$ 1,234.50", "$ 1,234.50 CAD", "₪ 1,234.50",
	"RM 1,234.50", "Php 1,234.50", "฿ 1,234.50", "¥ 1,235",
	// . for thousands, , for decimals.
	"1.234,50 €", "R$ 1.234,50", "1.234,50 kr.", "1.234,50 Ft", "Kr 1.234,50", "zł 1.234,50",
	// A space or ' for thousands. The rouble sign is a Latin p and y and a
	// Cyrillic б.
	"1 234,50 Kč", "1 234,50 Kr", "1 234.50 pyб", "CHF 1'234.50", "Fr. 1'234.50",
	// A code of the list, and a currency sign that is not in the list.
	"25.00 USD", "EUR 25,00", "₹ 1,234.50",
	// Amounts that the sweep would change as phone numbers.
	"R$ 39.010.200", "43.316.200,00 €", "6 116 300,50 Kč", "43517.50",
	// One decimal, and 3 digits after a point, which marks thousands (D-12).
	"7.5", "12.345",
}

// gfTypedPrices are texts in a price field that are no plain amount.
var gfTypedPrices = []string{
	"Smith 5", "Ann 5", "Rcnry-tip $25.00", "$25.00 Rcnry-note", "rcnry5@mail.test", "+1 201-555-0142", "201-555-0142",
	"4111 1111 1111 1111", "4111111111111111", "-5.00", "-$5.00", "$ -5.00", "10 20", "$10.00 $20.00", "1234567890.00", "$1,234,567,890.00",
	// 9 digits before the decimal mark (D-14): amounts, and a national phone
	// number in the ways that a visitor writes it.
	"123456789", "123,456,789.00", "R$ 912.345.678", "912.345.678,00 €", "912 345 678,50 Kč", "912'345'678",
	"612 345 678", "612345678", "612.345.678", "$ 612 345 678 CAD", "612.345.678,00 €",
	// More than 2 decimals (D-12): a phone and a card number typed with one
	// decimal mark, and amounts with 3 decimals.
	"201.5550142", "0.2015550142", "4111.1111111111111", "$1,234.567", "1234,567",
}

// Q-022.AC-04 (D-03, D-12, D-14; B-086; risk: personal data stays in the
// output, P×I 9): in a default and a --strict run, the value of a Gravity Forms
// product field with a price that the visitor enters stays byte for byte
// when it is a plain amount, also one that the sweep would take for a
// phone number, and becomes filler of its byte length when it is any
// other text, in gf_entry_meta and in both copies of a draft. The values
// of a single product, a hidden product, and a calculation, no visitor's
// text, stay. No typed text reaches the output, stderr, or the --report
// JSON.
func TestAVisitorsPriceStaysOnlyWhenItIsAPlainAmount(t *testing.T) {
	var cases []q008GFCase
	for _, v := range gfPlainAmounts {
		cases = append(cases, q008GFCase{"3", "3", v, true})
	}
	for _, v := range gfTypedPrices {
		cases = append(cases, q008GFCase{"3", "3", v, false})
	}
	cases = append(cases,
		q008GFCase{"5", "5", "$25.00", true},
		q008GFCase{"5", "5", "Rcnry-listed 5", false},
		q008GFCase{"14", "14.1", "Kcnry mug 5", true},
		q008GFCase{"14", "14.2", "$10.00", true},
		q008GFCase{"14", "14.3", "3", true},
		q008GFCase{"15", "15.1", "Kcnry fee 5", true},
		q008GFCase{"15", "15.2", "$2.50", true},
		q008GFCase{"16", "16.1", "Kcnry sum 5", true},
		q008GFCase{"16", "16.2", "$7.50", true},
	)
	dump := gfCasesDump(t, gfPriceForm, cases)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf visitor price "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			checkGFCases(t, cases, gfCaseValues(t, r.stdout, cases))
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}

// Q-022.AC-04 (D-03; risk: personal data stays in the output, P×I 9):
// under SET NAMES latin1, whose dump holds £ and € in one byte each, a
// plain amount with such a sign stays, and a typed text with a non-ASCII
// letter becomes filler of its byte length.
func TestALatin1VisitorsPriceStaysOnlyWhenItIsAPlainAmount(t *testing.T) {
	cases := []struct {
		value string
		kept  bool
	}{
		{"\xa3 1,234.50", true},
		{"1.234,50 \x80", true},
		{"M\xfcller 5", false},
		{"\xa3 5 M\xfcller", false},
	}
	var rows []string
	for i, c := range cases {
		rows = append(rows, fmt.Sprintf("(%d,1,%d,'3',%s,'')", i+1, i+1, sqlStr(c.value)))
	}
	dump := q008Latin1Dump(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", q008GFFormRow(gfPriceForm)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf visitor price latin1 "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, c := range cases {
				checkQ008Value(t, fmt.Sprintf("the price %q", c.value), meta[fmt.Sprint(i+1)]["3"], c.value, c.kept)
			}
			assertNoLatin1Typed(t, r, raw)
		})
	}
}
