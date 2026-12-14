---
id: M-007
changelog:
  - "Added: built-in packs for WooCommerce Subscriptions 9.5.0, Stripe 11.3.0, PayPal Payments 4.2.3 (with the retired PayPal Express Checkout keys), Memberships 1.30.4, and Bookings 3.19.0: their customer data, keys, and caches are replaced, emptied, or removed by rules, not left to the sweep."
  - "Added: a copy's Subscriptions staging lock points at `example.invalid`, so renewals on the copy become manual orders with no gateway charge."
  - "Added: the pack format's literal rule `{value: \"<text>\"}` writes a fixed text, and `empty-all` can stand on a recursive JSON or serialized path."
  - "Changed: the report names every pack with rules, and after an extension row says that gateway IDs and subscription, membership, and booking dates were kept."
---

## Summary

Five built-in extension packs (Subscriptions, Stripe, PayPal Payments, Memberships, Bookings) on top of the WooCommerce pack, the literal rule `{value: "<text>"}` (D-07), an explicit pack load order, two report lines (the packs with rules, D-08; kept gateway IDs and dates after an extension row), and recursive `empty-all` (D-16). AC tests 4386e0a and a33d963 (the amendments).

The review (8 lenses, a second pass on unread files, 33 verifiers, 2 fix rounds, a re-review) gave 56 findings; F-03, F-10, F-47, F-49 rejected. The user decided seven gate-3 questions on 2026-12-14: spec amendments D-10 to D-15 and record D-16. Verify passed at 75de625 (make check, red runs of both AC-test commits).

Open blockers for `/specstral:uat M-007`: F-12 (an event whose own object is a payment method keeps its `id`), F-16 (the AC-07 DDEV run proves the wc-logs check), F-42 (the legacy-card address rules lack their own canary), F-55 (`empty-all` empties a customer ID inside a payment method), F-56 (Boleto PDF, microdeposit, and redirect URLs kept). AC-07 runs in uat.

## Checklist

- [x] T-01: the literal rule of D-07 in `packs/`, `internal/anonymize`, and `internal/rewrite` paths; `architecture.md` and `docs/packs.md` name it
- [x] T-02: load order of the extension packs after `woocommerce.yaml`, and the report lines (packs with rules, kept IDs and dates)
- [x] T-03: the Subscriptions pack
- [x] T-04: the Stripe pack
- [x] T-05: the PayPal Payments pack with the retired Express Checkout keys
- [x] T-06: the Memberships and Bookings packs
- [x] T-07: the README, `docs/packs.md`, and `testing.md`
- [x] review (skipped: UI/a11y: no UI; agent instructions: no prompts, skills, or agent files changed); open findings are blockers F-12, F-16, F-42, F-55, F-56
- [x] verify: checker pass at 75de625: make check (gofmt, vet and golangci-lint on 6 targets and the host, go mod tidy -diff, go test -race ./..., the memory tests, the build, the dependency check); the DoD items; specstral check; 4386e0a and a33d963 red for the right reason; AC-07 skipped: a manual uat check on DDEV (/specstral:uat); visual check skipped: no UI; CI green at 0e247e5 (runs 49382741698, 49382727611) after one fix loop: 8b3cb7b (a faster whole-value helper), e3caa92 (`make test` -timeout 25m), 0e247e5 (the signal test waits for the stream; macOS runner capacity cancelled two jobs, a rerun passed)

## AC tests

- 4386e0a: go test -run 'TestExtensions|TestTheReportsNameEveryPack|TestAnonymizeWritesTheBytesOfTheBaseTree|TestAnonymizeReportsEachCoreTable' ./cmd/wanonymizer/ → 14 failing: no extension packs, no literal rule, no new report lines (canaries stay, caches and secrets kept, the staging lock keeps its URL, the packs line names only core and WooCommerce); AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md`
- a33d963: go test -count=1 -run 'TestExtensions|TestSharedMetaKeys|TestPayPal|TestTheKeptIDsLine|TestTheReportsNameEveryPack|TestStripe|TestSubscriptionsHealth|TestUnknownMemberships' ./cmd/wanonymizer/ → 8 failing (amendments D-10 to D-15): profile field keys still kept by a rule (D-10); the lock in the whole-URL form (D-11); receipt and voucher URLs, cashtag, tax ID, IBAN last 4 kept (D-12); the DateTime birth date emptied, not fixed (D-14); D-13 is the AC-07 checklist; green: D-15, fixed in 54cd28c


## Blockers

- F-12: an event whose own object is a Stripe payment method or source (for example `payment_method.attached`, `notification.data.object.id` = `pm_…`) keeps its `id`; no pack rule tells it from a kept charge or intent `id` at the same path. Options: a value-dependent rule (empty a value that starts with `pm_`, `src_`, or `card_`), a conditional field rule (when the sibling `object` is `payment_method` or `source`), or accept the risk that README.md and docs/packs.md now name.
- F-16: closed in text, not proven: the AC-07 uat run on DDEV did not run (it reads `uploads/wc-logs/` for a gateway request).
- F-42: the legacy-card `address_city` and `address_zip` rules of the Stripe args have no canary that only they empty (their canaries sit under `'**.source': empty-all`).
- F-55: D-16's `empty-all` empties a Stripe customer ID (`cus_`) inside a payment method or source object, against D-01; keep it with `'**.customer': keep`, or amend D-01 and the kept-IDs line.
- F-56: a Boleto voucher PDF link, a microdeposit verification URL, and a redirect URL with the intent's client secret stay in the Stripe args beside the emptied voucher URL; empty them under D-12, or accept.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | security | packs/woocommerce-memberships.yaml:105 | sensitive-data-exposure: a profile-field key ruled `keep` loses its name hints, so a date of birth, address, or full name slug keeps its value, also under `--strict` | fixed in 5daa5d7 (D-10; red: a33d963, the profile field keys kept by a rule) |
| F-02 | High | high | no | security | packs/woocommerce-stripe.yaml:224 | sensitive-data-exposure: Stripe args keep `verified_name`, `payer_name`, `owner.verified_name` (Scope names), and `cashtag`, `tax_id`, `iban_last4` | fixed in 3061c42 (names; red: 4 failing) and 3edc9c8 (`cashtag`, `tax_id`, `iban_last4`, D-12; red: a33d963) |
| F-03 | High | medium | no | spec/intent | packs/woocommerce-subscriptions.yaml:200 | ac-not-met: the deleted recipient's data may sit under `wcsg_recipient` | rejected: 3 refuted; Subscriptions 9.5.0 class-wcsg-recipient-management.php:525 writes the key `wcsg_deleted_recipient_data`; green repro |
| F-04 | High | low | no | correctness | packs/woocommerce-subscriptions.yaml:41 | wrong-result: the marker sits at the midpoint of the whole URL; Subscriptions 9.5.0 stores `https://example_[wc_subscriptions_siteurl]_.invalid` (class-wcs-staging.php:174-180); no runtime effect | fixed in 98ff999 (D-11; red: a33d963, both options in the whole-URL form) |
| F-05 | Medium | high | no | correctness | packs/woocommerce-memberships.yaml:68 | wrong-result: generic postmeta keys (`_order_id`, `_start_date`, …) and commentmeta `notified` ruled keep for every post: another plugin's rows lose the no-rule report, survive `--strict`, and print the kept-IDs line (with README.md:687, was F-06) | fixed in 54cd28c (red: `_order_id`, `_start_date`, `notified` kept by a rule, not removed by `--strict`, kept-IDs line printed); its `--strict` effect: D-15 |
| F-07 | Medium | medium | no | security | packs/woocommerce-memberships.yaml:76 | sensitive-data-exposure: `_wc_memberships_*` and `_wc_booking_*` globs keep a later version's keys unreported and without hints (with README.md:695, :846 and docs, was F-08) | fixed in b448e37 (red: 'Ada Rcnry' and 'Bea Rcnry' kept under the globs, none removed by `--strict`) |
| F-09 | Medium | high | no | spec/intent | packs/woocommerce-bookings.yaml:100 | scope-creep: `_booking_attendance_status: keep` though Out of scope leaves attendance without a rule | fixed in b448e37 (red: `_booking_attendance_status` kept by a rule) |
| F-10 | Medium | low | no | spec/intent | packs/woocommerce-paypal-payments.yaml:252 | ac-not-met: the payer birth date property may be `birthdate` | rejected: refuted, the sweep's `birthdate` hint empties it and `tax_info.tax_id` matches (green repro); lead F-53 |
| F-11 | Medium | high | no | correctness | internal/anonymize/sweep.go:309 | edge-path: a literal text too long for its column inside a serialized or JSON field is emptied with exit 0 (with docs/packs.md:290, was F-50) | fixed in 6c80664 (red: 2 failing, the serialized and JSON field cases exited 0 with the field emptied) |
| F-12 | Medium | high | no | security | packs/woocommerce-stripe.yaml:236 | sensitive-data-exposure: payment method IDs inside objects (`payment_method.id`, `source.id`) and `generated_sepa_debit` kept (D-01) | fixed in 3566917 (`generated_sepa_debit`, `generated_card`) and e2a194a (an object's `id` by D-16; red: `pm_` and `src_` ids kept); an event whose own object is a payment method keeps its `id`: blocker |
| F-13 | Medium | medium | no | security | packs/woocommerce-stripe.yaml:220 | sensitive-data-exposure: Stripe `receipt_url` (and likely hosted voucher URLs) kept; Scope keeps "the rest" | fixed in 3edc9c8 (D-12; red: a33d963, `receipt_url` and the hosted URLs kept) |
| F-14 | Medium | high | no | test quality | cmd/wanonymizer/m007_report_test.go:28 | missing-ac-test: the kept-IDs line's key and `when` triggers are not tested alone | fixed in 3b6bcd9 (the new tests fail with each trigger branch deleted) |
| F-15 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md:208 | doc-wrong: `grep -ci 'gateway'` and `grep -c 'Subscriptions'` (:207) pass without the lines they check | fixed in a33d963 (D-13, the AC-07 checklist greps the exact lines) |
| F-16 | Medium | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md:287 | doc-wrong: the debug.log grep cannot show that no gateway request was tried | blocker: closed in text, not proven: the AC-07 uat run on DDEV |
| F-17 | Low | medium | no | simplicity | packs/woocommerce-memberships.yaml:143 | unneeded-code: `member_profile_fields: keep` changes no output | fixed in cbcb764 |
| F-18 | Low | medium | no | simplicity | packs/woocommerce-memberships.yaml:93 | unneeded-code: a `when` block that repeats the table's `keep` | fixed in cbcb764 |
| F-19 | Low | medium | no | simplicity | packs/woocommerce-bookings.yaml:121 | unneeded-code: a `when` block that repeats the table's `keep` | fixed in cbcb764 |
| F-20 | Low | high | no | simplicity | internal/report/report.go:555 | unneeded-code: the one- and two-pack branches of packsLine are unreachable | fixed in 9af2c8d |
| F-21 | Low | medium | no | simplicity | packs/keys.go:322 | unneeded-code: the literal's UTF-8 check is unreachable after the YAML decoder | fixed in d0ccdba (a probe: the YAML decoder refuses non-UTF-8 bytes and surrogate escapes) |
| F-22 | Low | medium | no | simplicity | internal/report/report.go:67 | naming: `lineOtherTablesConfig` is now a phrase, not a line | fixed in 9af2c8d (`phraseConfig`) |
| F-23 | Low | high | no | test quality | internal/anonymize/anonymize.go:2481 | missing-ac-test: no test of a literal under latin1 | fixed in 4b06573 |
| F-24 | Low | high | no | test quality | internal/anonymize/anonymize.go:2628 | missing-ac-test: no test of a literal too long for its column | fixed in 6c80664 |
| F-25 | Low | high | yes | documentation quality | README.md:1827 | doc-missing: "What it does not cover yet" says no plugin but WooCommerce has JSON rules | fixed in 7f4cd69 |
| F-26 | Low | medium | no | documentation quality | README.md:731 | doc-unclear: the PayPal Standard row reads as if all four keys are emptied in user meta | fixed in 7f4cd69 |
| F-27 | Low | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md:199 | doc-wrong: "The output is anonymized" is a result label | fixed in a33d963 (D-13) |
| F-28 | Low | high | no | data/API contract | internal/anonymize/anonymize.go:2623 | contract-undocumented: a literal takes cp1252 or ASCII forms outside UTF-8; the docs say "the same text" | fixed in 6c80664 (docs/packs.md) and the record commit after it (pack-format.md) |
| F-29 | Low | medium | no | correctness | packs/packs.go:1209 | edge-path: rows that only joined extension fields cover (a PayPal session) never print the kept-IDs line | listed |
| F-30 | Low | high | no | security | cmd/wanonymizer/testdata/gen-woocommerce-extensions.py:402 | secret-in-file: `sk_test_`-shaped canaries a scanner can flag (synthetic, no rotate) | fixed in a33d963 (no scanner-shaped key canary left under `cmd/`) |
| F-31 | Low | high | no | simplicity | cmd/wanonymizer/core_report_test.go:277 | duplicate-logic: the packs-line finder is written three times | listed: AC test file |
| F-32 | Low | high | no | simplicity | cmd/wanonymizer/testdata/gen-woocommerce-extensions.py:772 | duplicate-logic: `section` and `write` copy gen-woocommerce.py | listed: AC test file (+4 more Low: F-33 gen py:233, F-34 gen py:89, F-36 m007_extensions_test.go:787, F-38 to F-40 docstrings, F-51 m007_helpers_test.go:158, F-52 lead gen py:588) |
| F-35 | Low | high | no | simplicity | internal/anonymize/literal_rule_test.go:27 | duplicate-logic: the pack repeats `literalText` four times | fixed in 4b06573 |
| F-37 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/gen-woocommerce-extensions.py:6 | doc-wrong: "a canary in every ruled value" is false; same defect as F-42 and F-44 | fixed in the record commit after 3b6bcd9 (testing.md :41 and :59 point to the new tests); the AC-file docstrings listed |
| F-41 | Medium | high | no | test quality | packs/woocommerce-paypal-payments.yaml:67 | missing-ac-test: the three PayPal token-cache transients have no canary | fixed in 46023aa (fails with the pack and core transient rules deleted; core `_transient_*` also removes these rows) |
| F-42 | Medium | high | no | test quality | packs/woocommerce-stripe.yaml:234 | missing-ac-test: legacy card, source, fingerprint, `charges.data.*`, and else-emptied Stripe address rules have no canary | blocker: open after fix round 2: e2a194a moved the legacy-card canaries under `'**.source': empty-all`, so a mutant deleting `'**.address_city'` and `'**.address_zip'` survives |
| F-43 | Medium | high | no | test quality | packs/woocommerce-stripe.yaml:357 | missing-ac-test: the `args` copies of both Stripe hooks' rules have no canary | fixed in b62f32d |
| F-44 | Medium | high | no | test quality | packs/woocommerce-paypal-payments.yaml:274 | missing-ac-test: session checkout form `shipping_company`, `shipping_address_2`, `shipping_phone` have no canary | fixed in 46023aa |
| F-45 | Low | medium | no | test quality | packs/woocommerce-subscriptions.yaml:243 | missing-ac-test: no `wcs_health_check_runs` row | fixed in b09ed09 |
| F-46 | Low | medium | no | spec/intent | .specstral/testing.md:39 | plan-drift: cites "D-08" of the spec; it is report D-08 | fixed in the record commit after 3b6bcd9 |
| F-47 | Medium | high | no | data/API contract | packs/woocommerce-bookings.yaml:137 | breaking-change: an old config with its own `match` on a new built-in suffix fails to load | rejected: refuted, M-006 spec "A config table with the same suffix and no action still merges rule by rule (D-02)"; no release (D-07) |
| F-48 | Medium | high | no | security | cmd/wanonymizer/m007_extensions_test.go:52 | sensitive-data-exposure: the reports are not scanned for the kept canary | fixed in 3b6bcd9 |
| F-49 | Medium | medium | no | correctness | packs/woocommerce-subscriptions.yaml:42 | wrong-result: equal lock and notice values may hide the duplicate-site notice | rejected: refuted, class-wcs-staging.php:173 builds the key from the copy's current URL; the notice shows on every copy host |
| F-53 | Medium | low | no | verifier | packs/woocommerce-paypal-payments.yaml:252 | lead: PayPal 4.2.3 stores `birthdate` as a DateTime (Payer.php:46); the sweep empties its strings and PHP cannot unserialize the session | fixed in f68f7e0 (D-14; red: a33d963, the DateTime's date and timezone emptied) |
| F-54 | Medium | low | yes | verifier | internal/report/report.go:709 | lead: the key-name filter hides only runs of 6+ digits, so a base62 gateway ID in a key without a rule reaches the report | listed, B-029 |
| F-55 | Medium | medium | no | spec/intent | packs/woocommerce-stripe.yaml:206 | ac-not-met: the recursive `empty-all` of D-16 also empties a gateway customer ID (`cus_`) inside an expanded payment method or source object, against D-01 and the kept-IDs report line | blocker (confirmed, red repro; no fix round left; a fix: `'**.customer': keep` in the four JSON blocks) |
| F-56 | Medium | medium | yes | security | packs/woocommerce-stripe.yaml:261 | sensitive-data-exposure: a Boleto's `next_action.boleto_display_details.pdf` (the voucher as a PDF), `verify_with_microdeposits.hosted_verification_url`, and `redirect_to_url.url` (with the intent's client secret) are kept beside the emptied voucher URL (D-12) | blocker (confirmed, red repro; no fix round left) |


## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-08 | The packs line lists the built-in packs by a display name that `packs/` keeps per embedded file (no new pack YAML key), core first, then the extension packs, WooCommerce last: "core, Subscriptions, Stripe, PayPal Payments, Memberships, Bookings, and WooCommerce packs" | The M-006.AC-01 test, which no supersede covers, reads "WooCommerce packs and of the project config have rules"; this order keeps it true with no AC change | Load order (WooCommerce second): needs a gate-3 change of an M-006 AC test. A `name:` key in the pack YAML: a pack format change the spec did not ask for |
| D-09 | In the Stripe webhook args, city and postcode get the address rules at the fixed paths that hold their country beside them, and `empty` at a fixed path for every other address place of the Stripe object types that R-010 names; no recursive `**.city` or `**.postal_code` rule. The pack docs name the risk that stays: a city or postcode at a place that no fixed path names is kept and swept | The pack format refuses a fixed path that ends at a recursive path's property (M-005 report D-32, `packs/keys.go` `fieldsMeet`); fixed paths meet the spec's "else emptied" for every place R-010 names with no format change | A fixed path beside a recursive one, the fixed path first (the plan's recursive `empty`): a change of the public pack format, which the project config shares |
| D-16 | The pack format lets `empty-all` stand on a recursive JSON or serialized path (`**.<property>: empty-all`): every string of the value at that property, a string or a whole object, is emptied; the Stripe pack uses it for `payment_method` and `source`, so an expanded payment method's or source's `id` is emptied (D-01) | The user's choice (2026-12-14, review F-12): a recursive rule skipped a value that is no string, so these IDs stayed | Record the risk in the README: a `pm_`, `card_`, or `src_` ID stays in a Stripe event |
| D-17 | CI runs on each pull request and on each push to `main` (replaces M-001.D-07, "CI on each push and pull request"): a branch with a pull request is checked once per commit, by its pull_request run | The user's choice (2026-12-14): a push run and a pull_request run of one commit doubled the macOS jobs, and GitHub cancelled 12 of the last 40 runs' macOS jobs (8 to 14 December) because no hosted macOS runner took them | Keep both runs and rerun a cancelled job by hand: no change, but a red check on most pushes |
| D-18 | The macOS CI job runs `go test -short ./...` without `-race`; Linux (`make check`) keeps the race detector and the memory tests, and Windows keeps `-race` (replaces the macOS part of M-001.D-07, "the race-enabled tests and the build on macOS and Windows") | The user's choice (2026-12-14): none of the 3 macOS test failures of the last 40 runs was macOS-specific (two `-race` timeouts, one timing flake), and a job of about 15 minutes holds a scarce hosted macOS runner; the run takes about 24 s on a Mac | macOS only on pushes to `main`: a macOS-only bug shows up after the merge. Keep `-race` on macOS: the timeouts and long holds stay |
