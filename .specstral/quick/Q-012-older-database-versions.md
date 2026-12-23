---
id: Q-012
title: older database versions
type: feature
rigor: strict
status: released
spec_hash: f6ca511f97d1a6e0d890ff9b55ddf0b4b07ae3604c316fae48cf3747177e7b4a
ac_test_commits:
  - 675a7d13eb763cedea5c1eeb8d633f0825c89aea f6ca511f97d1
changelog:
  - "Fixed: A MySQL dump with a partitioned table no longer stops the run. Dumps of MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 are now tested and listed in the README, and a run stops on every query that fills a `CREATE TABLE`, whose rows it does not read."
---

## Spec

The README lists only dumps from MySQL 8.4 and 9.x and MariaDB 11.4 and 11.8, and no test reads a dump of an older version, so a user with MySQL 5.7 or 8.0, or MariaDB 10.6 or 10.11, cannot know whether the tool reads theirs. These four versions are tested with dumps that their own dump tools wrote from synthetic data, the one form that fails is fixed, and the README lists the versions. Takes B-077. A probe of main on 2026-12-22 (5.7.44, 8.0.46, 10.6.28, 10.11.20; default and `--strict`; 8 sets of dump options, GTID on, the clients of other versions, and the golden fixtures loaded into each server) read and imported everything but a partitioned table of MySQL, also of 8.4: mysqldump writes its rule as a conditional comment inside the `CREATE TABLE`, which M-002 D-41 stops on.

### Acceptance criteria

- AC-01: A default and a `--strict` run exit with code 0 and leave no original personal value or secret in the rows of the output, the report, or stderr, when the input is a dump of a WordPress site with plugin tables that mysqldump of MySQL 5.7 or 8.0, or mariadb-dump of MariaDB 10.6 or 10.11, wrote.
- AC-02: The default and `--strict` outputs of each of these dumps import with no error into the server version that wrote the dump, when the import test runs with a container of that version.
- AC-03: A run changes the rows of a partitioned table as those of any other table and keeps its `CREATE TABLE` byte for byte, when the statement ends with its partition rule in one conditional comment (`/*!50100 PARTITION BY ... */` or `/*!50500 PARTITION BY ... */`), as mysqldump of MySQL 5.7, 8.0, 8.4, and 9.x writes it; any other conditional comment inside a `CREATE TABLE` still stops the run with exit code 1.
- AC-04: The README names MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 among the versions whose dumps the tool reads, names the partition rule as the one conditional comment that passes inside a `CREATE TABLE`, and says that a table partitioned by a text column that the run changes may not import, when a user looks up which dumps work.

## Route

quick

## Checklist

- [x] AC-01: dumps of the four older versions leave no original value, default and `--strict`
- [x] AC-02: their outputs import into the server version that wrote the dump
- [x] AC-03: a partition rule in one conditional comment passes, any other one inside a `CREATE TABLE` stops
- [x] AC-04: the README names the versions, the partition rule, and the limit of a text partition column
- [x] review (skipped: performance: nothing runs per row; UI/a11y: no UI; data/API contract: no flag, format, or config key changed; agent instructions: none changed)
- [x] verify (checker at 94448a9: each part of make check pass: fmt vet lint tidy build deps, test-race, test-memory; specstral check 0 errors; AC-test commit 675a7d1 red, 6 failing with no container and 7 with them, as recorded; DoD: no rule changed, the dumps have canary tests, README and docs/packs.md match by CLI probes; AC-02 session check: both import commands of testing.md with containers of 5.7.44, 8.0.46, 10.6.28, 10.11.20, and 11.8.10: pass, no skip; CI on PR #23, run 51278280920: green, macOS in attempt 2, as attempt 1 got no runner)

## AC tests

- 675a7d1: go test -count=1 -run '^(TestQ012|TestReaderStopsWhereAServerMaySkipAConditionalComment|TestReaderGivesTheSameTokensThroughASplitReader)' ./cmd/wanonymizer/ ./internal/dump/ → 7 failing (6 with no container named): the run stops on the partition rule of the MySQL dumps, and the README lacks the three facts of AC-04. Green already: the MariaDB dumps, whose rule has no comment, and the 36 stops of AC-03

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | documentation quality | README.md:1527 | doc-wrong: a config's always list also changes the strings of the partition rule, so "byte for byte" is wrong then, and a RANGE COLUMNS rule can come out of order (error 1493) | fixed in 00b6dca |
| F-02 | Low | medium | no | test quality | cmd/wanonymizer/q012_partition_test.go:145 | missing-ac-test: no case has a table option after the rule in its comment, or an empty rule (Medium, lowered by its verifier: every server refuses these forms) | fixed in 14842f9 (red: each form exits 0, want 1) |
| F-03 | Medium | high | no | test quality | cmd/wanonymizer/q012_readme_test.go:82 | shape-only-assertion: the README tests stay green when the README says the opposite of each fact | fixed in 13f4f25 (red for each of three README variants that say the opposite) |
| F-04 | Medium | high | no | test quality | cmd/wanonymizer/q012_older_versions_test.go:38 | missing-ac-test: the leak test does not look for the seed's 10.0.0.1 and 10.0.0.2 (no leak today) | fixed in 13f4f25 (red with both addresses kept by a changed rule and no name hint) |
| F-05 | Medium | high | yes | security | internal/dump/lexer.go:587 | sensitive-data-exposure: a number runs across a delimiter that starts with a digit, a dot, or an exponent, so an INSERT hides in the CREATE TABLE before it and its values stay | listed, B-100 |
| F-06 | Low | high | no | spec/intent | internal/dump/reader.go:572 | ac-not-met: only the first two words of the partition comment are checked, so one that holds more than the rule passes | fixed in 14842f9 (red: each form exits 0, want 1) |
| F-07 | Low | high | no | documentation quality | README.md:1529 | doc-unclear: with INSERT IGNORE the server leaves out a row that fits no partition, with no import error | fixed in 00b6dca |
| F-08 | Low | high | yes | documentation quality | README.md:117 | doc-unclear: the README does not name the ordinary MySQL 8 dumps that still stop (B-099) | fixed in 00b6dca |
| F-09 | Low | medium | no | documentation quality | README.md:2490 | doc-unclear: the import test of the older versions gives no start command and no ready check | fixed in 00b6dca |
| F-10 | Low | high | no | simplicity | internal/dump/reader.go:1707 | duplicate-logic: `options` repeats the TABLE check of `createTok` | fixed in 14842f9 (red: `UNION=(db.table)` stops as a query) |
| F-11 | Low | high | no | test quality | internal/dump/create_query_repro_test.go:44 | missing-ac-test: no case proves the WITH check | fixed in 14842f9 (four cases are red with WITH taken out of the check) |
| F-12 | Low | high | no | test quality | cmd/wanonymizer/q012_older_versions_test.go:43 | missing-ac-test: the row counts leave out six core tables with personal values | fixed in 13f4f25 (red when a rule removes `_edit_last` or `blogname`) |
| F-13 | Low | medium | no | simplicity | internal/dump/reader.go:551 | unneeded-code: other checks cover four conditions of `partitionCond`, and no test does | rejected: without them two broken forms would pass (the finding's own rationale); a direct guard on a sensitive path |
| F-14 | Low | low | no | test quality | cmd/wanonymizer/q012_partition_test.go:33 | missing-ac-test: nothing shows the partition rule of MySQL 9.x | rejected: mysqldump 9.7.4 wrote nine partition forms with the same words and versions as the test's, and a run kept that dump byte for byte (2026-12-23) |
| F-15 | Low | medium | no | simplicity | cmd/wanonymizer/q012_older_versions_test.go:129 | duplicate-logic: the import loop repeats the one of `q003_import_test.go` | listed |
| F-16 | Low | low | no | spec/intent | internal/dump/reader.go:1513 | scope-creep: a query that fills a CREATE TABLE with no partition rule stops too, which no AC asks for | listed: D-04, named in the summary (+4 more Low) |
| F-17 | Medium | high | yes | security | internal/dump/lexer.go:299 | sensitive-data-exposure: a number with a dot or an exponent directly before a word (`1e1SELECT`) is read as one word with it, so a query that fills a CREATE TABLE, or the END of a CASE in a routine body, is not seen, and values stay | listed, B-100 |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A partitioned MySQL table passes: this quick takes the fix, with rigor `strict` (`internal/dump/**`); it replaces M-002 D-41 for the partition rule only, and the other conditional comments stay a stop (B-099) | User's choice; both servers run a `/*!` comment below 50700 (M-002 D-42), and MariaDB's own dumps hold the same rule with no comment, which the run reads today | A backlog row: such dumps would still stop on every MySQL version |
| D-02 | The import check into the four older servers is a test that a person starts with the name of a container; CI imports the new dumps into MariaDB 11.8 only, as every golden fixture | User's choice; the probe found no import error that depends on a version | CI on all four servers: four more pinned images, and a change to the CI workflow |
| D-03 | Spaces and plain comments between the partition rule's conditional comment and the delimiter pass | UpdraftPlus ends each `CREATE TABLE` with ` ;`, so a stop there would refuse its backup of a partitioned MySQL table; both change nothing that a server runs | Only the delimiter right after the comment, as mysqldump writes it |
| D-04 | A `CREATE TABLE` filled by a query that starts with `TABLE`, `VALUES`, or `WITH`, or that stands in parentheses, stops the run, with and without a partition rule (6f970d3) | A probe of the five servers: MySQL 8.0 runs `(TABLE y)` and `(VALUES ROW(1))` and MariaDB `(VALUES (1))` after a complete partition list, so the comment that AC-03 lets pass could hold a row that no rule sees; the same check reads the forms with no comment, which passed before this quick | Stop only inside the partition comment: the same row would pass outside it |
| D-05 | Release v0.4.0 (Q-009 to Q-012) without a result of the CI job `test (macos-latest)` when GitHub gives it no runner, every other CI job passes, and its two commands pass on a local macOS arm64; any other CI failure stops the release | The user's choice at the release, as for v0.3.3 (Q-008 D-06): the last runs of Q-010 and Q-012 got no runner, and `main` does not require the job. On the merged head b4d7b13 the job got a runner and passed (run 51293676787), and its commands passed locally | Wait until GitHub has a free macOS runner |
