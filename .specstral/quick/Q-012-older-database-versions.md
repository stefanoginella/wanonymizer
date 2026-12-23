---
id: Q-012
title: older database versions
type: feature
rigor: strict
status: building
spec_hash: f6ca511f97d1a6e0d890ff9b55ddf0b4b07ae3604c316fae48cf3747177e7b4a
ac_test_commits:
  - 675a7d13eb763cedea5c1eeb8d633f0825c89aea f6ca511f97d1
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
- [ ] review
- [ ] verify

## AC tests

- 675a7d1: go test -count=1 -run '^(TestQ012|TestReaderStopsWhereAServerMaySkipAConditionalComment|TestReaderGivesTheSameTokensThroughASplitReader)' ./cmd/wanonymizer/ ./internal/dump/ → 7 failing (6 with no container named): the run stops on the partition rule of the MySQL dumps, and the README lacks the three facts of AC-04. Green already: the MariaDB dumps of AC-01 and AC-02, which hold the rule with no comment, and the 36 stops of AC-03, which the code must keep

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A partitioned MySQL table passes: this quick takes the fix, with rigor `strict` (`internal/dump/**`); it replaces M-002 D-41 for the partition rule only, and the other conditional comments stay a stop (B-099) | User's choice; both servers run a `/*!` comment below 50700 (M-002 D-42), and MariaDB's own dumps hold the same rule with no comment, which the run reads today | A backlog row: such dumps would still stop on every MySQL version |
| D-02 | The import check into the four older servers is a test that a person starts with the name of a container; CI imports the new dumps into MariaDB 11.8 only, as every golden fixture | User's choice; the probe found no import error that depends on a version | CI on all four servers: four more pinned images, and a change to the CI workflow |
| D-03 | Spaces and plain comments between the partition rule's conditional comment and the delimiter pass | UpdraftPlus ends each `CREATE TABLE` with ` ;`, so a stop there would refuse its backup of a partitioned MySQL table; both change nothing that a server runs | Only the delimiter right after the comment, as mysqldump writes it |
| D-04 | A `CREATE TABLE` filled by a query that starts with `TABLE`, `VALUES`, or `WITH`, or that stands in parentheses, stops the run, with and without a partition rule (6f970d3) | A probe of the five servers: MySQL 8.0 runs `(TABLE y)` and `(VALUES ROW(1))` and MariaDB `(VALUES (1))` after a complete partition list, so the comment that AC-03 lets pass could hold a row that no rule sees; the same check reads the forms with no comment, which passed before this quick | Stop only inside the partition comment: the same row would pass outside it |
