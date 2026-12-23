package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// extFixture is the synthetic shop of M-007 in testdata/, written by
// gen-woocommerce-extensions.py from R-010: the WooCommerce shop of
// wooFixture (gen-woocommerce.py) with the data of WooCommerce
// Subscriptions 9.5.0, Stripe 11.3.0, PayPal Payments 4.2.3 (and the
// retired PayPal Express Checkout), Memberships 1.30.4, and Bookings
// 3.19.0, a canary in every value that M-007 Scope replaces, empties,
// removes, or turns into filler. What it adds:
//
//   - subscription 110 of user 23 (Stripe), in HPOS and as a legacy post,
//     its renewal order 111 (Stripe IDs, a legacy account_password row)
//     and its switch order 115 (PayPal Payments payer meta, a fraud
//     result, nonces);
//   - guest subscription 112 (PayPal Payments, PayPal Express Checkout,
//     and PayPal Standard subscription keys);
//   - gift subscription 113 of user 24, billed under a name other than
//     the account's and shipped to user 25 (carol), its recipient;
//   - membership 120 of user 23 with its plan 121, a note by WooCommerce
//     and one by staff, a login token, and profile fields in user meta
//     (slugs with and without a name hint), order item meta, and the
//     session;
//   - booking 130 of order 101 with its resource 131 and person type 132,
//     an availability row from Google Calendar, and the calendar options;
//   - Stripe and PayPal settings, caches, and transients; payment tokens
//     and their meta; the session of user 23 with the PayPal order object
//     in its 4.2.3 shape (private properties, the payer's birth date a
//     DateTime) and checkout form (ppcp); and the Stripe webhook args of Action
//     Scheduler, two over 191 characters (actions 4 and 6), one under
//     (action 5, an address with no country beside it).
const extFixture = "woocommerce-extensions"

// The orders, subscriptions, and posts that the fixture adds.
const (
	extSub, extRenewal, extGuestSub, extGiftSub, extSwitch = "110", "111", "112", "113", "115"
	extMembership, extPlan, extBooking, extStripeEvent     = "120", "121", "130", "140"
)

// extValues are the original values of the fixture that hold no canary
// marker and that the run replaces or empties: those of the M-005 shop,
// and the card digits, birth dates (a Klarna token's, the PayPal payer's,
// and a Memberships profile field's), PayPal phone number, and the
// postcode of a deleted gift recipient of the extensions. None may be in
// the output or a report.
var extValues = append(slices.Clone(wooValues),
	"9183", "9184", "9185", "9187", "1987-06-05", "1986-04-03", "1979-08-14", "2015550142", "LS1 4AP")

// extFixedLock is the one value of both staging-lock options in every
// output (M-007 D-05, D-07, D-11): https://example.invalid in the form
// that Subscriptions 9.5.0 stores (WCS_Staging::get_duplicate_site_lock_key,
// class-wcs-staging.php:172-183), the scheme, then the rest of the URL
// with the marker _[wc_subscriptions_siteurl]_ at intval(strlen / 2) of
// the rest.
const extFixedLock = "https://example_[wc_subscriptions_siteurl]_.invalid"

// extProfileFieldKeys are the Memberships profile field keys of user 23
// in the fixture: keys without a rule (D-10), kept and swept with their
// name hints, listed in the report, and removed under --strict.
var extProfileFieldKeys = []string{
	"_wc_memberships_profile_field_phone_note", "_wc_memberships_profile_field_newsletter",
	"_wc_memberships_profile_field_interests", "_wc_memberships_profile_field_date_of_birth",
	"_wc_memberships_profile_field_home_address", "_wc_memberships_profile_field_full_name",
}

// extSharedMembershipKeys are the postmeta keys of membership 120 that
// other plugins write too (D-15): its dates and links, keys without a
// rule, kept and swept by default and removed under --strict.
var extSharedMembershipKeys = []string{
	"_start_date", "_end_date", "_cancelled_date", "_paused_date", "_order_id", "_product_id", "_subscription_id",
	"_previous_owners",
}

// extRemovedOptions are the options that the run removes (D-02): the
// Stripe caches and transients, the PayPal Payments transients, and the
// Google Calendar token, key, salt, and transients of Bookings, each
// transient with its timeout row.
var extRemovedOptions = []string{
	"wcstripe_cache_live_account_data",
	"wcstripe_cache_live_payment_method_for_source_pm_xcnryCache01",
	"wcstripe_prefetch_live_account_data",
	"_transient_stripe_customer_cus_kcnryAda001", "_transient_timeout_stripe_customer_cus_kcnryAda001",
	"_transient_stripe_sources_cus_kcnryAda001", "_transient_timeout_stripe_sources_cus_kcnryAda001",
	"_transient_stripe_payment_methods_cardcus_kcnryAda001",
	"_transient_timeout_stripe_payment_methods_cardcus_kcnryAda001",
	"_transient_ppcp-paypal-bearerppcp-bearer", "_transient_timeout_ppcp-paypal-bearerppcp-bearer",
	"_transient_ppcp_ru_KCNRYPPORDER115", "_transient_timeout_ppcp_ru_KCNRYPPORDER115",
	"_transient_ppcp_cart_by_order_KCNRYPPORDER115", "_transient_timeout_ppcp_cart_by_order_KCNRYPPORDER115",
	"wc_bookings_gcalendar_refresh_token", "BOOKINGS_ENCRYPTION_KEY", "BOOKINGS_ENCRYPTION_SALT",
	"_transient_wc_bookings_gcalendar_access_token", "_transient_timeout_wc_bookings_gcalendar_access_token",
	"_transient_wc_bookings_gcalendar_sync_token", "_transient_timeout_wc_bookings_gcalendar_sync_token",
}

// propName returns a key of a serialized value without the \0Class\0 or
// \0*\0 prefix that PHP gives a private or protected property.
func propName(k string) string {
	if i := strings.LastIndexByte(k, 0); i >= 0 {
		return k[i+1:]
	}
	return k
}

// plainPath returns a path of comparePHP or phpLeaves with each
// property's prefix taken off: a rule names a property by its name
// (M-007 plan).
func plainPath(p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = propName(parts[i])
	}
	return strings.Join(parts, "/")
}

// plainLeaves returns the strings of a serialized value by plain path,
// a string that holds a serialized array walked as that array.
func plainLeaves(t *testing.T, what, text string) map[string]string {
	t.Helper()
	raw := map[string]string{}
	phpLeaves(mustPHP(t, what, text), "", raw)
	out := map[string]string{}
	for k, v := range raw {
		out[plainPath(k)] = v
	}
	return out
}

// sessionPPCP returns the strings of the PayPal Payments value ppcp of a
// session value (the PayPal order object and the posted checkout form)
// by plain path, such as order/payer/email_address.
func sessionPPCP(t *testing.T, value string) map[string]string {
	t.Helper()
	outer := mustPHP(t, "a session value", value)
	p, ok := outer.get("ppcp")
	if !ok || p.kind != 's' {
		t.Fatalf("the session value has no ppcp string: %q", value)
	}
	return plainLeaves(t, "the session's ppcp value", p.str)
}

// extArgs returns the JSON args of an Action Scheduler action of dump:
// its extended_args when it has them, else its args.
func extArgs(t *testing.T, dump []byte, id string) string {
	t.Helper()
	row := wooRowByID(t, dump, "wp_actionscheduler_actions", id)
	if row[13] != "" {
		return row[13]
	}
	return row[6]
}

// emptiedWhole reports whether v holds no non-empty string: it is empty,
// or a serialized or JSON value whose every string is empty (a value
// emptied whole, or field by field).
func emptiedWhole(v string) bool {
	if v == "" {
		return true
	}
	if pv, err := readPHP(v); err == nil {
		leaves := map[string]string{}
		phpLeaves(pv, "", leaves)
		for _, s := range leaves {
			if s != "" {
				return false
			}
		}
		return true
	}
	ls, err := jsonLeaves(v)
	if err != nil {
		return false
	}
	for _, l := range ls {
		if s, ok := l.tok.(string); ok && !l.key && s != "" {
			return false
		}
	}
	return true
}

// The not-checked line that names the packs with rules: the start and
// the end of M-005's line, word for word, around the list of the packs.
const (
	packsLinePrefix = "Only the tables of the "
	packsLineSuffix = " have rules: every other table, the tables of other plugins and themes included, " +
		"is a table without a rule."
)

// extPackNames are the names of the built-in packs that M-007.AC-06
// wants in the not-checked line of the packs with rules: the core and
// WooCommerce packs and the five extension packs (M-007 plan: built from
// the packs that loaded).
var extPackNames = []string{"core", "WooCommerce", "Subscriptions", "Stripe", "PayPal Payments", "Memberships", "Bookings"}

// packsLineError returns why line is not the not-checked line that names
// every built-in pack (and, with config, the project config after them),
// "" when it is: the packs of extPackNames, and since M-008.AC-06 the
// five form packs of formPackNames.
func packsLineError(line string, config bool) string {
	mid, ok := strings.CutPrefix(line, packsLinePrefix)
	if ok {
		mid, ok = strings.CutSuffix(mid, packsLineSuffix)
	}
	if !ok {
		return "it does not read " + packsLinePrefix + "… have rules: …, is a table without a rule."
	}
	tail := " packs"
	if config {
		tail = " packs and of the project config"
	}
	names, ok := strings.CutSuffix(mid, tail)
	if !ok {
		return "its list does not end in " + strings.TrimSpace(tail)
	}
	for _, n := range append(slices.Clone(extPackNames), formPackNames...) {
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(n) + `\b`).MatchString(names) {
			return "it does not name the " + n + " pack"
		}
	}
	return ""
}

// isPacksLine reports whether a not-checked line is the one on the packs
// with rules, whatever packs it names.
func isPacksLine(line string) bool {
	return strings.HasPrefix(line, packsLinePrefix) && strings.Contains(line, " have rules: ")
}

// isKeptIDsLine reports whether a not-checked line is the one of M-007
// Scope and AC-06: gateway IDs and subscription, membership, and booking
// dates were kept.
func isKeptIDsLine(line string) bool {
	l := strings.ToLower(line)
	for _, w := range []string{"gateway", " ids", "subscription", "membership", "booking", "dates", "kept"} {
		if !strings.Contains(l, w) {
			return false
		}
	}
	return true
}
