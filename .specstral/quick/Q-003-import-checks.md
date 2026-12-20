---
id: Q-003
title: import checks
type: feature
rigor: strict
status: building
spec_hash: 26df67e3b27b51dccbd8cedfa2f4c86c67b2172d8f88632c3cec8cafe68ea70e
ac_test_commits:
  - 5197f7306c44c7e3aebf2735770badee53d8ca74 1b31ec204d02
  - 4ac8c6da68a2b730b8d7c9b82d2c64d1f4429293 26df67e3b27b
---

## Spec

With `--strict`, a column that no rule names in a ruled table is emptied in every row, also when a `PRIMARY KEY` or `UNIQUE` key holds it, so two emptied rows clash and MariaDB refuses the output (error 1062). Such a column gets a filler drawn per value, distinct across the run, so the output imports and two rows that held the same value are not linked; where the column's type or key leaves no room for such a filler, the run stops instead of writing an output that does not import. Separately, the fixture `wp-single-7.1.sql` keys `wp_term_relationships` on `object_id` alone and inserts object 1 twice, so it and its outputs do not import; it gets core's key (`object_id`, `term_taxonomy_id`). Each golden fixture and its default and `--strict` outputs are imported into MariaDB in CI, so a dump that does not import fails the run. Takes B-050. Source: .specstral/.local/review_external_tmp/wanonymizer-review.md

### Acceptance criteria

- AC-01: With `--strict`, each non-empty value of a column that no rule names, in a `PRIMARY KEY` or `UNIQUE` key of a ruled table, comes out as a filler that holds no original value and that no other value of the run shares, also when two original values are equal, and the output imports into MariaDB, when two or more rows hold such values; when the column's type or key leaves no room for such a filler (a bit, date, time, year, enum, set, or number type, a key on a column prefix, or a column too short for its values), the run stops with exit code 1 and an error that names the table and the column.
- AC-02: Each golden fixture of `cmd/wanonymizer/testdata/` and its default and `--strict` outputs import into MariaDB with no error, when the import test runs.
- AC-03: CI runs the import test on each pull request and push that runs the full checks, and a failed import fails the run.

### Amendments

- D-03: AC-01 draws each `--strict` key filler per value, not per original, so equal values no longer link rows (F-04), and stops the run with exit code 1 where no distinct filler can import: a bit, date, time, year, enum, set, or number type, a prefix key, or a column too short for its values (F-01, F-02, F-05, F-06); the user's answers 1A and 2A at gate 3.

## Route

quick

## Checklist

- [x] AC-01: a unique column that `--strict` empties gets a distinct filler, and the output imports (d43f1a9: `Sweeper.Filler` shares the sweep's issued record; hex values get a filler, bit values stay emptied)
- [x] AC-02: each golden fixture and its default and `--strict` outputs import into MariaDB (47703e1: `wp-single-7.1` gets core's key; the `--strict` help text and the `packs/core.yaml` comment follow AC-01)
- [x] AC-03: CI runs the import test, and a failed import fails the run (c745b12: job `check-import`, MariaDB 11.8 pinned by digest, a need of the gate)
- [x] review (7 lenses and 3 extra reviewers for unread files, 10 verifiers, 1 fix round, a combined and a security re-review; skipped: UI/a11y: no UI; data/API contract: no new public interface, stored format, schema, or config key; agent instructions: no prompts, skills, or agent files)
- [ ] verify

## AC tests

- 5197f73: `WANONYMIZER_IMPORT_CONTAINER=<mariadb:11.8 container> go test -count=1 -timeout 25m -run 'TestQ003|TestAFileRunWritesTheOutputsOfTheTreeBeforeM011|TestAGzipFileOrAnOutputFileWritesTheOutputsOfTheTreeBeforeM011|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture' ./scripts/ ./cmd/wanonymizer/` → 3 failing: `--strict` writes '' to both rows of a UNIQUE column with no rule (MariaDB 1062); `wp-single-7.1` and its two outputs fail at the `wp_term_relationships` INSERT; no CI job runs the import tests; the M-009 and M-011 base tests pass
- 4ac8c6d: `WANONYMIZER_IMPORT_CONTAINER=<mariadb:11.8 container> go test -count=1 -timeout 25m -run 'TestQ003StrictDrawsAKeyFillerPerValue|TestQ003StrictStopsOnAKeyColumn|TestQ003StrictGivesHexValues|TestQ003TheImportJobNeither' ./scripts/ ./cmd/wanonymizer/` → 2 failing (D-03): equal originals share the filler `rhnm3lyn`, and a longer column's filler starts with it; all 11 keyed stop cases (bit, date, datetime, time, year, enum, set, quoted int and decimal, a prefix key, char(1) with 40 values) exit 0 with no error; the hex test (F-07) and the CI guard (F-08) pass, as they guard code that exists

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | spec/intent | internal/anonymize/anonymize.go:2381 | ac-not-met: a bit value in a unique key with no rule is still emptied under `--strict`, so two rows clash (1062) | fixed in 8cfc830 (red: 4ac8c6d, the bit stop case exits 0) |
| F-02 | Medium | high | no | correctness | internal/sweep/sweep.go:623 | edge-path: a filler cut to a short key column runs out of distinct values (char(1): 32), and unique() keeps a taken one | fixed in 8cfc830 (red: 4ac8c6d, char(1) with 40 values exits 0) |
| F-03 | Medium | high | no | documentation quality | README.md:1538 | doc-wrong: "no two values of the run share a filler" is false for a short column and for equal originals | fixed in 31b177a |
| F-04 | Medium | high | no | security | internal/anonymize/anonymize.go:2382 | sensitive-data-exposure: the `--strict` filler is fixed per original, so equal values link rows and columns that emptying used to cut | fixed in 8cfc830 (red: 4ac8c6d, equal originals share `rhnm3lyn`) |
| F-05 | Medium | high | yes | correctness | internal/anonymize/anonymize.go:2381 | edge-path: a date or enum key column gets a base32 filler that MariaDB turns into one value (1062) | fixed in 8cfc830 (red: 4ac8c6d, the date, time, year, enum, set, and quoted number cases exit 0) |
| F-06 | Medium | high | no | correctness | internal/dump/reader.go:1596 | edge-path: a key on a column prefix drops the prefix length, so fillers share their first characters (1062) | fixed in 8cfc830 (red: 4ac8c6d, the prefix key case exits 0) |
| F-07 | Medium | high | no | test quality | cmd/wanonymizer/q003_import_test.go:209 | missing-ac-test: no test covers a hex value in a unique key under `--strict`; a mutant that drops hex survives | fixed in 4ac8c6d (a test of the hex branch; green: the code exists) |
| F-08 | Medium | high | no | test quality | scripts/q003_import_workflow_test.go:61 | missing-ac-test: the AC-03 test passes a step with `continue-on-error` or `\|\| true`, which hides a failed import | fixed in 4ac8c6d (a new AC-03 guard test; green: today's workflow is right) |
| F-09 | Medium | medium | yes | test quality | internal/anonymize/forms.go:719 | missing-ac-test: a key-table value with no key rule is emptied in a unique column | rejected: unreachable: a key row reaches formKeyValue only at internal/anonymize/anonymize.go:1963 when its key is an entry value, and the same lookup cannot return not-an-entry at forms.go:799; a key with no rule is dropped at :1974 (verifier trace, panic probe green) |
| F-10 | Low | medium | no | correctness | .specstral/architecture.md:41 | wrong-result: the gate clause reads as if the gate needs the Windows, macOS, and release jobs | fixed in the record commit after 31b177a |
| F-11 | Low | high | no | documentation quality | docs/packs.md:217 | doc-missing: the pack docs still say `--strict` empties every unruled column | fixed in 31b177a |
| F-12 | Low | medium | no | documentation quality | README.md:2337 | doc-example-broken: the README wait loop has no limit | fixed in 31b177a |
| F-13 | Low | medium | no | documentation quality | README.md:2335 | doc-unclear: the README uses a moving `mariadb:11.8` tag, CI the pinned image | fixed in 31b177a |
| F-14 | Low | low | no | verifier | internal/sweep/sweep.go:182 | doc-wrong: the Filler comment claims no two originals share one | fixed in 8cfc830 |
| F-15 | Low | medium | no | performance | internal/anonymize/anonymize.go:2382 | target-miss: each `--strict` key value adds an `issued` entry (about 100 to 140 B), which no memory test covers | listed |
| F-16 | Medium | high | no | correctness | internal/sweep/sweep.go:647 | edge-path: the `--strict` key fillers share the run-wide `issued` record, so two short key columns stop the run sooner than one would | rejected: AC-01 asks for a filler "that no other value of the run shares" and a stop where no such filler fits (Q-003-import-checks.md AC-01, D-03); a per-column record would break it (verifier, method spec) |
| F-17 | Low | low | no | verifier | README.md:1561 | doc-unclear: the stop list counts only the column's own values, not the same-length fillers of other columns that use up its room | listed: verifier lead, not reviewed (+13 more Low: 8 simplicity, 1 performance, 3 documentation quality, 1 test quality; 9 of them in AC test files, which stay as committed; the Filler name, its dead guard, the README "but in" wording, and the testing.md fixture-list wording fixed in 8cfc830, 31b177a, and the record commit) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The CI import uses MariaDB 11.8 only, its image pinned by digest | User's choice: a local run on 2026-12-20 imported every fixture and both outputs there but `wp-single-7.1`, and the review saw the error on MariaDB | MariaDB 11.8 and MySQL 8.4: a second container, not tried |
| D-02 | The import test is a Go test that pipes each dump into the `mariadb` client of a Docker container that an environment variable names, skipped when it is unset; CI starts the container | User's choice: no new Go dependency, the outputs come from the real run under a seeded key, and `make check` needs no Docker | A Go MySQL driver (a new test module); a shell script in CI (AC tests outside `go test`) |
