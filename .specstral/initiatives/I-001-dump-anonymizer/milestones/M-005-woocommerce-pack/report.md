---
id: M-005
---

## Checklist

- [x] T-01: pack format additions in `packs/` (`json:` field rules, the order link, the rules `phone`, `street`, `company`, `city`, `postcode`, the merge of a second pack with the conflict error), format tests, `architecture.md`
- [x] T-02: `scripts/gen-postcodes.*`, the generated `internal/wcloc/patterns.go` with its notice, and `internal/wcloc` matching of an address to its rule set
- [x] T-03: `internal/pseudo`: the postcode redraw, the fixed street, company, and city values, and the `phone` rule's replacement
- [x] T-04: `internal/rewrite` and `internal/anonymize`: JSON field rules by path before the sweep of the rest
- [x] T-05: `internal/anonymize`: first-pass reads, the order link (D-05), postcode and city rules with the stdin fallback, the two report counters
- [ ] T-06: `packs/woocommerce.yaml` with every table, column, key, option, and field of `## Scope`
- [ ] T-07: README and pack docs, `testing.md`, and the `uat` import check of AC-08
- [x] T-08: pack format keys `address:` and `customer:` (D-20, D-22), before T-05
- [ ] review
- [ ] verify

## AC tests

- 8e4616b: go test ./cmd/wanonymizer -run TestWooCommerce -count=1 → 15 failing: no WooCommerce pack; the sweep empties postcodes and cities, names, emails, and phones are not linked, secrets, notes, and ruled IPs stay, no address counters in the report
- 1e210d2: none (manual check) → AC-08 is the uat checklist `cmd/wanonymizer/testdata/uat/M-005.AC-08-import-check.md`, run on DDEV in `uat` (D-04, D-18)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-17 | The fixed values are `1 Example Street`, `Example Company`, and `Example City`, with `Sample City` when a tax rate names `Example City`; the same in every `--locale` | Plain English placeholders that read as fake in any admin, and one value per field keeps the README and the tests simple | A value per locale: three sets to keep and test for no gain in debugging |
| D-19 | Readings the AC tests fix: `woocommerce_bacs_accounts` empties `account_name`, `account_number`, `sort_code`, `iban`, and `bic` and keeps `bank_name`; the PayPal `email` and `receiver_email` get the email replacement, its token and API fields are emptied; a refund's `post_password` is kept like an order key; a hashed rate-limit key gets a unique value with no part of the hash, and a key that holds a user ID stays; the report keys are `addresses_kept_by_rule` and `addresses_replaced_before_rules`, absent from a run with no WooCommerce rows | R-008 names these fields; a bank name or a user ID points to no person, and the M-009 and M-010 base compares need core reports byte for byte | Empty `bank_name` too: B2B debugging loses which bank pays out. Always print the counters: every core-only report changes |
| D-20 | An order's customer comes from pack keys, beside `order:`: a table-level `customer: <column>` (`wc_orders.customer_id`) and a keys-block `customer: <key>` (postmeta `_customer_user`), each needing `order:`; built in T-05 | Spec `## Scope` allows the keys that link an address row to its order's customer (D-05), and a pack stays data | Both sources hard-coded in `internal/anonymize`: WooCommerce code in the engine, and M-007 could not reuse it |
| D-21 | `first-name` and `last-name` in a table with neither `user` nor `order` load, and give a name of its own (D-05), for the Action Scheduler args; `nickname` still needs a user column | D-05: a name that matches no customer gets a name of its own, the same for the same original | A new rule kind for unlinked names: a second name rule with the same output |
| D-22 | An `address:` pack key ties the fields of one address: per table, keys block, or serialized or JSON field set, it names the country, state, city, and postcode fields (a `{prefix}` such as `_billing_` for keys); the `postcode` and `city` rules read their address through it; `architecture.md` lists it under `format: 1` | The user's choice (2026-12-10, gate 3): a pack stays data, and project configs (M-006) and Subscriptions (M-007) tie their addresses the same way | A naming convention in the engine (`<prefix>postcode` with `<prefix>country`): a hidden WooCommerce rule in `internal/anonymize`, unusable for other field names |
| D-23 | The postcode generator is a Go command, `go run ./scripts/gen-postcodes TARBALL`, and the pinned `postcode-validator` 3.13.3 tarball (MIT, 7.6 KB) is committed as its test input; AT's lookahead `^(?!0)\d{4}$` is written as `^[1-9]\d{3}$` only while the source is exactly that text, and `UK` and `INTL` are left out | The rerun and RE2 tests run under `go test` on every CI OS, offline; any other pattern RE2 refuses still fails the run | A Python script as `gen-names.py`: a Python on the PATH of every CI runner, and a network fetch to rerun |
| D-24 | `internal/wcloc` reads R-009's open points toward a match: a location row of an unknown rate fits, stored values compare without case, LV, DK, CZ, and SK postcodes match with and without the country prefix, the continent table comes from common geography (a country on two continents is in both) | A rule set never smaller than WooCommerce's keeps every match on the copy (AC-04); the cost is a few more postcodes kept (D-12) | WooCommerce's continent list: GPL, not copied |
| D-25 | `address:` names each field exactly (`country` or `country-state` for a `CC:STATE` value, `state`, `city`, `postcode`), in a table, a keys block, or beside `serialized:` or `json:`; a keys block reads one address per order, else per user, else per table (options); the country and state of an address must be ruled `keep`, and a `postcode` or `city` rule outside an address is a load error | Refines D-22's example of a `{prefix}`: the store options share no prefix, and one form covers all four carriers; no field is drawn without its country | A `{prefix}` form: cannot describe the store options, so a second form would be needed |
| D-26 | A `locations:` table key names a table's role (tax rate, tax rate location, shipping zone location) and its columns; the first pass reads those rows as the shop's rules for `internal/wcloc`, and they are kept byte for byte, not swept; `architecture.md` lists it under `format: 1`; built in T-05 | The user's choice (2026-12-10, gate 3): the rows hold the shop's rules, not people, AC-03 keeps them byte for byte, and a pack stays data | The three WooCommerce tables hard-coded in the engine: WooCommerce code in `internal/anonymize` |
| D-27 | Engine readings of T-05: a user's original account name comes from the keys `first_name` and `last_name` of a keys table with a user column, when the pack rules them `first-name` and `last-name`; a key set's output waits until its country and state are read (the set ends at another order or user, or the INSERT's end; at most 64 MiB held, then drawn with what was read); rate and zone IDs carry their database and table prefix, so two sites never mix rules | Keys come in any order in a dump; two sites in one dump must keep their own rules | A pack key that marks the account-name keys: a format key for the two names WordPress core fixes |

## Blockers

- Gate 3: the WooCommerce pack changes the output that M-010.AC-06's base compares and M-003's core report test pin (usermeta `billing_*` ruled, `post_excerpt` replaced for `shop_order`, the address report lines). A new M-005 AC that supersedes them for these differences, or an engine change?
- Gate 3: `_used_by`, `_used_by_email`, and the hashed `rate_limit_key` need value-dependent rules (a user ID stays, an `<id>:` prefix stays, a trailing hash is replaced): new rules in the fixed list, or a wider `email` rule?
- Gate 3: Action Scheduler JSON rules apply to every hook, so the args of other hooks (a queued order email, download tracking) are emptied as unreadable: `when` blocks with `json:` rules by hook, a lenient JSON path, or accept?
