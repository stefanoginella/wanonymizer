---
id: Q-007
title: WooCommerce pack gaps
type: feature
rigor: strict
status: building
spec_hash: 7f96c783be6b90186965e1cce153b6c371fa8e2a0f802974afbda65514ae8314
ac_test_commits:
  - 2629ec4eb22cebc91acfd90797e18429585e0642 7f96c783be6b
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

- [ ] AC-01: WooCommerce and Subscriptions places get their rules
- [ ] AC-02: Stripe payment values emptied, and the options kept
- [ ] AC-03: PayPal session places and 2.x settings get their rules
- [ ] review
- [ ] verify

## AC tests

- 2629ec4: go test ./cmd/wanonymizer/ -run '^TestQ007' -count=1 → 11 failing: each rule is missing (the reset proof and `_stripe_multibanco` reference only swept, the CC and BCC and the PayPal session places kept, and the keep options removed under `--strict`)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every Subscriptions email gets the CC and BCC rule, not only the two of B-030. | The user's choice: R-013 shows 13 Subscriptions emails inherit the fields, and the WooCommerce pack rules all 22 of its own emails; a rule on an email without them costs nothing. | Only `new_renewal_order` and `new_switch_order`. |
| D-02 | Beyond B-035's list, UPI's QR, WeChat Pay's app values, and the Multibanco, Konbini, and OXXO voucher numbers of a `next_action` are emptied; the bank transfer's receiving account stays. | The user's choice: M-007 D-22 empties the values that pay a payment without the shop's account, and the quick empties the Multibanco reference in order meta too. | Only B-035's list; or also the bank account, which is the shop's, not the payer's. |
| D-03 | Beyond B-032's list, the PayPal session's shipping email, phone, and address, `account_password`, the card name, the nonces, and the payment source's properties get rules. | The user's choice: they are personal data or secrets in the value that the quick already rules (R-013). | Without the payment source; or only `account_password`. |
