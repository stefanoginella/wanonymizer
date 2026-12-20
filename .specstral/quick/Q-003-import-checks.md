---
id: Q-003
title: import checks
type: feature
rigor: strict
status: building
spec_hash: 1b31ec204d02f00b6b9bc445e9e73217b738b93571ec6855a54f7cc84277e4a1
ac_test_commits:
  - 5197f7306c44c7e3aebf2735770badee53d8ca74 1b31ec204d02
---

## Spec

With `--strict`, a column that no rule names in a ruled table is emptied in every row, also when a `PRIMARY KEY` or `UNIQUE` key holds it, so two emptied rows clash and MariaDB refuses the output (error 1062). Such a column gets the distinct filler that the sweep already gives a unique column (README, "The sweep"), so the output imports. Separately, the fixture `wp-single-7.1.sql` keys `wp_term_relationships` on `object_id` alone and inserts object 1 twice, so it and its outputs do not import; it gets core's key (`object_id`, `term_taxonomy_id`). Each golden fixture and its default and `--strict` outputs are imported into MariaDB in CI, so a dump that does not import fails the run. Takes B-050. Source: .specstral/.local/review_external_tmp/wanonymizer-review.md

### Acceptance criteria

- AC-01: With `--strict`, each non-empty value of a column that no rule names, in a `PRIMARY KEY` or `UNIQUE` key of a ruled table, comes out as a distinct filler that holds no original value, and the output imports into MariaDB, when two or more rows hold such values.
- AC-02: Each golden fixture of `cmd/wanonymizer/testdata/` and its default and `--strict` outputs import into MariaDB with no error, when the import test runs.
- AC-03: CI runs the import test on each pull request and push that runs the full checks, and a failed import fails the run.

## Route

quick

## Checklist

- [x] AC-01: a unique column that `--strict` empties gets a distinct filler, and the output imports (d43f1a9: `Sweeper.Filler` shares the sweep's issued record; hex values get a filler, bit values stay emptied)
- [x] AC-02: each golden fixture and its default and `--strict` outputs import into MariaDB (47703e1: `wp-single-7.1` gets core's key; the `--strict` help text and the `packs/core.yaml` comment follow AC-01)
- [x] AC-03: CI runs the import test, and a failed import fails the run (c745b12: job `check-import`, MariaDB 11.8 pinned by digest, a need of the gate)
- [ ] review
- [ ] verify

## AC tests

- 5197f73: `WANONYMIZER_IMPORT_CONTAINER=<mariadb:11.8 container> go test -count=1 -timeout 25m -run 'TestQ003|TestAFileRunWritesTheOutputsOfTheTreeBeforeM011|TestAGzipFileOrAnOutputFileWritesTheOutputsOfTheTreeBeforeM011|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture' ./scripts/ ./cmd/wanonymizer/` → 3 failing: `--strict` writes '' to both rows of a UNIQUE column with no rule (MariaDB 1062); `wp-single-7.1` and its two outputs fail at the `wp_term_relationships` INSERT; no CI job runs the import tests; the M-009 and M-011 base tests pass

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The CI import uses MariaDB 11.8 only, its image pinned by digest | User's choice: a local run on 2026-12-20 imported every fixture and both outputs there but `wp-single-7.1`, and the review saw the error on MariaDB | MariaDB 11.8 and MySQL 8.4: a second container, not tried |
| D-02 | The import test is a Go test that pipes each dump into the `mariadb` client of a Docker container that an environment variable names, skipped when it is unset; CI starts the container | User's choice: no new Go dependency, the outputs come from the real run under a seeded key, and `make check` needs no Docker | A Go MySQL driver (a new test module); a shell script in CI (AC tests outside `go test`) |
