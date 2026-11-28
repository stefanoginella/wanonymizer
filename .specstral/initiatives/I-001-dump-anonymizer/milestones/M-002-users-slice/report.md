---
id: M-002
---

## Checklist

- [x] T-01: In `cmd/wanonymizer`, the CLI of D-01 on `flag` (D-08): verb dispatcher, `anonymize` flags before or after the file, root `--help` and `--version`, usage errors with exit 2, and `run(args, stdin, stdout, stderr, random)` (a70f5ce: the AC-05 tests pass; vet, lint, deps clean on the packages that build)
- [x] T-02: In `internal/dump`, the input side: `OpenInput` with gzip detection, the lexer, the statement allowlist and the INSERT family of D-11, the `CREATE TABLE` columns, the charset check, errors with line and kind and no value; unit tests and a fuzz test (baa15b6: dump tests pass under -race; fuzz 4 min, 152M runs, one bug found and fixed with its seed; vet, lint, deps clean on the packages that build)
- [x] T-03: In `internal/dump`, the output side: raw-token copy, escaped replaced values, whole-token writes, the failure line, `CreateOutput` with temp file, rename, and removal, the same-file check; the round-trip property test (3363237: dump tests pass under -race; fuzz copy 3 min, 89M execs, and replace 3 min, 50M execs, pass; vet, lint, deps clean on the packages that build)
- [x] T-04: `internal/pseudo`: the run key, both styles of D-04 for the rules of D-10, identity from the email, memo tables, uniqueness with longer tags, the length fit, the fixed `user_pass`, the ASCII word lists with their sources (b1cf8a1: the AC-02 edge test passes under -race, 200,000 users; vet, lint, deps clean on every package; ~270 bytes per user, 13 MB for 50,000; a first run lost disk access to a macOS privacy-service error and was rerun)
- [ ] T-05: `packs/`: `core.yaml` with the users table, the embed, the strict decode with `go.yaml.in/yaml/v4`, the rule-name check, the D-07 matcher with `--prefix`; `go.mod` gains the module and `make check` stays green
- [ ] T-06: `internal/report` and `internal/anonymize`, wired into `anonymize`: rules applied, rows of tables without a rule dropped, D-09 columns kept and reported, text and JSON reports, golden dumps of every D-06 input; AC-01 to AC-04 green
- [ ] T-07: Docs: the README `anonymize` section; the CLI rule in `architecture.md` `## Boundaries`, the new packages in `## Structure`; the fixture and memory-test lines in `testing.md`
- [ ] review
- [ ] verify

## AC tests

- d321508: go test ./... → 2 packages fail to build: cmd/wanonymizer (undefined: run), internal/pseudo (no non-test Go files)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-12 | The AC-01 golden dumps are expected templates: each byte that AC-01 keeps is literal, and each replaced value is a placeholder that the test checks against its D-04 style pattern, its declared length, and the D-10 relations; outputs of one seed are compared byte for byte with each other (file, stdin, gzip, `-o`) | The AC-test commit comes before the word lists and the HMAC derivation exist, and an AC test is never edited after it | Byte-for-byte expected files made from the first build: an AC-test edit after the commit, and the word lists frozen in the tests |
| D-13 | The `--report` JSON keys are snake_case: `format`, `version`, `style`, `users_tables` (each `name`, `rows`, `replaced`, `emptied`, `kept`, `not_checked`), `tables_without_rule` (each `name`, `rows_removed`), and `not_checked` (the lines on what the run did not check) | The plan's fields, named like the SQL columns that the report lists | camelCase keys: a second naming style next to the column names |
| D-14 | The failure line on stdout: a line end when the output does not end in one, the comment line `-- wanonymizer: the run failed; this dump is incomplete`, then the line `wanonymizer: run failed, dump incomplete` followed by the current delimiter and a line end | An identifier followed by a colon is a syntax error in MySQL and MariaDB at the top level, inside a half-written INSERT, and inside a compound statement (a label needs BEGIN, LOOP, REPEAT, or WHILE) | A bare word such as `WANONYMIZER_FAILED;`: inside some half-written statements it can read as a column name |
| D-15 | Errors read `wanonymizer: <input>:<line>: <kind>: <reason>`, where `<input>` is the FILE as given or `stdin`, and `<kind>` the statement's leading keywords (`INSERT`, `UPDATE`, `LOAD DATA`, `SET NAMES`, …), or a fixed `comment`, `DELIMITER`, or `statement` for a lexing error between statements; an open or read error, which has no line, reads `wanonymizer: <input>: <reason>`, and a write error also names the output (`stdout` or the `-o` path) | The `file:line` form that editors and CI logs link | `line <n>` in prose: no link, and harder for scripts |
| D-16 | The INSERT of a table without a rule is removed from its first keyword through its delimiter; every byte outside it stays, the line end after it included | The smallest removal that leaves valid SQL, so every other byte equals the input (AC-01) | Also remove the line end after it: a tidier output, and one more rule to get right in CRLF and ` ;` dumps |
| D-17 | AC-06 is traced by its written manual procedure, `cmd/wanonymizer/testdata/uat/M-002.AC-06-import-check.md` (d2db8d4, before any production code); `uat` runs it. The CLI records one AC-test commit per approval, so d2db8d4 is not a recorded AC-test commit and the tamper check does not watch the file | The spec and the test design make AC-06 a hand check (I-001 D-10), and `specstral check` needs a test path that names each AC | A gate-3 re-approval only to record a commit that holds no automated test; an automated import test: I-001 D-10 declined a real import in CI |
| D-18 | The `-o` dump and the `--report` file get mode 0600, the mode of their `os.CreateTemp` file | The output can still hold what this milestone keeps (D-09 columns) and is meant to be shared on purpose, not by a loose mode | The umask mode, as `> out.sql` gives: readable by every local user on a shared server |
| D-19 | When the earlier replacement of an equal original does not fit a shorter column of a later users table, that row gets it cut to fit (same name and tag, the name part cut), and the cut value stays reserved for that original | AC-01 needs every value to fit its column, or the import fails; AC-02's equal replacements hold wherever the lengths allow it | Stop the run with an error: a dump whose installs declare different lengths could not be anonymized |
