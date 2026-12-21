---
id: Q-006
title: report and error leaks
type: feature
rigor: lean
status: released
spec_hash: 23da6b7b227c5f4db0e9adc592583dcf83c3eed79a949bc002cfcc2516d4710c
ac_test_commits:
  - a7dac4e1f29cd84153785fe71a1b32f3a8a193a4 23da6b7b227c
changelog:
  - "Security: the reports hide every IPv4 address and gateway-ID-like run in a key name, and with `--config` the reports and stop errors mask each always or never entry in a name, never showing its filler."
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
- [x] review (lenses: combined, documentation quality; skipped: security: no sensitive path; 1 fix round, re-reviewed: F-01, F-04, F-05 closed)
- [x] verify (`make check` exit 0 at 83df117: gofmt, vet and golangci-lint on 6 targets and the host, tidy, `go test -race ./...` and the memory tests without -race, build, check-deps; DoD: no rule changed, so no golden-dump change; README and docs/packs.md match the code (documentation reviewer); `specstral check` clean; visual check skipped: no UI; CI green on draft PR #14, run 50835091663, after one rerun of `test (macos-latest)`, which GitHub cancelled after 15 minutes with no step run)

## AC tests

- a7dac4e: go test -count=1 -run 'TestQ006|TestANameThatTheReportPrintsHoldsNoEntry' ./cmd/wanonymizer/ ./internal/always/ → 4 failing: the reports print `llar_blocked_10.0.0.1` and the ID runs in full, a never entry as it is and the always filler in names, and each stop error the entry in its table or column name; `always.Name` returns the filler, not the mask

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | medium | no | spec/intent | internal/anonymize/anonymize.go:2169 | ac-not-met: a stop error of the users identity draw names a fixed column (`user_login`, `user_email`, …) unmasked in its inner text, so a list entry such as `login` shows | fixed in 7830192 (red: 1 failing: stderr held the entry "Login" in `pseudo: user_login declares 2 characters`) |
| F-02 | Low | high | no | simplicity | internal/always/always.go:311 | unneeded-code: `Replacer.Name` and its matcher are used only by a unit test | rejected: that unit test is an AC test of a7dac4e (internal/always/name_test.go:26), and removing the method changes it |
| F-03 | Low | high | yes | correctness | internal/report/report.go:855 | edge-path: two key names that differ only in a list entry's case print as two rows of the same masked name | listed |
| F-04 | Low | high | no | documentation quality | .specstral/architecture/structure.md:13 | doc-wrong: the module map says `Replacer.Name` masks report names, with no never list or stop errors | fixed in 83df117 |
| F-05 | Low | medium | no | documentation quality | internal/always/always.go:308 | doc-wrong: the `Replacer.Name` comments say the report prints names through it | fixed in 6eaf0bd |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | In a key name, a run is the ASCII letters and digits between other bytes. A run of 8 or more shows as `*` when it holds a digit, or when its capitals do not each start a word of one capital and 2 or more lowercase letters (camelCase: `lastLoginDate`, `WooCommerce` stay; `NffrFeUfNVHib`, `getHTTPResponse` show as `*`) | The user's choice (2026-12-21): camelCase key names stay readable; a 14-character Stripe customer ID is missed about once in 1,500, a 24-character payment intent ID about once in 200,000 | A digit or any inner capital (misses about 1 in 100,000 customer IDs, hides camelCase names); a letter and a digit, with or without a list of gateway prefixes (misses about 8% of customer IDs, or needs a list kept up to date) |
