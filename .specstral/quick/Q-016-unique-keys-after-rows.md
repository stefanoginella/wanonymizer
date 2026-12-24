---
id: Q-016
title: unique keys added after the rows
type: feature
rigor: strict
status: done
spec_hash: 4e7b525b74e41adcbae61af759789f45c591c32ed5445d1591ff56857b89fb69
ac_test_commits:
  - 3d50b366307353a9e3009f9b03d7f42363476b4a a02500c5c079
  - 1fdc177e3344d606e3942e2c21950aaf676374ca 4e7b525b74e4
changelog:
  - "Fixed: a column with a `PRIMARY KEY` or `UNIQUE` key that an `ALTER TABLE` adds after the rows, as phpMyAdmin writes it, now keeps distinct values, so the output imports; fillers also differ within a key on the first characters of a column. With `--strict`, such an export stops where a key column has no room for a filler."
---

## Spec

phpMyAdmin writes a table's keys at the end of its export, in an `ALTER TABLE ... ADD UNIQUE KEY` after the rows, and the tool reads unique keys only from the `CREATE TABLE`. A column with such a key can then be emptied in every row, in a default run and with `--strict`, and the import fails with error 1062 (duplicate entry). The tool must treat such a key as it treats one in the `CREATE TABLE`. Also, in a default run, the distinct fillers of a column ignore that a key can hold only the first characters of its values (``UNIQUE KEY (`ref`(4))``), so two fillers can share those characters, and the import fails the same way. Takes B-114 and B-063. Source: .specstral/.local/db-tests-2026-12-23/report.md

### Acceptance criteria

- AC-01: In a run without `--strict`, different values of a swept column that would come out empty, or with the same phone number or IP address, come out as different values, and the output imports into MariaDB, when an `ALTER TABLE` after the rows adds the `PRIMARY KEY` or `UNIQUE` key that holds the column, as far as the column's length has room for that many different fillers.
- AC-02: With `--strict`, each non-empty value of a column that no rule names in a ruled table comes out as a filler of its own, and the output imports into MariaDB, when an `ALTER TABLE` after the rows adds the `PRIMARY KEY` or `UNIQUE` key that holds the column; where no such filler fits, the run stops with exit code 1 and an error that names the table and the column, as for a key in the `CREATE TABLE`.
- AC-03: In a run without `--strict`, the fillers of a swept column differ within the first characters that its key holds, and the output imports into MariaDB, when a `PRIMARY KEY` or `UNIQUE` key, in the `CREATE TABLE` or added after the rows, holds only the first characters of the column's values and these have room for that many different fillers; a filler can still share these characters with a value that is no filler, and the import can then fail.

### Amendments

- D-01: AC-01 holds as far as the column's length has room for that many different fillers (32 for each character), and AC-03 is about the fillers among themselves: a filler can share the characters that the key holds with a value that is no filler (F-03, F-04); the user's answer 1A at gate 3.

## Route

quick

## Checklist

- [x] AC-01: a swept column with a key added after the rows keeps distinct values (5cc9e97: the first pass collects the keys per `CREATE TABLE`)
- [x] AC-02: `--strict` gives a filler per value there, or stops (5cc9e97: the same change; no code of its own)
- [x] AC-03: fillers differ within the characters that a prefix key holds (4c37aeb: `sweep.PrefixRoom`, one per column)
- [x] review (7 lenses, 1 more for unread files, 19 verifiers, 2 fix rounds, 2 re-reviews with security; open: F-23; skipped: UI/a11y: no UI; data/API contract: no new interface, format, schema, or config key; agent instructions: none changed)
- [x] verify (checker at 4c21966: `make check`; 23 import tests on MariaDB 11.8, 0 skipped; `^TestQ012` on MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11; the fuzz targets of `internal/dump`; DoD; both AC-test commits red as recorded; session check: a phpMyAdmin-form dump, default and `--strict`, imports with distinct values, and an int key stops; CI run 51610532650 on PR #28: every other job green, `check-import` included; `test (macos-latest)` skipped: GitHub gave it no runner (B-094), and its two commands pass on a local macOS arm64)

## AC tests

- 3d50b36: `WANONYMIZER_IMPORT_CONTAINER=<container> go test -count=1 -run '^Test(MariaDBImport(Key|Prefix)|StrictKey)' ./cmd/wanonymizer/` → 8 failing: with a key added after the rows, the values come out '' or with the same phone number or IP address (MariaDB 1062), and the 11 `--strict` stop cases exit 0; under a key on 2 characters, 40 to 46 of 300 fillers share them; the 3 older `TestStrictKey` tests pass
- 1fdc177: `WANONYMIZER_IMPORT_CONTAINER=<container> go test -count=1 -run '^Test(MariaDBImport(Key|Prefix|Unreadable)|StrictKey)' ./cmd/wanonymizer/` → 5 failing: unreadable serialized values come out '' (F-01), and the fillers of short columns and of key prefixes clash before their room is full (F-02, F-04; MariaDB 1062); 4 new tests green: the code already does what they check, and a mutation of it turns each red (F-10 to F-12)

## Blockers

- F-23: a crafted 6 KB gzip dump that repeats one column name can still take over 1 GB of memory; the smallest fix is about 3 lines in `alterKeys` (mark one column of each name), its red test is in `.specstral/.local/tmp/Q-016-F-23.md`; fix it, or accept it with B-122?

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | yes | spec/intent | internal/anonymize/sweep.go:65 | ac-not-met: different values that look serialized and cannot be read whole all come out '' under a unique key (AC-01); also a broken string inside JSON (sweep.go:427) and a ruled value (anonymize.go:2905) | fixed in 82a6d42 (red: 1fdc177 4 of 4 cases, and 4 of 4 of its other instances: '' in every row, 1062) |
| F-02 | High | high | no | spec/intent | internal/sweep/sweep.go:639 | ac-not-met: 64 random draws miss the last free prefixes, so 1,000 values under a key on 2 characters (room 1,024) share some (AC-03); no test fills the room | fixed in 7b9a737 (red: 1fdc177, 9 of 10 cases and the 1-character test) |
| F-03 | Medium | high | no | spec/intent | internal/sweep/prefixroom.go:34 | ac-not-met: a filler can take the first characters of a value that the sweep keeps, also of one that comes later in the dump (AC-03) | accepted: a limit that AC-03 names since D-01 |
| F-04 | Medium | high | yes | spec/intent | internal/sweep/sweep.go:672 | ac-not-met: the fillers of short columns share one record for the whole run, so two char(1) columns use up each other's 32 fillers (AC-01) | fixed in 7b9a737 (red: 1fdc177, both tests of short columns) |
| F-05 | Medium | high | no | correctness | internal/anonymize/anonymize.go:450 | wrong-result: with two tables whose names differ only in case, a key added after the rows goes to the wrong table or to none | fixed in 9410933 (red: 2 of 6 cases: the key goes to the other table or to none) |
| F-06 | Medium | high | no | security | internal/dump/reader.go:1699 | resource-exhaustion: the key parts of an ALTER TABLE are kept with no cap; a 20 KB gzip dump takes 663 MB (22 MB at the base) | fixed in b6bec40, ddb19e9 (red: 4,097 key columns, and a name of 257 bytes, read with no stop) |
| F-07 | Medium | high | no | security | internal/anonymize/anonymize.go:441 | resource-exhaustion: the run keeps the columns of every CREATE TABLE to its end, also of dropped tables (653 MB, 6 MB at the base) | fixed in d71410a (red: peak heap 166 MB, limit 64 MB) |
| F-08 | Medium | high | no | documentation quality | docs/sweep.md:59 | doc-wrong: the page names no form in which a key does not reach the rows (B-120, B-121) | fixed in 05005b9 |
| F-09 | Low | high | yes | documentation quality | docs/usage.md:196 | doc-missing: the memory list leaves out the distinct values of key columns (about 210 B each, 60 B more under a short prefix) | fixed in 05005b9 (measured: 260 B a filler, 150 B more in a short prefix or column) |
| F-10 | Medium | high | no | test quality | internal/anonymize/anonymize.go:1345 | missing-ac-test: no prefix-key test on a swept column of a table with rules, nor on the options table of another prefix (anonymize.go:1286) | fixed in 1fdc177 (tests; green, a mutation turns each red) |
| F-11 | Medium | high | no | test quality | internal/anonymize/anonymize.go:462 | missing-ac-test: the shortest of two prefixes is tested only when it comes last | fixed in 1fdc177 (test; green, a mutation turns it red) |
| F-12 | Medium | high | no | test quality | internal/sweep/prefixroom.go:25 | missing-ac-test: no test of the fillers under a prefix of 3 characters or more | fixed in 1fdc177 (test; green, a mutation turns it red) |
| F-13 | Low | high | no | security | internal/anonymize/anonymize.go:460 | resource-exhaustion: each ALTER TABLE scans its key list once per column | fixed in b6bec40 |
| F-14 | Low | high | no | performance | internal/sweep/sweep.go:199 | target-miss: a full prefix room costs 64 draws for each later value | fixed in 7b9a737 |
| F-15 | Low | high | no | documentation quality | docs/core.md:361 | doc-missing: the first pass also reads the keys that an ALTER TABLE adds; docs/sweep.md:108 and :75 are unclear on `--strict` and on short columns | fixed in 05005b9 |
| F-16 | Low | medium | no | simplicity | internal/anonymize/anonymize.go:1735 | duplicate-logic: the run works out keys that the first pass then replaces; also the name `keysOf` (:471) and a dead default branch (reader.go:1663) | fixed in d71410a, b6bec40 |
| F-17 | Low | medium | no | test quality | internal/dump/alter.go:165 | missing-ac-test: no test of `MODIFY COLUMN IF EXISTS`, nor of a second CREATE TABLE with no DROP (anonymize.go:1746) | fixed in 8b57483 |
| F-18 | Low | low | no | spec/intent | internal/dump/alter.go:150 | ac-not-met: a key in `ADD ( ... )` is not read; no dump tool is known to write it | listed, B-121 |
| F-19 | Low | high | yes | correctness | internal/anonymize/anonymize.go:2815 | edge-path: a string inside a ruled value of a key-value row is swept with no look at a unique key on the value column; so are an unreadable form entry value (forms.go) and an unreadable string in a field that a rule keeps | listed |
| F-20 | Low | medium | no | simplicity | internal/sweep/prefixroom.go:18 | unneeded-code: the packed record of a prefix room | listed (+3 more Low: a placeholder length in reader.go:1704, and 2 on repeated helpers in AC test files, which stay as committed) |
| F-21 | Medium | high | no | security | internal/anonymize/anonymize.go:483 | resource-exhaustion: the first pass keeps each key column that an ALTER TABLE names, also of dropped tables and of columns that the table does not have, with no cap in all; a 219 KB gzip dump takes 1,324 MB (21 MB at the base) | fixed in d68783b (red: 4 of 4 cases, peak heap 98 to 106 MB, limit 64 MB) |
| F-22 | Medium | high | no | correctness | internal/sweep/fillerroom.go:96 | crash: with `--strict`, the search for a free filler never ends when the last free one of a short column is a `KeyFiller` filler (13 of 30 runs hang with 20 values in each of two char(1) columns) | fixed in 0f20be9 (red: 2 of 2 cases do not end within 5 s) |
| F-23 | Medium | high | no | security | internal/anonymize/anonymize.go:1844 | resource-exhaustion: a key on a column name that a CREATE TABLE repeats 4,096 times keeps 4,096 entries, so a crafted 6 KB gzip dump takes 1,315 MB (28 MB at the base); a server refuses such a table | blocker: found after fix round 2 |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-02 | In a default run, a value that looks serialized and cannot be read whole gets a distinct filler in a column that a unique key holds, where M-004.AC-05 and M-004.D-09 say empty; it still counts as unreadable in both reports | AC-01 names every value that would come out empty; the filler comes from the run key, so nothing unread leaks, as for a secret under a unique key (M-004 report D-29) | Keep it empty: two such rows fail the import |
