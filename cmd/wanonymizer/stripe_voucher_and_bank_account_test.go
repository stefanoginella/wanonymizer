package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// stripeWaitingEvent returns the args of wc_stripe_deferred_webhook for a
// payment intent that waits for the payer, as JSON: a whole event with
// its type, its IDs, its amount, and its currency, and nextAction, the
// JSON object of its next_action.
func stripeWaitingEvent(nextAction string) string {
	return `{"type":"payment_intent.requires_action","data":{"order_id":101},"notification":{` +
		`"id":"evt_kcnryVoucher01","object":"event","type":"payment_intent.requires_action","livemode":false,` +
		`"data":{"object":{"id":"pi_kcnryVoucher01","object":"payment_intent","amount":2900,"currency":"eur",` +
		`"customer":"cus_kcnryVoucher01","status":"requires_action","next_action":` + nextAction + `}}}}`
}

// stripeBankTransfer returns the next_action of a bank transfer of the
// kind typ, with the fields of Stripe's API reference
// (next_action.display_bank_transfer_instructions) in their order, and
// addresses, the JSON objects of its financial_addresses.
func stripeBankTransfer(typ, currency, addresses string) string {
	return `{"display_bank_transfer_instructions":{"amount_remaining":2900,"currency":"` + currency + `",` +
		`"financial_addresses":[` + addresses + `],` +
		`"hosted_instructions_url":"https:\/\/payments.stripe.com\/bank\/rcnryHosted","reference":"RCNRYREF01",` +
		`"type":"` + typ + `"},"type":"display_bank_transfer_instructions"}`
}

// stripeVoucherWant returns the string that a run leaves for orig at path
// in the events of this file: the fixed street for a street line of a
// financial address, the empty string for every other string of a
// financial address, for the Boleto number, and for the values beside
// them that older rules empty (the URLs, the PDF, and the transfer's
// reference), and orig for the rest.
func stripeVoucherWant(path, orig string) string {
	key := path[strings.LastIndexByte(path, '/')+1:]
	if strings.Contains(path, "/financial_addresses/") {
		if key == "line1" || key == "line2" {
			return exampleStreet
		}
		return ""
	}
	switch key {
	case "number", "pdf", "hosted_voucher_url", "hosted_instructions_url", "reference":
		return ""
	}
	return orig
}

// Q-011.AC-01 (D-02; risk: a pack misses a key, P×I 9; risk: a rewritten
// value breaks the dump, P×I 6): in the args of wc_stripe_deferred_webhook,
// the next_action of a payment intent that waits for the payer keeps
// neither the number that pays a Boleto nor the bank account that a
// customer sends a transfer to:
//
//   - boleto_display_details.number is empty;
//   - every string of financial_addresses is empty, in each entry of the
//     list, for each type of account that Stripe documents (iban,
//     sort_code, spei, zengin, aba, swift), with its supported networks
//     and its holder's and bank's addresses; a street line (line1, line2)
//     gets the fixed street.
//
// Every key, the order, the length of each list, each null, number, and
// boolean, and every string beside them (the event's type and IDs, the
// currency, the kind of transfer) stay. This holds in extended_args (a
// whole event, over 191 characters) and in args (one place alone, at
// most 191 characters). The sweep changes nothing in the args, so each
// value is a rule's work.
func TestStripeBoletoNumberAndBankTransferAccountAreEmptied(t *testing.T) {
	const (
		holderAddress = `"account_holder_address":{"city":"Rcnry-Holdertown","country":"IE","line1":"1 Rcnry Holder Street",` +
			`"line2":"Rcnry Floor 2","postal_code":"D02 RC01","state":"Rcnry-Dublin"}`
		bankAddress = `"bank_address":{"city":"Rcnry-Banktown","country":"DE","line1":"2 Rcnry Bank Street",` +
			`"line2":null,"postal_code":"10115","state":null}`
		iban = `{"iban":{` + holderAddress + `,"account_holder_name":"Rcnry-Ada Rcnry-Lovelace",` + bankAddress +
			`,"bic":"RCNRYDEFFXXX","country":"DE","iban":"DE89370400440532013000"},` +
			`"supported_networks":["sepa","swift"],"type":"iban"}`
		// A number and a boolean: Stripe documents none here today, and a
		// field that it adds later must stay readable JSON.
		sortCode = `{"sort_code":{` + holderAddress + `,"account_holder_name":"Rcnry-Ada Rcnry-Lovelace",` +
			`"account_number":"00012345",` + bankAddress + `,"sort_code":"200000","version":2,"virtual":true},` +
			`"supported_networks":["bacs","fps"],"type":"sort_code"}`
		spei = `{"spei":{` + holderAddress + `,"account_holder_name":"Rcnry-Ada Rcnry-Lovelace",` + bankAddress +
			`,"bank_code":"002","bank_name":"Rcnry Banco","clabe":"002180650612345670"},` +
			`"supported_networks":["spei"],"type":"spei"}`
		zengin = `{"supported_networks":["zengin"],"type":"zengin","zengin":{` + holderAddress +
			`,"account_holder_name":null,"account_number":"1234567","account_type":"futsu",` + bankAddress +
			`,"bank_code":"0009","bank_name":"\u30c6\u30b9\u30c8\u9280\u884c","branch_code":"950","branch_name":null}}`
		aba = `{"aba":{` + holderAddress + `,"account_holder_name":"Rcnry-Ada Rcnry-Lovelace",` +
			`"account_number":"11119987600453127","account_type":"checking",` + bankAddress +
			`,"bank_name":"Rcnry Test Bank","routing_number":"999999999"},` +
			`"supported_networks":["ach","domestic_wire_us"],"type":"aba"}`
		swift = `{"supported_networks":["swift"],"swift":{` + holderAddress +
			`,"account_holder_name":"Rcnry-Ada Rcnry-Lovelace","account_number":"11119987600453127",` +
			`"account_type":"checking",` + bankAddress + `,"bank_name":"Rcnry Test Bank","swift_code":"RCNRYUS99XXX"},` +
			`"type":"swift"}`
	)
	alone := func(details string) string {
		return `{"notification":{"data":{"object":{"next_action":{` + details + `}}}}}`
	}
	account := func(addresses string) string {
		return alone(`"display_bank_transfer_instructions":{"financial_addresses":[` + addresses + `]}`)
	}
	rows := []struct {
		name, args string
		long       bool
	}{
		{"boleto event", stripeWaitingEvent(`{"boleto_display_details":{"expires_at":1767225600,` +
			`"hosted_voucher_url":"https:\/\/payments.stripe.com\/boleto\/rcnryVoucher",` +
			`"number":"01010101010101010101010101010101010101010101010",` +
			`"pdf":"https:\/\/payments.stripe.com\/boleto\/rcnryVoucher\/pdf"},"type":"boleto_display_details"}`), true},
		{"eu_bank_transfer event", stripeWaitingEvent(stripeBankTransfer("eu_bank_transfer", "eur", iban)), true},
		{"gb_bank_transfer event", stripeWaitingEvent(stripeBankTransfer("gb_bank_transfer", "gbp", sortCode+","+iban)), true},
		{"mx_bank_transfer event", stripeWaitingEvent(stripeBankTransfer("mx_bank_transfer", "mxn", spei)), true},
		{"jp_bank_transfer event", stripeWaitingEvent(stripeBankTransfer("jp_bank_transfer", "jpy", zengin)), true},
		{"us_bank_transfer event", stripeWaitingEvent(stripeBankTransfer("us_bank_transfer", "usd", aba+","+swift)), true},
		{"boleto number", alone(`"boleto_display_details":{"expires_at":1767225600,` +
			`"number":"01010101010101010101010101010101010101010101010"}`), false},
		{"two accounts", account(`{"type":"iban"},{"iban":{"iban":"DE89370400440532013000"}}`), false},
		{"account with a null and a number", account(`{"aba":{"account_number":"000123456789","bank_name":null,"version":2}}`), false},
		{"supported networks", account(`{"supported_networks":["ach","domestic_wire_us"]}`), false},
		{"bank address", account(`{"iban":{"bank_address":{"city":"Rcnry-B","line1":"2 Rcnry Way"}}}`), false},
	}

	ext := readTestdata(t, extFixture+".sql")
	values := make([]string, len(rows))
	for i, row := range rows {
		if row.long != (len(row.args) > 191) {
			t.Fatalf("%s: args of %d characters, want over 191: %v", row.name, len(row.args), row.long)
		}
		values[i] = extAction{i + 1, "wc_stripe_deferred_webhook", row.args}.row()
	}
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, ext, "wp_actionscheduler_actions") +
		"INSERT INTO `wp_actionscheduler_actions` VALUES " + strings.Join(values, ",") + ";\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "stripe voucher and bank account")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "the JSON report", raw, ruledCanary)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
	for i, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			out := extArgs(t, r.stdout, strconv.Itoa(i+1))
			// The keys, the order, the lists, and each null, number, and
			// boolean; the strings are checked below, one by one.
			if diffs := compareJSON(row.args, out, func(string) bool { return true }); len(diffs) > 0 {
				t.Fatalf("the event does not keep its structure and its other values: %v", diffs)
			}
			before, got := jsonStrings(t, row.args), jsonStrings(t, out)
			for _, path := range sortedKeys(before) {
				if want := stripeVoucherWant(path, before[path]); got[path] != want {
					t.Errorf("%s: %q, want %q", path, got[path], want)
				}
			}
		})
	}
}
