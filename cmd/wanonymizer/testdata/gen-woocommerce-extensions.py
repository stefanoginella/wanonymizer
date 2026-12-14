"""Writes woocommerce-extensions.sql, the synthetic shop of the M-007
golden tests, and its template woocommerce-extensions.want.sql (the
placeholders of internal/testutil).

The shop is the WooCommerce 11.3.1 shop of gen-woocommerce.py (M-005),
which this script loads and extends, plus every table, key, option, and
field of R-010 that M-007 Scope names, for WooCommerce Subscriptions
9.5.0, Stripe 11.3.0, PayPal Payments 4.2.3 (with the retired PayPal
Express Checkout), Memberships 1.30.4, and Bookings 3.19.0:
subscriptions in HPOS and as legacy posts at once, with a renewal, a
switch, a guest, and a gift to another user; Stripe and PayPal orders,
tokens, settings, caches, transients, a session, and webhook args under
and over 191 characters; a membership with notes by WooCommerce and by
staff, profile fields, and a login token; a booking with an
availability row and the Google Calendar options.

Each cell is built once with its input and its template, so the two
files never drift apart; a change to the fixture is a change here. A
row that a rule removes is in the input only. With SIM_FILE, it also
writes an output that meets the template (match it with
testutil.MatchGoldenInput). A rerun writes the same bytes. Synthetic
values only: every secret is a short fake canary.

Run in this folder: python3 -I gen-woocommerce-extensions.py . [SIM_FILE]
"""
import hashlib
import importlib.util
import os
import sys

sys.dont_write_bytecode = True  # no __pycache__ beside the fixtures
HERE = os.path.dirname(os.path.abspath(__file__))
_spec = importlib.util.spec_from_file_location("gen_woocommerce", os.path.join(HERE, "gen-woocommerce.py"))
w = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(w)

K, N, NULL, R, E, X, C, Cell = w.K, w.N, w.NULL, w.R, w.E, w.X, w.C, w.Cell
L, P, F, Z, cat, s_, i_, a_, b_ = w.L, w.P, w.F, w.Z, w.cat, w.s_, w.i_, w.a_, w.b_
email, email_span, phone, phone_span = w.email, w.email_span, w.phone, w.phone_span
filler, street_span, city_span, company_span, postcode_span = w.filler, w.street_span, w.city_span, \
    w.company_span, w.postcode_span
ip, Name, Addr, Order, blen, inp_of, esc = w.ip, w.Name, w.Addr, w.Order, w.blen, w.inp_of, w.esc
TABLES, table, c, pk, TEXT, LONG = w.TABLES, w.table, w.c, w.pk, w.TEXT, w.LONG

# --- the people and values that this script adds ----------------------------

w._USERS["carol"] = 19
w.EMAILS.update({
    "rcnry.carol@mail.test": "carol",
    "rcnry.roberta@mail.test": "roberta",
    "rcnry.renewal@mail.test": "wcsrenewal",
    "rcnry.switch@mail.test": "wcsswitch",
    "rcnry.cancelled@mail.test": "wcscancelled",
    "rcnry.expired@mail.test": "wcsexpired",
    "rcnry.suspended@mail.test": "wcssuspended",
    "rcnry.reactivated@mail.test": "wcsreactivated",
    "rcnry.merchant@mail.test": "merchant",
    "rcnry.oldmerchant@mail.test": "oldmerchant",
    "rcnry.bookings@mail.test": "bookings",
    "rcnry.bookcancel@mail.test": "bookcancel",
    "scnry.member@scnry-mail.it": "member",
    "scnry.pf@scnry-mail.it": "pf",
    "scnry.pfitem@scnry-mail.it": "pfitem",
    "scnry.health@scnry-mail.it": "health",
})
w.PHONES["2015550142"] = "p8"
w.PHONES["4417"] = "p9"

ADA_EMAIL = "rcnry.ada@mail.test"
ADA, BOB, GIFT, GUEST = w.ADA, w.BOB, w.GIFT, w.GUEST
CAROL = Name("Rcnry-Carol", "Rcnry-Recipient", "carol", "carolfirst", "carollast")
ROBERTA = Name("Rcnry-Roberta", "Rcnry-Payer", "-", "robertafirst", "robertalast")
# The gift ships to Carol under the name that order 102's gift bears: a
# name of its own, the same original as there.
CAROL_SHIP = Addr(GIFT, "", "6 Rcnry Close", "", "Rcnry-London", "", "SW1A 1AA", "GB", "", "")
CAROL_OWN = Addr(CAROL, "", "6 Rcnry Close", "", "Rcnry-London", "", "SW1A 1AA", "GB", "", "")
# A billing name other than the account's (Bob pays for Carol's gift
# under another name).
ROBERTA_BILL = Addr(ROBERTA, "", "8 Rcnry Allee", "", "Rcnry-Munich", "", "80331", "DE", "rcnry.roberta@mail.test",
                    "+1 312-555-0190")


class Removed(Cell):
    """A cell of a row that a rule removes: the row is in the input only."""

    def __init__(self, s):
        Cell.__init__(self, "'" + esc(s) + "'", None, None)


def RM(s):
    return Removed(s)


def removed(row):
    return any(isinstance(x, Removed) for x in row)


# The staging lock of Subscriptions 9.5.0 (D-11,
# WCS_Staging::get_duplicate_site_lock_key): the scheme, then the rest of
# the URL with the marker at intval(strlen / 2) of the rest.
MARKER = "_[wc_subscriptions_siteurl]_"


def stored(url):
    scheme, rest = url.split("://", 1)
    return scheme + "://" + rest[:len(rest) // 2] + MARKER + rest[len(rest) // 2:]


LOCK = stored("https://example.invalid")
assert LOCK == "https://example_[wc_subscriptions_siteurl]_.invalid", LOCK

# --- subscriptions, renewal, switch: orders of the M-005 shape -----------------

TITLES = {"stripe": "Credit Card (Stripe)", "ppcp-gateway": "PayPal"}


def kk(v):
    return lambda mx: K(v)


def ee(v):
    return lambda mx: E(v)


def em(v):
    return lambda mx: email(v, mx)


def ph(v):
    return lambda mx: phone(v, mx)


def cc(parts):
    return lambda mx: C(parts)


def rm(v):
    return lambda mx: RM(v)


def schedule(start, nxt):
    return [
        ("_schedule_start", kk(start)), ("_schedule_trial_end", kk("0")), ("_schedule_next_payment", kk(nxt)),
        ("_schedule_cancelled", kk("0")), ("_schedule_end", kk("0")), ("_schedule_payment_retry", kk("0")),
        ("_billing_period", kk("month")), ("_billing_interval", kk("1")), ("_requires_manual_renewal", kk("false")),
    ]


FRAUD = a_([
    ("avs_code", s_("Y")),
    ("cvv2_code", s_("M")),
    ("response_code", s_("0000")),
    ("card_brand", s_("VISA")),
    ("card_last_digits", s_(Z("9183"))),
])

EXT = []


def add_order(o, otype, parent, extra):
    o.type, o.parent, o.extra = otype, parent, extra
    EXT.append(o)


add_order(Order(110, 23, "wc-active", w.ADA_BILL, w.ADA_SHIP, "Rcnry: subscription box to the back door", "192.0.2.10",
                "12.00", "2.00", "", "2026-11-01 09:00:00", "stripe"), "shop_subscription", 101,
          schedule("2026-11-01 09:00:00", "2026-12-01 09:00:00") + [
              ("_last_order_date_created", kk("2026-12-01 09:00:00")),
              ("_subscription_renewal_order_ids_cache", kk("a:1:{i:0;i:111;}")),
              ("_subscription_switch_order_ids_cache", kk("a:1:{i:0;i:115;}")),
              ("_stripe_customer_id", kk("cus_kcnryAda001")),
              ("_stripe_source_id", ee("pm_rcnrySrc0110")),
              ("_wc_stripe_express_checkout_payment_method_id", ee("pm_rcnryExpress0110")),
          ])
add_order(Order(111, 23, "wc-processing", w.ADA_BILL, w.ADA_SHIP, "", "192.0.2.10", "12.00", "2.00", "ch_kcnry111",
                "2026-12-01 09:00:00", "stripe"), "shop_order", 0, [
    ("_subscription_renewal", kk("110")),
    ("_stripe_customer_id", kk("cus_kcnryAda001")),
    ("_stripe_source_id", ee("pm_rcnrySrc0110")),
    ("_stripe_card_id", ee("card_rcnryCard0111")),
    ("_stripe_intent_id", kk("pi_kcnry111")),
    ("_stripe_setup_intent", kk("seti_kcnry111")),
    ("_stripe_checkout_session_id", kk("cs_kcnry111")),
    ("_stripe_mandate_id", kk("mandate_kcnry111")),
    ("_stripe_refund_id", kk("re_kcnry111")),
    ("_stripe_unexpected_charge_flagged_pi_kcnry111", kk("2026-12-01 09:05:00")),
    ("_stripe_charge_captured", kk("yes")),
    ("_stripe_fee", kk("0.59")),
    ("_stripe_net", kk("11.41")),
    ("_stripe_currency", kk("GBP")),
    ("account_password", rm("rcnry-plain-password-0111")),
])
add_order(Order(112, 0, "wc-active", w.GUEST_BILL, w.GUEST_SHIP, "Rcnry: guest box, ring once", "192.0.2.20", "12.00",
                "2.00", "", "2026-11-04 12:00:00", "ppcp-gateway"), "shop_subscription", 104,
          schedule("2026-11-04 12:00:00", "2026-12-04 12:00:00") + [
              ("ppcp_subscription", ee("I-RCNRYSUB0112")),
              ("_ppcp_is_subscription_renewal", kk("1")),
              ("_ppcp_paypal_order_id", kk("KCNRYPPORDER112")),
              ("_ppec_billing_agreement_id", ee("B-RCNRYBA0112")),
              ("_ppec_ba_converted_to_vault_v3", ee("rcnry-vault-0112")),
              ("_paypal_subscription_id", ee("I-RCNRYSTD0112")),
              ("_old_paypal_subscriber_id", ee("S-RCNRYOLD0112")),
              ("_old_paypal_subscription_id", ee("I-RCNRYOLDSUB0112")),
              ("_switched_paypal_subscription_id", ee("I-RCNRYSW0112")),
          ])
add_order(Order(113, 24, "wc-active", ROBERTA_BILL, CAROL_SHIP, "Rcnry: a gift for Carol, no price inside",
                "198.51.100.7", "12.00", "2.00", "", "2026-11-06 14:00:00", "stripe"), "shop_subscription", 106,
          schedule("2026-11-06 14:00:00", "2026-12-06 14:00:00") + [
              ("_recipient_user", kk("25")),
              ("_recipient_user_email_address", em("rcnry.carol@mail.test")),
              ("_stripe_customer_id", kk("cus_kcnryBob002")),
              ("_stripe_source_id", ee("pm_rcnrySrc0113")),
          ])
add_order(Order(115, 23, "wc-completed", w.ADA_BILL, w.ADA_SHIP, "", "192.0.2.10", "3.00", "0.50", "KCNRYCAPTURE115",
                "2026-11-15 10:00:00", "ppcp-gateway"), "shop_order", 0, [
    ("_subscription_switch", kk("110")),
    ("_ppcp_paypal_order_id", kk("KCNRYPPORDER115")),
    ("_ppcp_paypal_intent", kk("CAPTURE")),
    ("_ppcp_paypal_payer_email", em(ADA_EMAIL)),
    ("_ppcp_paypal_contact_email", em(ADA_EMAIL)),
    ("_ppcp_paypal_billing_email", em(ADA_EMAIL)),
    ("_ppcp_paypal_contact_phone", ph("+1 201-555-0142")),
    ("_ppcp_paypal_billing_phone", ph("+1 201-555-0142")),
    ("_ppcp_paypal_card_last_digits", ee("9183")),
    ("_ppcp_paypal_fraud_result", cc(FRAUD)),
    ("_ppcp_card_3ds_resume", ee("rcnry-3ds-nonce-0115")),
    ("_ppcp_card_3ds_resume_order", kk("115")),
    ("_ppcp_free_trial_vault_nonce", ee("rcnry-vault-nonce-0115")),
    ("_ppcp_free_trial_setup_token", ee("rcnry-setup-token-0115")),
    ("ppcp_oxxo_payer_action", ee("https://rcnry-oxxo.test/payer-action/0115")),
    ("_ppcp_refunds", kk('a:1:{i:0;s:15:"KCNRYREFUND0115";}')),
    ("_ppcp_paypal_tracking_info_meta_name", kk('a:1:{s:14:"KCNRYTRACK0115";a:1:{i:0;i:7;}}')),
    ("payment_token_id", kk("3")),
])

ORDER_STATS = TABLES["wp_wc_order_stats"][2]
for o in EXT:
    # Legacy: the post and its postmeta, as gen-woocommerce.py writes an
    # order's.
    w.meta(o.id, "_order_key", K(o.key))
    w.meta(o.id, "_customer_user", K(str(o.customer)))
    w.meta(o.id, "_payment_method", K(o.method))
    w.meta(o.id, "_order_currency", K("GBP"))
    w.meta(o.id, "_order_total", K(o.total))
    w.meta(o.id, "_order_tax", K(o.tax))
    w.meta(o.id, "_transaction_id", K(o.txn))
    w.meta(o.id, "_date_paid", K("1762000000"))
    w.meta(o.id, "_cart_hash", K("kcnry0cart0hash0%d" % o.id))
    w.meta(o.id, "_customer_ip_address", ip(o.ip, LONG))
    w.meta(o.id, "_customer_user_agent", E(o.ua))
    w.legacy_addr(o.id, "billing", o.bill)
    w.legacy_addr(o.id, "shipping", o.ship)
    w.meta(o.id, "_billing_address_index", w.index_cell(o.bill))
    w.meta(o.id, "_shipping_address_index", w.index_cell(o.ship))
    w.meta(o.id, "_wc_order_attribution_source_type", K("organic"))
    w.meta(o.id, "_wc_order_attribution_user_agent", E("Mozilla/5.0 rcnry-attribution-%d" % o.id))
    for key, f in o.extra:
        w.meta(o.id, key, f(LONG))
    if o.type == "shop_subscription":
        title = "Subscription &ndash; %s" % o.date[:10]
        name = "subscription-%s" % o.date[:10]
    else:
        title = "Order &ndash; %s" % o.date[:10]
        name = "order-%s" % o.date[:10]
    w.POSTS.append(w.post(o.id, 1, o.date, "", title, filler(o.note, TEXT), o.status, K(o.key), name, o.parent,
                          o.type))
    # HPOS: the order row, its addresses, its operational data, its meta.
    w.WC_ORDERS.append([N(o.id), K(o.status), K("GBP"), K(o.type), N(o.tax + "000000"), N(o.total + "000000"),
                        N(o.customer), email(o.bill.email, 320), K(o.date), K(o.date), N(o.parent), K(o.method),
                        K(TITLES[o.method]), K(o.txn), ip(o.ip, 100), E(o.ua), filler(o.note, TEXT)])
    for kind, a in (("billing", o.bill), ("shipping", o.ship)):
        w.ADDRS.append([N(len(w.ADDRS) + 1), N(o.id), K(kind), a.name.first_cell(TEXT), a.name.last_cell(TEXT),
                        w.company(a.company), w.street(a.a1), w.street(a.a2), w.city(a.city), K(a.state),
                        w.postcode(a.country, a.postcode, TEXT), K(a.country),
                        email(a.email, 320) if kind == "billing" else NULL, phone(a.phone, 100)])
    w.OPS.append([N(len(w.OPS) + 1), N(o.id), K("checkout"), K("11.3.1"), N(0), N(1), N(1),
                  K("kcnry0cart0hash0%d" % o.id), N(1), K(o.key), N(1), K(o.date), NULL, N("1.00000000"),
                  N("5.00000000"), N("0.00000000"), N("0.00000000"), N(1)])
    w.ometa(o.id, "_billing_address_index", w.index_cell(o.bill))
    w.ometa(o.id, "_shipping_address_index", w.index_cell(o.ship))
    w.ometa(o.id, "_wc_order_attribution_source_type", K("organic"))
    w.ometa(o.id, "_wc_order_attribution_user_agent", E("Mozilla/5.0 rcnry-attribution-%d" % o.id))
    for key, f in o.extra:
        w.ometa(o.id, key, f(TEXT))
    if o.type == "shop_order":
        ORDER_STATS.append([N(o.id), N(0), K(o.date), K(o.date), K(o.date), NULL, N(1), N(o.total), N(o.tax), N(5),
                            N(5), N(1), K(o.status), N(1), K(o.method), NULL])

# --- the posts of the other extensions --------------------------------------

# Memberships: a user membership of Ada (post_author), its plan (parent),
# and its lock (post_password); Bookings: a booking of Ada's order 101,
# its resource and person type; Stripe: a stored event of order 111.
w.POSTS.append(w.post(120, 23, "2026-11-01 09:00:00", "", "Kcnry Gold membership", K(""), "wcm-active",
                      K("um_kcnry0120"), "kcnry-gold-membership", 121, "wc_user_membership"))
w.POSTS.append(w.post(121, 1, "2026-10-01 09:00:00", "", "Kcnry Gold", K(""), "publish", K(""), "kcnry-gold", 0,
                      "wc_membership_plan"))
w.POSTS.append(w.post(130, 23, "2026-11-01 09:00:00", "", "Booking &ndash; Nov 10, 2026 @ 10:00 AM", K(""),
                      "confirmed", K(""), "booking-nov-10-2026", 101, "wc_booking"))
w.POSTS.append(w.post(131, 1, "2026-10-01 09:00:00", "", "Kcnry Tasting Room", K(""), "publish", K(""),
                      "kcnry-tasting-room", 0, "bookable_resource"))
w.POSTS.append(w.post(132, 1, "2026-10-01 09:00:00", "", "Adult", K(""), "publish", K(""), "adult", 200,
                      "bookable_person"))
w.POSTS.append(w.post(140, 1, "2026-12-01 09:01:00", "", "charge.succeeded", K(""), "publish", K(""), "evt_kcnry111",
                      111, "wc_stripe_event"))
w.POSTS.sort(key=lambda r: int(r[0].inp))
w.WC_ORDERS.sort(key=lambda r: int(r[0].inp))

MEMBERSHIP_TOKEN = 'a:2:{s:7:"expires";i:1765065600;s:5:"token";s:22:"rcnry-renew-token-0120";}'
for key, cell in [
    ("_start_date", K("2026-11-01 09:00:00")), ("_end_date", K("2027-11-01 09:00:00")), ("_cancelled_date", K("")),
    ("_paused_date", K("")), ("_paused_intervals", K("a:0:{}")), ("_product_id", K("200")), ("_order_id", K("101")),
    ("_subscription_id", K("110")), ("_previous_owners", K("a:1:{i:1762000000;i:24;}")),
    ("_renewal_login_token", R(MEMBERSHIP_TOKEN, "{{any %d}}" % LONG)), ("_locked", K("1")),
]:
    w.meta(120, key, cell)
w.meta(121, "_product_ids", K("a:1:{i:0;i:200;}"))
for key, cell in [
    ("_booking_customer_id", K("23")), ("_booking_order_id", K("101")), ("_booking_order_item_id", K("1")),
    ("_booking_product_id", K("200")), ("_booking_resource_id", K("131")), ("_booking_parent_id", K("0")),
    ("_booking_start", K("20261110100000")), ("_booking_end", K("20261110110000")), ("_booking_all_day", K("0")),
    ("_booking_cost", K("10")), ("_booking_persons", K("a:1:{i:132;i:2;}")), ("_local_timezone", K("Europe/London")),
    ("_wc_bookings_gcalendar_event_id", K("kcnrygcal0130")),
]:
    w.meta(130, key, cell)
w.meta(140, "_wc_stripe_livemode", K("1"))

# --- comments: membership notes (D-03) --------------------------------------

MEMBER_NOTE = ("Membership status changed from Active to Paused; notice sent to ", "scnry.member@scnry-mail.it", ".")
TABLES["wp_comments"][2].extend([
    # 6: a note that Memberships wrote itself, with an email in its body.
    [N(6), N(120), K("WooCommerce"), email("woocommerce@scnry-shop.it", 100), K(""), K(""), K("2026-11-20 09:00:00"),
     K("2026-11-20 09:00:00"), C(cat(L(MEMBER_NOTE[0]), email_span(MEMBER_NOTE[1]), L(MEMBER_NOTE[2]))), N(0), K("1"),
     K("WooCommerce"), K("user_membership_note"), N(0), N(0)],
    # 7: a note that staff wrote on the membership.
    [N(7), N(120), R("Rcnry Admin Display", "{{author - staffnote 255}}"), email("rcnry.admin@mail.test", 100), K(""),
     K(""), K("2026-11-21 09:00:00"), K("2026-11-21 09:00:00"), filler("Rcnry asked to pause until the spring", TEXT),
     N(0), K("1"), E("WooCommerce"), K("user_membership_note"), N(0), N(0)],
])
TABLES["wp_commentmeta"][2].append([N(4), N(6), K("notified"), K("0")])

# --- users and user meta ------------------------------------------------------

TABLES["wp_users"][2].append(
    [N(25), R("rcnry_carol", "{{login carol 60}}"), R("$P$Brcnry-carol.pass", "{{pass 255}}"),
     R("rcnry-carol", "{{slug carol 50}}"), email("rcnry.carol@mail.test", 100), K(""), K("2026-11-06 14:00:00"), K(""),
     N(0), R("Rcnry Carol Display", "{{name carol 250}}")])
for user, key, cell in [
    (23, "wp__stripe_customer_id", K("cus_kcnryAda001")),
    (23, "wp__stripe_source_id", E("src_rcnryAda0001")),
    (23, "_ppcp_target_customer_id", K("kcnryVaultCust23")),
    (23, "ppcp_customer_id", K("KCNRY-23")),
    (23, "_wcs_subscription_ids_cache", K("a:1:{i:0;i:110;}")),
    # Memberships profile fields (D-10): keys without a rule, kept and
    # swept with their name hints. The phone hint draws the digits of a
    # text field again and keeps its other bytes, the sweep replaces the
    # email in it; a birth date and an address part are emptied, a full
    # name gets a name; a checkbox and a multi-select with no hint stay.
    (23, "_wc_memberships_profile_field_phone_note",
     C(cat(L("Call the kcnry desk on "), phone_span("4417"), L(" or write to "),
           email_span("scnry.pf@scnry-mail.it")))),
    (23, "_wc_memberships_profile_field_newsletter", K("yes")),
    (23, "_wc_memberships_profile_field_interests", K('a:2:{i:0;s:3:"tea";i:1;s:6:"coffee";}')),
    (23, "_wc_memberships_profile_field_date_of_birth", E("1979-08-14")),
    (23, "_wc_memberships_profile_field_home_address", E("14 Rcnry Terrace, Rcnry-York")),
    (23, "_wc_memberships_profile_field_full_name", R("Rcnry-Fern Rcnry-Member", "{{author - pffull %d}}" % LONG)),
    (24, "wp__stripe_customer_id", K("cus_kcnryBob002")),
    (24, "_wcs_subscription_ids_cache", K("a:1:{i:0;i:113;}")),
    (24, "_paypal_subscription_id", E("I-RCNRYUSR0024")),
    (25, "nickname", R("rcnry_carol", "{{nick carol nickcarol 4294967295}}")),
    (25, "first_name", CAROL.first_cell(LONG)),
    (25, "last_name", CAROL.last_cell(LONG)),
    (25, "wp_capabilities", K('a:1:{s:8:"customer";b:1;}')),
    (25, "wcsg_recipient_activated", K("1")),
    (25, "wcsg_update_account", K("false")),
]:
    w.umeta(user, key, cell)
w.user_addr(25, "shipping", CAROL_OWN)
w.UM.sort(key=lambda r: (int(r[1].inp), int(r[0].inp)))

# --- options ------------------------------------------------------------------

OPTS = TABLES["wp_options"][2]


def opt(name, cell, autoload="on"):
    OPTS.append([N(len(OPTS) + 1), K(name), cell, K(autoload)])


def email_settings(addr):
    return C(a_([
        ("enabled", s_("yes")),
        ("recipient", s_(email_span(addr))),
        ("subject", s_("")),
        ("email_type", s_("html")),
    ]))


# The Stripe key canaries keep the key prefix but break the run of
# letters and digits after it with a hyphen, so that no secret scanner
# reads them as a live or test key (review F-30); each one is unique.
def webhook_data(n):
    return a_([
        ("id", s_(Z("we_rcnry-id-%d" % n))),
        ("url", s_(Z("https://kcnry-shop.test/?wc-api=wc_stripe"))),
        ("signing_secret", s_(Z("whsec_rcnry-sign-%d" % n))),
        ("secret", s_(Z("whsec_rcnry-secret-%d" % n))),
    ])


STRIPE_SETTINGS = a_([
    ("enabled", s_("yes")),
    ("title", s_("Credit Card (Stripe)")),
    ("testmode", s_("no")),
    ("publishable_key", s_(Z("pk_test_rcnry-a"))),
    ("secret_key", s_(Z("sk_test_rcnry-b"))),
    ("webhook_secret", s_(Z("whsec_rcnry-c"))),
    ("refresh_token", s_(Z("rt_rcnry-d"))),
    ("webhook_data", webhook_data(1)),
    ("test_publishable_key", s_(Z("pk_test_rcnry-e"))),
    ("test_secret_key", s_(Z("sk_test_rcnry-f"))),
    ("test_webhook_secret", s_(Z("whsec_rcnry-g"))),
    ("test_refresh_token", s_(Z("rt_rcnry-h"))),
    ("test_webhook_data", webhook_data(2)),
    ("connection_type", s_("connect")),
    ("pmc_enabled", s_("yes")),
    ("statement_descriptor", s_("KCNRY SHOP")),
])
PPCP_COMMON = a_([
    ("use_sandbox", b_(False)),
    ("client_id", s_(Z("rcnry-ppcp-client-id"))),
    ("client_secret", s_(Z("rcnry-ppcp-client-secret"))),
    ("merchant_id", s_("KCNRYMERCHANT1")),
    ("merchant_email", s_(email_span("rcnry.merchant@mail.test"))),
    ("merchant_country", s_("GB")),
    ("seller_type", s_("business")),
])
PPCP_LEGACY = a_([
    ("client_id", s_(Z("rcnry-ppcp-old-client-id"))),
    ("client_secret", s_(Z("rcnry-ppcp-old-client-secret"))),
    ("merchant_id", s_("KCNRYMERCHANT0")),
    ("merchant_email", s_(email_span("rcnry.oldmerchant@mail.test"))),
    ("sandbox_on", b_(False)),
])
RECAPTCHA = a_([
    ("enabled", s_("yes")),
    ("site_key_v2", s_("kcnry-site-key-v2")),
    ("secret_key_v2", s_(Z("rcnry-recaptcha-secret-v2"))),
    ("site_key_v3", s_("kcnry-site-key-v3")),
    ("secret_key_v3", s_(Z("rcnry-recaptcha-secret-v3"))),
])
PPEC = a_([("enabled", s_("yes")), ("environment", s_("live"))] +
          [(f, s_(Z("rcnry-ppec-" + f.replace("_", "-")))) for f in (
              "api_username", "api_password", "api_signature", "api_certificate", "api_subject",
              "sandbox_api_username", "sandbox_api_password", "sandbox_api_signature", "sandbox_api_certificate",
              "sandbox_api_subject")] +
          [("invoice_prefix", s_("KCNRY-"))])
GCAL = a_([
    ("client_id", s_(Z("rcnry-gcal-client-id"))),
    ("client_secret", s_(Z("rcnry-gcal-client-secret"))),
    ("calendar_id", s_(Z("rcnry-calendar@group.calendar.google.com"))),
    ("sync_preference", s_("both_ways")),
    ("debug", s_("no")),
])
GCAL_LEGACY = a_([
    ("client_id", s_(Z("rcnry-gcal-old-client-id"))),
    ("client_secret", s_(Z("rcnry-gcal-old-client-secret"))),
    ("calendar_id", s_(Z("rcnry-old-calendar@group.calendar.google.com"))),
    ("debug", s_("no")),
])
STRIPE_ACCOUNT_CACHE = ('a:3:{s:4:"data";a:2:{s:2:"id";s:15:"acct_xcnry00001";s:5:"email";'
                        's:21:"xcnry.owner@mail.test";}s:3:"ttl";i:3600;s:7:"updated";i:1765065600;}')
STRIPE_PM_CACHE = ('a:3:{s:4:"data";a:3:{s:4:"name";s:16:"Xcnry-Ada Xcnry-";s:5:"email";s:19:"xcnry.ada@mail.test";'
                   's:5:"last4";s:4:"9184";}s:3:"ttl";i:3600;s:7:"updated";i:1765065600;}')

opt("wc_subscriptions_siteurl", X(stored("https://rcnry-rcnry.test"), LOCK))
opt("wcs_ignore_duplicate_siteurl_notice", X(stored("https://rcnry-shop.test/rcnry-store"), LOCK))
opt("woocommerce_subscriptions_external_trigger_token", E("rcnry-trigger-token-0001"))
opt("wcs_paypal_rt_enabled_accounts", R('["rcnry-api-one.mail.test","rcnry_api_two"]', "{{any %d}}" % LONG))
opt("wcs_paypal_credentials_error_affected_profiles",
    R('a:2:{i:0;s:15:"I-RCNRYPROF0001";i:1;s:15:"I-RCNRYPROF0002";}', "{{any %d}}" % LONG))
opt("woocommerce_new_renewal_order_settings", email_settings("rcnry.renewal@mail.test"))
opt("woocommerce_new_switch_order_settings", email_settings("rcnry.switch@mail.test"))
opt("woocommerce_cancelled_subscription_settings", email_settings("rcnry.cancelled@mail.test"))
opt("woocommerce_expired_subscription_settings", email_settings("rcnry.expired@mail.test"))
opt("woocommerce_suspended_subscription_settings", email_settings("rcnry.suspended@mail.test"))
opt("woocommerce_reactivated_subscription_settings", email_settings("rcnry.reactivated@mail.test"))
opt("woocommerce_stripe_settings", C(STRIPE_SETTINGS))
opt("wc_stripe_agentic_commerce_webhook_secret", E("whsec_rcnry-agentic"))
opt("wcstripe_cache_live_account_data", RM(STRIPE_ACCOUNT_CACHE), "off")
opt("wcstripe_cache_live_payment_method_for_source_pm_xcnryCache01", RM(STRIPE_PM_CACHE), "off")
opt("wcstripe_prefetch_live_account_data", RM("xcnry-prefetch-1765065600"), "off")
opt("_transient_timeout_stripe_customer_cus_kcnryAda001", RM("1765065600"), "off")
opt("_transient_stripe_customer_cus_kcnryAda001",
    RM('O:8:"stdClass":2:{s:4:"name";s:15:"Xcnry-Ada Xcnry";s:5:"email";s:19:"xcnry.ada@mail.test";}'), "off")
opt("_transient_timeout_stripe_sources_cus_kcnryAda001", RM("1765065600"), "off")
opt("_transient_stripe_sources_cus_kcnryAda001", RM('a:1:{i:0;s:17:"src_xcnrySource01";}'), "off")
opt("_transient_timeout_stripe_payment_methods_cardcus_kcnryAda001", RM("1765065600"), "off")
opt("_transient_stripe_payment_methods_cardcus_kcnryAda001", RM('a:1:{i:0;s:17:"pm_xcnryMethod001";}'), "off")
opt("woocommerce-ppcp-data-common", C(PPCP_COMMON))
opt("woocommerce-ppcp-settings", C(PPCP_LEGACY))
opt("ppcp_oauth_connection_details",
    R('a:2:{s:10:"auth_token";s:17:"rcnry-oauth-token";s:10:"expires_at";i:1765065600;}', "{{any %d}}" % LONG))
opt("ppcp_agentic_registration_token", E("rcnry-agentic-token-0001"))
opt("woocommerce_ppcp-recaptcha_settings", C(RECAPTCHA))
opt("_transient_timeout_ppcp-paypal-bearerppcp-bearer", RM("1765065600"), "off")
opt("_transient_ppcp-paypal-bearerppcp-bearer", RM('{"access_token":"xcnry-bearer-token","expires_in":32400}'), "off")
opt("_transient_timeout_ppcp_ru_KCNRYPPORDER115", RM("1765065600"), "off")
opt("_transient_ppcp_ru_KCNRYPPORDER115", RM("https://kcnry-shop.test/checkout/?xcnry-return=1"), "off")
opt("_transient_timeout_ppcp_cart_by_order_KCNRYPPORDER115", RM("1765065600"), "off")
opt("_transient_ppcp_cart_by_order_KCNRYPPORDER115",
    RM('a:2:{s:7:"user_id";i:23;s:11:"customer_id";s:16:"xcnry-session-23";}'), "off")
opt("woocommerce_ppec_paypal_settings", C(PPEC))
opt("wc_bookings_google_calendar_wooconnect_settings", C(GCAL))
opt("wc_bookings_google_calendar_settings", C(GCAL_LEGACY))
opt("wc_bookings_gcalendar_refresh_token", RM("xcnry-gcal-refresh-token"), "off")
opt("BOOKINGS_ENCRYPTION_KEY", RM("xcnry-encryption-key"), "off")
opt("BOOKINGS_ENCRYPTION_SALT", RM("xcnry-encryption-salt"), "off")
opt("_transient_timeout_wc_bookings_gcalendar_access_token", RM("1765065600"), "off")
opt("_transient_wc_bookings_gcalendar_access_token", RM("xcnry-gcal-access-token"), "off")
opt("_transient_timeout_wc_bookings_gcalendar_sync_token", RM("1765065600"), "off")
opt("_transient_wc_bookings_gcalendar_sync_token", RM("xcnry-gcal-sync-token"), "off")
opt("woocommerce_new_booking_settings", email_settings("rcnry.bookings@mail.test"))
opt("woocommerce_admin_booking_cancelled_settings", email_settings("rcnry.bookcancel@mail.test"))

# --- Action Scheduler: the Stripe webhook args and the extensions' hooks ----

ADA_NAME = cat(ADA.first_span(), L(" "), ADA.last_span())
DEFERRED = cat(
    L('{"type":"charge.succeeded","data":{"order_id":111,"intent_id":"pi_kcnry111"},"notification":{"id":'
      '"evt_kcnry111","object":"event","type":"charge.succeeded","data":{"object":{"id":"ch_kcnry111","object":'
      '"charge","customer":"cus_kcnryAda001","payment_intent":"pi_kcnry111","payment_method":"'),
    Z("pm_rcnryCharge0111"),
    L('","description":"Kcnry caf\\u00e9 order 111","receipt_email":"'), email_span(ADA_EMAIL),
    # The charge's receipt opens without the shop's account: emptied (D-12).
    L('","receipt_url":"'), Z("https://pay.stripe.com/receipts/payment/rcnryRcpt0111"),
    L('","billing_details":{"name":"'), ADA_NAME,
    L('","email":"'), email_span(ADA_EMAIL),
    L('","phone":"'), phone_span("+1 201-555-0142"),
    L('","address":{"line1":"'), street_span("12 Rcnry Road"),
    L('","line2":"'), street_span("Flat Rcnry 3"),
    L('","city":"'), city_span("Rcnry-Cambridge"),
    L('","postal_code":"'), postcode_span("GB", "CB1 2AB"),
    L('","state":null,"country":"GB"}},"shipping":{"name":"'), ADA_NAME,
    L('","phone":"'), phone_span("+1 416-555-0175"),
    L('","address":{"line1":"'), street_span("7 Rcnry Gracht"),
    L('","line2":null,"city":"'), city_span("Amsterdam"),
    L('","postal_code":"'), postcode_span("NL", "1012 AB"),
    L('","state":null,"country":"NL"}},"payment_method_details":{"type":"card","card":{"brand":"visa","last4":"'),
    Z("9184"),
    L('","funding":"credit"}}}}}}'),
)
# An address with no country beside it: its city and postcode emptied.
UNDER = cat(
    L('{"type":"customer.updated","notification":{"data":{"object":{"address":{"city":"'), Z("Rcnry-Cambridge"),
    L('","postal_code":"'), Z("CB1 2AB"),
    L('"},"email":"'), email_span(ADA_EMAIL),
    L('"}}}}'),
)
METADATA = cat(
    L('{"payment_intent_id":"pi_kcnry111","request":{"description":"Kcnry Shop - Order 111","metadata":'
      '{"customer_name":"'), ADA_NAME,
    L('","customer_email":"'), email_span(ADA_EMAIL),
    L('","site_url":"https://kcnry-shop.test","order_id":"111","order_key":"wc_order_kcnry111key",'
      '"signature":"kcnry0sig0111","payment_type":"recurring"}}}'),
)
assert blen(inp_of(DEFERRED)) > 191 and blen(inp_of(METADATA)) > 191
# The args under 191 stay under it with an email of up to 60 bytes.
assert blen(inp_of(UNDER)) - len("Rcnry-Cambridge") - len("CB1 2AB") - len(ADA_EMAIL) + 60 <= 191, blen(inp_of(UNDER))


def md5(parts):
    return hashlib.md5(inp_of(parts).encode()).hexdigest()


ACTIONS = TABLES["wp_actionscheduler_actions"][2]
NS = w.NULL_SCHEDULE
ND = w.NODATE
ACTIONS.extend([
    [N(4), K("wc_stripe_deferred_webhook"), K("pending"), K("2026-12-01 09:02:00"), K("2026-12-01 09:02:00"), N(10),
     R(md5(DEFERRED), "{{any 191}}"), K(NS), N(0), N(0), K(ND), K(ND), N(0), C(DEFERRED)],
    [N(5), K("wc_stripe_deferred_webhook"), K("pending"), K("2026-12-01 09:03:00"), K("2026-12-01 09:03:00"), N(10),
     C(UNDER), K(NS), N(0), N(0), K(ND), K(ND), N(0), NULL],
    [N(6), K("wc_stripe_process_payment_intent_metadata"), K("pending"), K("2026-12-01 09:04:00"),
     K("2026-12-01 09:04:00"), N(10), R(md5(METADATA), "{{any 191}}"), K(NS), N(0), N(0), K(ND), K(ND), N(0),
     C(METADATA)],
    [N(7), K("woocommerce_scheduled_subscription_payment"), K("pending"), K("2027-01-01 09:00:00"),
     K("2027-01-01 09:00:00"), N(10), K('{"subscription_id":110}'), K(NS), N(2), N(0), K(ND), K(ND), N(0), NULL],
    [N(8), K("wc_memberships_user_membership_expiry"), K("pending"), K("2027-11-01 09:00:00"),
     K("2027-11-01 09:00:00"), N(10), K('{"user_membership_id":120}'), K(NS), N(3), N(0), K(ND), K(ND), N(0), NULL],
])
TABLES["wp_actionscheduler_groups"][2].extend([[N(2), K("wc_subscription_scheduled_event")],
                                               [N(3), K("woocommerce-memberships")]])

# --- order items: gifting, switching, profile fields, bookings --------------

TABLES["wp_woocommerce_order_items"][2].extend([
    [N(5), K("Kcnry Tea Club"), K("line_item"), N(110)],
    [N(6), K("Kcnry Tea Club"), K("line_item"), N(111)],
    [N(7), K("Kcnry Tea Club Plus"), K("line_item"), N(115)],
    [N(8), K("Kcnry Tea Club"), K("line_item"), N(113)],
    [N(9), K("Kcnry Tea Club"), K("line_item"), N(112)],
])
# The deleted recipient's data as Subscriptions 9.5.0 writes it
# (WCSG_Recipient_Management::maybe_remove_recipient): the display name
# and the recipient's shipping address, flat, in one JSON object.
DELETED_RECIPIENT = ('wcsg_deleted_recipient_data_{"display_name":"Rcnry Former Recipient","first_name":"Rcnry-Former",'
                     '"last_name":"Rcnry-Gone","company":"Rcnry Former Co","address_1":"3 Rcnry Way",'
                     '"address_2":"Rcnry Flat 2","city":"Rcnry-Leeds","state":"","postcode":"LS1 4AP","country":"GB"}')
PROFILE_ITEM = a_([
    ("phone_note", s_(cat(L("Call me via "), email_span("scnry.pfitem@scnry-mail.it")))),
    ("interests", a_([(0, s_("tea")), (1, s_("coffee"))])),
    ("newsletter", s_("yes")),
])
TABLES["wp_woocommerce_order_itemmeta"][2].extend([
    [N(26), N(5), K("_product_id"), K("200")],
    [N(27), N(6), K("_product_id"), K("200")],
    [N(28), N(6), K("_wc_memberships_member_profile_fields"), C(PROFILE_ITEM)],
    [N(29), N(7), K("_switched_subscription_item_id"), K("5")],
    [N(30), N(8), K("wcsg_recipient"), K("wcsg_recipient_id_25")],
    [N(31), N(9), K("wcsg_deleted_recipient_data"), E(DELETED_RECIPIENT)],
    [N(32), N(1), K("_booking_id"), K("a:1:{i:0;i:130;}")],
])

# --- payment tokens of Stripe and PayPal ------------------------------------

TABLES["wp_woocommerce_payment_tokens"][2].extend([
    [N(2), K("stripe"), E("pm_rcnryTok0002"), N(23), K("CC"), N(0)],
    [N(3), K("ppcp-gateway"), E("rcnry-vault-tok-0003"), N(23), K("PayPal"), N(0)],
    [N(4), K("ppcp-credit-card-gateway"), E("rcnry-vault-tok-0004"), N(23), K("CC"), N(0)],
    [N(5), K("stripe_link"), E("pm_rcnryTok0005"), N(23), K("Link"), N(0)],
    [N(6), K("stripe_cashapp"), E("pm_rcnryTok0006"), N(23), K("CashApp"), N(0)],
    [N(7), K("stripe_klarna"), E("pm_rcnryTok0007"), N(23), K("Klarna"), N(0)],
])
TABLES["wp_woocommerce_payment_tokenmeta"][2].extend([
    [N(5), N(2), K("fingerprint"), E("rcnryFpTok0002")],
    [N(6), N(2), K("last4"), E("9187")],
    [N(7), N(2), K("card_type"), K("visa")],
    [N(8), N(2), K("payment_method_type"), K("card")],
    [N(9), N(5), K("email"), email(ADA_EMAIL, LONG)],
    [N(10), N(6), K("cashtag"), E("$rcnryCash")],
    [N(11), N(7), K("dob"), E("1987-06-05")],
    [N(12), N(3), K("email"), email(ADA_EMAIL, LONG)],
    [N(13), N(4), K("_ppcp_card_last4"), E("9185")],
    [N(14), N(4), K("_ppcp_card_brand"), K("visa")],
])

# --- the session of Ada: the PayPal order object and the checkout form ------

PP = "WooCommerce\\PayPalCommerce\\ApiClient\\Entity\\"
ORDER_CLASS = PP + "Order"


def obj(cls, pairs):
    """A serialized object of cls whose properties are all private, as
    every property of the PayPal Payments 4.2.3 entities is: each name
    behind the \\0Class\\0 prefix that PHP gives a private property."""
    out = L('O:%d:"%s":%d:{' % (blen(cls), cls, len(pairs)))
    for k, v in pairs:
        out += s_("\0" + cls + "\0" + k) + v
    return out + L("}")


def date_time(date):
    """A PHP DateTime as serialize() writes it: its public date,
    timezone_type, and timezone. date is a part list or a str."""
    return cat(L('O:8:"DateTime":3:{'), s_("date"), s_(date), s_("timezone_type"), i_(3), s_("timezone"),
               s_("UTC"), L("}"))


# The payer of PayPal Payments 4.2.3 (Entity/Payer.php): its birth date a
# DateTime in birthdate, which gets a fixed date in the same form, so
# that PHP still reads the session (D-14); its tax ID inside tax_info
# (Entity/PayerTaxInfo.php) emptied.
PAYER = obj(PP + "Payer", [
    ("name", obj(PP + "PayerName", [("given_name", s_(ADA.first_span())), ("surname", s_(ADA.last_span()))])),
    ("email_address", s_(email_span(ADA_EMAIL))),
    ("payer_id", s_("KCNRYPAYER23")),
    ("birthdate", date_time(F("1986-04-03 00:00:00.000000", "1970-01-01 00:00:00.000000"))),
    ("address", obj(PP + "Address", [
        ("country_code", s_("GB")),
        ("address_line_1", s_(street_span("12 Rcnry Road"))),
        ("address_line_2", s_(street_span("Flat Rcnry 3"))),
        ("admin_area_1", s_("")),
        ("admin_area_2", s_(city_span("Rcnry-Cambridge"))),
        ("postal_code", s_(postcode_span("GB", "CB1 2AB"))),
    ])),
    ("phone", obj(PP + "PhoneWithType", [
        ("type", s_("HOME")),
        ("phone", obj(PP + "Phone", [("national_number", s_(phone_span("2015550142")))])),
    ])),
    ("tax_info", obj(PP + "PayerTaxInfo", [("tax_id", s_(Z("rcnry-tax-id-0001"))), ("type", s_("BR_CPF"))])),
])
# The PayPal order (Entity/Order.php), every property in its order; its
# create_time is a DateTime that no rule names, kept.
PAYPAL_ORDER = obj(ORDER_CLASS, [
    ("id", s_("KCNRYPPORDER115")),
    ("create_time", date_time("2026-11-15 10:00:00.000000")),
    ("purchase_units", L("a:0:{}")),
    ("payer", PAYER),
    ("order_status", obj(PP + "OrderStatus", [("status", s_("APPROVED"))])),
    ("intent", s_("CAPTURE")),
    ("update_time", L("N;")),
    ("payment_source", L("N;")),
    ("links", L("N;")),
])
CHECKOUT_FORM = a_([
    ("billing_first_name", s_(ADA.first_span())),
    ("billing_last_name", s_(ADA.last_span())),
    ("billing_company", s_(company_span("Rcnry Analytics Ltd"))),
    ("billing_country", s_("GB")),
    ("billing_address_1", s_(street_span("12 Rcnry Road"))),
    ("billing_address_2", s_(street_span("Flat Rcnry 3"))),
    ("billing_city", s_(city_span("Rcnry-Cambridge"))),
    ("billing_state", s_("")),
    ("billing_postcode", s_(postcode_span("GB", "CB1 2AB"))),
    ("billing_phone", s_(phone_span("+1 201-555-0142"))),
    ("billing_email", s_(email_span(ADA_EMAIL))),
    ("shipping_first_name", s_(ADA.first_span())),
    ("shipping_last_name", s_(ADA.last_span())),
    ("shipping_country", s_("NL")),
    ("shipping_address_1", s_(street_span("7 Rcnry Gracht"))),
    ("shipping_city", s_(city_span("Amsterdam"))),
    ("shipping_state", s_("")),
    ("shipping_postcode", s_(postcode_span("NL", "1012 AB"))),
    ("payment_method", s_("ppcp-gateway")),
    ("terms_note", s_("Kcnry's \"terms\" \\ read")),
    ("terms", s_("on")),
])
# The session's ppcp value as SessionHandler::make_array writes it
# (modules/ppcp-session/src/SessionHandler.php): the Order object itself.
PPCP = a_([
    ("order", PAYPAL_ORDER),
    ("bn_code", s_("")),
    ("insufficient_funding_tries", i_(0)),
    ("funding_source", s_("paypal")),
    ("checkout_form", CHECKOUT_FORM),
    ("payer_action_order_id", s_("")),
    ("created_order_id", s_("KCNRYPPORDER115")),
    ("free_trial_vaulted", b_(False)),
])


def ada_session():
    pairs = [
        ("cart", s_(a_([(w.CART_KEY, w.CART_ITEM)]))),
        ("cart_totals", s_(a_([("subtotal", s_("20.00")), ("total", s_("29.00"))]))),
        ("applied_coupons", s_("a:0:{}")),
        ("chosen_shipping_methods", s_(a_([(0, s_("flat_rate:1"))]))),
        ("store_api_customer_note", s_(w.filler_span("Rcnry: ring twice at the side gate"))),
        ("customer", s_(w.customer(23, w.ADA_BILL, w.ADA_SHIP))),
        ("ppcp", s_(PPCP)),
        ("member_profile_fields", s_(a_([("photo", i_(301))]))),
    ]
    return a_(pairs)


TABLES["wp_woocommerce_sessions"][2][0] = [N(1), K("23"), C(ada_session()), N(1765065600)]

# --- the tables of Subscriptions and Bookings (kept and swept) --------------

table("wp_wcs_payment_retries", [
    c("retry_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("order_id", "bigint unsigned NOT NULL"),
    c("status", "varchar(255) NOT NULL"), c("date_gmt", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'"),
    c("rule_raw", "text"),
], [pk("retry_id"), "KEY `order_id` (`order_id`)"], [
    [N(1), N(111), K("complete"), K("2026-12-02 09:00:00"),
     K('{"retry_after_interval":43200,"status_to_apply_to_order":"pending",'
       '"status_to_apply_to_subscription":"on-hold"}')],
])
table("wp_wcs_health_check_candidates", [
    c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("subscription_id", "bigint unsigned NOT NULL"),
    c("signal_summary", "longtext"), c("error_message", "text"), c("snapshot_key", "varchar(64) NOT NULL DEFAULT ''"),
    c("created_at", "datetime NOT NULL"),
], [pk("id"), "KEY `subscription_id` (`subscription_id`)"], [
    [N(1), N(110), K('{"missed_renewal":1}'),
     C(cat(L("Renewal 111 failed, notice sent to "), email_span("scnry.health@scnry-mail.it"))), K("kcnry-snap-0001"),
     K("2026-12-02 10:00:00")],
])
table("wp_woocommerce_subscription_downloads", [
    c("id", "bigint NOT NULL AUTO_INCREMENT"), c("product_id", "bigint NOT NULL"), c("subscription_id", "bigint NOT NULL"),
], [pk("id"), "KEY `product_id` (`product_id`)"], [[N(1), N(200), N(110)]])
table("wp_wc_booking_relationships", [
    c("ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("product_id", "bigint unsigned NOT NULL"),
    c("resource_id", "bigint unsigned NOT NULL"), c("sort_order", "bigint unsigned NOT NULL DEFAULT 0"),
], [pk("ID"), "KEY `product_id` (`product_id`)"], [[N(1), N(200), N(131), N(0)]])
table("wp_wc_bookings_availability", [
    c("ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("kind", "varchar(100) NOT NULL"),
    c("kind_id", "varchar(100) NOT NULL"), c("gcal_event_id", "varchar(100) NOT NULL"), c("title", "varchar(255) NULL"),
    c("range_type", "varchar(60) NOT NULL"), c("from_date", "varchar(60) NOT NULL"), c("to_date", "varchar(60) NOT NULL"),
    c("from_range", "varchar(60) NULL"), c("to_range", "varchar(60) NULL"),
    c("bookable", "varchar(5) NOT NULL DEFAULT 'yes'"), c("priority", "int NOT NULL DEFAULT 10"),
    c("ordering", "int NOT NULL DEFAULT 0"), c("date_created", "datetime NULL DEFAULT NULL"),
    c("date_modified", "datetime NULL DEFAULT NULL"), c("rrule", "text NULL"),
], [pk("ID"), "KEY `kind` (`kind`,`kind_id`)"], [
    # An event imported from Google Calendar: its summary becomes filler.
    [N(1), K("store_availability"), K(""), K("kcnrygcalev0001"), filler("Rcnry dentist, Dr Rcnry at noon", 255),
     K("custom:daterange"), K("2026-11-20"), K("2026-11-20"), K("09:00"), K("10:00"), K("no"), N(10), N(0),
     K("2026-11-01 09:00:00"), K("2026-11-01 09:00:00"), K("FREQ=WEEKLY;COUNT=2")],
    # A rule made in the shop, with no title: it stays empty.
    [N(2), K("product"), K("200"), K(""), K(""), K("days"), K(""), K(""), K("1"), K("5"), K("yes"), N(10), N(1),
     K("2026-10-01 09:00:00"), K("2026-10-01 09:00:00"), K("")],
])
table("wp_wc_bookings_availabilitymeta", [
    c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("bookings_availability_id", "bigint unsigned NOT NULL"),
    c("meta_key", "varchar(255) NULL"), c("meta_value", "longtext NULL"),
], [pk("meta_id"), "KEY `bookings_availability_id` (`bookings_availability_id`)"],
    [[N(1), N(1), K("gcal_calendar"), K("primary")]])


# --- writing --------------------------------------------------------------------


def section(name, which):
    cols, keys, rows = TABLES[name]
    if which != "inp":
        rows = [r for r in rows if not removed(r)]
    lines = ["  " + x for x in cols] + ["  " + k for k in keys]
    out = "\n--\n-- Table structure for table `%s`\n--\n\nDROP TABLE IF EXISTS `%s`;\n" % (name, name)
    out += "/*!40101 SET @saved_cs_client     = @@character_set_client */;\n"
    out += "/*!50503 SET character_set_client = utf8mb4 */;\n"
    out += "CREATE TABLE `%s` (\n" % name + ",\n".join(lines) + \
        "\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n"
    out += "/*!40101 SET character_set_client = @saved_cs_client */;\n"
    out += "\n--\n-- Dumping data for table `%s`\n--\n\nLOCK TABLES `%s` WRITE;\n" % (name, name)
    out += "/*!40000 ALTER TABLE `%s` DISABLE KEYS */;\n" % name
    if rows:
        vals = ["(" + ",".join(getattr(x, which) for x in r) + ")" for r in rows]
        out += "INSERT INTO `%s` VALUES %s;\n" % (name, ",".join(vals))
    out += "/*!40000 ALTER TABLE `%s` ENABLE KEYS */;\nUNLOCK TABLES;\n" % name
    return out


def write(path, which):
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(w.HEADER)
        for name in sorted(TABLES):
            f.write(section(name, which))
        f.write(w.FOOTER)


if __name__ == "__main__":
    out = sys.argv[1]
    write(os.path.join(out, "woocommerce-extensions.sql"), "inp")
    write(os.path.join(out, "woocommerce-extensions.want.sql"), "tmpl")
    if len(sys.argv) > 2:
        write(sys.argv[2], "sim")
