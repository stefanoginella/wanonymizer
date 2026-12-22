---
id: Q-011
title: payment pack gaps
type: feature
rigor: strict
status: building
spec_hash: 711672afd365174a490f2488b907f3beee51ee8731bb98ba43fb05262b804462
ac_test_commits:
  - d29531ea99d628a0a0e869d2bdda93d7cb064c32 711672afd365
---

## Spec

The Stripe, Subscriptions, and PayPal Payments packs still leave some payment and personal data that a run only sweeps, so it can stay readable in the output. A stored Stripe event keeps the number that pays a Boleto, while the voucher's PDF and page are already emptied (B-071), and the bank account that a customer sends a bank transfer to: Stripe gives each customer an account number of their own, so it identifies the payer (B-075). The recipients of the Subscriptions email "Payment Retry" have no rule, while its CC and BCC have one (B-072). The PayPal checkout form can hold the driver's license number, its state, and the check number of another plugin's eCheck form (B-074). This quick gives each place a rule.

### Acceptance criteria

- AC-01: In a stored Stripe event, the Boleto number of `next_action.boleto_display_details` is empty, and so is every text value of `financial_addresses` in `next_action.display_bank_transfer_instructions`, but a street line, which gets the fixed street, with every key and every other value as before, when a run meets them.
- AC-02: Each address of `recipient` in `woocommerce_payment_retry_settings` gets the run's email, as its CC and BCC do, with the commas and spaces kept, when a run meets the option.
- AC-03: In the checkout form of PayPal Payments' session value `ppcp`, `wc-<gateway ID>-drivers-license-number`, `wc-<gateway ID>-drivers-license-state`, and `wc-<gateway ID>-check-number` are empty, with PHP still reading the session, when a run meets them.

## Route

quick

## Checklist

- [x] AC-01: a stored Stripe event's Boleto number and bank transfer account are empty
- [x] AC-02: each recipient of the "Payment Retry" email gets the run's email
- [x] AC-03: the PayPal checkout form's driver's license and check number are empty
- [ ] review
- [ ] verify

## AC tests

- d29531e: `go test -count=1 -run '^(TestStripeBoletoNumberAndBankTransferAccountAreEmptied|TestPaymentRetryEmailRecipientsGetTheRunsEmail|TestPayPalCheckoutFormLicenseAndCheckNumberAreEmptied|TestStripeWebhookArgsEmptyTheNextActionURLs|TestQ007StripeNextActionPaymentValuesAreEmptied|TestQ007BankTransferReferenceIsEmptied)$' ./cmd/wanonymizer/` → 6 failing: the packs have no rule for the Boleto number, `financial_addresses`, the recipient of "Payment Retry", and the three eCheck fields, so each value stays or only the sweep changes it

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | B-073 is dropped: the PayPal session's `account_username` keeps the `login` rule on the typed string, as the README says. | The user's choice (2026-12-22): it is rare (the shop turned off "Generate account login", the typed login is one that `sanitize_user()` changes, and the payment neither finished nor failed, as PayPal Payments 4.2.3 clears the form in both cases, `ProcessPaymentTrait.php`), and no original name stays. | Match the login as WordPress stores it (new code in the `login` rule of several packs, and a list of accents to maintain); leave the row for later. |
| D-02 | A bank transfer's `financial_addresses` are emptied whole; it replaces the bank-transfer part of Q-007 D-02. | The user's choice (2026-12-22): Stripe "supplies each customer with a unique set of bank transfer details" (https://docs.stripe.com/payments/customer-balance/funding-instructions, read 2026-12-22), so the account is not the shop's. For debugging, the event type, the IDs, the amount, the currency, and the kind of transfer stay, and Stripe Gateway 11.3.0 works from these (`class-wc-stripe-webhook-handler.php`, `process_deferred_webhook`). | Empty only the account numbers and the holder, and keep the bank and country (a field that Stripe adds later stays readable); fixed made-up values (the same, and a reader can take them for a real account); keep it. |
| D-03 | The AC-test commit changes three older tests that pin the old result: `m007_stripe_next_action_urls_test.go` (the Boleto number kept), `q007_stripe_payment_values_test.go`, and `q007_bank_transfer_reference_repro_test.go` (the bank account kept). M-007.AC-02 and Q-007.AC-02 stay in force. | The words of both ACs name neither value, so AC-01 changes the result of no old AC; Q-010 D-03 did the same for M-004.AC-01. | Mark both ACs as superseded (their other tests would lose their AC). |

## Learnings

- A fixed path ruled `empty-all` fails the load beside a recursive path (`docs/packs.md`, "Values inside serialized and JSON data"), and the Stripe event has many (`**.line1`). So `financial_addresses` needs the recursive path `'**.financial_addresses': empty-all`, and a `line1` or `line2` inside it then gets the fixed street, as AC-01 says.
- Q-009 (done, not released) takes the IDs out of the Go test names: a new test file and function gets a name without an ID, with the full AC ID in a comment. If Q-009 is merged first, the three test files of D-03 have other names.
