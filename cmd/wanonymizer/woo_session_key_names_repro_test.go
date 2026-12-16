package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Reproduction (verifier, F-01): WooCommerce 11.3.1 writes a session customer
// with its billing fields under unprefixed keys (first_name, company,
// address_1, city, postcode, ...): WC_Customer_Data_Store_Session strips
// billing_ in get_customer_session_data and in read; shipping keys keep
// shipping_. The session below is the fixture session of user 23 with
// the key names WooCommerce writes; the control run uses the billing_
// keys of the fixture. Scope wants the fixed company and street, the city
// by D-11, a redrawn postcode, and new names, email, and phone.

func reproSerStr(s string) string {
	return "s:" + strconv.Itoa(len(s)) + ":\"" + s + "\";"
}

func reproSessionDump(t *testing.T, billing string) []byte {
	t.Helper()
	in := readTestdata(t, wooFixture+".sql")
	fields := [][2]string{
		{"id", "23"},
		{"date_modified", "2026-11-30T10:00:00+00:00"},
		{billing + "first_name", "Rcnry-Ada"},
		{billing + "last_name", "Rcnry-Lovelace"},
		{billing + "company", "Rcnry Analytics Ltd"},
		{billing + "phone", "+1 201-555-0142"},
		{billing + "email", "rcnry.ada@mail.test"},
		{billing + "address", "12 Rcnry Road"},
		{billing + "address_1", "12 Rcnry Road"},
		{billing + "address_2", "Flat Rcnry 3"},
		{billing + "city", "Rcnry-Cambridge"},
		{billing + "state", ""},
		{billing + "postcode", "CB1 2AB"},
		{billing + "country", "GB"},
		{"shipping_first_name", "Rcnry-Ada"},
		{"shipping_last_name", "Rcnry-Lovelace"},
		{"shipping_company", ""},
		{"shipping_phone", "+1 416-555-0175"},
		{"shipping_address", "7 Rcnry Gracht"},
		{"shipping_address_1", "7 Rcnry Gracht"},
		{"shipping_address_2", ""},
		{"shipping_city", "Amsterdam"},
		{"shipping_state", ""},
		{"shipping_postcode", "1012 AB"},
		{"shipping_country", "NL"},
		{"is_vat_exempt", ""},
		{"calculated_shipping", "1"},
	}
	var c strings.Builder
	c.WriteString("a:" + strconv.Itoa(len(fields)+1) + ":{")
	for _, f := range fields {
		c.WriteString(reproSerStr(f[0]) + reproSerStr(f[1]))
	}
	c.WriteString(reproSerStr("meta_data") + "a:0:{}}")
	value := "a:2:{" + reproSerStr("store_api_customer_note") + reproSerStr("") +
		reproSerStr("customer") + reproSerStr(c.String()) + "}"
	old := insertOf(t, in, "wp_woocommerce_sessions")
	head := old[:bytes.Index(old, []byte("VALUES "))+len("VALUES ")]
	row := "(1,\x2723\x27,\x27" + strings.ReplaceAll(value, "\"", "\\\"") + "\x27,1765065600);\n"
	return bytes.Replace(in, old, append(append([]byte{}, head...), row...), 1)
}

func TestWooSessionCustomerWithWooCommerceKeyNamesRepro(t *testing.T) {
	for _, tc := range []struct{ name, billing string }{
		{"fixture billing_ keys", "billing_"},
		{"WooCommerce 11.3.1 keys", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dump := reproSessionDump(t, tc.billing)
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "woo session keys "+tc.name)
			mustExit(t, r, 0)
			c := sessionCustomer(t, wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2])
			p := tc.billing
			want := map[string]string{
				p + "company":        exampleCompany,
				p + "address":        exampleStreet,
				p + "address_1":      exampleStreet,
				p + "address_2":      exampleStreet,
				p + "city":           exampleCity,
				"shipping_address_1": exampleStreet,
			}
			for _, k := range sortedKeys(want) {
				if c[k] != want[k] {
					t.Errorf("session customer %s is %q, want %q", k, c[k], want[k])
				}
			}
			orig := map[string]string{
				p + "first_name":    "Rcnry-Ada",
				p + "last_name":     "Rcnry-Lovelace",
				p + "postcode":      "CB1 2AB",
				p + "email":         "rcnry.ada@mail.test",
				p + "phone":         "+1 201-555-0142",
				"shipping_postcode": "1012 AB",
			}
			for _, k := range sortedKeys(orig) {
				if c[k] == "" || c[k] == orig[k] {
					t.Errorf("session customer %s is %q, want a replacement of %q", k, c[k], orig[k])
				}
			}
		})
	}
}
