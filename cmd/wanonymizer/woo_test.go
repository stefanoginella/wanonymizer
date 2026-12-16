package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// wooStyles are the styles that each WooCommerce golden run checks.
var wooStyles = []string{testutil.Realistic, testutil.Synthetic}

// M-005.AC-01: run from a FILE, the WooCommerce fixture, with a canary in
// every personal or secret column, key, and serialized or JSON field that
// Scope replaces, empties, or turns into filler, and its orders in HPOS
// and in posts at once, leaves no canary marker and no original IP
// address, phone number, redrawn postcode, rate-limit hash, or card
// fragment in the output, on stderr, or in the --report JSON. Edge: the
// canary emails of the kept and swept keys (an extra _billing_* key, a
// _wc_other/* key, a system order note, the logs) are replaced too.
func TestWooCommerceDumpLeavesNoCanaryInTheOutputOrTheReports(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, v := range wooValues {
		if !wholeValue(v).Match(in) {
			t.Fatalf("the fixture does not hold the value %q", v)
		}
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, rep := wooRun(t, in, style, testutil.FileInput, "woo canaries "+style)
			mustExit(t, r, 0)
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
				assertNoCanary(t, out.what, out.b, ruledCanary, sweptCanary)
				assertNoWords(t, out.what, out.b, wooValues)
			}
		})
	}
}

// M-005.AC-02: run from a FILE in each style, the WooCommerce fixture
// comes out as its template woocommerce-11.3.want.sql: every field of
// Scope holds its replacement by kind (names by D-05: the account's new
// names where they equal the account's, names of their own elsewhere;
// the fixed street, company, and city values word for word; emails,
// phones, IPv4 and IPv6 addresses, logins, a url under example.com for
// the webhook, filler of the original's byte length, redrawn postcodes,
// and the emptied keys and secrets empty), one original gives one value
// of a kind in every table, key, and field, an empty company, street
// line, postcode, or city stays empty, every other byte is kept, and
// every serialized value reads whole with its new s: lengths.
func TestWooCommerceDumpMatchesItsTemplate(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	want := readTestdata(t, wooFixture+".want.sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo template "+style)
			mustExit(t, r, 0)
			testutil.MatchGoldenInput(t, want, r.stdout, style, testutil.FileInput)
			testutil.CheckSerializedValues(t, r.stdout)
		})
	}
}

// reAnyEmail is an email replacement of either style.
var reAnyEmail = map[string]*regexp.Regexp{
	testutil.Realistic: testutil.ReRealisticEmail,
	testutil.Synthetic: regexp.MustCompile(`^user-[a-z2-7]{4,}@example\.com$`),
}

// actionArgs returns the JSON args of an Action Scheduler action of dump:
// its extended_args when it has them, else its args.
func actionArgs(t *testing.T, dump []byte, id string) []any {
	t.Helper()
	row := wooRowByID(t, dump, "wp_actionscheduler_actions", id)
	text := row[6]
	if row[13] != "" {
		text = row[13]
	}
	var v []any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("action %s: the args are not a JSON array (%v): %q", id, err, text)
	}
	return v
}

// createdCustomer returns the customer fields of the args of the pending
// woocommerce_created_customer email (action 2): [filter, [id, fields,
// generated], locale] (R-008).
func createdCustomer(t *testing.T, dump []byte) map[string]any {
	t.Helper()
	args := actionArgs(t, dump, "2")
	hook, ok := args[1].([]any)
	if !ok || len(hook) < 2 {
		t.Fatalf("action 2: no hook args in %v", args)
	}
	fields, ok := hook[1].(map[string]any)
	if !ok {
		t.Fatalf("action 2: no customer fields in %v", args)
	}
	return fields
}

// addressRow returns the wp_wc_order_addresses row of an order and type.
func addressRow(t *testing.T, dump []byte, order, kind string) []string {
	t.Helper()
	for _, r := range wooRows(t, dump, "wp_wc_order_addresses") {
		if r[addrOrder] == order && r[addrType] == kind {
			return r
		}
	}
	t.Fatalf("wp_wc_order_addresses has no %s row of order %s", kind, order)
	return nil
}

// sameEverywhere checks that every place holds one value that is not the
// original and, when form is not nil, has its form.
func sameEverywhere(t *testing.T, what, orig string, form *regexp.Regexp, places map[string]string) {
	t.Helper()
	var first, firstAt string
	for _, at := range sortedKeys(places) {
		v := places[at]
		if strings.EqualFold(v, orig) {
			t.Errorf("%s at %s is still the original %q", what, at, orig)
		}
		if form != nil && !form.MatchString(v) {
			t.Errorf("%s at %s is %q, not of its replacement's form", what, at, v)
		}
		if firstAt == "" {
			first, firstAt = v, at
			continue
		}
		if v != first {
			t.Errorf("%s at %s is %q, but %q at %s: want one replacement everywhere", what, at, v, first, firstAt)
		}
	}
}

// M-005.AC-02: one registered customer's email, login, postcode, phone,
// and IP get one replacement each in every place that holds them: her
// users row, her user meta (also _wc_email_verified_wp, the new email in
// lower case), both copies of her orders (HPOS columns, the address rows,
// and the legacy post meta), her download permission and download log,
// the customer lookup, the coupon's _used_by_email after its user ID, her
// session's customer, and the args of a pending email to her in Action
// Scheduler; each differs from the original.
func TestWooCommerceGivesOneCustomerOneReplacementEverywhere(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo one customer "+style)
			mustExit(t, r, 0)
			out := r.stdout
			um, pm := wooMeta(t, out, "wp_usermeta")["23"], wooMeta(t, out, "wp_postmeta")
			lookup := wooRowByID(t, out, "wp_wc_customer_lookup", "1")
			session := sessionCustomer(t, wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2])
			created := createdCustomer(t, out)
			usedBy, ok := strings.CutPrefix(pm["300"]["_used_by_email"], "23:")
			if !ok {
				t.Errorf("the coupon's _used_by_email %q lost its user ID 23", pm["300"]["_used_by_email"])
			}
			createdEmail, _ := created["user_email"].(string)
			createdLogin, _ := created["user_login"].(string)
			email := map[string]string{
				"wp_users 23 user_email":                  wooRowByID(t, out, "wp_users", "23")[4],
				"usermeta billing_email":                  um["billing_email"],
				"usermeta _wc_email_verified_wp":          um["_wc_email_verified_wp"],
				"wc_orders 101 billing_email":             wooRowByID(t, out, "wp_wc_orders", "101")[orderBillingEmail],
				"wc_orders 102 billing_email":             wooRowByID(t, out, "wp_wc_orders", "102")[orderBillingEmail],
				"wc_order_addresses 101 billing email":    addressRow(t, out, "101", "billing")[addrEmail],
				"wc_order_addresses 102 billing email":    addressRow(t, out, "102", "billing")[addrEmail],
				"postmeta 101 _billing_email":             pm["101"]["_billing_email"],
				"postmeta 102 _billing_email":             pm["102"]["_billing_email"],
				"download permission 1 user_email":        wooRowByID(t, out, "wp_woocommerce_downloadable_product_permissions", "1")[5],
				"customer lookup 1 email":                 lookup[lookupEmail],
				"coupon _used_by_email":                   usedBy,
				"session 23 billing_email":                session["billing_email"],
				"woocommerce_created_customer user_email": createdEmail,
			}
			sameEverywhere(t, "the email", "rcnry.ada@mail.test", reAnyEmail[style], email)
			if v := um["_wc_email_verified_wp"]; v != strings.ToLower(v) {
				t.Errorf("_wc_email_verified_wp %q is not in lower case", v)
			}
			sameEverywhere(t, "the login", "rcnry_ada", nil, map[string]string{
				"wp_users 23 user_login":                  wooRowByID(t, out, "wp_users", "23")[1],
				"customer lookup 1 username":              lookup[lookupUsername],
				"woocommerce_created_customer user_login": createdLogin,
			})
			sameEverywhere(t, "the billing postcode", "CB1 2AB", nil, map[string]string{
				"usermeta billing_postcode":      um["billing_postcode"],
				"wc_order_addresses 101 billing": addressRow(t, out, "101", "billing")[addrPostcode],
				"postmeta 101 _billing_postcode": pm["101"]["_billing_postcode"],
				"customer lookup 1 postcode":     lookup[lookupPostcode],
				"session 23 billing_postcode":    session["billing_postcode"],
			})
			sameEverywhere(t, "the billing phone", "+1 201-555-0142", nil, map[string]string{
				"usermeta billing_phone":               um["billing_phone"],
				"wc_order_addresses 101 billing phone": addressRow(t, out, "101", "billing")[addrPhone],
				"wc_order_addresses 102 billing phone": addressRow(t, out, "102", "billing")[addrPhone],
				"postmeta 101 _billing_phone":          pm["101"]["_billing_phone"],
				"postmeta 102 _billing_phone":          pm["102"]["_billing_phone"],
				"customer lookup 1 billing_phone":      lookup[lookupBillingPhone],
				"session 23 billing_phone":             session["billing_phone"],
			})
			sameEverywhere(t, "the IP address", "192.0.2.10", nil, map[string]string{
				"wc_orders 101 ip_address":          wooRowByID(t, out, "wp_wc_orders", "101")[orderIP],
				"wc_orders 102 ip_address":          wooRowByID(t, out, "wp_wc_orders", "102")[orderIP],
				"postmeta 101 _customer_ip_address": pm["101"]["_customer_ip_address"],
				"download log 1 user_ip_address":    wooRowByID(t, out, "wp_wc_download_log", "1")[4],
			})
			sameEverywhere(t, "the gift's shipping postcode", "90012-3456", nil, map[string]string{
				"wc_order_addresses 102 shipping": addressRow(t, out, "102", "shipping")[addrPostcode],
				"postmeta 102 _shipping_postcode": pm["102"]["_shipping_postcode"],
			})
		})
	}
}

// personName is a first and a last name.
type personName struct{ first, last string }

// M-005.AC-02 (D-05): a billing or shipping first or last name equal to
// the order customer's original account name gets that customer's new
// first or last name: in both copies of her orders, her user meta, the
// customer lookup, her session, and the PayPal payer keys of another
// customer's order. Edges: the gift order's shipping name, a guest's
// name, and an order whose billing name differs from the account name
// get names of their own, the same in both copies of an order and in the
// customer lookup, and not the customer's new name.
func TestWooCommerceNamesFollowTheOrderCustomer(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo names "+style)
			mustExit(t, r, 0)
			out := r.stdout
			um, pm, om := wooMeta(t, out, "wp_usermeta"), wooMeta(t, out, "wp_postmeta"), wooMeta(t, out, "wp_wc_orders_meta")
			hpos := func(order, kind string) personName {
				row := addressRow(t, out, order, kind)
				return personName{row[addrFirst], row[addrLast]}
			}
			meta := func(m map[string]string, prefix string) personName {
				return personName{m[prefix+"first_name"], m[prefix+"last_name"]}
			}
			lookup := func(id string) personName {
				row := wooRowByID(t, out, "wp_wc_customer_lookup", id)
				return personName{row[lookupFirst], row[lookupLast]}
			}
			session := sessionCustomer(t, wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2])

			ada, bob := meta(um["23"], ""), meta(um["24"], "")
			for _, c := range []struct {
				who  string
				orig personName
				new  personName
				at   map[string]personName
			}{
				{"user 23", personName{"Rcnry-Ada", "Rcnry-Lovelace"}, ada, map[string]personName{
					"order 101 billing (HPOS)":   hpos("101", "billing"),
					"order 101 shipping (HPOS)":  hpos("101", "shipping"),
					"order 101 billing (posts)":  meta(pm["101"], "_billing_"),
					"order 101 shipping (posts)": meta(pm["101"], "_shipping_"),
					"order 102 billing (HPOS)":   hpos("102", "billing"),
					"order 102 billing (posts)":  meta(pm["102"], "_billing_"),
					"user meta billing":          meta(um["23"], "billing_"),
					"user meta shipping":         meta(um["23"], "shipping_"),
					"customer lookup 1":          lookup("1"),
					"session billing":            meta(session, "billing_"),
					"session shipping":           meta(session, "shipping_"),
				}},
				{"user 24", personName{"Rcnry-Bob", "Rcnry-Builder"}, bob, map[string]personName{
					"order 106 billing (HPOS)":       hpos("106", "billing"),
					"order 106 shipping (HPOS)":      hpos("106", "shipping"),
					"order 106 billing (posts)":      meta(pm["106"], "_billing_"),
					"order 106 shipping (posts)":     meta(pm["106"], "_shipping_"),
					"order 106 PayPal payer (posts)": {pm["106"]["Payer first name"], pm["106"]["Payer last name"]},
					"order 106 PayPal payer (HPOS)":  {om["106"]["Payer first name"], om["106"]["Payer last name"]},
					"user meta billing":              meta(um["24"], "billing_"),
					"user meta shipping":             meta(um["24"], "shipping_"),
					"customer lookup 2":              lookup("2"),
				}},
			} {
				if c.new == c.orig || c.new.first == "" || c.new.last == "" {
					t.Fatalf("%s: first_name and last_name %v, want the new names of the account", c.who, c.new)
				}
				for _, at := range sortedKeys(c.at) {
					if got := c.at[at]; got != c.new {
						t.Errorf("%s, %s: names %v, want the account's new names %v (D-05)", c.who, at, got, c.new)
					}
				}
			}

			for _, c := range []struct {
				who   string
				orig  personName
				owner personName // the order customer's new names, if any
				at    map[string]personName
			}{
				{"the gift's recipient", personName{"Rcnry-Giftfirst", "Rcnry-Giftlast"}, ada, map[string]personName{
					"order 102 shipping (HPOS)":  hpos("102", "shipping"),
					"order 102 shipping (posts)": meta(pm["102"], "_shipping_"),
				}},
				{"a billing name other than the account's", personName{"Rcnry-Augusta", "Rcnry-King"}, ada, map[string]personName{
					"order 103 billing (HPOS)":  hpos("103", "billing"),
					"order 103 billing (posts)": meta(pm["103"], "_billing_"),
				}},
				{"a guest", personName{"Rcnry-Guestfirst", "Rcnry-Guestlast"}, personName{}, map[string]personName{
					"order 104 billing (HPOS)":   hpos("104", "billing"),
					"order 104 shipping (HPOS)":  hpos("104", "shipping"),
					"order 104 billing (posts)":  meta(pm["104"], "_billing_"),
					"order 104 shipping (posts)": meta(pm["104"], "_shipping_"),
					"customer lookup 3":          lookup("3"),
				}},
			} {
				var first personName
				for i, at := range sortedKeys(c.at) {
					got := c.at[at]
					switch {
					case got.first == "" || got.last == "":
						t.Errorf("%s, %s: names %v, want names of their own", c.who, at, got)
					case got.first == c.orig.first || got.last == c.orig.last:
						t.Errorf("%s, %s: names %v keep an original of %v", c.who, at, got, c.orig)
					case got == c.owner:
						t.Errorf("%s, %s: names %v are the order customer's new names; want names of their own (D-05)", c.who, at, got)
					case i > 0 && got != first:
						t.Errorf("%s, %s: names %v, but %v elsewhere: want the same names for the same original", c.who, at, got, first)
					}
					if i == 0 {
						first = got
					}
				}
			}
		})
	}
}

// M-005.AC-02 (D-08, D-11, I-001 D-16, report D-17): the README names
// each fixed value word for word in a code span: the street value, the
// company value, the city value, and the second city value used when a
// tax rate of the shop names the first.
func TestWooCommerceFixedValuesAreTheOnesTheReadmeNames(t *testing.T) {
	spans := backtickSpans(readFile(t, filepath.Join("..", "..", "README.md")))
	for _, v := range []string{exampleStreet, exampleCompany, exampleCity, sampleCity} {
		if !slices.Contains(spans, v) {
			t.Errorf("README.md does not name the fixed value %q in a code span", v)
		}
	}
}

// M-005.AC-02 (D-11, report D-17): when a tax rate of the shop names the
// city value Example City, every city that no rate names becomes the
// second city value Sample City, so no address matches that rate by its
// new city; a city that a rate names stays.
func TestWooCommerceCityValueAvoidsACityThatARateNames(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	rows := insertOf(t, in, "wp_woocommerce_tax_rate_locations")
	extra := bytes.Replace(rows, []byte(");\n"), []byte("),(11,'EXAMPLE CITY',5,'city');\n"), 1)
	dump := bytes.Replace(in, rows, extra, 1)
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "woo second city")
	mustExit(t, r, 0)
	inAddr, outAddr := wooAddresses(t, dump), wooAddresses(t, r.stdout)
	checked := 0
	for _, key := range sortedKeys(inAddr) {
		a, b := inAddr[key], outAddr[key]
		switch a.City {
		case "":
			if b.City != "" {
				t.Errorf("%s: the empty city became %q", key, b.City)
			}
		case "Los Angeles", "Amsterdam":
			if b.City != a.City {
				t.Errorf("%s: the city %q that a rate names became %q", key, a.City, b.City)
			}
		default:
			checked++
			if b.City != sampleCity {
				t.Errorf("%s: city %q, want %q: a rate names %q", key, b.City, sampleCity, exampleCity)
			}
		}
	}
	if checked == 0 {
		t.Fatal("the fixture has no address whose city no rate names")
	}
	if bytes.Contains(r.stdout, []byte("'"+exampleCity+"'")) {
		t.Errorf("the output still holds the city value %q, which a rate names", exampleCity)
	}
}

// M-005.AC-02: each wc_rate_limits key that holds a hash of an IP
// address or an email (store_api_request_<md5 of the IP>,
// stock_notifications_signup_ip_ and _email_<sha256>) is replaced: it
// differs from the original, holds no part of its hash, and is unique in
// the table; the keys that hold a user ID stay.
func TestWooCommerceReplacesRateLimitKeysThatHoldAHash(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "woo rate limits")
	mustExit(t, r, 0)
	before, after := wooRows(t, in, "wp_wc_rate_limits"), wooRows(t, r.stdout, "wp_wc_rate_limits")
	if len(after) != len(before) {
		t.Fatalf("wp_wc_rate_limits has %d rows, want %d", len(after), len(before))
	}
	reHash := regexp.MustCompile(`[0-9a-f]{32,64}$`)
	seen := map[string]bool{}
	for i, row := range before {
		orig, got := row[1], after[i][1]
		if seen[got] {
			t.Errorf("row %s: key %q is also another row's: want unique keys", row[0], got)
		}
		seen[got] = true
		hash := reHash.FindString(orig)
		if hash == "" {
			if got != orig {
				t.Errorf("row %s: key %q of a user ID became %q, want it kept", row[0], orig, got)
			}
			continue
		}
		if got == orig || strings.Contains(got, hash[:16]) || strings.Contains(got, hash[len(hash)-16:]) {
			t.Errorf("row %s: key %q still holds the hash of %q", row[0], got, orig)
		}
	}
}

// wooKeptTables are the tables that M-005 keeps whole (AC-03): tax and
// shipping, order items, the lookup and stats tables, and the order keys
// of wc_order_operational_data.
var wooKeptTables = []string{
	"wp_woocommerce_tax_rates", "wp_woocommerce_tax_rate_locations", "wp_woocommerce_shipping_zones",
	"wp_woocommerce_shipping_zone_locations", "wp_woocommerce_shipping_zone_methods", "wp_woocommerce_order_items",
	"wp_woocommerce_order_itemmeta", "wp_wc_order_stats", "wp_wc_order_product_lookup", "wp_wc_order_tax_lookup",
	"wp_wc_order_coupon_lookup", "wp_wc_product_meta_lookup", "wp_wc_category_lookup",
	"wp_wc_product_attributes_lookup", "wp_wc_tax_rate_classes", "wp_wc_order_operational_data", "wp_wc_reserved_stock",
}

// M-005.AC-03 (D-01, D-13): the tax and shipping tables, order items, the
// lookup and stats tables, and the order keys of the operational data
// keep every byte of their INSERT statements.
func TestWooCommerceKeepsTaxShippingItemAndLookupTables(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "woo kept tables")
	mustExit(t, r, 0)
	for _, table := range wooKeptTables {
		assertSameBytes(t, table, insertOf(t, in, table), insertOf(t, r.stdout, table))
	}
}

// assertKeptColumns checks that the rows of table, matched by their first
// column, keep the raw bytes of the columns whose position keep allows.
func assertKeptColumns(t *testing.T, in, out []byte, table string, keep func(row []cell, col int) bool) {
	t.Helper()
	before, after := rowCells(t, in, table), rowCells(t, out, table)
	if len(before) != len(after) {
		t.Fatalf("%s: %d rows became %d", table, len(before), len(after))
	}
	n := 0
	for i, row := range before {
		for col := range row {
			if !keep(row, col) {
				continue
			}
			n++
			if after[i][col].raw != row[col].raw {
				t.Errorf("%s row %s column %d: %s became %s, want it kept", table, row[0].raw, col, row[col].raw, after[i][col].raw)
			}
		}
	}
	if n == 0 {
		t.Errorf("%s: no kept value was checked", table)
	}
}

// wooKeptKeys are the order meta keys whose values M-005 keeps (AC-03):
// order keys, links, transaction IDs (D-13), dates and totals (D-01),
// countries and states, and the attribution's source and referrer.
var wooKeptKeys = []string{
	"_order_key", "_customer_user", "_payment_method", "_order_currency", "_order_total", "_order_tax",
	"_transaction_id", "_date_paid", "_cart_hash", "_billing_country", "_billing_state", "_shipping_country",
	"_shipping_state", "_refund_amount", "_refunded_by", "Transaction ID", "Payment type", "_paypal_capture_id",
	"_paypal_order_id", "_wc_order_attribution_source_type", "_wc_order_attribution_referrer",
	"billing_country", "billing_state", "shipping_country", "shipping_state",
}

// M-005.AC-03 (D-01, D-13): order IDs and links, order keys (and each
// order post's post_password), dates, totals, statuses, payment methods,
// transaction IDs, countries, and states keep their bytes in both copies
// of each order, the download permissions, the customer lookup, the user
// meta, and the store's country option.
func TestWooCommerceKeepsOrderKeysIDsDatesTotalsStatusesAndCountries(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "woo kept columns")
	mustExit(t, r, 0)
	out := r.stdout
	except := func(cols ...int) func([]cell, int) bool {
		return func(_ []cell, col int) bool { return !slices.Contains(cols, col) }
	}
	only := func(cols ...int) func([]cell, int) bool {
		return func(_ []cell, col int) bool { return slices.Contains(cols, col) }
	}
	keyed := func(_ []cell, col int) bool { return col != 3 }
	keptKey := func(row []cell, col int) bool { return slices.Contains(wooKeptKeys, row[2].val) }
	assertKeptColumns(t, in, out, "wp_wc_orders", except(orderBillingEmail, orderIP, orderUserAgent, orderNote))
	assertKeptColumns(t, in, out, "wp_wc_order_addresses", only(0, addrOrder, addrType, addrState, addrCountry))
	assertKeptColumns(t, in, out, "wp_wc_customer_lookup", only(0, lookupUser, 6, 7, lookupCountry, lookupState))
	assertKeptColumns(t, in, out, "wp_woocommerce_downloadable_product_permissions", except(5))
	assertKeptColumns(t, in, out, "wp_wc_download_log", except(4))
	assertKeptColumns(t, in, out, "wp_posts", func(row []cell, col int) bool {
		return strings.HasPrefix(row[20].val, "shop_order") && col != 6
	})
	for _, table := range []string{"wp_postmeta", "wp_wc_orders_meta", "wp_usermeta"} {
		assertKeptColumns(t, in, out, table, keyed)
		assertKeptColumns(t, in, out, table, func(row []cell, col int) bool { return col == 3 && keptKey(row, col) })
	}
	opts := wooOptions(t, out)
	for name, want := range map[string]string{"woocommerce_default_country": "GB", "woocommerce_tax_based_on": "base"} {
		if opts[name] != want {
			t.Errorf("option %s = %q, want %q as it is", name, opts[name], want)
		}
	}
}

// M-005.AC-03 (D-03; supersedes M-003.AC-02 for the order notes that
// WooCommerce writes): a note by WooCommerce itself (author WooCommerce)
// keeps its author, agent, and body, but for an email in it, which the
// sweep replaces; a note that staff wrote keeps the core comment rules:
// its body is filler of the original's byte length and its agent is
// emptied. A product review's body is filler too (D-16).
func TestWooCommerceSystemOrderNotesKeepTheirTextAndStaffNotesBecomeFiller(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "woo notes")
	mustExit(t, r, 0)
	const author, content, agent = 2, 8, 11
	before := map[string][]string{}
	for _, row := range wooRows(t, in, "wp_comments") {
		before[row[0]] = row
	}
	after := map[string][]string{}
	for _, row := range wooRows(t, r.stdout, "wp_comments") {
		after[row[0]] = row
	}
	for _, id := range []string{"1", "2"} {
		b, a := before[id], after[id]
		if a == nil {
			t.Fatalf("comment %s is gone", id)
		}
		if a[author] != "WooCommerce" || a[agent] != "WooCommerce" {
			t.Errorf("system note %s: author %q and agent %q, want WooCommerce and WooCommerce as they are", id, a[author], a[agent])
		}
		if id == "2" && a[content] != b[content] {
			t.Errorf("system note 2: body %q, want %q as it is", a[content], b[content])
		}
	}
	const prefix, payer = "Payment received from ", "scnry.payer@scnry-mail.it"
	suffix := strings.TrimPrefix(before["1"][content], prefix+payer)
	body := after["1"][content]
	mid, ok := strings.CutPrefix(body, prefix)
	if ok {
		mid, ok = strings.CutSuffix(mid, suffix)
	}
	if !ok || !testutil.ReRealisticEmail.MatchString(mid) {
		t.Errorf("system note 1: body %q, want %q with the payer's email replaced and every other byte kept", body, before["1"][content])
	}
	for _, id := range []string{"3", "4", "5"} {
		b, a := before[id], after[id]
		if a == nil {
			t.Fatalf("comment %s is gone", id)
		}
		if len(a[content]) != len(b[content]) || a[content] == b[content] || !regexp.MustCompile(`^[A-Za-z .,]*[A-Za-z][A-Za-z .,]*$`).MatchString(a[content]) {
			t.Errorf("comment %s: body %q, want filler of %d bytes (the core comment rule)", id, a[content], len(b[content]))
		}
		if a[agent] != "" {
			t.Errorf("comment %s: agent %q, want it emptied (the core comment rule)", id, a[agent])
		}
	}
}
