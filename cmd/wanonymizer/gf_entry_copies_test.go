package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfPHPList is a serialized list whose items are serialized already.
func gfPHPList(items ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(items))
	for i, v := range items {
		fmt.Fprintf(&b, "i:%d;%s", i, v)
	}
	b.WriteString("}")
	return b.String()
}

// gfProductInfo is a gform_product_info_* value (R-021): the products of
// an entry with the choices and the prices that the visitor gave.
var gfProductInfo = phpArr([]phpElem{
	{"products", phpArr([]phpElem{{"p3", phpArr([]phpElem{
		{"name", phpStr("Rcnry-product Smith")}, {"price", phpStr("Rcnry-price 5")}, {"quantity", "i:1;"},
		{"options", gfPHPList(phpArr([]phpElem{{"id", "i:7;"}, {"field_label", phpStr("Rcnry-label")},
			{"option_name", phpStr("Rcnry-option")}, {"option_label", phpStr("Rcnry-label: Rcnry-option")}, {"price", "i:2;"}}))},
	})}})},
	{"shipping", phpArr([]phpElem{{"id", "i:9;"}, {"name", phpStr("Delivery (Rcnry-shipping)")}, {"price", "i:4;"}})},
})

// gfPaymentElementOrder is a payment_element_order value (R-021), whose
// temp_lead is the whole entry.
var gfPaymentElementOrder = phpArr([]phpElem{
	{"line_items", gfPHPList(phpArr([]phpElem{{"name", phpStr("Rcnry-item")}, {"description", phpStr("")}, {"unit_amount", "i:500;"}, {"quantity", "i:1;"}}))},
	{"total", "d:5;"},
	{"temp_lead", phpArr([]phpElem{{"1.3", phpStr("Rcnry-first")}, {"2.1", phpStr("12 Rcnry-street Road")}, {"5", phpStr("Rcnry-message")},
		{"ip", phpStr("192.0.2.10")}, {"user_agent", phpStr("Mozilla/5.0 Rcnry-agent")}})},
})

// gfRemovedKeys are the keys of an entry whose rows the run removes: the
// four forms of gform_product_info_* that PHP writes (R-021), and
// payment_element_order.
var gfRemovedKeys = []string{"gform_product_info__", "gform_product_info__1", "gform_product_info_1_", "gform_product_info_1_1",
	"payment_element_order"}

// reNamedKey matches the name of a key in a line of the text report,
// alone or in a list.
func reNamedKey(name string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^A-Za-z0-9_*])` + regexp.QuoteMeta(name) + `($|[^A-Za-z0-9_*])`)
}

// textNamesRemoved reports whether the text report names the key name as
// removed by its rule: on a line that says removed, or under a head line
// that does. A list of keys without a rule does not count.
func textNamesRemoved(stderr []byte, name string) bool {
	says := func(l string) bool {
		l = strings.ToLower(l)
		return strings.Contains(l, "removed") && !strings.Contains(l, "without a rule")
	}
	indent := func(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }
	lines := strings.Split(string(stderr), "\n")
	re := reNamedKey(name)
	for i, l := range lines {
		if !re.MatchString(l) {
			continue
		}
		head := ""
		for j := i - 1; j >= 0 && head == ""; j-- {
			if indent(lines[j]) < indent(l) {
				head = lines[j]
			}
		}
		if says(l) || says(head) {
			return true
		}
	}
	return false
}

// jsonNamesRemoved reports whether the --report JSON names the key name
// as removed: as a string or an object's key, under a key that says
// removed or beside one in the same object.
func jsonNamesRemoved(n *jsonNode, name string, removed bool) bool {
	says := func(k string) bool { return strings.Contains(k, "removed") }
	if !n.isObj && !n.isArr {
		return removed && n.str() == name
	}
	for i, v := range n.vals {
		under := removed
		if n.isObj {
			under = under || says(n.keys[i]) || v.str() == name && slices.ContainsFunc(n.keys, says)
			if under && n.keys[i] == name {
				return true
			}
		}
		if jsonNamesRemoved(v, name, under) {
			return true
		}
	}
	return false
}

// Q-022.AC-02 (D-01, D-02; B-085; risk: personal data stays in the
// output, P×I 9): in a default and a --strict run, the rows
// gform_product_info_*, in each form of the key, and payment_element_order
// of an entry are not in the output, and its other rows stay, also when
// the entry has no other row. The text report and the --report JSON name
// each key as removed, by its own name or, for gform_product_info_*, by
// the pattern of its rule. No text of a removed row reaches the output,
// stderr, or the --report JSON.
func TestTheRowsThatCopyAGravityFormsEntryAreRemovedAndNamed(t *testing.T) {
	kept := map[string]map[string]string{
		"1": {"1.3": "", "7": "kcnry-wrap|10", "payment_gateway": "gravityformsstripe", "gform_order": "a:0:{}",
			"stripe_customer_id": "cus_kcnryGf01", "payment_element_intent_id": "pi_kcnryGf01"},
		"2": {"7": "kcnry-none|0"},
	}
	var rows []string
	add := func(entry, key, value string) {
		rows = append(rows, fmt.Sprintf("(%d,1,%s,'%s',%s,'')", len(rows)+1, entry, key, sqlStr(value)))
	}
	addCopies := func(entry string) {
		for _, key := range gfRemovedKeys {
			value := gfProductInfo
			if key == "payment_element_order" {
				value = gfPaymentElementOrder
			}
			add(entry, key, value)
		}
	}
	addCopies("1")
	for _, key := range sortedKeys(kept["1"]) {
		value := kept["1"][key]
		if key == "1.3" {
			value = "Rcnry-first"
		}
		add("1", key, value)
	}
	add("2", "7", kept["2"]["7"])
	addCopies("3")
	form := strings.Replace(q008GFForm, `"fields":[`, `"fields":[{"type":"name","id":1,"inputs":[{"id":"1.3"},{"id":"1.6"}]},`, 1)
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf entry copies "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			if got := sortedKeys(meta); !slices.Equal(got, sortedKeys(kept)) {
				t.Errorf("the entries with a row in the output are %q, want %q", got, sortedKeys(kept))
			}
			for _, entry := range sortedKeys(kept) {
				if got, want := sortedKeys(meta[entry]), sortedKeys(kept[entry]); !slices.Equal(got, want) {
					t.Errorf("entry %s has the rows %q, want %q", entry, got, want)
				}
				for _, key := range sortedKeys(kept[entry]) {
					if want := kept[entry][key]; want != "" && meta[entry][key] != want {
						t.Errorf("entry %s %s: %q, want it kept as %q", entry, key, meta[entry][key], want)
					}
				}
			}
			if v := meta["1"]["1.3"]; !testutil.GivenNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) {
				t.Errorf("entry 1 1.3: %q, want a first name", v)
			}
			d := json.NewDecoder(bytes.NewReader(raw))
			d.UseNumber()
			rep, err := parseJSONNode(d)
			if err != nil {
				t.Fatalf("the --report JSON does not read: %v", err)
			}
			for _, key := range gfRemovedKeys {
				names := []string{key}
				if strings.HasPrefix(key, "gform_product_info_") {
					names = append(names, "gform_product_info_*")
				}
				if !slices.ContainsFunc(names, func(n string) bool { return textNamesRemoved(r.stderr, n) }) {
					t.Errorf("the text report does not name the key %s as removed", key)
				}
				if !slices.ContainsFunc(names, func(n string) bool { return jsonNamesRemoved(rep, n, false) }) {
					t.Errorf("the --report JSON does not name the key %s as removed", key)
				}
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}

// gfSubmissionData is a submission_data value of the Stripe add-on
// (R-021): two products, one with its numbers as numbers and one with its
// numbers as strings, a shipping item, and a coupon. Its texts to fill
// are at the paths of gfSubmissionTexts.
var gfSubmissionData = phpArr([]phpElem{
	{"form_title", phpStr("Kcnry order")},
	{"payment_amount", "d:1239.5;"}, {"setup_fee", "i:0;"}, {"trial", phpStr("")},
	{"line_items", gfPHPList(
		phpArr([]phpElem{
			{"id", "i:3;"}, {"name", phpStr("Rcnry-item caf\u00e9 for Smith")}, {"description", phpStr("options: Rcnry-wrap, Rcnry-card")},
			{"quantity", "i:2;"}, {"unit_price", "d:617.25;"},
			{"options", gfPHPList(
				phpArr([]phpElem{{"id", "i:7;"}, {"field_label", phpStr("Rcnry-wrapping")}, {"option_name", phpStr("Rcnry-wrap")},
					{"option_label", phpStr("Rcnry-wrapping: Rcnry-wrap")}, {"price", "d:2.5;"}}),
				phpArr([]phpElem{{"id", phpStr("8")}, {"field_label", phpStr("Rcnry-greeting")}, {"option_name", phpStr("Rcnry-card")},
					{"option_label", phpStr("Rcnry-greeting: Rcnry-card")}, {"price", phpStr("5.00")}}))},
		}),
		phpArr([]phpElem{
			{"id", phpStr("4")}, {"name", phpStr("Rcnry-gift")}, {"description", phpStr("")},
			{"quantity", phpStr("1")}, {"unit_price", phpStr("1,234.50")}, {"options", "a:0:{}"},
		}),
		phpArr([]phpElem{
			{"id", phpStr("9")}, {"name", phpStr("Delivery (Rcnry-courier)")}, {"description", phpStr("")},
			{"quantity", "i:1;"}, {"unit_price", "i:5;"}, {"is_shipping", "i:1;"},
		}))},
	{"discounts", gfPHPList(phpArr([]phpElem{
		{"id", phpStr("RCNRY-SMITH5")}, {"name", phpStr("Rcnry-coupon SMITH5")}, {"description", phpStr("options: Rcnry-family")},
		{"quantity", "i:1;"}, {"unit_price", "d:-5.5;"},
		{"options", gfPHPList(phpArr([]phpElem{{"option_name", phpStr("Rcnry-family")}, {"option_label", phpStr("Coupon Code: RCNRY-SMITH5")}}))},
	}))},
})

var gfSubmissionTexts = []string{
	"line_items/0/name", "line_items/0/description",
	"line_items/0/options/0/field_label", "line_items/0/options/0/option_name", "line_items/0/options/0/option_label",
	"line_items/0/options/1/field_label", "line_items/0/options/1/option_name", "line_items/0/options/1/option_label",
	"line_items/1/name", "line_items/2/name",
	"discounts/0/id", "discounts/0/name", "discounts/0/description",
	"discounts/0/options/0/option_name", "discounts/0/options/0/option_label",
}

// Q-022.AC-03 (D-02; B-085; risk: personal data stays in the output, P×I
// 9): in a default and a --strict run, each name, description, and option
// text of the line_items and discounts of a submission_data row, and the
// coupon's code in its id, name, and options, become filler of their byte
// length. The amounts, quantities, and numeric IDs stay, stored as a
// number or as a string, and so does every other part of the value, which
// still reads as PHP reads it.
func TestTheItemAndCouponTextsOfSubmissionDataBecomeFiller(t *testing.T) {
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'submission_data'," + sqlStr(gfSubmissionData) + ",'')"},
		{"wp_gf_form_meta", q008GFFormRow(q008GFForm)},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf submission data "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, "wp_gf_entry_meta")["1"]["submission_data"]
			for _, d := range comparePHP(mustPHP(t, "the input", gfSubmissionData), mustPHP(t, "submission_data", got), "", pathsIn(gfSubmissionTexts...)) {
				t.Errorf("submission_data %s", d)
			}
			in, out := plainLeaves(t, "the input", gfSubmissionData), plainLeaves(t, "submission_data", got)
			for _, p := range gfSubmissionTexts {
				checkQ008Value(t, "submission_data "+p, out[p], in[p], false)
			}
			for _, o := range []struct {
				what string
				b    []byte
			}{{"the output", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", raw}} {
				assertNoCanary(t, o.what, o.b, ruledCanary)
			}
		})
	}
}
