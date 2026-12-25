---
id: Q-022
title: gravity forms values that stay
type: feature
rigor: strict
status: building
spec_hash: 43ac111773cb81e9b48bb3309aef3e1d8d83a6117e87e987afeabfa06f5c25a2
ac_test_commits:
  - a0b5cb94610b29396224ba95f2591649e4b86984 43ac111773cb
---

## Spec

Four kinds of Gravity Forms data still leave the run as they are, in a default and in a `--strict` run. The `display_meta` of a form can hold copies of its notifications and confirmations, whose addresses and sender names stay, while the `notifications` column gets new ones (B-119). Gravity Forms and its Stripe add-on copy entry values into other rows of the same entry (`gform_product_info_*`, `payment_element_order`, and `submission_data`): the pack keeps these copies, and `payment_element_order` even holds the whole entry, with its names, messages, and streets (B-085). A product field with a price that the visitor enters stores the typed text, such as `Smith 5`, and the pack keeps it (B-086). The suffix of a name field, and its prefix when the form has no list of prefixes, are typed text, and the pack keeps both (B-088). The fix replaces or removes each of them; real choices and plain amounts stay. The storage of each is in [R-021](../research/R-021-gravity-forms-copies-and-typed-values.md). Takes B-119, B-085, B-086, and B-088.

### Acceptance criteria

- AC-01: Each email address and sender name in the copies of the notifications and confirmations inside `display_meta` (`notifications`, `confirmations`, and the older `notification`, `autoResponder`, and `confirmation`) gets the replacement that the same value gets in the `notifications` column, and in `gf_form_meta` every other byte of `display_meta` stays, when a default or `--strict` run reads a JSON or an old PHP-serialized definition in `gf_form_meta` or `gf_form_revisions`.
- AC-02: The rows `gform_product_info_*` and `payment_element_order` of an entry are not in the output, and the report names their keys as removed, when a default or `--strict` run reads an entry that has them.
- AC-03: The names, descriptions, options, and coupon codes in the `line_items` and `discounts` of a `submission_data` row become filler of their byte length, and its amounts and quantities stay, when a default or `--strict` run reads an entry that has the row.
- AC-04: The value of a product field with a price that the visitor enters becomes filler of its byte length, unless it is a plain amount (D-03), which stays, when a default or `--strict` run reads the entries and drafts of a form.
- AC-05: The suffix of a name field, and a prefix that is no choice of the field's own prefix list, become filler of their byte length, and a prefix that is a choice stays, when a default or `--strict` run reads the entries and drafts of a form.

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

## Checklist

- [x] AC-01: the copies of the notifications and confirmations in display_meta get the replacements of the notifications column
- [ ] AC-02: the rows gform_product_info_* and payment_element_order are removed and reported
- [ ] AC-03: the item, option, and coupon texts of submission_data become filler, its amounts stay
- [ ] AC-04: a typed price that is no plain amount becomes filler
- [x] AC-05: the suffix and a prefix outside the field's own list become filler
- [ ] review
- [ ] verify

## AC tests

- a0b5cb9: go test -short -count=1 ./cmd/wanonymizer/ ./internal/forms/ ./packs/ → 7 failing in cmd/wanonymizer: the display_meta copies keep their addresses and names, an unreadable display_meta is not emptied, the copied rows stay and no report names them, and the submission_data texts, typed prices, prefixes, and suffixes stay

## Blockers

- Gate 3: AC-02 asks that the report names the removed keys, but the text report and the `--report` JSON only count the rows that a rule removes. Which keys does the new part of the report name: only those of the entry tables of a form pack, those of every table of keys, or none (AC-02 then asks for the count only)?
- Gate 3: AC-01 moves `display_meta` from `kept` to `replaced` in both reports, so the two tests of M-011.AC-03 in `cmd/wanonymizer/base_file_runs_test.go`, which compare whole reports with a recorded base, fail for the fixture `forms`. May the comparison make this one move in the recorded copy before it compares?
- Gate 3: AC-03 is not met in two cases, as no rule keeps a field ID and fills a text: a product with a negative price is a discount whose `id` is an integer, which makes the row unreadable, so its amounts are lost; and a coupon that takes nothing off is a line item, so its code stays in that `id`. Does the pack format get a new rule that keeps an ID of digits only, stored as a number or as a text, and makes every other text filler?
- Gate 3: D-03 limits the digits of a plain amount before the decimal mark, but not after it, so a phone or card number typed with one decimal mark (`201.5550142`, `4111.1111111111111`) is a plain amount and stays unswept, against the reason of D-03 ("a phone or card number does not fit"). How many decimals may a plain amount have: at most 2, at most 3, or any number?
