---
id: Q-016
title: unique keys added after the rows
type: feature
rigor: strict
status: defined
spec_hash: a02500c5c0793b4b02ede0e36163146567e63f49a0c8e15dec5c28db5907af51
---

## Spec

phpMyAdmin writes a table's keys at the end of its export, in an `ALTER TABLE ... ADD UNIQUE KEY` after the rows, and the tool reads unique keys only from the `CREATE TABLE`. A column with such a key can then be emptied in every row, in a default run and with `--strict`, and the import fails with error 1062 (duplicate entry). The tool must treat such a key as it treats one in the `CREATE TABLE`. Also, in a default run, the distinct fillers of a column ignore that a key can hold only the first characters of its values (``UNIQUE KEY (`ref`(4))``), so two fillers can share those characters, and the import fails the same way. Takes B-114 and B-063. Source: .specstral/.local/db-tests-2026-12-23/report.md

### Acceptance criteria

- AC-01: In a run without `--strict`, different values of a swept column that would come out empty, or with the same phone number or IP address, come out as different values, and the output imports into MariaDB, when an `ALTER TABLE` after the rows adds the `PRIMARY KEY` or `UNIQUE` key that holds the column.
- AC-02: With `--strict`, each non-empty value of a column that no rule names in a ruled table comes out as a filler of its own, and the output imports into MariaDB, when an `ALTER TABLE` after the rows adds the `PRIMARY KEY` or `UNIQUE` key that holds the column; where no such filler fits, the run stops with exit code 1 and an error that names the table and the column, as for a key in the `CREATE TABLE`.
- AC-03: In a run without `--strict`, the fillers of a swept column differ within the first characters that its key holds, and the output imports into MariaDB, when a `PRIMARY KEY` or `UNIQUE` key, in the `CREATE TABLE` or added after the rows, holds only the first characters of the column's values and these have room for that many different fillers.

## Route

quick
