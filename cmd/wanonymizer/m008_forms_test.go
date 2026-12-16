package main

import (
	"crypto/sha512"
	"encoding/hex"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-01 (risk: a pack misses a key, P×I 9; an original in a log or
// a report, 6): run from a FILE, default and --strict, the forms fixture,
// with a canary in every personal or secret column, key, option field,
// and serialized or JSON field that Scope replaces, empties, or turns
// into filler, for the five plugins, and the Gravity Forms and Fluent
// Forms definitions after their entries, leaves no canary marker and no
// original phone, IP address, postcode, or card value in the output, on
// stderr, or in the --report JSON. Edges: canaries inside a Gravity Forms
// list field, a Fluent Forms repeater, a Ninja Forms repeater, the
// WPForms value_raw of a file field, an encrypted settings value, and a
// base64 task payload, which holds no marker itself.
func TestFormsDumpLeavesNoCanaryInTheOutputOrTheReports(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	values := slices.Clone(formValues)
	payload := wooRowByID(t, in, "wp_wpforms_tasks_meta", "1")[2]
	if strings.Contains(strings.ToLower(payload), ruledCanary) {
		t.Fatalf("the task payload %q is not base64", payload)
	}
	values = append(values, payload)
	for _, v := range values {
		if !wholeValue(v).Match(in) {
			t.Fatalf("the fixture does not hold the value %q", v)
		}
	}
	at := func(table string) int { return strings.Index(string(in), "INSERT INTO `"+table+"`") }
	if at("wp_gf_form_meta") < at("wp_gf_entry_meta") || at("wp_fluentform_forms") < at("wp_fluentform_entry_details") {
		t.Fatal("the fixture's Gravity Forms and Fluent Forms definitions do not come after their entries")
	}
	edges := map[string]string{
		"a Gravity Forms list field":       gfMeta(t, in, "wp_gf_entry_meta")["1"]["7"],
		"a Fluent Forms repeater":          jsonStrings(t, wooRowByID(t, in, "wp_fluentform_submissions", "1")[ffResponse])["repeater_field/0/0"],
		"a Ninja Forms repeater":           plainLeaves(t, "_field_15", wooMeta(t, in, "wp_postmeta")["400"]["_field_15"])["15.2_0/value"],
		"the WPForms value_raw of a file":  jsonStrings(t, wooRowByID(t, in, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])["7/value_raw/0/file_original"],
		"an encrypted settings value":      wooOptions(t, in)["gravityformsaddon_gravityformsppcp_settings"],
		"a Ninja Forms halted submission":  wooOptions(t, in)["_wp_session_kcnry01"],
		"a Fluent Forms scheduled feed":    wooRowByID(t, in, "wp_ff_scheduled_actions", "1")[7],
		"the Gravity Forms feed's message": gfMeta(t, in, "wp_gf_entry_meta")["1"]["feed_3_status"],
	}
	for what, v := range edges {
		if !strings.Contains(strings.ToLower(v), ruledCanary) {
			t.Fatalf("the fixture holds no canary in %s: %q", what, v)
		}
	}
	for _, c := range []struct {
		name  string
		extra []string
	}{{"default", nil}, {"--strict", []string{"--strict"}}} {
		t.Run(c.name, func(t *testing.T) {
			r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms canaries "+c.name, c.extra...)
			mustExit(t, r, 0)
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
				assertNoCanary(t, out.what, out.b, ruledCanary, removedCanary, sweptCanary)
				assertNoWords(t, out.what, out.b, values)
			}
		})
	}
}

// M-008.AC-02, AC-03, AC-05: run from a FILE in each style, the forms
// fixture comes out as its template forms.want.sql: every entry value
// holds the replacement of its field's kind (names, Ada's by her
// account's new names (D-02), emails, phones, the fixed street and city
// values, postcodes drawn again for their country or, with none, digit
// by digit (D-13), filler of the original's byte length for free text and
// for a value with no known type (D-01, D-12), new file names in their
// folders with their extensions (D-04), emptied passwords, card
// fragments, tokens, and secrets, kept choices, numbers, and dates), one
// original gets one value of a kind wherever it sits, every other byte
// is kept (definitions, merge tags, IDs, statuses, dates), and every
// serialized value reads whole with its new s: lengths.
func TestFormsDumpMatchesItsTemplate(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	want := readTestdata(t, formsFixture+".want.sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "forms template "+style)
			mustExit(t, r, 0)
			testutil.MatchGoldenInput(t, want, r.stdout, style, testutil.FileInput)
			testutil.CheckSerializedValues(t, r.stdout)
		})
	}
}

// reHex32Lower is a Gravity Forms resume token: 32 lower-case hex digits.
var reHex32Lower = regexp.MustCompile(`^[0-9a-f]{32}$`)

// sha512Hex returns the SHA-512 of s in lower-case hex, as PHP's
// hash('sha512', s) gives it: the key of a Gravity Forms file row.
func sha512Hex(s string) string {
	h := sha512.Sum512([]byte(s))
	return hex.EncodeToString(h[:])
}

// formStores are Ada's values of each kind in every store of an output
// of the forms fixture, by where they sit.
type formStores struct {
	email, phone, full, street, city, postcode map[string]string
	names                                      map[string]personName
}

// adaStores returns Ada's values of each kind in the output out.
func adaStores(t *testing.T, out []byte) formStores {
	t.Helper()
	gf := gfMeta(t, out, "wp_gf_entry_meta")["1"]
	draft := jsonStrings(t, wooRows(t, out, "wp_gf_draft_submissions")[0][gfDraftSubmission])
	order := plainLeaves(t, "order_data", gf["order_data"])
	sub := plainLeaves(t, "submission_data", gf["submission_data"])
	wp := jsonStrings(t, wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	wpf := wpEntryFields(t, out)
	pm := wooMeta(t, out, "wp_wpforms_payment_meta")
	payFields := jsonStrings(t, pm["1"]["fields"])
	post := wooMeta(t, out, "wp_postmeta")
	in310, c320, nf := post["310"], post["320"], post["400"]
	fl := plainLeaves(t, "_meta", in310["_meta"])
	props := plainLeaves(t, "_props", c320["_props"])
	from := reFromLine.FindStringSubmatch(in310["_from"])
	if from == nil {
		t.Fatalf("Flamingo _from %q is not a name and an email in <>", in310["_from"])
	}
	contact := wooRowByID(t, out, "wp_posts", "320")
	lines := strings.Split(contact[postContent], "\n")
	if len(lines) != 2 {
		t.Fatalf("the Flamingo contact's post_content %q is not two lines", contact[postContent])
	}
	ff := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse])
	det := ffDetails(t, out)
	ffDraft := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_draft_submissions", "1")[ffDraftResponse])
	tx := wooRowByID(t, out, "wp_fluentform_transactions", "1")
	note := plainLeaves(t, "payment_note", tx[ffTxNote])
	vend := plainLeaves(t, "vendor_response", wooRowByID(t, out, "wp_fluentform_subscriptions", "1")[ffSubResponse])
	pp := plainLeaves(t, "vendor_response", wooRowByID(t, out, "wp_fluentform_subscriptions", "2")[ffSubResponse])
	addr := addressRow(t, out, "101", "billing")
	const bill = "__checkout_billing_address_details/"
	const ship, payer = "purchase_units/0/shipping/", "payer/address/"
	const charge, cship = "charges/data/0/billing_details/", "customer_shipping/"
	const ppShip = "subscriber/shipping_address/"
	s := formStores{
		email: map[string]string{
			"wp_users 23 user_email":                     wooRowByID(t, out, "wp_users", "23")[4],
			"gf_entry_meta 1 3":                          gf["3"],
			"gf_entry_meta 1 submission_data email":      sub["email"],
			"gf_entry_meta 1 order_data payer email":     order["payer/email_address"],
			"gf_draft_submissions email":                 wooRows(t, out, "wp_gf_draft_submissions")[0][gfDraftEmail],
			"gf draft submitted_values 3":                draft["submitted_values/3"],
			"gf draft partial_entry 3":                   draft["partial_entry/3"],
			"wpforms entry fields 2/value":               wp["2/value"],
			"wpforms_entry_fields 2":                     wpf["2"],
			"wpforms_payment_meta 1 customer_email":      pm["1"]["customer_email"],
			"wpforms_payment_meta 1 fields 2/value":      payFields["2/value"],
			"wpforms_payment_meta 2 payer_email":         pm["2"]["payer_email"],
			"wpforms_payments 2 title":                   wooRowByID(t, out, "wp_wpforms_payments", "2")[wpPaymentTitle],
			"flamingo 310 _from_email":                   in310["_from_email"],
			"flamingo 310 _from email":                   from[2],
			"flamingo 310 _field_your-email":             in310["_field_your-email"],
			"flamingo 310 _meta user_email":              fl["user_email"],
			"flamingo 320 _email":                        c320["_email"],
			"flamingo 320 post_title":                    contact[postTitle],
			"flamingo 320 post_content line 1":           lines[0],
			"fluentform response email":                  ff["email"],
			"fluentform response __stripe_email":         ff["__stripe_email"],
			"fluentform_entry_details email":             det["email"],
			"fluentform draft email":                     ffDraft["email"],
			"fluentform_transactions payer_email":        tx[ffTxPayerEmail],
			"fluentform payment_note email":              note["billing_details/email"],
			"fluentform vendor_response customer_email":  vend["customer_email"],
			"fluentform payment_note receipt_email":      note["receipt_email"],
			"fluentform payment_note charges email":      note[charge+"email"],
			"fluentform payment_note charges receipt":    note["charges/data/0/receipt_email"],
			"fluentform subscription 2 subscriber email": pp["subscriber/email_address"],
			"ninja forms 400 _field_9":                   nf["_field_9"],
			"wc_orders 101 billing_email":                wooRowByID(t, out, "wp_wc_orders", "101")[orderBillingEmail],
			"wc_order_addresses 101 email":               addr[addrEmail],
		},
		phone: map[string]string{
			"gf_entry_meta 1 4":                         gf["4"],
			"wpforms entry fields 3/value":              wp["3/value"],
			"wpforms_entry_fields 3":                    wpf["3"],
			"wpforms_payment_meta 1 fields 3/value":     payFields["3/value"],
			"flamingo 310 _field_yourphone":             in310["_field_yourphone"],
			"fluentform response phone":                 ff["phone"],
			"fluentform response __stripe_phone":        ff["__stripe_phone"],
			"fluentform_entry_details phone":            det["phone"],
			"fluentform payment_note phone":             note["billing_details/phone"],
			"fluentform vendor_response customer_phone": vend["customer_phone"],
			"fluentform vendor_response shipping phone": vend[cship+"phone"],
			"fluentform payment_note charges phone":     note[charge+"phone"],
			"fluentform draft phone":                    ffDraft["phone"],
			"gf_entry_meta 1 order_data payer phone":    order["payer/phone/phone_number/national_number"],
			"gf draft submitted_values 4":               draft["submitted_values/4"],
			"ninja forms 400 _field_10":                 nf["_field_10"],
			"wc_order_addresses 101 phone":              addr[addrPhone],
		},
		full: map[string]string{
			"wpforms entry fields 1/value":             wp["1/value"],
			"wpforms_entry_fields 1":                   wpf["1"],
			"wpforms_payments 1 title":                 wooRowByID(t, out, "wp_wpforms_payments", "1")[wpPaymentTitle],
			"wpforms_payment_meta 1 customer_name":     pm["1"]["customer_name"],
			"wpforms_payment_meta 1 fields 1/value":    payFields["1/value"],
			"wpforms_payment_meta 2 payer_name":        pm["2"]["payer_name"],
			"flamingo 310 _from_name":                  in310["_from_name"],
			"flamingo 310 _from name":                  from[1],
			"flamingo 310 _field_your-name":            in310["_field_your-name"],
			"flamingo 320 _name":                       c320["_name"],
			"flamingo 320 post_content line 2":         lines[1],
			"fluentform response __stripe_name":        ff["__stripe_name"],
			"fluentform_transactions payer_name":       tx[ffTxPayerName],
			"fluentform payment_note name":             note["billing_details/name"],
			"fluentform vendor_response customer_name": vend["customer_name"],
			"fluentform vendor_response shipping name": vend[cship+"name"],
			"fluentform payment_note charges name":     note[charge+"name"],
			"fluentform subscription 2 shipping name":  pp[ppShip+"name/full_name"],
			"gf order_data shipping full_name":         order[ship+"name/full_name"],
			"flamingo 320 _props name":                 props["name"],
		},
		names: map[string]personName{
			"gf_entry_meta 1 1.3 1.6":              {gf["1.3"], gf["1.6"]},
			"gf_entry_meta 1 order_data payer":     {order["payer/name/given_name"], order["payer/name/surname"]},
			"gf draft submitted_values":            {draft["submitted_values/1.3"], draft["submitted_values/1.6"]},
			"gf draft partial_entry":               {draft["partial_entry/1.3"], draft["partial_entry/1.6"]},
			"wpforms entry fields 1":               {wp["1/first"], wp["1/last"]},
			"wpforms_payment_meta 1 fields 1":      {payFields["1/first"], payFields["1/last"]},
			"flamingo 320 _props":                  {props["first_name"], props["last_name"]},
			"flamingo 310 _field_your-first -last": {in310["_field_your-first"], in310["_field_your-last"]},
			"fluentform subscription 2 subscriber": {pp["subscriber/name/given_name"], pp["subscriber/name/surname"]},
			"fluentform response names":            {ff["names/first_name"], ff["names/last_name"]},
			"fluentform_entry_details names":       {det["names/first_name"], det["names/last_name"]},
			"fluentform draft names":               {ffDraft["names/first_name"], ffDraft["names/last_name"]},
			"ninja forms 400 _field_7 _field_8":    {nf["_field_7"], nf["_field_8"]},
			"wc_order_addresses 101 billing":       {addr[addrFirst], addr[addrLast]},
		},
		street: map[string]string{
			"gf_entry_meta 1 2.1": gf["2.1"], "gf_entry_meta 1 2.2": gf["2.2"],
			"gf submission_data address": sub["address"], "gf submission_data address2": sub["address2"],
			"wpforms 4/address1": wp["4/address1"], "wpforms 4/address2": wp["4/address2"],
			"fluentform address_line_1": ff["address_1/address_line_1"], "fluentform address_line_2": ff["address_1/address_line_2"],
			"fluentform details address_line_1": det["address_1/address_line_1"],
			"fluentform details address_line_2": det["address_1/address_line_2"],
			"fluentform stripe line1":           ff[bill+"line1"], "fluentform stripe line2": ff[bill+"line2"],
			"fluentform payment_note line1":        note["billing_details/address/line1"],
			"fluentform payment_note line2":        note["billing_details/address/line2"],
			"ninja forms 400 _field_11":            nf["_field_11"],
			"ninja forms 400 _field_21 (address2)": nf["_field_21"],
			"wc_order_addresses 101 address_1":     addr[addrA1], "wc_order_addresses 101 address_2": addr[addrA2],
			"gf order_data payer line 1": order[payer+"address_line_1"], "gf order_data payer line 2": order[payer+"address_line_2"],
			"gf order_data shipping line 1":             order[ship+"address/address_line_1"],
			"gf order_data shipping line 2":             order[ship+"address/address_line_2"],
			"gf draft submitted_values 2.1":             draft["submitted_values/2.1"],
			"fluentform draft address_line_1":           ffDraft["address_1/address_line_1"],
			"fluentform payment_note charges line1":     note[charge+"address/line1"],
			"fluentform payment_note charges line2":     note[charge+"address/line2"],
			"fluentform vendor_response address line1":  vend["customer_address/line1"],
			"fluentform vendor_response address line2":  vend["customer_address/line2"],
			"fluentform vendor_response shipping line1": vend[cship+"address/line1"],
			"fluentform vendor_response shipping line2": vend[cship+"address/line2"],
			"fluentform subscription 2 shipping line 1": pp[ppShip+"address/address_line_1"],
			"fluentform subscription 2 shipping line 2": pp[ppShip+"address/address_line_2"],
		},
		city: map[string]string{
			"gf_entry_meta 1 2.3": gf["2.3"], "gf submission_data city": sub["city"], "wpforms 4/city": wp["4/city"],
			"fluentform city": ff["address_1/city"], "fluentform details city": det["address_1/city"],
			"fluentform stripe city": ff[bill+"city"], "fluentform payment_note city": note["billing_details/address/city"],
			"ninja forms 400 _field_12": nf["_field_12"], "wc_order_addresses 101 city": addr[addrCity],
			"gf order_data payer city": order[payer+"admin_area_2"], "gf order_data shipping city": order[ship+"address/admin_area_2"],
			"gf draft submitted_values 2.3": draft["submitted_values/2.3"], "fluentform draft city": ffDraft["address_1/city"],
			"fluentform payment_note charges city":     note[charge+"address/city"],
			"fluentform vendor_response city":          vend["customer_address/city"],
			"fluentform vendor_response shipping city": vend[cship+"address/city"],
			"fluentform subscription 2 shipping city":  pp[ppShip+"address/admin_area_2"],
		},
		postcode: map[string]string{
			"gf_entry_meta 1 2.5": gf["2.5"], "gf submission_data zip": sub["zip"], "wpforms 4/postal": wp["4/postal"],
			"fluentform zip": ff["address_1/zip"], "fluentform details zip": det["address_1/zip"],
			"fluentform stripe postal_code":                   ff[bill+"postal_code"],
			"fluentform payment_note postal_code":             note["billing_details/address/postal_code"],
			"wc_order_addresses 101 postcode":                 addr[addrPostcode],
			"gf order_data payer postal_code":                 order[payer+"postal_code"],
			"gf order_data shipping postal_code":              order[ship+"address/postal_code"],
			"fluentform payment_note charges postal_code":     note[charge+"address/postal_code"],
			"fluentform vendor_response postal_code":          vend["customer_address/postal_code"],
			"fluentform vendor_response shipping postal_code": vend[cship+"address/postal_code"],
			"fluentform subscription 2 shipping postal_code":  pp[ppShip+"address/postal_code"],
		},
	}
	return s
}

// M-008.AC-02 (D-02, D-05, D-08, D-13): run from a FILE in each style,
// Ada's email, phone, first and last names, full name, street lines,
// city, and postcode, which sit in her Gravity Forms entry (its field
// rows, its submission_data and PayPal order_data keys, the order's
// payer and shipping blocks) and draft, her WPForms entry, entry fields,
// payments, and payment meta (with its copy of the fields), her Flamingo
// message (its given and family name tags) and contact (the contact's
// post_title, post_content lines, and props too), her Fluent Forms
// submission (its Stripe extras), entry details, draft, transaction (its
// payment_note charge and the charges copy in it), and Stripe and PayPal
// subscriptions (their address, shipping, and subscriber blocks), her
// Ninja Forms submission, her WooCommerce order, and her WordPress user,
// get one replacement each in
// every store, which is not the original: her names those of her
// account, the new first_name and last_name of user 23 (she was logged
// in and gave her account's names), her full name the two joined by a
// space; the fixed street and city values; one postcode drawn again from
// CB1 2AB that passes the GB pattern; and her country kept.
func TestFormsGiveOnePersonOneReplacementEverywhere(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "forms one person "+style)
			mustExit(t, r, 0)
			out := r.stdout
			s := adaStores(t, out)
			sameEverywhere(t, "Ada's email", formAdaEmail, reAnyEmail[style], s.email)
			sameEverywhere(t, "Ada's phone", formAdaPhone, nil, s.phone)
			um := wooMeta(t, out, "wp_usermeta")["23"]
			ada := personName{um["first_name"], um["last_name"]}
			if ada.first == "" || ada.last == "" || ada == (personName{"Rcnry-Ada", "Rcnry-Lovelace"}) {
				t.Fatalf("user 23: first_name and last_name %v, want the new names of the account", ada)
			}
			for _, at := range sortedKeys(s.names) {
				if got := s.names[at]; got != ada {
					t.Errorf("Ada, %s: names %v, want her account's new names %v (D-02)", at, got, ada)
				}
			}
			full := ada.first + " " + ada.last
			for _, at := range sortedKeys(s.full) {
				if got := s.full[at]; got != full {
					t.Errorf("Ada, %s: full name %q, want her account's new names %q (D-02)", at, got, full)
				}
			}
			for _, at := range sortedKeys(s.street) {
				if got := s.street[at]; got != exampleStreet {
					t.Errorf("Ada, %s: street line %q, want the fixed %q (D-13)", at, got, exampleStreet)
				}
			}
			for _, at := range sortedKeys(s.city) {
				if got := s.city[at]; got != exampleCity {
					t.Errorf("Ada, %s: city %q, want the fixed %q (D-13)", at, got, exampleCity)
				}
			}
			sameEverywhere(t, "Ada's postcode", "CB1 2AB", nil, s.postcode)
			for _, at := range sortedKeys(s.postcode) {
				if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", s.postcode[at]); why != "" {
					t.Errorf("Ada, %s: postcode %q is not one drawn again from CB1 2AB in GB: %s", at, s.postcode[at], why)
				}
			}
			gf := gfMeta(t, out, "wp_gf_entry_meta")["1"]
			wp := jsonStrings(t, wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
			ff := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse])
			for at, got := range map[string][2]string{
				"gf_entry_meta 1 2.6":            {gf["2.6"], "United Kingdom"},
				"wpforms 4/country":              {wp["4/country"], "GB"},
				"fluentform address country":     {ff["address_1/country"], "GB"},
				"fluentform stripe country":      {ff["__checkout_billing_address_details/country"], "GB"},
				"wc_order_addresses 101 country": {addressRow(t, out, "101", "billing")[addrCountry], "GB"},
			} {
				if got[0] != got[1] {
					t.Errorf("Ada, %s: country %q, want it kept as %q (D-13)", at, got[0], got[1])
				}
			}
		})
	}
}

// M-008.AC-02 (D-02, D-13): Bea, a guest, gets names, an email, and a
// phone of her own, not Ada's, the fixed street and city values, her
// state New York kept, and a postcode drawn again from 10001 that passes
// the US pattern; in Ada's WPForms entry, a second name field with
// another person's names gets names of its own, not Ada's new names.
func TestFormsGiveAGuestAndAnotherPersonNamesOfTheirOwn(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms guest")
	mustExit(t, r, 0)
	out := r.stdout
	um := wooMeta(t, out, "wp_usermeta")["23"]
	ada := personName{um["first_name"], um["last_name"]}
	bea := gfMeta(t, out, "wp_gf_entry_meta")["2"]
	wp := jsonStrings(t, wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	for who, c := range map[string]struct {
		got, orig personName
	}{
		"Bea, gf_entry_meta 2 1.3 1.6":     {personName{bea["1.3"], bea["1.6"]}, personName{"Rcnry-Bea", "Rcnry-Guest"}},
		"the WPForms emergency contact 16": {personName{wp["16/first"], wp["16/last"]}, personName{"Rcnry-Eve", "Rcnry-Contact"}},
	} {
		switch {
		case c.got.first == "" || c.got.last == "":
			t.Errorf("%s: names %v, want names of their own", who, c.got)
		case c.got.first == c.orig.first || c.got.last == c.orig.last:
			t.Errorf("%s: names %v keep an original of %v", who, c.got, c.orig)
		case c.got == ada:
			t.Errorf("%s: names %v are Ada's account's new names; want names of their own (D-02)", who, c.got)
		}
	}
	if got := wp["16/value"]; got != wp["16/first"]+" "+wp["16/last"] {
		t.Errorf("the WPForms emergency contact 16: value %q, want its first and last names %q %q joined", got, wp["16/first"], wp["16/last"])
	}
	if !testutil.ReRealisticEmail.MatchString(bea["3"]) || bea["3"] == gfMeta(t, out, "wp_gf_entry_meta")["1"]["3"] {
		t.Errorf("Bea, gf_entry_meta 2 3: %q, want an email replacement of her own", bea["3"])
	}
	if bea["4"] == "" || bea["4"] == "(212) 555-0187" || bea["4"] == gfMeta(t, out, "wp_gf_entry_meta")["1"]["4"] {
		t.Errorf("Bea, gf_entry_meta 2 4: %q, want a phone replacement of her own", bea["4"])
	}
	if bea["2.1"] != exampleStreet || bea["2.3"] != exampleCity || bea["2.4"] != "New York" || bea["2.6"] != "United States" {
		t.Errorf("Bea's address: street %q, city %q, state %q, country %q, want %q, %q, and New York and United States kept",
			bea["2.1"], bea["2.3"], bea["2.4"], bea["2.6"], exampleStreet, exampleCity)
	}
	if why := testutil.PostcodeRedrawError("US", "10001", bea["2.5"]); why != "" {
		t.Errorf("Bea's postcode %q is not one drawn again from 10001 in the US: %s", bea["2.5"], why)
	}
}

// M-008.AC-02 (D-01, D-04, D-08, D-10, D-12, D-13, D-22; Scope): run from a
// FILE, each entry value holds the rule of its field's kind. Free text
// (a paragraph, a single-line text, a hidden field, a list cell, a
// repeater's text cell, a message's subject, Flamingo's posts) is filler
// of its byte length, and so is a value with no known type: the WPForms
// signature (an add-on type the pack does not map), the deleted WPForms
// field 99, and the Ninja Forms file_upload field. Edges: on the site
// wp_2_, whose form 1 has a single-line text at field 1 and a paragraph
// at field 3, both values are filler, while field 3 of site wp_'s form 1,
// an email field, holds an email; a CF7 tag your.phone, whose Flamingo
// key sanitize_key makes _field_yourphone, holds a phone of its
// original's shape; Ninja Forms' _field_7 holds a name beside Flamingo's
// _field_your-name in the same postmeta table, and a _field_ key of
// another plugin on a page keeps its bytes and is listed as a key
// without a rule; the zip of a Ninja Forms submission with no country
// has its digits drawn again and its letters kept; the postcode row of a
// Gravity Forms address that comes before its country row is drawn
// again for GB. Choices, numbers, consents, ratings, and dates keep
// their bytes; stored passwords, card fragments (Gravity Forms'
// submission_data and PayPal order card, a WPForms Stripe card, the
// Fluent Forms charge and its charges copy, Ninja Forms' card fields),
// the Fluent Forms Stripe payment method ID (D-08), a signature, every
// captcha response, protection and resume hashes, the Flamingo Akismet
// copy, user agents, cookie IDs, and the Flamingo inbound message's
// post_name, a slug of its subject (D-22), are emptied; each Gravity
// Forms draft's resume uuid is 32 hex digits drawn again, one per draft
// (D-24); a Venmo user name is a user name of the run; every entry IP is
// one address of 240.0.0.0/4 for one original. Free text includes a
// draft's paragraph and hidden values, WPForms text and rich text in
// each of its three stores, and the joined block of a WPForms address.
func TestFormsGiveEachEntryValueTheRuleOfItsFieldKind(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms kinds")
	mustExit(t, r, 0)
	out := r.stdout
	gfIn, gf := gfMeta(t, in, "wp_gf_entry_meta")["1"], gfMeta(t, out, "wp_gf_entry_meta")["1"]
	s2In, s2 := gfMeta(t, in, "wp_2_gf_entry_meta")["1"], gfMeta(t, out, "wp_2_gf_entry_meta")["1"]
	wpRowIn, wpRow := wooRowByID(t, in, "wp_wpforms_entries", "1"), wooRowByID(t, out, "wp_wpforms_entries", "1")
	wpIn, wp := jsonStrings(t, wpRowIn[wpEntryFieldsJSON]), jsonStrings(t, wpRow[wpEntryFieldsJSON])
	wpfIn, wpf := wpEntryFields(t, in), wpEntryFields(t, out)
	pmIn, pm := wooMeta(t, in, "wp_postmeta"), wooMeta(t, out, "wp_postmeta")
	ffRowIn, ffRow := wooRowByID(t, in, "wp_fluentform_submissions", "1"), wooRowByID(t, out, "wp_fluentform_submissions", "1")
	ffIn, ff := jsonStrings(t, ffRowIn[ffResponse]), jsonStrings(t, ffRow[ffResponse])
	detIn, det := ffDetails(t, in), ffDetails(t, out)
	inbIn, inb := wooRowByID(t, in, "wp_posts", "310"), wooRowByID(t, out, "wp_posts", "310")
	listIn, list := plainLeaves(t, "list field", gfIn["7"]), plainLeaves(t, "list field", gf["7"])
	repIn, rep := plainLeaves(t, "repeater", pmIn["400"]["_field_15"]), plainLeaves(t, "repeater", pm["400"]["_field_15"])
	draftsIn, drafts := wooRows(t, in, "wp_gf_draft_submissions"), wooRows(t, out, "wp_gf_draft_submissions")
	draftIn, draft := jsonStrings(t, draftsIn[0][gfDraftSubmission]), jsonStrings(t, drafts[0][gfDraftSubmission])
	payIn, pay := wooMeta(t, in, "wp_wpforms_payment_meta"), wooMeta(t, out, "wp_wpforms_payment_meta")
	payFieldsIn, payFields := jsonStrings(t, payIn["1"]["fields"]), jsonStrings(t, pay["1"]["fields"])
	ffDraftIn := jsonStrings(t, wooRowByID(t, in, "wp_fluentform_draft_submissions", "1")[ffDraftResponse])
	ffDraft := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_draft_submissions", "1")[ffDraftResponse])
	if inbIn[postName] != "rcnry-question-about-my-order" || pmIn["310"]["_field_your-subject"] != "Rcnry question about my order" {
		t.Fatalf("the fixture's inbound 310 post_name %q is not the slug of its subject %q with a canary",
			inbIn[postName], pmIn["310"]["_field_your-subject"])
	}

	filler := map[string][2]string{
		"gf_entry_meta 1 5 (paragraph)":           {gf["5"], gfIn["5"]},
		"gf_entry_meta 1 11 (hidden)":             {gf["11"], gfIn["11"]},
		"gf_entry_meta 1 7 (list cell Child)":     {list["0/Child"], listIn["0/Child"]},
		"gf_entry_meta 1 7 (list cell Note)":      {list["0/Note"], listIn["0/Note"]},
		"wp_2_gf_entry_meta 1 1 (single-line)":    {s2["1"], s2In["1"]},
		"wp_2_gf_entry_meta 1 3 (paragraph)":      {s2["3"], s2In["3"]},
		"wpforms 5/value (textarea)":              {wp["5/value"], wpIn["5/value"]},
		"wpforms 12/value (hidden)":               {wp["12/value"], wpIn["12/value"]},
		"wpforms 13/value (signature, unmapped)":  {wp["13/value"], wpIn["13/value"]},
		"wpforms_entry_fields 13 (unmapped)":      {wpf["13"], wpfIn["13"]},
		"wpforms_entry_fields 99 (deleted field)": {wpf["99"], wpfIn["99"]},
		"flamingo 310 _subject":                   {pm["310"]["_subject"], pmIn["310"]["_subject"]},
		"flamingo 310 _field_your-subject (text)": {pm["310"]["_field_your-subject"], pmIn["310"]["_field_your-subject"]},
		"flamingo 310 _field_your-message":        {pm["310"]["_field_your-message"], pmIn["310"]["_field_your-message"]},
		"flamingo inbound 310 post_title":         {inb[postTitle], inbIn[postTitle]},
		"flamingo inbound 310 post_content":       {inb[postContent], inbIn[postContent]},
		"fluentform description (textarea)":       {ff["description"], ffIn["description"]},
		"fluentform hidden":                       {ff["hidden"], ffIn["hidden"]},
		"fluentform input_text (in a container)":  {ff["input_text"], ffIn["input_text"]},
		"fluentform repeater text cell":           {ff["repeater_field/0/0"], ffIn["repeater_field/0/0"]},
		"fluentform_entry_details description":    {det["description"], detIn["description"]},
		"ninja forms 400 _field_14 (textarea)":    {pm["400"]["_field_14"], pmIn["400"]["_field_14"]},
		"ninja forms 400 _field_20 (hidden)":      {pm["400"]["_field_20"], pmIn["400"]["_field_20"]},
		"ninja forms 400 repeater textbox":        {rep["15.2_0/value"], repIn["15.2_0/value"]},
		"ninja forms 400 _field_17 (unmapped)":    {pm["400"]["_field_17"], pmIn["400"]["_field_17"]},
		"gf draft submitted_values 5 (paragraph)": {draft["submitted_values/5"], draftIn["submitted_values/5"]},
		"gf draft submitted_values 11 (hidden)":   {draft["submitted_values/11"], draftIn["submitted_values/11"]},
		"wpforms 4/value (an address's block)":    {wp["4/value"], wpIn["4/value"]},
		"wpforms 17/value (text)":                 {wp["17/value"], wpIn["17/value"]},
		"wpforms 18/value (richtext)":             {wp["18/value"], wpIn["18/value"]},
		"wpforms_entry_fields 4 (address block)":  {wpf["4"], wpfIn["4"]},
		"wpforms_entry_fields 17 (text)":          {wpf["17"], wpfIn["17"]},
		"wpforms_entry_fields 18 (richtext)":      {wpf["18"], wpfIn["18"]},
		"wpforms payment 1 fields 17/value":       {payFields["17/value"], payFieldsIn["17/value"]},
		"flamingo 310 _field_your-ref (hidden)":   {pm["310"]["_field_your-ref"], pmIn["310"]["_field_your-ref"]},
		"fluentform draft hidden":                 {ffDraft["hidden"], ffDraftIn["hidden"]},
		"fluentform draft input_text":             {ffDraft["input_text"], ffDraftIn["input_text"]},
	}
	for _, at := range sortedKeys(filler) {
		if v := filler[at]; !isFillerOf(v[0], v[1]) {
			t.Errorf("%s: %q, want filler of the %d bytes of %q (D-01, D-12)", at, v[0], len(v[1]), v[1])
		}
	}
	if !testutil.ReRealisticEmail.MatchString(gf["3"]) {
		t.Errorf("gf_entry_meta 1 3 (site wp_, an email field): %q, want an email replacement", gf["3"])
	}
	if v := rep["15.1_0/value"]; v == "" || v == repIn["15.1_0/value"] || !testutil.GivenNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) {
		t.Errorf("ninja forms 400 repeater firstname: %q, want a given name in place of %q", v, repIn["15.1_0/value"])
	}
	if v := pm["400"]["_field_7"]; v == "" || v == "Rcnry-Ada" {
		t.Errorf("ninja forms 400 _field_7 (firstname): %q, want a name", v)
	}
	if v := pm["310"]["_field_yourphone"]; len(v) != len(formAdaPhone) || v == formAdaPhone || !strings.HasPrefix(v, "+1 ") {
		t.Errorf("flamingo 310 _field_yourphone (tag your.phone): %q, want a phone of the shape of %q", v, formAdaPhone)
	}
	if v := pm["12"]["_field_kcnry_color"]; v != "kcnry blue" {
		t.Errorf("page 12 _field_kcnry_color, a key of another plugin: %q, want it kept", v)
	}
	rep2 := decodeReport(t, raw)
	i := slices.IndexFunc(rep2.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_postmeta" })
	if i < 0 || !slices.ContainsFunc(rep2.KeyTables[i].KeysWithoutRule, func(k jsonKeyCount) bool { return k.Name == "_field_kcnry_color" }) {
		t.Errorf("the report does not list _field_kcnry_color among the keys without a rule of wp_postmeta")
	}
	if why := testutil.PostcodeRedrawError("-", "CB1 2AB", pm["400"]["_field_13"]); why != "" {
		t.Errorf("ninja forms 400 _field_13 (zip, no country): %q is not CB1 2AB with its digits drawn again: %s", pm["400"]["_field_13"], why)
	}
	if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", gf["2.5"]); why != "" {
		t.Errorf("gf_entry_meta 1 2.5 (before its country row): %q is not drawn again from CB1 2AB in GB: %s", gf["2.5"], why)
	}

	kept := map[string][2]string{
		"gf 8 (date)": {gf["8"], "2026-12-01"}, "gf 9 (select)": {gf["9"], "Kcnry Gold"}, "gf 10.1": {gf["10.1"], "1"},
		"gf 10.2 (consent label)": {gf["10.2"], "I agree to the kcnry terms"}, "gf 10.3": {gf["10.3"], "1"},
		"gf 12.4 (card type)": {gf["12.4"], "Visa"}, "gf 15 (number)": {gf["15"], "2"},
		"wpforms 9/value": {wp["9/value"], "Kcnry Gold"}, "wpforms 9/value_raw": {wp["9/value_raw"], "kcnry-gold"},
		"wpforms 10/value": {wp["10/value"], "12/01/2026"}, "wpforms 14/value": {wp["14/value"], "3"},
		"wpforms 15/value (rating)": {wp["15/value"], "5"}, "wpforms_entry_fields 9": {wpf["9"], "Kcnry Gold"},
		"fluentform dropdown": {ff["dropdown"], "Kcnry Gold"}, "fluentform datetime": {ff["datetime"], "2026-12-01"},
		"fluentform repeater number": {ff["repeater_field/0/1"], "7"},
		"ninja forms _field_18":      {pm["400"]["_field_18"], "kcnry-gold"}, "ninja forms _field_19": {pm["400"]["_field_19"], "12/01/2026"},
		"flamingo _field_your-topic":   {pm["310"]["_field_your-topic"], "Kcnry billing"},
		"flamingo _field_your-consent": {pm["310"]["_field_your-consent"], "1"},
		"flamingo _field_your-date":    {pm["310"]["_field_your-date"], "2026-12-01"},
	}
	for _, at := range sortedKeys(kept) {
		if v := kept[at]; v[0] != v[1] {
			t.Errorf("%s: %q, want %q kept (D-10)", at, v[0], v[1])
		}
	}

	tx := wooRowByID(t, out, "wp_fluentform_transactions", "1")
	note := plainLeaves(t, "payment_note", tx[ffTxNote])
	sub := plainLeaves(t, "submission_data", gf["submission_data"])
	order := plainLeaves(t, "order_data", gf["order_data"])
	protected := wooRowByID(t, out, "wp_wpforms_protected_files", "1")
	fl := plainLeaves(t, "_meta", pm["310"]["_meta"])
	const card, charge = "payment_method_details/card/", "charges/data/0/payment_method_details/card/"
	emptied := map[string]string{
		"gf 12.1 (masked card number)":                 gf["12.1"],
		"gf userregistration_password":                 gf["userregistration_password"],
		"gf submission_data card_number":               sub["card_number"],
		"gf submission_data card_expiration_date 0":    sub["card_expiration_date/0"],
		"gf submission_data card_expiration_date 1":    sub["card_expiration_date/1"],
		"gf submission_data card_security_code":        sub["card_security_code"],
		"gf submission_data card_name":                 sub["card_name"],
		"gf order_data payment_source card name":       order["payment_source/card/name"],
		"gf order_data card last_digits":               order["payment_source/card/last_digits"],
		"gf order_data card expiry":                    order["payment_source/card/expiry"],
		"gf draft submitted_values 12.1 (card)":        draft["submitted_values/12.1"],
		"gf draft partial_entry user_agent":            draft["partial_entry/user_agent"],
		"gf Bea's draft partial_entry user_agent":      jsonStrings(t, drafts[1][gfDraftSubmission])["partial_entry/user_agent"],
		"gf_entry 1 user_agent":                        wooRowByID(t, out, "wp_gf_entry", "1")[gfEntryUserAgent],
		"wpforms 8/value (password)":                   wp["8/value"],
		"wpforms 11/value (card block)":                wp["11/value"],
		"wpforms_entry_fields 8":                       wpf["8"],
		"wpforms_entry_fields 11":                      wpf["11"],
		"wpforms_entries user_agent":                   wpRow[wpEntryUA],
		"wpforms_entries user_uuid":                    wpRow[wpEntryUUID],
		"wpforms_payment_meta credit_card_name":        pay["1"]["credit_card_name"],
		"wpforms_payment_meta credit_card_last4":       pay["1"]["credit_card_last4"],
		"wpforms_payment_meta credit_card_expires":     pay["1"]["credit_card_expires"],
		"wpforms_payment_meta user_agent":              pay["1"]["user_agent"],
		"wpforms_payment_meta user_uuid":               pay["1"]["user_uuid"],
		"wpforms payment 1 fields 8/value (password)":  payFields["8/value"],
		"wpforms 19/value (stripe-credit-card)":        wp["19/value"],
		"wpforms_entry_fields 19":                      wpf["19"],
		"wpforms 6/protection_hash":                    wp["6/protection_hash"],
		"wpforms 7/value_raw/0/protection_hash":        wp["7/value_raw/0/protection_hash"],
		"wpforms 7/value_raw/1/protection_hash":        wp["7/value_raw/1/protection_hash"],
		"wpforms_protected_files 1 hash":               protected[wpProtectedHash],
		"wpforms_file_restrictions 1 password":         wooRowByID(t, out, "wp_wpforms_file_restrictions", "1")[wpRestrictionPassword],
		"flamingo _meta user_agent":                    fl["user_agent"],
		"flamingo 310 _akismet":                        pm["310"]["_akismet"],
		"flamingo inbound 310 post_name (D-22)":        inb[postName],
		"fluentform password":                          ff["password"],
		"fluentform g-recaptcha-response":              ff["g-recaptcha-response"],
		"fluentform h-captcha-response":                ff["h-captcha-response"],
		"fluentform cf-turnstile-response":             ff["cf-turnstile-response"],
		"fluentform __stripe_payment_method_id (D-08)": ff["__stripe_payment_method_id"],
		"fluentform draft password":                    ffDraft["password"],
		"fluentform_entry_details password":            det["password"],
		"fluentform_draft_submissions hash":            wooRowByID(t, out, "wp_fluentform_draft_submissions", "1")[2],
		"fluentform_transactions card_last_4":          tx[ffTxCardLast4],
		"fluentform payment_note last4":                note[card+"last4"],
		"fluentform payment_note fingerprint":          note[card+"fingerprint"],
		"fluentform payment_note exp_month":            note[card+"exp_month"],
		"fluentform payment_note exp_year":             note[card+"exp_year"],
		"fluentform payment_note charges last4":        note[charge+"last4"],
		"fluentform payment_note charges fingerprint":  note[charge+"fingerprint"],
		"fluentform payment_note charges exp_month":    note[charge+"exp_month"],
		"fluentform payment_note charges exp_year":     note[charge+"exp_year"],
		"ninja forms _field_16 (signature)":            pm["400"]["_field_16"],
	}
	// Ninja Forms' cards, passwords, and captcha responses: fields 22 to
	// 33 of its form.
	for id := 22; id <= 33; id++ {
		key := "_field_" + strconv.Itoa(id)
		emptied["ninja forms 400 "+key] = pm["400"][key]
	}
	for _, at := range sortedKeys(emptied) {
		if v := emptied[at]; v != "" {
			t.Errorf("%s: %q, want it emptied (D-08, Scope)", at, v)
		}
	}

	// The resume token of each Gravity Forms draft, the table's primary
	// key, is drawn again by the hash rule (D-24): 32 lower-case hex
	// digits as its original, not its original, and no two drafts share
	// one.
	if len(drafts) != 2 || len(draftsIn) != 2 {
		t.Fatalf("gf_draft_submissions: %d rows in, %d out, want the 2 drafts", len(draftsIn), len(drafts))
	}
	if drafts[0][gfDraftUUID] == drafts[1][gfDraftUUID] {
		t.Errorf("gf_draft_submissions: both drafts have the uuid %q, want a new one each (D-24)", drafts[0][gfDraftUUID])
	}
	for i := range drafts {
		if v := drafts[i][gfDraftUUID]; !reHex32Lower.MatchString(v) || v == draftsIn[i][gfDraftUUID] {
			t.Errorf("gf_draft_submissions row %d: uuid %q, want 32 hex digits drawn again from %q (D-24)", i+1, v, draftsIn[i][gfDraftUUID])
		}
	}

	// A WPForms Venmo user name is a user name of the run, as the login
	// rule makes one: not its original.
	if v := pay["2"]["venmo_username"]; v == payIn["2"]["venmo_username"] || !testutil.ReRealisticLogin.MatchString(v) {
		t.Errorf("wpforms_payment_meta 2 venmo_username: %q, want a user name of the run in place of %q", v, payIn["2"]["venmo_username"])
	}

	ips := map[string]string{
		"gf_entry 1 ip":                wooRowByID(t, out, "wp_gf_entry", "1")[gfEntryIP],
		"gf_draft_submissions ip":      wooRows(t, out, "wp_gf_draft_submissions")[0][gfDraftIP],
		"gf draft partial_entry ip":    draft["partial_entry/ip"],
		"wpforms_entries ip_address":   wpRow[wpEntryIP],
		"wpforms_payment_meta ip":      pay["1"]["ip_address"],
		"flamingo _meta remote_ip":     fl["remote_ip"],
		"fluentform_submissions ip":    ffRow[ffIP],
		"fluentform draft ip":          wooRowByID(t, out, "wp_fluentform_draft_submissions", "1")[ffDraftIP],
		"fluentform_form_analytics ip": wooRowByID(t, out, "wp_fluentform_form_analytics", "1")[8],
		"wc_orders 101 ip_address":     wooRowByID(t, out, "wp_wc_orders", "101")[orderIP],
	}
	sameEverywhere(t, "the entry IP 192.0.2.10", "192.0.2.10", nil, ips)
	for _, at := range sortedKeys(ips) {
		if a, err := netip.ParseAddr(ips[at]); err != nil || !testutil.IP4Pool.Contains(a) {
			t.Errorf("%s: %q is not an IPv4 address of 240.0.0.0/4", at, ips[at])
		}
	}
}

// M-008.AC-02 (D-03, D-04, D-23): run from a FILE, every file upload URL,
// path, and file name (Gravity Forms' field, its {path, url, file_name}
// row, its signature, and its JSON list of two files; WPForms' value,
// file, file_original, file_user_name, and value_raw, and the file of
// its wpforms_protected_files row, the uploader's name and a hash;
// Fluent Forms' ff-<md5>-ff-<name> URL; a Contact Form 7 file tag's
// value in Flamingo) keeps its folders and extension with a new file
// name, one name for one original file name: the Gravity Forms field and
// its file row share one, the WPForms value, file, and protected file
// another, and two files never share one. The Gravity Forms file row's
// key, the SHA-512 of the field's file URL in the input, is the SHA-512
// of the field's new URL in the output, so that no kept key confirms a
// guessed original name. The Flamingo contact's post_name is its new
// post_title email made into a slug as Flamingo makes it (D-03).
func TestFormsGiveFilesNewNamesAndTheContactASlugOfItsNewEmail(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms files")
	mustExit(t, r, 0)
	out := r.stdout
	gfIn, gf := gfMeta(t, in, "wp_gf_entry_meta")["1"], gfMeta(t, out, "wp_gf_entry_meta")["1"]
	var fileKey string
	for k := range gfIn {
		if len(k) == 128 {
			fileKey = k
		}
	}
	if fileKey == "" || fileKey != sha512Hex(gfIn["6"]) {
		t.Fatalf("the fixture's Gravity Forms entry 1 has no file row under the SHA-512 of its field 6 URL %q", gfIn["6"])
	}
	var newKey string
	for k := range gf {
		if len(k) == 128 {
			newKey = k
		}
	}
	if newKey != sha512Hex(gf["6"]) || newKey == fileKey {
		t.Errorf("gf file row key: %q, want %q, the SHA-512 of the new URL %q, in place of %q (D-23)",
			newKey, sha512Hex(gf["6"]), gf["6"], fileKey)
	}
	rowIn, row := plainLeaves(t, "file row", gfIn[fileKey]), plainLeaves(t, "file row", gf[newKey])
	pmIn, pm := wooMeta(t, in, "wp_postmeta")["310"], wooMeta(t, out, "wp_postmeta")["310"]
	wpIn := jsonStrings(t, wooRowByID(t, in, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	wp := jsonStrings(t, wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	ffIn := jsonStrings(t, wooRowByID(t, in, "wp_fluentform_submissions", "1")[ffResponse])
	ff := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse])
	multiIn, multi := jsonStrings(t, gfIn["14"]), jsonStrings(t, gf["14"])
	files := map[string][2]string{
		"gf 6":                        {gfIn["6"], gf["6"]},
		"gf file row path":            {rowIn["path"], row["path"]},
		"gf file row url":             {rowIn["url"], row["url"]},
		"gf file row file_name":       {rowIn["file_name"], row["file_name"]},
		"gf 13 (signature)":           {gfIn["13"], gf["13"]},
		"gf 14 file 0":                {multiIn["0"], multi["0"]},
		"gf 14 file 1":                {multiIn["1"], multi["1"]},
		"wpforms 6/value":             {wpIn["6/value"], wp["6/value"]},
		"wpforms 6/file":              {wpIn["6/file"], wp["6/file"]},
		"wpforms 6/file_original":     {wpIn["6/file_original"], wp["6/file_original"]},
		"wpforms 6/file_user_name":    {wpIn["6/file_user_name"], wp["6/file_user_name"]},
		"wpforms 7/value_raw/0/value": {wpIn["7/value_raw/0/value"], wp["7/value_raw/0/value"]},
		"wpforms 7/value_raw/1/file":  {wpIn["7/value_raw/1/file"], wp["7/value_raw/1/file"]},
		"fluentform file-upload/0":    {ffIn["file-upload/0"], ff["file-upload/0"]},
		"wpforms_protected_files 1 file": {wooRowByID(t, in, "wp_wpforms_protected_files", "1")[wpProtectedFile],
			wooRowByID(t, out, "wp_wpforms_protected_files", "1")[wpProtectedFile]},
		"flamingo 310 _field_your-file": {pmIn["_field_your-file"], pm["_field_your-file"]},
	}
	for _, at := range sortedKeys(files) {
		v := files[at]
		if why := testutil.FileRedrawError(v[0], v[1]); why != "" {
			t.Errorf("%s: %q is not a file drawn again from %q: %s (D-04)", at, v[1], v[0], why)
		}
	}
	name := testutil.FileName
	for _, same := range [][]string{
		{"gf 6", "gf file row path", "gf file row url", "gf file row file_name"},
		{"wpforms 6/value", "wpforms 6/file", "wpforms_protected_files 1 file"},
		{"wpforms 6/file_original", "wpforms 6/file_user_name"},
	} {
		for _, at := range same[1:] {
			if a, b := name(files[same[0]][1]), name(files[at][1]); a != b {
				t.Errorf("%s and %s hold one original file name, but the new names %q and %q differ (D-04)", same[0], at, a, b)
			}
		}
	}
	if name(multi["0"]) == name(multi["1"]) || name(files["gf 6"][1]) == name(files["gf 13 (signature)"][1]) {
		t.Errorf("two original files got one new name: %q, %q, %q, %q", multi["0"], multi["1"], gf["6"], gf["13"])
	}
	contact := wooRowByID(t, out, "wp_posts", "320")
	if contact[postTitle] == formAdaEmail || contact[postName] != flamingoSlug(contact[postTitle]) {
		t.Errorf("flamingo contact 320: post_name %q, want %q, the slug of its new post_title %q (D-03)",
			contact[postName], flamingoSlug(contact[postTitle]), contact[postTitle])
	}
}
