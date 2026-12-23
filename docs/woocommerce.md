# WooCommerce

This page tells what a run changes in the data of a WooCommerce shop and
of five of its extensions, Subscriptions, Stripe, PayPal Payments,
Memberships, and Bookings, and which risk stays.

## What a run changes in a WooCommerce shop

The rules for WooCommerce 11.3.1 and the Action Scheduler 4.1.0 that
it bundles are in [`packs/woocommerce.yaml`](../packs/woocommerce.yaml),
each with a comment that says why. They cover orders stored in HPOS
(`wp_wc_orders` and its tables), in posts (legacy), or in both, with
data sync on: both copies of an order get the same replacements. The
pack rules WooCommerce's own tables, and its keys, options, and
columns in the core tables (usermeta, postmeta, options, posts,
comments, and commentmeta). As in the core tables, an empty or NULL
value stays as it is, a value that a rule keeps is still swept (a
kept field inside a serialized or JSON value too, with no name hint,
as a kept column is), and a
table, key, or column that no rule names is swept, or removed or
emptied with `--strict` (see [The sweep](sweep.md)).

### Addresses

These rules apply to each billing and shipping address: of an order
(`wc_order_addresses`, and the `_billing_*` and `_shipping_*` keys of
a legacy order), of a customer (the `billing_*` and `shipping_*` keys
of usermeta), of `wc_customer_lookup`, of the customer inside a cart
session, and to the store's own address (`woocommerce_store_address`,
`woocommerce_store_address_2`, `woocommerce_store_city`, and
`woocommerce_store_postcode`, and the street, email, and phone of the
point-of-sale store, whose name, the shop's own, is kept) and to the address
of each local pickup location
(`pickup_location_pickup_locations`).

| Field | In the output |
|---|---|
| first name, last name | the new name of the address's user (in a customer's own address, the customer lookup, and a session) or of the order's customer (in an order), where the name equals that person's original account name (`first_name` and `last_name` in usermeta), byte for byte; any other name, such as a guest's or a gift's recipient's, also one saved in a customer's own address, a name of its own, the same for the same original everywhere in the run |
| company | `Example Company` |
| street lines (`address_1`, `address_2`) | `1 Example Street` |
| city | kept when a tax rate of the shop that fits the address names it; else the first of `Example City`, `Sample City`, `Example Town`, `Example City 2`, `Example City 3`, and so on, that no tax rate of the shop names |
| postcode | kept when the shop's rules name it, else drawn again in its shape (see below) |
| country, state | kept |
| email | the new address that the same address gets everywhere in the run |
| phone | the number that the sweep gives the same number: the same shape with other digits (see [What the sweep finds](sweep.md#what-the-sweep-finds)); a digit of another script, such as `٤` or `４`, is drawn again in its own script here, which the sweep of other values does not do |

The fixed values are the same in every `--style` and `--locale`, and
are cut to fit their column. So a business customer still shows a
company, and a reorder on the copy finds a street and a city.

The postcodes and cities keep the tax rates and the shipping zone that
WooCommerce picks for their address. The run reads the shop's rules
from `woocommerce_tax_rates`, `woocommerce_tax_rate_locations`, and
`woocommerce_shipping_zone_locations`, which it keeps byte for byte,
and matches each address against them as WooCommerce does: exact
postcodes, wildcards such as `CB1*`, numeric and letter ranges such as
`90210...90299`, a US ZIP+4 against its 5-digit form (in a range, only
one of digits up to 99999; any other range compares it whole), a tax rate's
country, state, and cities, and a zone's continent, country, and
state. Where WooCommerce's matching leaves a case open, the run reads
it toward a match, so a few more postcodes stay than WooCommerce needs.

- A postcode that a rule names exactly stays as it is. So does one
  that a wildcard or a range leaves no other value for, and one whose
  country's pattern allows no other value of its shape, such as
  `STHL 1ZZ` or `GIR 0AA`; the report counts these as kept.
- Every other postcode is drawn again in its shape: the start that a
  matched wildcard needs, such as `CB1` of `CB1 2AB` under `CB1*`, or
  the 5-digit ZIP of a ZIP+4, stays; each other letter, of any script,
  becomes an ASCII upper-case letter (`Е` of a Cyrillic `ЕК 123`
  becomes one of `A` to `Z`), and each other digit a digit of its own
  script (`٣` stays an Arabic-Indic digit), inside a matched range; spaces
  and hyphens stay in place. A draw is taken when it differs from the
  original, matches the same tax rates and zone, and passes its
  country's pattern of the `postcode-validator` package, which
  WooCommerce's checkout uses (when the original passes it; a DK, CZ,
  or SK postcode may carry its country prefix, such as `DK-`; a
  country without a pattern needs only the shape). When no draw passes
  the pattern, the first letter or digit stays and the rest is drawn
  again, then the first two, and so on, so that a fixed start of the
  pattern, such as `LV-`, `SE-`, `JE`, `D6W`, `980`, or `BFPO`, stays.
  The same postcode in the same country gets the same new postcode in
  a run.
- An empty postcode stays empty, and one with no letter or digit stays
  as it is, counted as kept. So does one that finds no draw with up to
  its first 15 letters and digits kept, which only a value longer than
  any country's postcode can.

The report counts the addresses whose postcode or city a rule kept
(see [The report](report.md)). The first pass reads the tax and
shipping rules before any address, also when the dump writes them
after the addresses (see
[The first pass and the names](core.md#the-first-pass-and-the-names)).

### Orders, notes, sessions, and emails

| Data | In the output |
|---|---|
| an order's IP (`wc_orders.ip_address`, `_customer_ip_address`) and a download's IP (`wc_download_log`) | an address as in the comments, the same for the same original (see [comments and commentmeta](core.md#comments-and-commentmeta)) |
| an order's browser string (`user_agent`, `_customer_user_agent`), and that of order attribution | emptied |
| the customer's checkout note (`wc_orders.customer_note`, a legacy order's `post_excerpt`), a refund's reason (`_refund_reason`, an older refund's `post_excerpt`) | ASCII filler words of the original's length in bytes |
| `_billing_address_index`, `_shipping_address_index` | emptied; WooCommerce rebuilds them on the next save of the order |
| the payer of a legacy PayPal Standard order (`Payer first name`, `Payer last name`, `Payer PayPal address`) | names as in an order's address, and the new address that the same address gets everywhere in the run |
| order and refund keys (`_order_key`, `order_key`, and the `post_password` of a legacy order or refund), transaction IDs, the PayPal capture, authorization, and order IDs, dates, totals, statuses, currency, payment method, and the links to the customer and the parent order | kept |
| order attribution (`_wc_order_attribution_*`): the source, referrer, and UTM values | kept, and swept |
| an order note that WooCommerce writes itself (comment type `order_note` and author `WooCommerce`) | its author, agent, and body kept, and swept; its email by the core comment rule |
| an order note that staff write, and a product review or a comment, also one whose author is named `WooCommerce` | the core comment rules: the body becomes filler and the agent is emptied |
| a cart session (`woocommerce_sessions`) | inside `session_value`, the customer's fields by the address rules (the billing fields under the names that WooCommerce 11.3.1 writes, `first_name`, `company`, `address_1`, `city`, `postcode`, and so on, and under the `billing_` names of older stores) and the checkout note filler; the cart and the rest kept, and swept, so the cart can be replayed on the copy |
| a saved cart (`_woocommerce_persistent_cart_*`) | kept, and swept |
| `wc_customer_lookup` | `username` the user's new login; the names, email, phones, city, and postcode by the address rules; the dates kept |
| the emails of download permissions, back-in-stock sign-ups, a coupon's `customer_email`, `_wc_email_verified_*`, the store's sender, reply-to, and stock alert addresses, the store email of the setup wizard's answers (`store_email` in `woocommerce_onboarding_profile`), and the recipients, CC, and BCC of each email of WooCommerce itself, to the shop or to a customer (`woocommerce_<id>_settings`) | the new address that the same address gets everywhere in the run, so a download link still checks the order's email; in a list of recipients (the stock alert recipients, and the recipients, CC, or BCC of an email) separated by commas, each address on its own, the commas and spaces kept; the other settings of each email (its subject, heading, preheader, and additional content) are kept, and swept, also with `--strict`, so a name or street that the shop wrote there stays |
| who used a coupon (`_used_by`, `_maybe_used_by_*`, `_coupon_held_*`) | a user ID kept, a guest's email replaced as above; in `_used_by_email`, `<user ID>:<email>`, the ID kept and the email replaced |
| a rate-limit key that ends in a hash of an IP or an email (`wc_rate_limits`) | the hash drawn again from the run key, in hex of its length, unique in the table; a key that ends in a user ID is kept, and swept |
| the `args` and `extended_args` of a queued email (`woocommerce_send_queued_transactional_email`) | the customer note filler; a new customer's login and email by their kinds, and their first and last name the new names of the user whom that login or email names where they are that user's account name, else names of their own; each cut to fit the room that the column leaves; the rest kept, and swept |
| the `args` of an action whose JSON sits in `extended_args` | `args` holds the MD5 of that JSON, and someone who guesses the args could confirm the guess with it: it becomes a hash drawn from the run key |
| the other actions' args, the action logs, and the database log (`woocommerce_log`) | kept, and swept |
| the tax and shipping tables, order items and their meta, and the lookup and stats tables | kept |
| WooCommerce's own settings, by name (pages, flags, units, formats, endpoints, stock and tax settings, the HPOS and feature switches, versions), and its user meta of no person (`_woocommerce_tracks_anon_id`, `dismissed_*_notice`, `wc_admin_*`, and the `woocommerce_admin_*` screen settings) | kept, and swept, also with `--strict`; the store's sender and reply-to names, email footer, store notice, and privacy policy texts have no rule, and an extension's option has one only in the extension's pack (see [What a run changes with the WooCommerce extensions](#what-a-run-changes-with-the-woocommerce-extensions)) |

### Keys and secrets

Each of these is emptied, so that no key of the live shop works on the
copy:

- REST API keys (`woocommerce_api_keys`): `consumer_key`,
  `consumer_secret`, `truncated_key`, and `nonces`; the description
  becomes filler.
- Webhooks (`wc_webhooks`): `secret`; the name becomes filler, and
  `delivery_url` becomes `https://example.com`, so the copy never calls
  the live endpoint.
- Saved cards (`woocommerce_payment_tokens`): `token`, and the
  `last4`, `expiry_year`, and `expiry_month` meta; the card type stays.
- Shipments (`wc_order_fulfillment_meta`): `_tracking_number` and
  `_tracking_url`, which lead to the delivery address at the carrier;
  the fulfillment's order, status, items, provider, and dates stay.
- Back-in-stock sign-ups: `verification_action_key` and
  `unsubscribe_action_key`; and a pending email verification,
  `_wc_email_verification_key_*`, with its reset proof,
  `_wc_email_verification_reset_proof_*` (a hash of the user's
  password reset key, `user_activation_key`, and a hash of the
  recipient's email).
- Options: in `woocommerce_bacs_accounts`, each account's
  `account_name`, `account_number`, `sort_code`, `iban`, and `bic` (the
  `bank_name` stays); in `woocommerce_paypal_settings`, the identity
  token and the live and sandbox API credentials (its `email` and
  `receiver_email` are replaced); `woocommerce_share_key`; in
  `woocommerce_helper_data`, the access token and its secret (the
  account's email is replaced, and its name gets a name of its own, as
  do the email and name of the account that was last disconnected,
  `last_disconnected_user_data`);
  and the MaxMind `license_key` of
  `woocommerce_maxmind_geolocation_settings`.

### The risk that stays in a shop

These stay as they are, on purpose, and can still point to a person
together with other records:

- Order dates and totals: reports, refunds, and scheduled actions need
  them, but a date and a total can still match a bank statement or a
  card payment; the report says so in a run that met orders.
- Transaction IDs and the PayPal IDs: payment debugging needs them, and
  the order notes that WooCommerce writes quote them; someone with the
  shop's gateway account can look up the payer by one.
- The postcodes that the shop's rules name exactly, or so narrowly
  that no other postcode fits, and the cities that a tax rate names:
  a customer at such an address keeps their postcode or city. The
  report counts these addresses. A redrawn postcode keeps the start
  that a matched wildcard needs, such as `CB1`, and stays inside a
  matched range, so it still names the area that the rule names.
- Countries, states, and order keys, and the text of WooCommerce's own
  order notes, of order attribution, of order item meta, and of the
  logs, beyond what the sweep finds.

Not covered by this pack: the WooCommerce extensions, which have packs
of their own for Subscriptions, Stripe, PayPal Payments, Memberships,
and Bookings (see
[What a run changes with the WooCommerce extensions](#what-a-run-changes-with-the-woocommerce-extensions));
any other extension, such as WooPayments, Square, or Braintree, and its
options, whose tables and keys get the sweep only, or are removed with
`--strict`, until a pack for it or your project config rules them; a
plugin's data inside order item meta and cart items, such as a product
add-on's text, kept and swept; and the older Action Scheduler stores
(`scheduled-action` posts and `action_log` comments), kept and swept.

## What a run changes with the WooCommerce extensions

Five more packs rule the data of paid WooCommerce extensions, each in
its own file with a comment that says why for each rule. They load
after the WooCommerce pack and add their rules to the core and
WooCommerce tables (usermeta, postmeta, options, posts, comments,
commentmeta, `wc_orders_meta`, order item meta, payment token meta,
sessions, and the Action Scheduler args), and rule the few tables of
their own. A pack reads no plugin list: it changes the rows of its
extension wherever the dump holds them, and nothing in a dump without
them. As in the WooCommerce pack, an empty or NULL value stays as it
is, a value that a rule keeps is still swept (a field inside a
serialized or JSON value too), and a table, key, or field that no rule
names is swept, or removed or emptied with `--strict`.

Each pack was written from one version of its extension and the
sources below. A later version may store data under keys that the pack
does not know: those are kept and swept, and the report lists them as
keys without a rule (see [The report](report.md)).

| Pack | File | Written for | Read from |
|---|---|---|---|
| Subscriptions | [`packs/woocommerce-subscriptions.yaml`](../packs/woocommerce-subscriptions.yaml) | WooCommerce Subscriptions 9.5.0 | its code in the GPL mirror `pronamic/woocommerce-subscriptions`, tag v9.5.0 |
| Stripe | [`packs/woocommerce-stripe.yaml`](../packs/woocommerce-stripe.yaml) | WooCommerce Stripe Payment Gateway 11.3.0 | its public code, tag 11.3.0 |
| PayPal Payments | [`packs/woocommerce-paypal-payments.yaml`](../packs/woocommerce-paypal-payments.yaml) | WooCommerce PayPal Payments 4.2.3, and the data that the retired PayPal Express Checkout left | the public code of PayPal Payments, tag 4.2.3, and the last public code of PayPal Express Checkout (2023) |
| Memberships | [`packs/woocommerce-memberships.yaml`](../packs/woocommerce-memberships.yaml) | WooCommerce Memberships 1.30.4 | closed source: the 1.26.11 code of a GPL mirror (2025) and WooCommerce's data-structure document of Memberships |
| Bookings | [`packs/woocommerce-bookings.yaml`](../packs/woocommerce-bookings.yaml) | WooCommerce Bookings 3.19.0 | closed source: the 2.2.0 code of a GPL mirror (2024), the official changelog up to 3.19.0, and Automattic's public list of the 3.x booking meta keys |

The payment method IDs and recurring agreements of the gateways are
emptied, so that no card or PayPal account of the live shop can be
charged from the copy; their customer, intent, charge, order, and
refund IDs are kept, as they open a record only with the shop's own
gateway account. A run that meets a row of one of these packs says in
its report that these IDs and the subscription, membership, and
booking dates were kept.

### Subscriptions

A subscription is an order of the type `shop_subscription`, in HPOS,
as a legacy post with its postmeta, or both. It gets the order rules
of the WooCommerce pack (see [Addresses](#addresses) and
[Orders, notes, sessions, and emails](#orders-notes-sessions-and-emails)),
with the subscription's customer: the names, `Example Company`,
`1 Example Street`, the city and postcode against the same tax and
shipping rules, the email, phone, and IP replaced, the browser string
emptied, and the checkout note filler. A renewal, resubscribe, or
switch order is an order, with the same rules.

| Data | In the output |
|---|---|
| the staging lock, `wc_subscriptions_siteurl` and `wcs_ignore_duplicate_siteurl_notice` | the fixed URL `https://example.invalid` in the form that Subscriptions stores, `https://example_[wc_subscriptions_siteurl]_.invalid`, whatever the live URL; an empty option stays empty |
| a gift's recipient email (`_recipient_user_email_address`) | the new address that the same address gets everywhere in the run, as in the recipient's users row; a recipient is a user, with the core and WooCommerce rules |
| a deleted gift recipient's data on a line item (`wcsg_deleted_recipient_data`) | emptied |
| the PayPal Standard subscription profile IDs (`_paypal_subscription_id`, `_old_paypal_subscriber_id`, `_old_paypal_subscription_id`, `_switched_paypal_subscription_id`) in order meta, and `_paypal_subscription_id` in user meta | emptied |
| the external trigger token (`woocommerce_subscriptions_external_trigger_token`), the PayPal API usernames of `wcs_paypal_rt_enabled_accounts`, and the PayPal profile IDs of `wcs_paypal_credentials_error_affected_profiles` | emptied, each string of a list; the list kept |
| the recipients of the seven admin emails of Subscriptions (new renewal and switch orders, cancelled, expired, suspended, and reactivated subscriptions, and payment retries), and the CC and BCC of every Subscriptions email, to the shop, to a customer, or to a gift recipient (`woocommerce_<id>_settings`) | as the recipients, CC, and BCC of WooCommerce's own emails |
| the failed scheduled actions (`woocommerce_subscriptions_failed_scheduled_actions`) and the early renewal locks (`woocommerce_subscriptions_early_renewal_lock_*`) | kept, and swept, also with `--strict` |
| the order key, the transaction ID, the schedule dates (`_schedule_*`), the billing period and interval, the statuses, the PayPal IPN tracking IDs, and the links between subscriptions, orders, users, and products | kept |
| the tables `wcs_payment_retries`, `wcs_health_check_candidates`, `wcs_health_check_runs`, and `woocommerce_subscription_downloads` | kept, and swept |

Subscriptions compares the host and path of the staging lock with the
site's URL, and treats a site where they differ as a duplicate. So
every copy, also one at the live site's host, is a duplicate:
Subscriptions shows its duplicate-site notice, a renewal becomes a
manual order with no gateway charge, and no subscription email is
sent. Code on the copy can undo this: the filter
`woocommerce_subscriptions_is_duplicate_site` changes the check, and
the constant `WCS_FORCE_EMAIL` sends the subscription emails again.

### Stripe

| Data | In the output |
|---|---|
| the payment method IDs of an order or a subscription (`_stripe_source_id`, `_stripe_card_id`, `_wc_stripe_express_checkout_payment_method_id`), and a user's legacy saved one (`<prefix>_stripe_source_id`) | emptied |
| the customer (`_stripe_customer_id`, and a user's `<prefix>_stripe_customer_id`), intent, setup intent, checkout session, mandate, and refund IDs, and the fees, statuses, and flags of a payment | kept |
| `_stripe_multibanco` in order meta, a Multibanco payment's `amount`, `entity`, and `reference` | the `reference`, with which anyone pays the order at an ATM, emptied; the amount and the entity kept, and swept |
| `account_password` in order meta, a customer's password in plain text that older versions stored | the row is removed |
| in `woocommerce_stripe_settings`: `publishable_key`, `secret_key`, `webhook_secret`, and `refresh_token`, and their `test_` forms; `webhook_data` and `test_webhook_data`; and the option `wc_stripe_agentic_commerce_webhook_secret` | emptied (each string of the webhook data, its keys kept), so the copy shows no connected account; the other settings kept, and swept |
| the caches: `wcstripe_cache_*` (the Stripe account, payment methods with their billing details, checkout sessions), `wcstripe_prefetch_*`, and the transients `stripe_customer_*`, `stripe_sources_*`, and `stripe_payment_methods_*` with their timeout rows | removed; Stripe fetches them again |
| the options `wc_stripe_wh_*` (the webhook state), `wc_stripe_oauth_*` and `wc_stripe_test_oauth_*` (the OAuth state), and `woocommerce_stripe_<method>_settings` (a payment method's settings) for each of the 19 methods whose settings Stripe 11.3.0 deletes when it is uninstalled (`affirm`, `afterpay_clearpay`, `alipay`, `bancontact`, `boleto`, `cashapp`, `card`, `eps`, `giropay`, `ideal`, `klarna`, `link`, `multibanco`, `oxxo`, `p24`, `sepa`, `sepa_debit`, `sofort`, `wechat_pay`) | kept, and swept, also with `--strict`. Another option of the same shape, such as `woocommerce_stripe_api_settings` of another Stripe plugin, has no rule: kept, and swept, listed as a key without a rule, and removed with `--strict` |
| the session value `wc_stripe_checkout_session` (the cart's Checkout Session) | its `client_secret`, with which a client finishes the Checkout Session, emptied; the session ID and the rest kept, and swept |
| payment token meta: `fingerprint`, `dob` (Klarna), and `cashtag` (Cash App) | emptied |
| payment token meta: `email` (Link, Amazon Pay) | the new address that the same address gets everywhere in the run |
| the args of the actions `wc_stripe_deferred_webhook` (a whole Stripe event) and `wc_stripe_process_payment_intent_metadata`, in `args` and `extended_args` | at any depth: each `name`, `customer_name`, `verified_name` (a bank payment's or a source owner's verified name), and `payer_name` (a PayPal payment through Stripe) a name (the new display name of the user whom the value's email names, where it is that user's first and last name joined by a space, else a name of its own), each `email`, `receipt_email`, and `customer_email` the run's email, each `phone` the phone rule, each `line1` and `line2` (and, in an event, `address_line1` and `address_line2`) `1 Example Street`, each `payment_method` and `source` emptied, a string, or an object that Stripe expanded, such as a payment intent's `last_payment_error.payment_method` or a charge's `source`, with every string in it, its `id` included, but one that another rule here names, which gets that rule's value, its customer (`cus_`) and charge IDs emptied with it, as these IDs stay at their own places (the intent's `customer`, `last_payment_error.charge`); each `generated_sepa_debit`, `generated_card`, `last4`, and `fingerprint` string emptied, as a legacy card's `address_city` and `address_zip` in an event; in an event, a legacy card's ID (`card_`) outside a source emptied too: a charge's `card.id` in a payment intent's `charges` list and a customer's `default_source`, and a customer's `sources` list emptied whole, as an expanded source is; the same for a customer of the API versions from 2013-07-05 to 2015-02-18, its `default_card` emptied and its `cards` list emptied whole, at any depth, and the `card.id` of a charge of that time at the event's object; each `receipt_url`, `hosted_voucher_url`, and `hosted_instructions_url` (a receipt, voucher, or bank transfer page that opens without the shop's account), Cash App `cashtag`, Boleto `tax_id`, and `iban_last4` (the last 4 digits of an IBAN) emptied; in an event, the event's own `next_action.boleto_display_details.pdf` (a Boleto voucher as a PDF) and `next_action.boleto_display_details.number` (the number that pays the Boleto), `next_action.verify_with_microdeposits.hosted_verification_url` (the page that verifies a bank account by microdeposits), and `next_action.redirect_to_url.url` (a redirect URL that carries the payment intent's client secret) emptied too, as `next_action.use_stripe_sdk.three_d_secure_2_source` (a 3-D Secure 2 source ID, `src_`) and the values that open or pay the payment without the shop's account: `next_action.use_stripe_sdk.stripe_js` (a card's 3-D Secure page), `next_action.alipay_handle_redirect.url` (Alipay's redirect), `next_action.cashapp_handle_redirect_or_display_qr_code.mobile_auth_url` and its `qr_code.image_url_png` and `qr_code.image_url_svg` (Cash App), `next_action.wechat_pay_display_qr_code` `data`, `image_url_png`, `image_url_svg`, and `image_data_url` (WeChat Pay's QR code), `next_action.alipay_handle_redirect.native_url` and `native_data` (Alipay's app values), Swish's mobile authorization URL (`next_action.swish_handle_redirect_or_display_qr_code.mobile_auth_url`), the QR code `data`, `image_url_png`, and `image_url_svg` of Swish (`next_action.swish_handle_redirect_or_display_qr_code.qr_code`), PayNow, PromptPay, and Pix (`next_action.paynow_display_qr_code`, `promptpay_display_qr_code`, `pix_display_qr_code`), and UPI's `image_url_png` and `image_url_svg` (`next_action.upi_handle_redirect_or_display_qr_code.qr_code`), WeChat Pay's app values (`next_action.wechat_pay_redirect_to_ios_app.native_url`, and `app_id`, `nonce_str`, `package`, `partner_id`, `prepay_id`, `sign`, and `timestamp` of `next_action.wechat_pay_redirect_to_android_app`), the voucher numbers of Konbini (`next_action.konbini_display_details.stores.*.confirmation_number` and `payment_code`, every store), Multibanco (`next_action.multibanco_display_details.reference`), and OXXO (`next_action.oxxo_display_details.number`), and a bank transfer's `reference` (`next_action.display_bank_transfer_instructions.reference`, the code that matches the transfer to the payment); in an event, every string of a bank transfer's `financial_addresses`, the bank account that the customer sends the money to, emptied, as Stripe gives each customer an account of their own, but a `line1` or `line2` in it, which gets `1 Example Street`; in an event, the city and postcode of a billing or shipping address that holds its country beside it (`billing_details.address` and `shipping.address` of the event's object and of each charge of an older payment intent) by the address rules, and those of the event's other address places (a customer's address, a checkout session's customer and shipping details, a source's owner) emptied; the rest kept, and swept. The MD5 in `args` of args that sit in `extended_args` becomes a hash drawn from the run key |

### PayPal Payments

| Data | In the output |
|---|---|
| the payer's, contact, and billing emails of an order or a subscription (`_ppcp_paypal_payer_email`, `_ppcp_paypal_contact_email`, `_ppcp_paypal_billing_email`), and the email of a saved PayPal account in payment token meta | the new address that the same address gets everywhere in the run |
| the contact and billing phones (`_ppcp_paypal_contact_phone`, `_ppcp_paypal_billing_phone`) | the phone rule, as in an address |
| the card's last digits (`_ppcp_paypal_card_last_digits`, `card_last_digits` inside `_ppcp_paypal_fraud_result`, and `_ppcp_card_last4` in payment token meta) | emptied; the fraud result's AVS, CVV, and response codes and card brand kept, and swept |
| the 3-D Secure and free-trial nonces (`_ppcp_card_3ds_resume`, `_ppcp_free_trial_vault_nonce`), the free trial's setup token, and the OXXO payer-action URL | emptied |
| the PayPal subscription ID (`ppcp_subscription`), and PayPal Express Checkout's billing agreement ID (`_ppec_billing_agreement_id`) and the vault token converted from it (`_ppec_ba_converted_to_vault_v3`) | emptied |
| the PayPal order, refund, and tracking IDs, Express Checkout's transaction data, and a user's PayPal customer IDs (`_ppcp_target_customer_id`, `ppcp_customer_id`, `ppcp_guest_customer_id`) | kept |
| `woocommerce-ppcp-data-common`, and the older `woocommerce-ppcp-settings`: `client_id` and `client_secret`, and in the older option also their `_production` and `_sandbox` forms (the 2.x copies of the connection for each environment) | emptied, so the copy shows no connected account; `merchant_email`, and in the older option `merchant_email_production` and `merchant_email_sandbox`, the run's email; the merchant IDs and the other settings kept, and swept |
| `ppcp_oauth_connection_details` and `ppcp_agentic_registration_token`, and `secret_key_v2` and `secret_key_v3` of `woocommerce_ppcp-recaptcha_settings` | emptied; the reCAPTCHA site keys, which are public, kept |
| `woocommerce_ppec_paypal_settings` of PayPal Express Checkout: `api_username`, `api_password`, `api_signature`, `api_certificate`, and `api_subject`, and their `sandbox_api_` forms | emptied; the other settings kept, and swept |
| the transients of the bearer token, the client credentials, ID token, and vault client token caches, the return URL of a PayPal order (`ppcp_ru_*`), and the cart of a PayPal order (`ppcp_cart_by_order_*`), with their timeout rows | removed; PayPal Payments fetches them again |
| the session value `ppcp` (`woocommerce_sessions`): the PayPal order, a serialized PHP object, and the posted checkout form | the payer's given name and surname as the names of an address, email, and phone by their rules, street lines `1 Example Street`, city and postcode by the address rules with the country beside them, the birth date, a PHP `DateTime`, the date `1970-01-01 00:00:00.000000` with its time zone kept, so PHP still reads the session, and the tax ID emptied; the shipping of each purchase unit by the payer's rules: its `name` (the recipient's full name) a name, its email and phone by their rules, its street lines `1 Example Street`, and its city and postcode by the address rules with its country and state kept beside them; each string of the payment source's `properties` (PayPal's raw account data: a name, an email, a phone, an address, the account ID) emptied, its keys and objects kept; the checkout form's billing and shipping fields by the rules of an order's address, its `account_username` the new login that the same string gets in the run, which is the users row's new login where the typed name is that user's `user_login` (WordPress stores `sanitize_user()` of the typed name, so a name that it changed, such as one whose accent it removed, gets a different new login), its `account_password` (a password in plain text) and nonces (`woocommerce-process-checkout-nonce`, `woocommerce-pay-nonce`) emptied, its `order_comments` filler of the same length, the card holder's name (`ppcp-credit-card-gateway-card-name`) a name, and the card, bank, and driver's license fields that another payment form posts emptied: the card number, expiry, and CVC of WooCommerce's card form (`<gateway ID>-card-number`, `-card-expiry`, and `-card-cvc`), the card number, expiry, and security code of a SkyVerge (GoDaddy) framework gateway's form (`wc-<gateway ID>-account-number`, `-expiry` or `-exp-month` and `-exp-year`, and `-csc`), the account and routing numbers of an eCheck form (`-account-number` and `-routing-number`), and the driver's license number, its state, and the check number of a SkyVerge framework gateway's eCheck form (`wc-<gateway ID>-drivers-license-number`, `-drivers-license-state`, and `-check-number`), while a card, bank, or license field under any other name is only swept; the class names and the rest kept, and swept |

### Memberships

| Data | In the output |
|---|---|
| the renewal login token (`_renewal_login_token`), which logs the member in through the renew link | emptied |
| a membership's status, its lock (`post_password`, `um_` and a random ID), and its links to the member and plan (the post's author and parent) | kept |
| a membership's dates (`_start_date`, `_end_date`, `_cancelled_date`, `_paused_date`, `_free_trial_end_date`), paused intervals, `_locked`, and links to its order, product, subscription, group, and previous owners (`_order_id`, `_product_id`, `_subscription_id`, `_has_installment_plan`, `_group_id`, `_previous_owners`), and a note's `notified` | no rule, as other plugins write the same keys on their own posts: kept, and swept, which leaves a date or an ID as it is, and listed as keys without a rule; with `--strict`, removed |
| a membership note (comment type `user_membership_note`) that WooCommerce writes itself, author `WooCommerce` | its author, agent, and body kept, and swept; its email by the core comment rule. A transfer note keeps the two usernames it quotes |
| a membership note that staff write | the core comment rules (see [comments and commentmeta](core.md#comments-and-commentmeta)): the body becomes filler and the agent is emptied |
| the profile field values in user meta, `_wc_memberships_profile_field_<slug>` | no rule, as the slugs are the site's own: kept, and swept with the name hints of the slug, so a `date_of_birth` or `home_address` field is emptied and a `full_name` field gets a name, and listed as keys without a rule; with `--strict`, removed; a project config can rule a site's own field |
| the profile field values in order item meta, `_wc_memberships_member_profile_fields`, and in the session's `member_profile_fields` | kept, and swept, so a select or checkbox value still matches its options |
| the content rules and the profile field definitions (`wc_memberships_rules`, `wc_memberships_profile_fields`), and the memberships an order granted (`_wc_memberships_access_granted`) | kept |
| the Memberships settings of products and posts (`_wc_memberships_*` in postmeta) | no rule: kept, and swept, and listed as keys without a rule; with `--strict`, removed |

### Bookings

| Data | In the output |
|---|---|
| bookings (`wc_booking` posts), person types, and resources: the dates (`_booking_start`, `_booking_end`), the shopper's time zone (`_local_timezone`), the cost, persons, and cancel date, and the links to the order, line item, customer, product, resource, and Google Calendar event | kept, as an order's dates are |
| a booking's attendance (`_booking_attendance_status`, 3.x), and a bookable product's settings (`_wc_booking_*`) | no rule: kept, and swept, and listed as keys without a rule; with `--strict`, removed |
| `wc_booking_relationships`, and the availability rules of `wc_bookings_availability` but their title | kept |
| an availability rule's title, the summary of an event imported from Google Calendar | ASCII filler words of the original's length in bytes |
| `wc_bookings_availabilitymeta` | kept, and swept |
| `client_id`, `client_secret`, and `calendar_id` of the Google Calendar settings (`wc_bookings_google_calendar_wooconnect_settings`, and the older `wc_bookings_google_calendar_settings`) | emptied, so the copy shows no connected calendar |
| the refresh token (`wc_bookings_gcalendar_refresh_token`), the stored encryption key and salt (`BOOKINGS_ENCRYPTION_KEY`, `BOOKINGS_ENCRYPTION_SALT`), and the access and sync token transients with their timeout rows | removed; Bookings asks for a new connection |
| the recipients of the new booking and cancelled booking admin emails | as the recipients of WooCommerce's own emails |

A booking holds no name, email, or phone of its own: Bookings reads
them from the order or the user, which have their rules.

### The risk that stays with the extensions

These stay as they are, on purpose or because no rule can find them,
and can still point to a person together with other records:

- The gateway customer, intent, charge, order, and refund IDs, and the
  PayPal customer IDs: someone with the shop's Stripe or PayPal
  account opens the payer's record with one. A Stripe customer or
  charge ID inside an expanded payment method or source is emptied
  with it; the same IDs stay at their own places. The subscription,
  membership, and booking dates and the booking's time zone: they can
  match a bank statement or a calendar. The report says so.
- Stripe: a city or postcode at a place of a Stripe event that no rule
  names, such as an invoice's `customer_address`, is not redrawn: the
  sweep reads it, and empties it by its name hint (`city`,
  `postal_code`, or the `address` above it; see
  [Name hints](sweep.md#name-hints)), so a field there under a
  name without a hint stays. A legacy card's `address_country` and
  `address_state` are swept the same way. The `id` of an event whose
  own object is a payment method or a source (such as
  `payment_method.attached`) has no rule, as no rule tells it from the
  ID of a charge or an intent: kept, and swept. Of a `next_action`,
  only the values named above are emptied: another one, such as the
  QR code of a wallet that Stripe adds later, has no rule: kept, and
  swept. A bank transfer's amount, currency, and kind (such as
  `eu_bank_transfer`) stay without its `reference` and its
  `financial_addresses`. A Multibanco payment's
  `entity` and amount stay without its `reference`. The site's own
  checkout fields that express checkout copies into order meta have no
  rule: kept, and swept. An option of another Stripe plugin, such as
  `woocommerce_stripe_api_settings`, has no rule: kept, and swept, and
  listed as a key without a rule; with `--strict`, removed.
- PayPal Payments: in the session's `ppcp` value, the payer, the
  shipping of each purchase unit, the payment source's properties, and
  the checkout form have rules. The payee of a purchase unit is swept:
  its email is replaced. The checkout form's fields that no rule names
  (such as a field that the site or another plugin adds) are kept and
  swept; the card, bank, and driver's license fields that another
  payment form posts are emptied by their names (`*-card-number`,
  `*-expiry`, `*-exp-month`, `*-exp-year`, `*-card-cvc`, `*-csc`,
  `*-account-number`, `*-routing-number`, `*-drivers-license-number`,
  `*-drivers-license-state`, `*-check-number`: WooCommerce's card and
  eCheck forms and a SkyVerge framework gateway's card and eCheck
  forms), but a card, bank, or license field under any other name is
  only swept.
  The other session keys of PayPal Payments (`ppcp_guest_customer_id`,
  `ppcp_fraudnet_session_id`, `ppcp_guest_payment_for_free_trial`) are
  kept and swept, and those whose names hold `token`
  (`ppcp_card_payment_token_for_free_trial`,
  `ppcp_setup_token_bindings`) are emptied by the sweep. The older
  `woocommerce-ppcp-settings` has rules only for its client IDs,
  secrets, and merchant emails, with and without their `_production`
  and `_sandbox` suffixes. The options `ppcp-webhook`,
  `ppcp-last-webhook`, `ppcp-webhook-simulation`, and
  `woocommerce_ppec_payer_id_*` are kept and swept. Order notes that
  quote a card's brand and last 4 digits follow the rules of order
  notes: a note that WooCommerce writes keeps them.
- Memberships: the profile field values beyond what the sweep finds
  (in user meta, with the name hints of their slugs),
  and the usernames that a transfer note by WooCommerce quotes.
- Memberships and Bookings were written from older public code
  (1.26.11 and 2.2.0): a key that a later version added and the sources
  do not name, such as the 3.x Bookings keys of the analytics customer
  ID, the attendance values, and the team members' contact details, is
  kept and swept, and the report lists it as a key without a rule.
- Files outside the dump: the Memberships profile field uploads and
  CSV exports under `uploads/` are not in a SQL dump, and the tool does
  not read them.
