---
id: Q-007
title: WooCommerce pack gaps
type: feature
rigor: strict
status: released
spec_hash: 7f96c783be6b90186965e1cce153b6c371fa8e2a0f802974afbda65514ae8314
ac_test_commits:
  - 2629ec4eb22cebc91acfd90797e18429585e0642 7f96c783be6b
changelog:
  - "Fixed: The WooCommerce, Subscriptions, Stripe, and PayPal Payments packs now rule places that a run only swept: the email-verification reset proof, a disconnected WooCommerce.com account, the CC and BCC of every Subscriptions email, the Stripe values that pay a payment, legacy Stripe cards, and the PayPal session's shipping, checkout form, and card fields; their option rows that hold no person stay with `--strict`."
---

## Spec

The WooCommerce, Subscriptions, Stripe, and PayPal Payments packs leave some places of personal data, secrets, and payment values without a rule. A run keeps and sweeps them, so a name, a password, or a value that pays a payment can reach the output, and with `--strict` the run removes options that hold no person. This quick gives each place a rule. It takes the backlog rows B-022, B-023, B-030, B-031, B-032, B-035, and B-036. The shapes and sources of each place are in [R-013](../research/R-013-woocommerce-pack-gaps.md), which corrects R-010 on `_stripe_multibanco` and adds the reset proof key that R-008 does not name.

### Acceptance criteria

- AC-01: The email-verification reset proof (`_wc_email_verification_reset_proof_<pfx>`) is emptied, the name and email of `last_disconnected_user_data` in `woocommerce_helper_data` get a name and the run's email, each CC and BCC address of the Subscriptions emails gets the run's email, and `woocommerce_subscriptions_failed_scheduled_actions` and `woocommerce_subscriptions_early_renewal_lock_<id>` stay byte for byte with `--strict` and are not listed as keys without a rule, when a run meets them.
- AC-02: The Stripe values that pay or finish a payment without the shop's account are emptied (the `reference` of `_stripe_multibanco`; the `client_secret` of the session's `wc_stripe_checkout_session`; in a stored event, Alipay's `native_url` and `native_data`, the QR data and image URLs of Swish, PayNow, PromptPay, Pix, and UPI, WeChat Pay's app values, and the Multibanco, Konbini, and OXXO voucher numbers), as are a legacy customer's `cards` and `default_card` and a legacy charge's `card` ID, and the options `wc_stripe_wh_*`, `wc_stripe_*oauth_*`, and `woocommerce_stripe_<method>_settings` stay byte for byte with `--strict` and are not listed as keys without a rule, when a run meets them.
- AC-03: In PayPal Payments' session value `ppcp`, each purchase unit's shipping name, email, phone, and address get the rules of the payer's, the checkout form's `account_username` gets that user's new login, its `account_password` and nonces are emptied, its `order_comments` become filler, its card name gets a name, and the payment source's properties are emptied, with PHP still reading the session; and in the 2.x option `woocommerce-ppcp-settings` the `_production` and `_sandbox` client IDs and secrets are emptied and their merchant emails get the run's email, when a run meets them.

## Route

quick

## Checklist

- [x] AC-01: WooCommerce and Subscriptions places get their rules
- [x] AC-02: Stripe payment values emptied, and the options kept
- [x] AC-03: PayPal session places and 2.x settings get their rules
- [x] review (skipped: performance: pack data, no per-item or I/O loop changed; UI/a11y: no UI; data/API contract: no format, schema, or config key changed; agent instructions: no prompt or agent file)
- [x] verify (checker: make check pass; go test -race -count=1 ./... pass; specstral check 0 errors; AC-test commit 2629ec4 red, 11 failing as recorded; DoD: each new rule has a canary test, of the 19 Stripe method keep rules sepa and boleto are tested; docs match the rules)

## AC tests

- 2629ec4: go test ./cmd/wanonymizer/ -run '^TestQ007' -count=1 → 11 failing: each rule is missing (the reset proof and `_stripe_multibanco` reference only swept, the CC and BCC and the PayPal session places kept, and the keep options removed under `--strict`)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | correctness | packs/woocommerce-stripe.yaml:398 | wrong-result: a Konbini store's `payment_code` stays in a stored event; only `confirmation_number` is emptied (R-013 left it out) | fixed in 9564771 (red: 2 failing: each payment_code not emptied, 4 stores in extended_args, 1 in args, and the numeric code) |
| F-02 | Medium | high | yes | security | packs/woocommerce-stripe.yaml:361 | sensitive-data-exposure: a Boleto's `next_action.boleto_display_details.number` stays, while its PDF and voucher URL are emptied | listed, B-071 (M-007's test `m007_stripe_next_action_urls_test.go:33` pins it as kept; outside AC-02's list) |
| F-03 | Medium | high | no | spec/intent | packs/woocommerce-stripe.yaml:290 | ac-not-met: a bank transfer's `next_action.display_bank_transfer_instructions.reference` stays; with the kept account it pays the payment | fixed in 9564771 (red: 1 failing: display_bank_transfer_instructions/reference not emptied in extended_args and args) |
| F-04 | Medium | high | no | correctness | packs/woocommerce-stripe.yaml:78 | wrong-result: `woocommerce_stripe_*_settings: keep` also keeps another Stripe plugin's `woocommerce_stripe_api_settings` (API secrets) under `--strict`, unlisted; `wc_stripe_*oauth_*` is wider than R-013's names too | fixed in 8353fe7 (red: 1 failing: under --strict woocommerce_stripe_api_settings, woocommerce_stripe_cc_settings, and wc_stripe_live_oauth_x kept and not listed) |
| F-05 | Medium | high | no | test quality | cmd/wanonymizer/q007_woocommerce_subscriptions_places_test.go:18 | missing-ac-test: the CC and BCC rule of `woocommerce_WCSG_Email_Customer_New_Account_settings` has no test | fixed in d412c96 (the new test fails with the rule deleted) |
| F-06 | Medium | medium | no | test quality | cmd/wanonymizer/q007_paypal_session_test.go:173 | missing-ac-test: `account_username` tested only with a login that has a users row | rejected: a run without the rule fails the test (canary at :129, login at :174); internal/anonymize/anonymize.go:2844 draws from the string with no users-row check |
| F-07 | Medium | high | yes | security | packs/woocommerce-paypal-payments.yaml:303 | sensitive-data-exposure: another card gateway's `<id>-card-number`, `-card-expiry`, and `-card-cvc` in the PayPal session's checkout form stay byte for byte | fixed in 02c407f (red: 1 failing: the three card values kept byte for byte) |
| F-08 | Medium | high | no | security | packs/woocommerce-stripe.yaml:376 | sensitive-data-exposure: Swish's `next_action` `mobile_auth_url` stays, where Cash App's is emptied | fixed in 9564771 (red: 1 failing: mobile_auth_url not emptied) |
| F-09 | Medium | low | no | security | packs/woocommerce-stripe.yaml:291 | sensitive-data-exposure: a bank transfer's `financial_addresses` can be a per-customer virtual account | rejected: D-02 keeps the receiving account (the user's choice); the code matches it |
| F-10 | Medium | high | no | correctness | README.md:832 | edge-path: the README promises the users table's new login for `account_username`, true only when the typed string equals the stored login (WordPress stores `sanitize_user()` of it) | fixed in 02c407f |
| F-11 | Low | high | no | documentation quality | README.md:688 | doc-wrong: the reset proof hashes the password reset key, not the verification key | fixed in 01b4043 |
| F-12 | Low | medium | no | documentation quality | docs/packs.md:1471 | doc-wrong: names a UPI QR "data" that no rule empties | fixed in 9564771 |
| F-13 | Low | medium | no | documentation quality | docs/packs.md:1495 | doc-unclear: "the new login of that user" names no user | fixed in 02c407f |
| F-14 | Low | medium | no | spec/intent | README.md:812 | constitution-break: the README's OAuth option names do not match the rule's pattern | fixed in 8353fe7 |
| F-15 | Low | medium | yes | security | docs/packs.md:1494 | doc-wrong: says the checkout form's fields are replaced, while fields that no rule names stay | fixed in 02c407f |
| F-16 | Low | low | no | test quality | cmd/wanonymizer/q007_stripe_payment_values_test.go:245 | missing-ac-test: no test of `cards` in `previous_attributes` | fixed in d412c96 (the new test fails with the rule deleted) |
| F-17 | Low | medium | yes | security | packs/woocommerce-stripe.yaml:353 | sensitive-data-exposure: a wallet card's `dynamic_last4` stays beside an emptied `last4` | listed |
| F-18 | Low | medium | no | test quality | cmd/wanonymizer/q007_paypal_session_test.go:217 | missing-ac-test: the payment source's `properties` subtree is left out of the structure compare | listed |
| F-19 | Low | high | no | documentation quality | cmd/wanonymizer/q007_woocommerce_subscriptions_places_test.go:117 | doc-wrong: test comments describe the pre-fix state as "today" | rejected: the fix edits an AC test after the AC-test commit (+9 more Low in the AC test files: names, comments, `join`, a repeated report check, `sqlStrNUL`) |
| F-20 | Medium | high | yes | security | packs/woocommerce-paypal-payments.yaml:315 | sensitive-data-exposure: the F-07 patterns miss a SkyVerge-framework card gateway's `wc-<id>-account-number` and `wc-<id>-csc`, and the eCheck form's `<id>-account-number` and `<id>-routing-number`, in the PayPal checkout form | fixed in ed65a39 (red: 7 failing: each other-form card, expiry, CSC, account, and routing value kept) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every Subscriptions email gets the CC and BCC rule, not only the two of B-030. | The user's choice: R-013 shows 13 Subscriptions emails inherit the fields, and the WooCommerce pack rules all 22 of its own emails; a rule on an email without them costs nothing. | Only `new_renewal_order` and `new_switch_order`. |
| D-02 | Beyond B-035's list, UPI's QR, WeChat Pay's app values, and the Multibanco, Konbini, and OXXO voucher numbers of a `next_action` are emptied; the bank transfer's receiving account stays. | The user's choice: M-007 D-22 empties the values that pay a payment without the shop's account, and the quick empties the Multibanco reference in order meta too. | Only B-035's list; or also the bank account, which is the shop's, not the payer's. |
| D-03 | Beyond B-032's list, the PayPal session's shipping email, phone, and address, `account_password`, the card name, the nonces, and the payment source's properties get rules. | The user's choice: they are personal data or secrets in the value that the quick already rules (R-013). | Without the payment source; or only `account_password`. |

## Learnings

- R-013's lists of Stripe `next_action` fields missed Konbini's `payment_code`, Swish's `mobile_auth_url`, and the bank transfer's `reference` (F-01, F-03, F-08); the Stripe pack and its tests now hold the full lists.
- A pattern on a keep rule took another plugin's secret option (F-04): keep rules for options name each key exactly, as `packs/woocommerce.yaml` already says.
- The checkout form's card and bank patterns cover the field names of WooCommerce core's card and eCheck forms and of the SkyVerge framework only (F-07, F-20); a payment field under another name is only swept.
