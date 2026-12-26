---
id: Q-022
title: gravity forms values that stay
type: feature
rigor: strict
status: done
spec_hash: 7ef3bb0b9652de09fa3abc5b5399eacf1d5b16a98085150ed38a99641d866be3
ac_test_commits:
  - a0b5cb94610b29396224ba95f2591649e4b86984 43ac111773cb
  - aae0c827b049f3442790f842523555eafe5e1185 e74b267c356e
  - 6a1f4c2d1758d2baf75de04ae430bb5282f25ee0 7ef3bb0b9652
changelog:
  - "Security: Four kinds of Gravity Forms data no longer stay in the output: the email addresses and sender names in a form's own copy of its notifications, the rows that copy the values of an entry (the report names them), a typed price that is no plain amount, and the typed prefix and suffix of a name. In a project config, add `other` to `name` in a `types` map copied from an older pack, and use the new rule `filler-or-id` for a value that is an ID or a text."
  - "Fixed: The names and options of the items in a PayPal Checkout order of Gravity Forms become filler."
---

## Spec

Four kinds of Gravity Forms data still leave the run as they are, in a default and in a `--strict` run. The `display_meta` of a form can hold copies of its notifications and confirmations, whose addresses and sender names stay, while the `notifications` column gets new ones (B-119). Gravity Forms and its Stripe add-on copy entry values into other rows of the same entry (`gform_product_info_*`, `payment_element_order`, and `submission_data`): the pack keeps these copies, and `payment_element_order` even holds the whole entry, with its names, messages, and streets (B-085). A product field with a price that the visitor enters stores the typed text, such as `Smith 5`, and the pack keeps it (B-086). The suffix of a name field, and its prefix when the form has no list of prefixes, are typed text, and the pack keeps both (B-088). The fix replaces or removes each of them; real choices and plain amounts stay. The storage of each is in [R-021](../research/R-021-gravity-forms-copies-and-typed-values.md). Takes B-119, B-085, B-086, and B-088.

### Acceptance criteria

- AC-01: Each email address and sender name in the copies of the notifications and confirmations inside `display_meta` (`notifications`, `confirmations`, and the older `notification`, `autoResponder`, and `confirmation`) gets the replacement that the same value gets in the `notifications` column, and in `gf_form_meta` every other byte of `display_meta` stays, when a default or `--strict` run reads a JSON or an old PHP-serialized definition in `gf_form_meta` or `gf_form_revisions`.
- AC-02: The rows `gform_product_info_*` and `payment_element_order` of an entry are not in the output, and the report names their keys as removed, when a default or `--strict` run reads an entry that has them.
- AC-03: The names, descriptions, options, and coupon codes in the `line_items` and `discounts` of a `submission_data` row become filler of their byte length, and its amounts and quantities stay, when a default or `--strict` run reads an entry that has the row.
- AC-04: The value of a product field with a price that the visitor enters becomes filler of its byte length, unless it is a plain amount (D-03), which stays, when a default or `--strict` run reads the entries and drafts of a form.
- AC-05: The suffix of a name field, and a prefix that is no choice of the field's own prefix list, become filler of their byte length, and a prefix that is a choice stays, when a default or `--strict` run reads the entries and drafts of a form.

### Amendments

- D-09: Both reports list `display_meta` of `gf_form_meta` and `gf_form_revisions` as replaced, no longer as kept (AC-01). The two tests of M-011.AC-03, which compare whole reports with a recorded base, make this one move in the recorded copy and compare every other byte as before; the user's answer 2A at gate 3.
- D-14: A plain amount (AC-04) has at most 8 digits before the decimal mark, not 9, so a national phone number of 9 digits, as in Spain, Portugal, and Poland, becomes filler in each way of writing it. It replaces this limit of D-03; the limit of 2 decimals (D-12) and the rest of D-03 stay. The amounts of 9 digits in the AC test become filler; the user's answer A at gate 3 (F-09).

## Route

quick

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The run removes the rows `gform_product_info_*` | The user's choice: no copied text can stay, and Gravity Forms builds the row again from the entry and the current form (R-021) | Fill the names in the row: real product names become filler too |
| D-02 | The run removes the row `payment_element_order`, and fills the item, option, and coupon texts of `submission_data`, whose amounts stay | The user's choice: the first row is a second copy of the whole entry, and the second has working rules for its address and card | Remove both rows: the amounts and the address of an unfinished payment are gone. Fill inside both: a text that a later version of the add-on adds could stay |
| D-03 | A plain amount is one number of at most 9 digits before the decimal mark, with or without thousands marks and decimals, alone or with one currency symbol or code of Gravity Forms' own list or one Unicode currency sign (such as ₹); a minus sign or any other text makes it no plain amount | The user's choice: it covers each format that Gravity Forms writes (R-021), and a phone or card number does not fit | A number only: `$25.00`, the normal form of a visitor's price, becomes filler. A number and any 3 letters: `Ann 5` stays |
| D-04 | Each typed prefix and suffix becomes filler, also a common one such as `Jr.` | The user's choice: the same rule as for every other typed text | Keep a fixed list of common titles: a list in the code, in English only. Empty them: a required suffix shows as missing |
| D-05 | The rules for the copies in `display_meta` are in the pack: the value column of a definitions block may now have the rules of its fields (`json:`), which the loader refused before | A pack is data, not code (`architecture.md`). The format gets no new key, and each config that loads today still loads | Fixed paths in the Go code: a project config could not change them |
| D-06 | A `display_meta` that the run cannot read is emptied, and the report counts it | The general rule of `docs/packs.md` for each value that the run cannot read, and the constitution's "never silent": the addresses in it would stay unseen. Before, the run kept it | Keep it as it is: an address could stay with no line in the report |
| D-07 | The loader has a short list of the two columns whose `json:` rules also read PHP-serialized data: `display_meta` of `gf_form_meta` and of `gf_form_revisions` | Both can hold the form that a Gravity Forms version before 1.8 wrote, and D-05 allows no new key | Every `json:` rule reads both forms: the format would mean something else in each pack and config, and a value that is emptied today could stay |
| D-08 | An amount of `submission_data` that is stored as a text is still swept, as every kept field is | Gravity Forms writes the prices and quantities of the items as numbers, which the sweep never reads; only an option's price can be a text, and Q-018 keeps plain decimals in the sweep | A new rule that keeps an amount without the sweep: a change of the pack format for amounts of 9 digits with thousands marks. `sweep: false` on the row: it also turns the sweep off for the address keys of the Stripe add-on, which only the sweep empties |
| D-10 | The report names the keys whose rows a rule removes only for the entry tables of a form pack, today `gf_entry_meta`: by the name of the rule (`gform_product_info_*`) and with its rows, in the text report and in a new list of the `--report` JSON | The user's answer 1A at gate 3: it does what AC-02 asks, and the reports of every other table keep their bytes | Name them in every table: most reports change, and older approved tests with them. The count only: AC-02 is not met |
| D-11 | The pack format gets the rule `filler-or-id`: a value of digits only, stored as a whole number or as a text, stays, and any other text becomes filler of its byte length; the `id` of each item in `line_items` and `discounts` takes it | The user's answer 3A at gate 3: a field ID stays, so a row with a negative price keeps its amounts, and each coupon code becomes filler | Accept both limits: the amounts of such a row are lost, and the code of a coupon that takes nothing off stays |
| D-12 | A plain amount has at most 2 decimals (replaces Q-022.D-03, whose other limits stay) | The user's answer 4A at gate 3: it covers each currency of Gravity Forms' own list, and a phone or card number typed with one decimal mark (`201.5550142`, `4111.1111111111111`) does not fit | At most 3: also covers currencies that a site adds. No limit: such numbers stay |
| D-13 | In the value column of a definitions block, the email addresses in the rest of each top-level property that a `json:` rule of the column names also get the sweep's replacement, and nothing else there is swept; every other property stays byte for byte | F-01, F-05: a closed list of paths misses each key that Gravity Forms or an add-on adds, and the copy then keeps and replaces the same addresses as the column, whose rest is swept too. No new key, and no released config changes, as D-05 is not released yet | Name the two missing keys: the next unknown key stays unseen. Sweep the copies in full: phone numbers in them change, against AC-01. A new path form such as `notifications.**`: a change of the pack format |

## Checklist

- [x] AC-01: the copies of the notifications and confirmations in display_meta get the replacements of the notifications column
- [x] AC-02: the rows gform_product_info_* and payment_element_order are removed and reported
- [x] AC-03: the item, option, and coupon texts of submission_data become filler, its amounts stay
- [x] AC-04: a typed price that is no plain amount becomes filler
- [x] AC-05: the suffix and a prefix outside the field's own list become filler
- [x] review (skipped: UI/a11y: no UI; agent instructions: none changed; test quality did not read the docs, which hold no tests; 2 fix rounds, no finding open; make check in full: exit 0 at 559f5ca and at a71edcc)
- [x] verify (checker at a71edcc: each part of make check pass; specstral check 0 errors; DoD: canary tests for each rule, docs match; AC-test commits a0b5cb9, aae0c82, and 6a1f4c2 red, 7, 6, and 1 failing as recorded; no session check, as no AC names a running environment. CI on PR #36, run 51923913619: every job green, `check-import` and `test (macos-latest)` included)

## AC tests

- a0b5cb9: go test -short -count=1 ./cmd/wanonymizer/ ./internal/forms/ ./packs/ → 7 failing in cmd/wanonymizer: the display_meta copies keep their addresses and names, an unreadable display_meta is not emptied, the copied rows stay and no report names them, and the submission_data texts, typed prices, prefixes, and suffixes stay
- aae0c82: go test -short -count=1 ./... → 6 failing in cmd/wanonymizer: a number in a display_meta copy empties the form (AC-01), no report names a removed key with its rows (AC-02, two tests), a discount with an integer id empties its row and a coupon code stays in a line item's id, and the loader does not know `filler-or-id` (AC-03, two tests), and typed prices with more than 2 decimals stay (AC-04). The two tests of M-011.AC-03 with the move of D-09 are green: the code of AC-01 is already there
- 6a1f4c2: go test -short -count=1 ./... → 1 failing in cmd/wanonymizer (default and strict): each of the 11 prices with 9 digits before the decimal mark stays (AC-04, D-14)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | security, spec/intent | packs/gravity-forms.yaml:98 | sensitive-data-exposure: the copies in `display_meta` are ruled by a closed list of paths, so an address under another key stays, such as the second store of a notification's or confirmation's condition (`notification_conditional_logic_object`, `confirmation_conditional_logic_object`) | fixed in 559f5ca (red: 2 failing: both second conditions keep the address in gf_form_meta) |
| F-02 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:2919 | breaking-change: in the two `display_meta` columns, a number stays under every rule of a project config, also `phone`, with no line in the report | fixed in 559f5ca (red: 12 failing: the number stays under phone, empty, and filler, and no report counts it) |
| F-03 | Medium | high | no | data/API contract | packs/forms.go:188 | contract-undocumented: a config table with a longer suffix (`wp_gf_form_meta`) loses the PHP reading and the kept numbers, so its `display_meta` is emptied | fixed in 559f5ca (red: 2 failing: display_meta is emptied under both longer suffixes) |
| F-04 | Medium | high | no | spec/intent, correctness | internal/anonymize/anonymize.go:2765 | regression: under `SET NAMES latin1`, a serialized `display_meta` with an accented letter, whose `s:` counts UTF-8 bytes, is emptied | fixed in 559f5ca (red: 2 failing: a definition with UTF-8 lengths is emptied) |
| F-05 | Medium | high | no | spec/intent, correctness, documentation quality | packs/gravity-forms.yaml:95 | ac-not-met: in a subject, message, name, or rule value, an address at a reserved domain or on the never list stays in the `notifications` column and is replaced in the copy; docs/forms.md says that both are equal | fixed in 559f5ca (red: 2 failing: the copy replaces addresses that the column keeps) |
| F-06 | Medium | high | yes | spec/intent, correctness, data/API contract | internal/forms/gravity.go:93 | edge-path: the entries of a form with a PHP-serialized definition get no field types, so a plain amount and a listed prefix become filler too; the docs and the report's reasons do not say so | fixed in 559f5ca (red: 2 failing: the amount, the prefix, and the choice become filler) |
| F-07 | Medium | medium | no | correctness | packs/gravity-forms.yaml:295 | edge-path: an item name or option text that is stored as an integer empties the whole `submission_data` row | rejected: Gravity Forms and its Stripe and Coupons add-ons store these fields as texts, only site code gives an integer (read in the sources of R-021); the general rule of docs/packs.md empties and counts the row |
| F-08 | Low | high | yes | correctness, spec/intent | internal/rewrite/json.go:369 | wrong-result: a JSON string with mixed escapes is written again in one style when an address in it changes, so other bytes of `display_meta` change | listed: the decoded value is the same; the encoder is that of B-016 |
| F-09 | Medium | high | no | security | internal/forms/gravity.go:70 | sensitive-data-exposure: a phone number of 9 digits (`612 345 678`) is a plain amount and stays unswept; the reason of D-03 does not hold for it | fixed in a71edcc by D-14 (red: 1 failing: the 11 prices with 9 digits stay) |
| F-10 | Medium | medium | yes | security | packs/gravity-forms.yaml:339 | sensitive-data-exposure: the PayPal Checkout row `order_data` copies the item names and option texts (`purchase_units.*.items.*`), and no rule names them | fixed in 559f5ca (red: 2 failing: the item names and the description stay) |
| F-11 | Medium | high | no | documentation quality | docs/packs.md:737 | doc-wrong: a plain amount under `keep` is not swept only where the type's map names `other` | fixed in 559f5ca |
| F-12 | Medium | medium | no | documentation quality | docs/packs.md:775 | doc-unclear: the upgrade advice misses a `types` map copied from v0.7.0, which keeps each typed prefix and suffix | fixed in 559f5ca |
| F-13 | Medium | high | no | documentation quality | docs/sweep.md:12 | doc-missing: the kept values that are not swept, a plain amount and the digits of `filler-or-id`, are not in the list; docs/forms.md:17 and docs/packs.md:305 name no exception | fixed in 559f5ca |
| F-14 | Medium | high | no | test quality | cmd/wanonymizer/gf_display_meta_rules_test.go:57 | shape-only-assertion: the test checks that the old address is gone, not what replaced it, so five paths ruled `empty` pass | fixed in 559f5ca (the new test fails for each of the 11 texts ruled `empty`) |
| F-15 | Medium | high | no | test quality | cmd/wanonymizer/gf_visitor_price_test.go:49 | missing-ac-test: the limits of 9 digits and 2 decimals have no test for some thousands marks | fixed in 559f5ca (green on the right code; red on the verifier's mutant) |
| F-16 | Medium | high | no | test quality | cmd/wanonymizer/gf_visitor_price_test.go:36 | missing-ac-test: 21 of the 25 currency codes have no test | fixed in 559f5ca |
| F-17 | Low | high | no | documentation quality, performance | docs/forms.md:125 | doc-wrong: 9 more places in the docs were wrong or incomplete (docs/sweep.md, docs/forms.md, docs/packs.md, docs/report.md, docs/usage.md) | fixed in 559f5ca |
| F-18 | Low | high | no | simplicity | packs/gravity-forms.yaml:153 | duplicate-logic: the rules of `display_meta` were written twice, and two pieces of `internal/anonymize` did more than needed | fixed in 559f5ca |
| F-19 | Low | high | no | documentation quality | .specstral/architecture/structure.md:6 | doc-wrong: three stale sentences in structure.md and pack-format.md | fixed in ebf6e1e |
| F-20 | Low | medium | no | correctness, spec/intent | internal/forms/gravity.go:67 | edge-path: an amount with no digit before the decimal mark (`.50`) becomes filler | listed |
| F-21 | Low | high | no | performance | internal/anonymize/anonymize.go:2766 | unbounded-read: a PHP-serialized `display_meta` of about 15 MB or more takes the heap over the 256 MiB of docs/usage.md | listed |
| F-22 | Low | medium | no | security | internal/anonymize/forms.go:477 | sensitive-data-exposure: no report line says that the rest of a definition stays unswept | listed |
| F-23 | Low | medium | yes | security | packs/gravity-forms.yaml:553 | sensitive-data-exposure: in a draft, a text typed into a quantity or number field stays | listed (+13 more Low, four of them from the re-reviews: a copy that is a PHP reference, a `\u0040` in a JSON text inside a message, a `fromName` one level deeper, and a price that a draft's JSON holds as a bare number) |
| F-24 | Medium | high | no | correctness | docs/packs.md:784 | doc-wrong: the upgrade advice names version 0.3.1 as the last one with plain `keep` choice types, but it is 0.3.2 (only `radio` of Gravity Forms has `other` there) | fixed in a71edcc |

## Not added

- A literal text of a config with a character that cp1252 lacks empties a latin1 `display_meta` whose lengths count UTF-8 bytes: the report counts it, and only a config with such a text meets it.

## Learnings

- A closed list of paths misses what a plugin or an add-on stores beside them. The save code of the plugin shows which keys it writes; the code that reads them does not.
- The reason of a limit needs a check against real data: "a phone number does not fit" was false for 9 digits.
- An AC that asks the report for something new needs the form of the report at gate 1, as the recorded reports pin every byte.
