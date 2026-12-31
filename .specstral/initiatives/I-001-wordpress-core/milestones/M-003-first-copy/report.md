---
id: M-003
changelog:
  - "Added: `wanonymizer <dump> -o <output>` writes a copy of a WordPress dump in which the logins, names, emails, and websites of each users table are replaced by invented ones, and the password hashes are gone. All other tables stay as they are, so the copy is not safe to share yet."
  - "Added: it reads plain and gzip dumps of `mysqldump`, `mariadb-dump`, `wp db export`, phpMyAdmin, and Adminer."
  - "Added: `--force` replaces an output file that already exists."
---

## Summary

Built: the first command that reads a dump and writes a new one. `internal/dump` reads and writes the dump as a stream and handles the files, `internal/replace` holds the run key and invents the values, `internal/users` has the rules for the users table, and `cmd/wanonymizer` connects them. `make sites` runs the tool on the eight exports: both counts are zero, and 146 values still have an open mark for later milestones.

Open: F-37, a missing test for a dump with Windows line ends. The code is right. The user decides it at the release.

For the next sessions:

- The reader stops at each form that it does not know. Each new form needs a real export that has it. The review found most forms only with real exports that have binary columns, stored programs, and several databases: the core test site has none of these.
- A leak in the reader needs three things to look at: columns that change without notice (F-07), a second statement behind the first one (F-08), and a hidden end of a stored program (F-36).
- The rules in `internal/users/users.go` are also the list of required columns. M-004 moves them into a pack.
- The facts for later milestones are in `## Learnings`.

## Checklist

- [x] T-01: add the reader and writer in `internal/dump`
- [x] T-02: add the files to `internal/dump`: checks, gzip, the unfinished file
- [x] T-03: add `internal/replace`
- [x] T-04: add `internal/users` and the command
- [x] T-05: measure memory and time on the dump of AC-10: about 12 s and 170 MB on an M4 Max, 25 s with gzip in both directions and varied text; almost all of it is processor time. No change of the code was needed. Other work on the computer can make the test slower (59 s next to 64 busy processes)
- [x] T-06: run the tool in `make sites`, remove the marks `M-003`, build the site again, extend `make sites-test`
- [x] T-07: update the README, `testsites/README.md`, and the texts in `main.go`
- [x] review (2 fix rounds; skipped: UI/a11y: no UI; agent instructions: no prompt or agent file changed). Re-review after round 2: F-36 and F-26 are closed, with 1,048 real exports and no leak; one new finding, F-37
- [x] verify, by the `checker` at 0954a06: `make check`, `make test-short`, `make workflows`, `make sites`, `make sites-test`, the fuzz test for 3 minutes, and `specstral check M-003`: pass. Both AC-test commits red: pass. AC-10: 12.4 s and 170 MB. AC-11: both counts are zero for 8 of 8 exports, 146 open values, no mark `M-003`. The README example gives exactly its text. GitHub, pull request 1, run 53016738914 at 0954a06: all six checks green

## AC tests

- ba55106: `go test ./cmd/wanonymizer ./internal/...`, and for the Docker test `go test -tags sites -count=1 -run TestOutputWithUniqueKeys ./cmd/wanonymizer` → 27 tests of the command and the Docker test fail: 26 and the Docker test because the program cannot read a dump yet, 1 because the lists still have 36 marks `M-003`; `internal/dump` and `internal/replace` do not exist yet
- 860131c: `go test -short -count=1 ./cmd/wanonymizer ./internal/...` → 1 test fails: a display name that is an email gets an invented domain, not `example.com` (the correction D-23)

## Blockers

- F-37: No test has a stored program that ends with a comment in a dump with Windows line ends (CRLF). The code handles it, but a later change could bring the leak of F-36 back for such dumps with no failing test. Choices: (a) add it: one more line in the loop of `cmd/wanonymizer/comment_at_program_end_test.go`, which runs each case also with `strings.ReplaceAll(dump, "\n", "\r\n")` (tried: green now, 4 of 4 cases red without `bytes.TrimSpace` in `internal/dump/tokens.go`); recommended; (b) accept it.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | data/API contract, correctness | internal/dump/rows.go:164 | breaking-change: a default Adminer export stops when a table has a binary, bit, or spatial value, because Adminer writes function calls such as `UNHEX('...')` | fixed in 601c4b5 (red: 4 of 6 cases: exit code 1, unknown statement) |
| F-02 | Medium | high | no | data/API contract, correctness | internal/dump/statements.go:62 | breaking-change: an Adminer export with TRUNCATE+INSERT stops, because Adminer leaves out the word TABLE | fixed in 601c4b5 (red: line 25: unknown statement) |
| F-03 | Medium | high | no | correctness | internal/dump/tokens.go:170 | breaking-change: a dump of mariadb-dump 10.11.8 stops at line 1, because its line about the sandbox mode has no letter M | fixed in 601c4b5 (red: line 1: unknown statement) |
| F-04 | Medium | high | no | simplicity | internal/dump/tokens.go:194 | unneeded-code: a check stops a real mysqldump file with `*/` in the text of a trigger or view | fixed in 601c4b5 (red: 4 of 4 cases: unknown statement) |
| F-05 | Medium | high | no | spec/intent, test quality | internal/users/users.go:25 | ac-not-met: an email in `display_name` gets an invented domain, not `example.com`, and the AC test accepts it | fixed in 601c4b5 (red: the AC test of 860131c) |
| F-06 | Medium | high | no | spec/intent | internal/replace/parts.go:118 | ac-not-met: a single letter next to a digit gets another letter in each value | fixed in 601c4b5 (red: 5 of 5 runs: the letter differs) |
| F-07 | Medium | high | no | security | internal/dump/statements.go:301 | sensitive-data-exposure: a second CREATE TABLE with the same name and other columns is ignored, so its users stay. Adminer can write such a file with two unusual options | fixed in 601c4b5 (red: exit code 0 with the original values) |
| F-08 | Medium | high | no | security | internal/dump/statements.go:73 | sensitive-data-exposure: under a longer delimiter, an INSERT behind another statement is copied with no notice. Only a file changed by hand has this | fixed in 601c4b5 (red: 5 of 6 cases: the original values stay) |
| F-09 | Medium | high | no | documentation quality | README.md:106 | doc-wrong: the README promises a warning for each cut dump, but phpMyAdmin and Adminer dumps give none | fixed in 601c4b5 |
| F-10 | Medium | high | no | documentation quality | README.md:87 | doc-wrong: the README says that no old password works, but an old application password does (tried on WordPress 7.2.0) | fixed in 601c4b5 |
| F-11 | Low | high | no | documentation quality | README.md:31 | doc-wrong: the README says that the tool names all that it did not change, but it does not name a column that stays in a changed table | fixed in 601c4b5 |
| F-12 | Medium | high | no | test quality | cmd/wanonymizer/replacements_test.go:168 | missing-ac-test: the test of two runs passes when only one of five values differs, so a plain hash of the words would pass | fixed in 601c4b5 (the code was right; red with a plain hash) |
| F-13 | Medium | high | no | test quality | internal/dump/rows.go:133 | missing-ac-test: no test has a replacement with a quote or a backslash | fixed in 601c4b5 (the code was right; red without the escapes) |
| F-14 | Medium | medium | no | test quality | internal/dump/statements.go:125 | missing-ac-test: no test has the GTID lines that mysqldump writes | fixed in 601c4b5 (the code was right; red without the branch) |
| F-15 | Medium | medium | no | test quality | cmd/wanonymizer/output_file_test.go:118 | missing-ac-test: no test has a missing dump or another error of the system | fixed in 601c4b5 (the code was right; red without the branch) |
| F-16 | Medium | high | no | documentation quality | cmd/sitecheck/no_docker_zero_test.go:11 | doc-wrong: 20 values have no open mark now, so this test no longer notices a false zero | fixed in 601c4b5 (the code was right; red without each half of the guard) |
| F-17 | Low | high | no | security | internal/replace/replace_test.go:242 | sensitive-data-exposure: a test holds the address of a real website | fixed in 860131c |
| F-18 | Low | high | no | documentation quality, simplicity | internal/replace/replace_test.go:14 | doc-wrong: comments in seven places of the AC tests do not match the code | fixed in 860131c |
| F-19 | Low | high | no | security | internal/dump/statements.go:126 | sensitive-data-exposure: a made-up form of the SQL mode passes the check, and then users can stay | fixed in 601c4b5 |
| F-20 | Low | high | no | security, correctness | internal/dump/files.go:41 | unhandled-error: Ctrl-\\ leaves the unfinished file | fixed in 601c4b5 |
| F-21 | Low | high | no | security | internal/replace/replace.go:110 | sensitive-data-exposure: digits after a colon stay in a website without `//`, such as `St.Gallen:90210` | fixed in 601c4b5 |
| F-22 | Low | high | no | performance, security | internal/replace/parts.go:197 | quadratic: a value much longer than its column takes very long. Only a file changed by hand has this | fixed in 601c4b5 |
| F-23 | Low | high | no | correctness | internal/dump/statements.go:284 | edge-path: a table of MariaDB 11.8 with a `VECTOR KEY` stops the run | fixed in 601c4b5 |
| F-24 | Low | medium | no | correctness | internal/dump/rows.go:12 | edge-path: `INSERT DELAYED` of phpMyAdmin stops the run | fixed in 601c4b5 |
| F-25 | Low | medium | no | data/API contract | cmd/wanonymizer/main.go:38 | contract-undocumented: `-o --force` writes a file named `--force` | fixed in 601c4b5 |
| F-26 | Low | high | no | documentation quality, performance | README.md:82 | doc-wrong: eight small statements in the README are wrong or missing, such as the parts of the users table that stay | fixed in 601c4b5; one sentence about dumps of a whole server in e0259e9 |
| F-27 | Low | medium | no | documentation quality | testsites/README.md:638 | doc-unclear: a rule for a new column, added in the obvious way, makes all older dumps stop | fixed in 601c4b5 |
| F-28 | Low | high | no | test quality | internal/dump/rows.go:146 | missing-ac-test: some checks that stop a run, the output after a failed print, and the loss of whole words have no test | fixed in 601c4b5 |
| F-29 | Low | high | no | simplicity, security | internal/dump/dump.go:58 | doc-wrong: a comment says that all that stays in memory has a limit | fixed in 601c4b5 |
| F-30 | Low | high | no | spec/intent | .specstral/initiatives/I-001-wordpress-core/milestones/M-003-first-copy/plan.md:58 | plan-drift: the text after a signal is not in the contract, and `architecture.md` leaves out the second meaning of exit code 1 | fixed in the close commit |
| F-31 | Low | high | no | security | internal/dump/tokens.go:174 | sensitive-data-exposure: a conditional comment is read as if each server runs it. A made-up file with a version that no server has can hide columns | listed: known limit, no export tool writes it |
| F-32 | Low | high | no | performance, security | internal/replace/replace.go:132 | unbounded-read: about 370 bytes of memory for each user whose five values differ, so 1 GB at about 2.7 million users | listed: a fact for M-005 and M-009 |
| F-33 | Low | low | no | security | cmd/wanonymizer/testdata/wp-single-7.1.sql:477 | sensitive-data-exposure: the old dumps have invented emails, a phone number, and server addresses outside the reserved ranges | listed: D-16 takes the dumps without a change; none is a person |
| F-34 | Low | medium | no | data/API contract | cmd/wanonymizer/main.go:97 | contract-undocumented: two tables with the same name in two databases give two equal lines | listed |
| F-35 | Low | medium | no | performance | Makefile:111 | target-miss: the limit of `make sites-test` is longer than the time that the job on GitHub has left, so a test that hangs is not named | listed (+16 more Low) |
| F-36 | Medium | high | no | security | internal/dump/statements.go:255 | sensitive-data-exposure: a line comment, a text, or a block comment at the end of a stored program can hide the long delimiter. The next statements, also a whole users table, then count as a part of the program and stay. Real exports of `mysqldump`, phpMyAdmin, and Adminer had it | fixed in e0259e9 and 0954a06 (red: 7 of 7 cases: exit code 0 with the original values) |
| F-37 | Medium | high | no | test quality | internal/dump/tokens.go:155 | missing-ac-test: no test has a hidden delimiter behind a line comment in a dump with CRLF line ends. The code is right | blocker |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-18 | The replacement of a run of digits depends on the whole text around it. A single letter is a word, so it gets the same letter in the whole run (F-06). So `1984` in two different logins gives two numbers | If a `7` always became the same digit, a few known people would show the digits of all others | The same digits for the same number in the whole run |
| D-19 | Clashes are checked over names, emails, and addresses together, without letter case, control characters, and spaces at the end | The servers compare text this way (tried on MySQL 8.4.13 and MariaDB 11.8.10), so such values would break a unique key | One list for each kind of value; compare only without letter case |
| D-20 | A login and password inside a web address are dropped, and only `http`, `https`, and `//` count as a web address. The text of all other schemes is read as words | An invented password helps nobody. Other schemes do not belong in this column | Replace them; read each scheme as an address |
| D-21 | When the text on stderr cannot be written after a complete run, the exit code is 1 and the output stays | Nobody then sees the warnings. To remove the output would not bring back an old one that `--force` replaced | Exit code 0; remove the output |
| D-22 | `make sites-test` leaves out the test with a dump of 1 GB and tests one package after the other | `make check` runs that test, and more containers at the same time can need too much memory on GitHub | Run it twice; run both packages together |
| D-24 | A bare `;` under a longer delimiter stops the run, except in the body of a trigger or stored program (F-08). An INSERT behind such a body, in a file changed by hand, is a known limit. A delimiter that a comment or a text hides stops the run (F-36), because real exports have it | To count BEGIN and END needs much code for a file that is changed by hand. A dump with a hidden delimiter does not import completely either | Follow BEGIN and END; stop at each `;` |
| D-25 | The list of known statements also has `DO SETVAL(name, number, number)` of `mariadb-dump` and `ANALYZE TABLE ... UPDATE HISTOGRAM ON ... WITH n BUCKETS` of `mysqldump` 8.4 | Default dumps of a sequence or of a column with a histogram stopped without them (tried on real servers) | Leave them as known limits |
| D-26 | SQL modes are on a fixed list of names that change nothing for the reader. An unknown name stops the run (F-19) | A list of refused names lets each unknown form pass | Only refuse the two modes of D-15 |

## Not added

- A test in `cmd/sitecheck` that a stopped run of the tool makes `make sites` red: it was shown by hand, and a defect there would show as a red run or a missing report.
- Faster reading in `internal/dump/tokens.go` (about 7 % less time): the time is far below the limit, and it is a sensitive path.
- A limit on processor time instead of wall time in the test of AC-10: it changes an AC test, and the time was at most 37 of 90 seconds in normal work.
- Dumps with `mariadb-dump --dump-history`, `--system=all`, `mysqldump --skip-quote-names`, or `--all-databases` of MySQL 8.0 and newer: they stop with an error, and the plan does not name these options.

## Learnings

- M-004: application passwords in `usermeta` still work in the copy, over the REST API and XML-RPC, with the new login or email (tried on WordPress 7.2.0). An administrator can then set a new normal password.
- M-004: Adminer writes binary, bit, spatial, and vector values as function calls. The reader decodes only `UNHEX` for a column with a rule and stops at the others.
- M-005 and M-009: the list of given replacements needs about 370 bytes for each user whose five values all differ, so 1 GB is reached at about 2.7 million users. The dump of 1 GB takes about 12 seconds on an M4 Max, and 25 seconds with gzip in both directions.
- To find what the reader does not know, make real exports with triggers, stored programs, comments, and rare column types. Random input found no error in more than 100 million runs, and real exports showed most of the errors of the reader.
- phpMyAdmin and Adminer write stored programs before the tables. `mysqldump` writes them after the tables of each database.
