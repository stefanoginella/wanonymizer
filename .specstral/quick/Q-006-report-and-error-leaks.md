---
id: Q-006
title: report and error leaks
type: feature
rigor: lean
status: building
spec_hash: 23da6b7b227c5f4db0e9adc592583dcf83c3eed79a949bc002cfcc2516d4710c
ac_test_commits:
  - a7dac4e1f29cd84153785fe71a1b32f3a8a193a4 23da6b7b227c
---

## Spec

The reports and the errors of a run still show some original values, against the constitution's rule that no original value appears in a log, a report, or an error, and against M-006.AC-07. The key-name filter of the report (M-003 D-12, D-37) masks only runs of 6 or more digits or hex digits, so a gateway ID in base62 (`cus_…`, `pi_…`) and an IPv4 address with fewer than 6 digits (`llar_blocked_10.0.0.1`) in a key without a rule reach stderr and the JSON report (B-029, B-049). With `--config`, a table, key, or column name that holds a never entry is printed as it is (B-039); a name that holds an always entry shows the entry's filler, and as the output keeps the name, a reader of both maps the filler back to its entry (B-041); and an error that stops the run names a table or column as it is, with any entry of either list (B-040). This quick masks each of these, and the README and `docs/packs.md` say so. Source: the `Quick:` row "Report and error leaks" of `roadmap.md`.

### Acceptance criteria

- AC-01: The text and JSON reports show as `*` each dotted IPv4 address, whatever its digit count, and each run of 8 or more letters and digits that holds a digit or is not camelCase (D-01), in the name of a key without a rule, when a run meets such a key (`llar_blocked_10.0.0.1` shows as `llar_blocked_*`, `_stripe_cus_NffrFeUfNVHib` as `_stripe_cus_*`, `lastLoginDate` as it is).
- AC-02: Each occurrence of an always or never entry in a table, key, column, or replaced-rule name that the text or JSON report prints shows as a mask of its length, never as the entry or its filler, when a `--config` run's local file holds the entry.
- AC-03: An error that stops a `--config` run shows each occurrence of an always or never entry in the table or column name that it gives as a mask of its length, when such a name holds one.

## Route

quick

## Checklist

- [x] AC-01: the reports mask every IPv4 address and every ID-like run of 8+ in a key name
- [x] AC-02: the reports mask every always or never entry in a printed name
- [x] AC-03: a stop error masks every always or never entry in a table or column name
- [ ] review
- [ ] verify

## AC tests

- a7dac4e: go test -count=1 -run 'TestQ006|TestANameThatTheReportPrintsHoldsNoEntry' ./cmd/wanonymizer/ ./internal/always/ → 4 failing: the reports print `llar_blocked_10.0.0.1` and the ID runs in full, a never entry as it is and the always filler in names, and each stop error the entry in its table or column name; `always.Name` returns the filler, not the mask

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | In a key name, a run is the ASCII letters and digits between other bytes. A run of 8 or more shows as `*` when it holds a digit, or when its capitals do not each start a word of one capital and 2 or more lowercase letters (camelCase: `lastLoginDate`, `WooCommerce` stay; `NffrFeUfNVHib`, `getHTTPResponse` show as `*`) | The user's choice (2026-12-21): camelCase key names stay readable; a 14-character Stripe customer ID is missed about once in 1,500, a 24-character payment intent ID about once in 200,000 | A digit or any inner capital (misses about 1 in 100,000 customer IDs, hides camelCase names); a letter and a digit, with or without a list of gateway prefixes (misses about 8% of customer IDs, or needs a list kept up to date) |
