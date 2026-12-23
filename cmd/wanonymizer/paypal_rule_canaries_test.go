package main

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007.AC-01 (F-41; D-02; risk: a pack misses a key, P×I 9): the
// PayPal Payments caches of client credentials, ID tokens, and vault
// client tokens, transients whose names end in a key of their own, are
// removed with their timeout rows.
func TestPayPalTokenCacheTransientsAreRemoved(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	names := []string{
		"_transient_ppcp-client-credentials-cache-sandbox", "_transient_timeout_ppcp-client-credentials-cache-sandbox",
		"_transient_ppcp-id-token-cache-23", "_transient_timeout_ppcp-id-token-cache-23",
		"_transient_ppcp-vault-client-token-cache-23", "_transient_timeout_ppcp-vault-client-token-cache-23",
	}
	var rows []string
	for i, n := range names {
		v := "1765065600"
		if !strings.Contains(n, "_timeout_") {
			v = "xcnry-ppcp-cache-" + strconv.Itoa(i)
		}
		rows = append(rows, "("+strconv.Itoa(i+1)+",'"+n+"','"+v+"','off')")
	}
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_options") +
		"INSERT INTO `wp_options` VALUES " + strings.Join(rows, ",") + ";\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ppcp token caches")
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	for _, n := range names {
		if _, ok := opts[n]; ok {
			t.Errorf("the option %s is still in the output", n)
		}
	}
	assertNoCanary(t, "stdout", r.stdout, removedCanary)
	rep := decodeReport(t, raw)
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_options" })
	if i < 0 || rep.KeyTables[i].RowsRemovedByRule != len(names) {
		t.Errorf("the report counts no %d rows of wp_options removed by a rule: %+v", len(names), rep.KeyTables)
	}
}

// M-007.AC-01, AC-02 (F-44; risk: a pack misses a key, P×I 9): the
// shipping company, second street line, and phone of the checkout form
// that PayPal Payments keeps in the session's ppcp value get the rules
// of an order's address: the fixed company and street, and a phone in
// place of the original; the sweep changes nothing in the value, as
// each of them has its rule.
func TestPayPalSessionCheckoutFormShippingFieldsHaveTheirRules(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	form := phpArr([]phpElem{
		{"shipping_company", phpStr("Rcnry Freight Co")},
		{"shipping_address_2", phpStr("Rcnry Dock 4")},
		{"shipping_phone", phpStr("+1 416-555-0175")},
		{"shipping_country", phpStr("CA")},
	})
	ppcp := phpArr([]phpElem{{"checkout_form", form}})
	value := phpArr([]phpElem{{"ppcp", phpStr(ppcp)}})
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_woocommerce_sessions") +
		"INSERT INTO `wp_woocommerce_sessions` VALUES (1,'t_guest01'," + sqlStr(value) + ",1767225600);\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ppcp checkout form")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	got := sessionPPCP(t, wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2])
	for key, want := range map[string]string{
		"shipping_company": exampleCompany, "shipping_address_2": exampleStreet, "shipping_country": "CA",
	} {
		if v := got["checkout_form/"+key]; v != want {
			t.Errorf("checkout_form %s: %q, want %q", key, v, want)
		}
	}
	if v := got["checkout_form/shipping_phone"]; v == "" || v == "+1 416-555-0175" {
		t.Errorf("checkout_form shipping_phone: %q, want a phone number in place of the original", v)
	}
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == "wp_woocommerce_sessions" && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s: a field has no rule", c.ValuesChanged, c.Column)
		}
	}
}
