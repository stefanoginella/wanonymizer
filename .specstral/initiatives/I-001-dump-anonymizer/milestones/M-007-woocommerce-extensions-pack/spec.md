---
id: M-007
title: woocommerce extensions pack
type: feature
rigor: strict
uat: yes
status: building
spec_hash: 550c97b7955213605cf45330bc25ca7949ef50e44318e5ea647a50c939109c9b
ac_test_commits:
  - 4386e0a5e4bbe934750bf14b300bc556fdd77ca0 86e381ecfdae
  - a33d963365edf4a212c5a2056475ecbba688b990 e74e8bae0837
  - ff05bb0ca57ea633f86c909d909835bc975af82c c798f40f4ad9
  - 240870e4dc2b62bd8dbab4fe154c376ffdfbd06a 550c97b79552
---

## Goal

A shop that runs the common paid WooCommerce extensions comes out of the tool with the extensions' customer data and keys covered by rules, not left to the sweep alone. Subscriptions copies every order address into its own order type, the Stripe and PayPal gateways keep API secrets, payment method IDs, payer emails, and whole billing records in options, meta, sessions, and caches, Memberships keeps a login token and member notes, and Bookings keeps Google Calendar secrets; today the sweep finds only their emails, phones, IPs, and tokens, and leaves names, street lines, card fragments, and secrets without a known prefix. This milestone is for the developers, agencies, and support teams who debug such a shop on a copy.

## Scope

Five built-in packs on top of the WooCommerce pack of M-005, for the versions that [R-010](../../../../research/R-010-woocommerce-extensions-data.md) read, which names each table, key, option, and field below: WooCommerce Subscriptions 9.5.0, WooCommerce Stripe Payment Gateway 11.3.0, WooCommerce PayPal Payments 4.2.3 (with the data of the retired PayPal Express Checkout), WooCommerce Memberships 1.30.4 (from the 1.26.11 code and the 1.30 data docs), and WooCommerce Bookings 3.19.0 (from the 2.2.0 code, the changelog, and the 3.x meta list). Per extension:

- Subscriptions:
  - A subscription (`shop_subscription`, in HPOS and as legacy posts and postmeta at once) gets the order rules of the WooCommerce pack: names (M-005 D-05, with the subscription's customer), company, street lines, city, and postcode (M-005 D-08 to D-12, against the same tax and shipping rules), email, phone, IP, user agent emptied, and the customer note filler (M-005 D-06); its order key, transaction ID, schedule dates, billing period, statuses, and links to orders, users, and products kept. Renewal, resubscribe, and switch orders are orders and keep the M-005 rules.
  - The staging lock by D-05.
  - Gifting: the recipient email (`_recipient_user_email_address`) the run's email replacement, the deleted recipient's data (`wcsg_deleted_recipient_data`, JSON behind a text prefix) emptied; recipients are users and get the core rules.
  - Emptied: the external trigger token, the PayPal API usernames and profile IDs of `wcs_paypal_rt_enabled_accounts` and `wcs_paypal_credentials_error_affected_profiles`, and PayPal Standard subscription profile IDs by D-01. The recipients of the six Subscriptions admin emails get the email rule.
  - Its tables (payment retries, health checks, subscription downloads) kept and swept.
- Stripe:
  - Order and subscription meta: payment method IDs (`_stripe_source_id`, `_stripe_card_id`, `_wc_stripe_express_checkout_payment_method_id`) emptied by D-01; customer, intent, setup intent, checkout session, mandate, and refund IDs kept; the legacy plain-text `account_password` row removed.
  - User meta `{prefix}_stripe_customer_id` kept, `{prefix}_stripe_source_id` emptied.
  - Options: the key and secret fields of `woocommerce_stripe_settings` (`secret_key`, `publishable_key`, `webhook_secret`, `refresh_token`, `webhook_data`, and their `test_` forms) and `wc_stripe_agentic_commerce_webhook_secret` emptied; the caches removed by D-02.
  - Payment token meta: `fingerprint`, `dob`, and `cashtag` emptied, `email` the run's email replacement.
  - Action Scheduler args of `wc_stripe_deferred_webhook` and `wc_stripe_process_payment_intent_metadata`: the payer's names, emails, and phones by their kinds, street lines the fixed street value, city and postcode by the address rules of M-005 where the value names their country beside them, else emptied, payment method IDs and card fragments emptied, the rest kept and swept.
- PayPal Payments:
  - Order meta: the payer, contact, and billing emails the run's email replacement, the contact and billing phones the phone rule, card digits (`_ppcp_paypal_card_last_digits`, inside `_ppcp_paypal_fraud_result`) emptied, the 3-D Secure and free-trial nonces and setup tokens and the OXXO payer-action URL emptied, PayPal order, refund, and tracking IDs kept; the PayPal subscription ID (`ppcp_subscription`) emptied by D-01.
  - User meta: the PayPal customer IDs kept.
  - Options: client ID and secret of `woocommerce-ppcp-data-common` and the legacy `woocommerce-ppcp-settings` emptied, the merchant email the run's email replacement, the OAuth connection details, the agentic registration token, and the reCAPTCHA secret keys emptied; the transients removed by D-02.
  - Payment token meta: `email` the run's email replacement, `_ppcp_card_last4` emptied.
  - The session's `ppcp` value (a serialized PHP object): the payer's names, email, phone, and address by their kinds, birth date and tax ID emptied, the posted checkout form's fields by the order address rules, the rest kept and swept.
  - Retired PayPal Express Checkout: `_ppec_billing_agreement_id` and `_ppec_ba_converted_to_vault_v3` emptied by D-01, the API fields of `woocommerce_ppec_paypal_settings` (`api_*`, `sandbox_api_*`) emptied.
- Memberships:
  - `_renewal_login_token` emptied; membership dates, statuses, the post lock, and links (member, plan, order, product, subscription, previous owners) kept.
  - Membership notes by D-03; an admin note's author and email by the core comment rules.
  - Profile field values by D-04.
- Bookings:
  - Bookings, persons, and resources kept: booking dates and the shopper's time zone as order dates are (M-005 D-01), links to the order, item, customer, product, and resource kept.
  - The title of an availability rule (`wc_bookings_availability.title`, the summary of an imported calendar event) filler.
  - Google Calendar: `client_id`, `client_secret`, and `calendar_id` of both settings options emptied; the refresh token, the stored encryption key and salt, and the token transients removed.
  - The booking emails' recipients get the email rule.
- The pack format addition of D-07, named in `architecture.md` and `docs/packs.md`.
- The report: the not-checked line names the packs with rules, and, in a run that met a row of an extension, a line says that gateway customer, intent, and order IDs and subscription, membership, and booking dates were kept.
- The README and the pack docs name each extension pack, the version and source it was written from, what it replaces, empties, removes, and keeps, and the risk that stays.

## Out of scope

- Other gateways (WooPayments, Square, Braintree, …) and extensions, Teams for Memberships among them (I-001 D-09; a backlog row).
- Files outside the dump: Memberships profile field uploads and CSV exports under `uploads/` (the companion files roadmap row).
- Bookings 3.x keys without public code (the analytics customer ID, attendance values, team-member contact fields): kept and swept as today, and named in the report as keys without a rule.
- Site-defined checkout fields that Stripe's express checkout copies into order meta: kept and swept; the project config (M-006) rules a site's own field.
- A uat import of Memberships and Bookings (D-06): golden dumps only.

## Acceptance criteria

- AC-01: No canary value of the extensions fixture appears in the output, on stderr, or in the `--report` JSON, when the fixture (a canary in every personal or secret column, key, option field, and serialized or JSON field that `## Scope` replaces, empties, removes, or turns into filler, for the five extensions, with subscriptions in HPOS and in posts at once) runs from a FILE.
- AC-02: Each field of `## Scope` holds its replacement by kind (names, the fixed company, street, and city values, postcodes, emails, phones, IPs, filler, emptied secrets and payment method IDs, removed rows), every subscription address matches the same tax rates and shipping zone as its input (as M-005.AC-04 checks orders), and one customer's original gets the same replacement in their user meta, their order, both copies of their subscription, a renewal order, the PayPal payer meta, the Stripe webhook args, and the PayPal session, when one customer's data sits across them and a gift subscription names another recipient.
- AC-03: Gateway customer, intent, charge, order, and refund IDs, subscription schedule dates, membership and booking dates, the booking time zone, statuses, and every link between orders, subscriptions, memberships, bookings, users, and products keep their bytes; a membership note by WooCommerce keeps its author, agent, and body except what the sweep replaces, a staff note's body is filler; and profile field values keep every byte that the sweep does not replace, when the fixture runs (supersedes M-003.AC-02).
- AC-04: `wc_subscriptions_siteurl` and `wcs_ignore_duplicate_siteurl_notice` hold the fixed `example.invalid` URL in the form that Subscriptions stores, whatever the input URL, when the fixture holds both options.
- AC-05: Every serialized and JSON value that a rule rewrites inside (the gateway settings, the PayPal session object, the Stripe webhook args, the fraud result, the profile fields) unserializes (or decodes) to the same structure, objects and their class names included, with only its ruled and swept strings changed and each `s:` length equal to its new byte count, when the fixture holds such values, args over 191 characters included.
- AC-06: The text and JSON reports name the packs with rules and, in a run that met an extension row, say that gateway IDs and subscription, membership, and booking dates were kept; the base compares of M-005.AC-09 (golden fixtures and generator mixes, default and `--strict`, FILE and stdin) match their base as before, except that the not-checked line names the extension packs, when the fixtures and mixes run with the built-in packs (supersedes M-005.AC-09).
- AC-07: The output of the `uat` fixture imports into an empty WordPress on DDEV with WooCommerce 11.3, Subscriptions 9.5.0, Stripe 11.3.0, and PayPal Payments 4.2.3, and on the copy the subscriptions list and an HPOS and a legacy subscription edit screen open with the replaced customer, Subscriptions shows its duplicate-site notice, "Process renewal" on a subscription makes a manual renewal order with no gateway charge, the Stripe and PayPal settings show no connected account, and a customer's My Account subscriptions page lists their subscription.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Gateway payment method and recurring agreement IDs (Stripe `pm_`, `src_`, `card_`; PayPal vault, billing agreement, and subscription IDs; PayPal Standard subscription profile IDs) are emptied; gateway customer, intent, charge, order, and refund IDs are kept | The user's choice (2026-12-14): the WooCommerce pack already empties the same values in the payment token table, and the kept IDs open a record only with the shop's gateway account, as transaction IDs do (M-005 D-13) | Keep all: a stored payment method stays in order meta while the token table empties it. Fakes of the same shape: a new rule kind, and no lookup in the gateway dashboard |
| D-02 | The gateway cache rows in options (Stripe `wcstripe_cache_*`, `wcstripe_prefetch_*`, and its customer and payment-method transients; PayPal Payments token, bearer, return-URL, and cart transients) are removed, each transient with its timeout row | The user's choice (2026-12-14): the plugins refetch them, and a cache holds a whole billing record that no field rule reads; the core pack already removes rows with no use on a copy (M-003 D-08) | Keep and sweep: names and street lines in the cached objects stay. Empty the values: the plugin may read an empty cache as broken data |
| D-03 | Membership notes follow the order notes of M-005 D-03: a note by WooCommerce itself is kept and swept, a note by staff becomes filler | The user's choice (2026-12-14): the membership history stays readable; a transfer note keeps the two usernames it quotes, since the sweep finds a known user only as a whole value | All filler (the recommended option): no username stays, but the history is unreadable |
| D-04 | Memberships profile field values (user meta `_wc_memberships_profile_field_<slug>`, order item meta `_wc_memberships_member_profile_fields`, the session's `member_profile_fields`) are kept and swept | The user's choice (2026-12-14): the slugs are site-defined, so no fixed rule fits; filler would break select and checkbox values; the project config (M-006) can rule a site's own field | Filler: select and checkbox values no longer match their options, file IDs break. Emptied: required fields show as incomplete |
| D-05 | The Subscriptions staging lock `wc_subscriptions_siteurl` (and `wcs_ignore_duplicate_siteurl_notice`) gets a fixed URL under `example.invalid` in the plugin's stored form, so every copy reads as a duplicate site at any host: renewals become manual orders, with no gateway charge and no subscription email | The user's choice (2026-12-14): Subscriptions compares the host and path of this URL with the site's (`includes/core/class-wcs-staging.php:207-232` in 9.5.0), so a copy at the production host would renew automatically | Keep it: a copy at the production host renews and sends subscription emails. Empty it: untested, and a later version may store the copy's URL as live |
| D-06 | The uat import runs on DDEV with WooCommerce 11.3, Subscriptions 9.5.0 (the GPL mirror `pronamic/woocommerce-subscriptions`), Stripe 11.3.0, and PayPal Payments 4.2.3; Memberships and Bookings are proven by golden dumps only | The user's choice (2026-12-14): their only public code is 1.26.11 (2025-06) and 2.2.0 (2024-11), so an import would test a data model that the pack does not target (R-010) | All five with the old mirrors: an import check of every pack, on versions one to two years old. No uat: no import check of any extension |
| D-07 | The pack format gets a rule that writes a given literal text, `{value: "<text>"}`, for a column, key, or field; the Subscriptions pack writes the staging lock of D-05 with it | The user's choice (2026-12-14): a pack stays data, not code (`architecture.md` `## Boundaries`), and a project config can use it too; `format: 1` is not frozen until the first release | A rule name for this lock alone (`staging-url`): no new syntax, but the engine knows one plugin's storage |

## Amendments

- D-10: Memberships profile field user meta keys (`_wc_memberships_profile_field_<slug>`) get no rule: kept and swept with their name hints by default, named in the report as keys without a rule, and removed under `--strict`; it replaces D-04 for the user meta form (the order item meta and session forms stay kept and swept). Why: a `keep` rule turns the name hints off, so a `date_of_birth`, `home_address`, or `full_name` slug kept its value (review F-01, the user's choice, 2026-12-14). AC-03 holds as written: the hint sweep may replace a whole value.
- D-11: The staging lock literal is Subscriptions 9.5.0's own form: the scheme, then the rest of the URL with the marker at `intval(strlen / 2)` of the rest, `https://example_[wc_subscriptions_siteurl]_.invalid` (`class-wcs-staging.php:174-180`); it corrects D-05 and the plan's whole-URL midpoint (review F-04, the user's choice, 2026-12-14).
- D-12: In the Stripe Action Scheduler args, `receipt_url`, the hosted voucher and instructions URLs of `next_action`, Cash App `cashtag`, Boleto `tax_id`, and `iban_last4` are emptied; it narrows Scope's "the rest kept and swept" for Stripe. Why: a receipt or voucher URL opens the live payer document without the shop's account, and a tax ID or account fragment is personal data that the sweep does not find; the PayPal pack empties the same kinds (review F-13 and F-02, the user's choice, 2026-12-14).
- D-13: The AC-07 checklist checks the exact report lines (the packs line and the kept-IDs line) and the WooCommerce log folder `wp-content/uploads/wc-logs/` for a gateway request, and uses no result label (review F-15, F-16, F-27, the user's choice, 2026-12-14).
- D-14: The PayPal payer birth date, which PayPal Payments 4.2.3 stores as a `DateTime` in the private `birthdate` property of the session's `Payer` object, gets a fixed date in the same `DateTime` form, not emptied, so PHP still reads the session back; it replaces "birth date … emptied" of Scope (PayPal Payments) for the birth date. The fixture models the real 4.2.3 shape (review F-53, the user's choice, 2026-12-14).
- D-15: Membership dates, statuses, and links stored under postmeta keys that other plugins also use (`_start_date`, `_end_date`, `_order_id`, `_product_id`, `_subscription_id`, and the like) and commentmeta `notified` get no rule: kept and swept in the default run, named in the report as keys without a rule, and removed under `--strict`; it narrows Scope (Memberships) "membership dates … kept" to the default run. Why: a postmeta key rule cannot see the post type, and a `keep` rule on these names also kept another plugin's rows unreported, past `--strict`, and printed the kept-IDs line on a dump with no extension (review F-05, the user's choice, 2026-12-14).
- D-19: In the Stripe Action Scheduler args, a Boleto's `next_action.boleto_display_details.pdf`, `next_action.verify_with_microdeposits.hosted_verification_url`, and `next_action.redirect_to_url.url` are emptied too; it extends D-12. Why: the voucher PDF holds the payer's name, tax ID, and address, and the verification page and the redirect URL (which carries the intent's client secret) open the payment without the shop's account, as the hosted voucher URL that D-12 empties does (review F-56, the user's choice, 2026-12-15).
- D-20: The AC-07 checklist's step 3 adds `wcs_ignore_duplicate_siteurl_notice` to the original site with the original's own lock value, the form that Subscriptions 9.5.0 stores when an admin dismisses the duplicate-site notice on a copy (`class-wcs-staging.php:118`), so that step 7 reads both options on the copy. Why: no setup step made the option, and the uat run of 2026-12-15 found it missing on a correct output (the user's choice, 2026-12-15).
- D-22: In the Stripe Action Scheduler args, the other `next_action` values that open or pay the pending payment without the shop's account are emptied too: a card's 3-D Secure `use_stripe_sdk.stripe_js`, Alipay's `alipay_handle_redirect.url`, Cash App's `cashapp_handle_redirect_or_display_qr_code.mobile_auth_url` and its `qr_code` image URLs, and WeChat Pay's `wechat_pay_display_qr_code` `data`, `image_url_png`, `image_url_svg`, and `image_data_url`; it extends D-19. Why: each holds a client secret or a payment link as `redirect_to_url.url` does (review F-60, the user's choice, 2026-12-15).
