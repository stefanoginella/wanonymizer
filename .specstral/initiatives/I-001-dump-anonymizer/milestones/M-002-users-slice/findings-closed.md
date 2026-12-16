# M-002 closed findings

The closed rows (fixed, rejected, or listed) of the `## Findings` table of [report.md](report.md), moved here to keep the record under its size cap. The open rows stay in the record.

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-02 | High | high | no | spec/intent | cmd/wanonymizer/main.go:44 | ac-not-met: a closed stdout pipe gives exit 141 and no error | fixed in 41efda3, 236b6c0 (red: killed by SIGPIPE, empty stderr) |
| F-03 | High | high | no | spec/intent | internal/dump/output.go:42 | ac-not-met: create and write errors do not name the input | fixed in 9000090 (red: 3 failing, only the output named) |
| F-04 | Medium | high | no | spec/intent | internal/anonymize/anonymize.go:103 | ac-not-met: a failed report commit leaves the committed -o dump | fixed in 776f258 (red: -o file left, no failure line) |
| F-05 | High | high | no | data/API contract | cmd/wanonymizer/anonymize.go:114 | contract-undocumented: -o or --report can overwrite an input on stdin | fixed in a22e09f (red: exit 0, input replaced) |
| F-06 | High | high | no | spec/intent | internal/pseudo/pseudo.go:275 | ac-not-met: a realistic display_name can equal an original | fixed by D-30 (gate 3) in fb2e183 (red f6060cc: own name back) |
| F-07 | Medium | high | no | spec/intent | internal/pseudo/pseudo.go:191 | ac-not-met: D-19 gives one login two replacements | fixed by D-31 (gate 3) in ae03057 |
| F-08 | Medium | high | no | spec/intent | internal/dump/output.go:66 | ac-not-met: SIGINT, SIGTERM, SIGHUP leave temp files | fixed in c878cee (red: 6 failing, temp files left) |
| F-09 | Medium | high | no | spec/intent | internal/anonymize/anonymize.go:293 | ac-not-met: CREATE TABLE … LIKE is missing from the reports | fixed in ab06f7d (red: in neither report) |
| F-10 | Medium | high | no | correctness | cmd/wanonymizer/anonymize.go:118 | edge-path: `-o X --report X` lets the report replace the dump | fixed in a22e09f (red: exit 0, JSON in the dump file) |
| F-11 | Medium | low | no | spec/intent | packs/packs.go:120 | ac-not-met: with --prefix, a users-named table with unknown columns does not stop | fixed in 365c18d (red: exit 0) |
| F-14 | Medium | high | no | security | internal/dump/reader.go:627 | sensitive-data-exposure: a DELIMITER chunk hides a second statement | fixed in 36bb4f8 (red: 5 failing), 00c3c1d (red: 7 failing); see F-72 |
| F-15 | Medium | medium | no | security | packs/core.yaml:37 | sensitive-data-exposure: the kept ID's link to the live site is not stated | fixed in 2af76b5 (re-review reading) |
| F-16 | Medium | high | no | performance | internal/dump/lexer.go:78 | target-miss: memory grows with a held users row or a comment | fixed by D-24 in 229a391, 5dec8ab (red: peaks 958 and 752 MB); the 2.5× factor accepted |
| F-17 | Medium | high | no | test quality | internal/anonymize/anonymize.go:212 | missing-ac-test: 9 AC edge cases of the run and the reports | fixed in 70984a3 (15 mutants fail) |
| F-18 | Medium | high | no | test quality | internal/pseudo/pseudo_test.go:13 | missing-ac-test: no clash, plain-hash, or tagless-email check | fixed in f9b4bca (mutants A, B, C fail) |
| F-19 | Medium | medium | no | security | cmd/wanonymizer/helpers_test.go:216 | sensitive-data-exposure: the report scans find text canaries only | fixed in ee0dd10 (a hex-leak mutant fails) |
| F-20 | Medium | high | no | test quality | internal/dump/lexer.go:235 | missing-ac-test: 15 tokenizer branches, no split-reader test | fixed in cedd40e (18 mutants fail) |
| F-21 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-002.AC-06-import-check.md:36 | doc-unclear: step 5 deletes the outputs inside the loop | fixed by D-32 (gate 3) in f6060cc |
| F-22 | Medium | medium | no | data/API contract | internal/pseudo/pseudo.go:228 | contract-undocumented: the email is not a function of the email | rejected: comments are M-003 (spec Out of scope); AC-02 makes the email memo win (pseudo.go:219) |
| F-23 | Low | medium | no | data/API contract | internal/pseudo/pseudo.go:191 | contract-undocumented: the login memo seeds the name | fixed in 095abb2 (D-22) |
| F-24 | Medium | medium | no | data/API contract | internal/pseudo/pseudo.go:259 | wrong-result: a D-19 cut loses a longer tag | fixed in ae03057 (red: tag "jawoy" lost) |
| F-25 | Low | high | no | documentation quality | README.md:129 | doc-missing: the stop list is incomplete | fixed in c02f71a |
| F-26 | Low | medium | no | documentation quality | README.md:131 | doc-missing: a dump cut between statements is not caught | fixed in c02f71a |
| F-27 | Low | medium | no | documentation quality | cmd/wanonymizer/main.go:32 | doc-wrong: the help says it replaces "the personal data" | fixed in c02f71a |
| F-28 | Low | medium | no | documentation quality | README.md:39 | doc-unclear: --version works only before the command | fixed in c02f71a |
| F-29 | Low | low | no | documentation quality | README.md:54 | doc-wrong: the examples name the output safe.sql | fixed in c02f71a |
| F-30 | Low | low | no | security | internal/report/report.go:267 | injection: C1 controls pass into the text report | fixed in 9e9a23b |
| F-31 | Low | high | no | correctness | packs/packs_test.go:33 | wrong-result: the unknown-rule word is inside the column name | fixed in 154459c |
| F-32 | Low | high | no | test quality | internal/dump/reader_test.go:426 | missing-ac-test: the stop table never checks the reason | fixed in cedd40e |
| F-33 | Low | high | no | simplicity | packs/packs.go:62 | unneeded-code: Table.Suffix has no caller | fixed in 154459c |
| F-34 | Low | medium | no | simplicity | internal/dump/input.go:37 | duplicate-logic: two bufio buffers for plain input | fixed in 853f9cd |
| F-35 | Low | medium | no | security | internal/testutil/seeded.go:17 | insecure-default: nothing keeps testutil out of the binary | fixed in 154459c |
| F-36 | Low | high | no | performance | internal/anonymize/anonymize.go:451 | unbounded-read: a whole decode to test emptiness | fixed in 853f9cd |
| F-37 | Low | high | no | documentation quality | .specstral/architecture.md:29 | doc-wrong: the error forms are incomplete | fixed in 3d7ac03 |
| F-38 | Low | medium | no | documentation quality | .specstral/testing.md:22 | doc-wrong: the memory-test time | fixed in 3d7ac03 |
| F-39 | Low | high | no | documentation quality | .specstral/testing.md:28 | doc-wrong: "one fixture per input of D-06" | fixed in 3d7ac03 |
| F-40 | Low | medium | no | data/API contract | .specstral/architecture.md:58 | contract-undocumented: the JSON report's versioning | fixed in 3d7ac03 |
| F-41 | Low | medium | no | data/API contract | .specstral/architecture.md:28 | contract-undocumented: the pack format | fixed in 3d7ac03 |
| F-42 | Low | medium | no | test quality | .specstral/testing.md:24 | missing-ac-test: the fuzz targets run only by hand | fixed in 3d7ac03 (doc); fuzz in CI listed |
| F-43 | Low | medium | no | documentation quality | README.md:117 | doc-wrong: equal logins without D-19's exception | fixed in ae03057 |
| F-44 | Low | high | no | data/API contract | cmd/wanonymizer/failures_test.go:141 | contract-undocumented: the D-15 no-line form is not pinned | fixed in 70984a3 |
| F-45 | Low | high | no | data/API contract | cmd/wanonymizer/failures_test.go:217 | contract-undocumented: the D-14 comment line is not pinned | fixed in 70984a3 |
| F-46 | Low | high | no | data/API contract | cmd/wanonymizer/anonymize.go:84 | contract-undocumented: `-style` and `--o` forms are accepted | listed |
| F-47 | Low | high | no | data/API contract | internal/dump/output.go:172 | contract-undocumented: `-o -` writes a file named `-` | listed |
| F-48 | Low | high | yes | data/API contract | .goreleaser.yaml:16 | contract-undocumented: the version is spelled by channel | listed |
| F-49 | Low | high | no | data/API contract | internal/pseudo/pseudo.go:151 | contract-undocumented: emails compare in ASCII case only | listed |
| F-50 | Low | low | no | verifier | .specstral/initiatives/I-001-dump-anonymizer/milestones/M-002-users-slice/plan.md:17 | doc-wrong: the plan says the email is always `<login>@example.com` | listed: verifier lead, not reviewed |
| F-51 | Medium | high | no | correctness | internal/anonymize/anonymize.go:103 | regression: a signal does not end a run whose stdout write blocks | fixed in 0a42a6b (red: alive 3 s after SIGTERM) |
| F-52 | Medium | high | no | correctness | internal/dump/output.go:46 | edge-path: -o and --report differing in case pass D-27 | fixed in 98785d1 (red: exit 0, want 2) |
| F-53 | Medium | high | no | correctness | internal/dump/reader.go:965 | regression: a bare IF or WHILE body stops falsely | fixed in 00c3c1d (red: 3 false stops) |
| F-54 | Medium | high | yes | correctness | internal/dump/alter.go:135 | edge-path: a MODIFY that shortens a column keeps the old length | fixed in 99c6922 (red: 20 characters in varchar(8)) |
| F-55 | Medium | high | no | spec/intent | internal/pseudo/pseudo.go:391 | ac-not-met: a synthetic display_name can equal its original | fixed in 65ce39a (red: "User" back) |
| F-56 | Medium | high | no | test quality | internal/pseudo/pseudo.go:170 | missing-ac-test: the D-33 redraw paths | fixed in 34b62de (each mutant fails alone) |
| F-57 | Medium | high | no | test quality | internal/pseudo/pseudo.go:394 | missing-ac-test: the case and space compare | fixed in 34b62de (both mutants fail) |
| F-59 | Medium | high | no | test quality | internal/anonymize/anonymize.go:285 | missing-ac-test: a LIKE copy of an unknown source | fixed in 44ed1fd |
| F-61 | Medium | high | no | test quality | internal/pseudo/pseudo.go:305 | missing-ac-test: a cut with a shorter prefix and the same tag | fixed in e4ec896 |
| F-62 | Medium | high | no | test quality | internal/pseudo/pseudo.go:363 | missing-ac-test: the synthetic display name after a cut | fixed in cd9bba2 |
| F-64 | Medium | high | no | security | internal/dump/set.go:317 | insecure-default: unseen variable assignments pass as never set | fixed in 19a08f0 (red: 5 of 6, 2 of 2) |
| F-65 | Medium | high | no | security | internal/anonymize/anonymize.go:431 | sensitive-data-exposure: IF NOT EXISTS, case, or TEMPORARY sets unused columns | fixed in 1b07fe5 (red: 4 of 4) |
| F-66 | Medium | high | yes | security | internal/anonymize/anonymize.go:314 | sensitive-data-exposure: USE keeps another database's columns | fixed in 1b07fe5 (red: email kept) |
| F-74 | Low | medium | yes | security | internal/dump/reader.go:830 | injection: a CREATE EVENT body changes columns unseen | listed (+27 more Low) |
| F-75 | Medium | low | no | verifier | internal/dump/reader.go:548 | edge-path: a chunk that ends with open blocks is not stopped | listed: verifier lead, not reviewed |
| F-01 | High | high | no | security | internal/dump/lexer.go:289 | wrong-result: a backslash is always an escape, so a NO_BACKSLASH_ESCAPES trigger desyncs the lexer and raw users rows reach stdout | fixed in adef855 (red: raw wp_users INSERT on stdout), 19a08f0, 70bf4df; by version in 425bba2 (red: a /*!80000 DROP TABLE let an email reach user_email) |
| F-12 | Medium | high | no | correctness | internal/anonymize/anonymize.go:211 | wrong-result: an ALTER column move maps values to keep rules | fixed in ab06f7d, 99c6922 (red: email kept); by version in 425bba2 (F-01) |
| F-13 | Medium | high | no | correctness | internal/dump/reader.go:1096 | edge-path: other literal forms of a D-11 charset do not stop | fixed in adef855 (red: 5 failing), 19a08f0, 70bf4df; by version in 425bba2 (F-01) |
| F-60 | Medium | high | no | test quality | internal/dump/set.go:314 | missing-ac-test: the 4096-variable limit | fixed in 8ebbf03 (red: the limit-removed mutant gives no stop) |
| F-63 | Medium | high | no | security | internal/dump/reader.go:882 | sensitive-data-exposure: conditional-comment content is read as run | fixed in 70bf4df (red: 3 of 4); by version in 425bba2 (F-01) |
| F-67 | High | high | no | correctness | internal/dump/reader.go:462 | regression: a default mysqldump GTID_PURGED line stops the run | fixed in fc7ce3d (red: both GTID dumps exit 1) |
| F-68 | Medium | high | no | correctness | internal/dump/chunk.go:308 | regression: a handler's BEGIN … END body stops falsely | fixed in 2f0d82d (red: 3 false stops), 538cc73 (red: hex and +N codes, 4 false stops) |
| F-69 | Medium | high | no | test quality | internal/dump/set.go:184 | missing-ac-test: nested := after a saved variable | fixed in 842be58 (red: the no-taint mutant passes the restore) |
| F-70 | Medium | high | no | test quality | internal/dump/reader.go:819 | missing-ac-test: a plain CREATE TEMPORARY TABLE | fixed in 39a2e81 (red: the no-stop mutant) |
| F-71 | Medium | high | no | test quality | internal/anonymize/anonymize.go:373 | missing-ac-test: a users table name with capitals | fixed in 6fd2105 (red: two case-sensitive mutants) |
| F-72 | High | high | no | security | internal/dump/chunk.go:311 | injection: a CASE handler action hides a second statement | fixed in 2f0d82d (red: raw users row on stdout), 538cc73 (red: hex and +N codes, raw row), 0407393 (red: 5 heads that start no statement, raw row) |
| F-73 | High | high | yes | security | internal/dump/set.go:202 | injection: SET STATEMENT … FOR INSERT passes its rows | fixed in 53309e6 (red: the INSERT form exits 0) |
| F-76 | Medium | high | no | test quality | internal/dump/chunk.go:378 | missing-ac-test: the condition forms of the handler head (uat review) | fixed in 2923626 (red: six handler-head mutants) |
| F-77 | Medium | high | no | test quality | internal/pseudo/fold.go:137 | missing-ac-test: ß read as "ss" in the redraw (uat review) | fixed in 2546c0c (red: the {"s","s"} mutant gives "Jessica Price" back for "Jeßica Price") |
| F-78 | Medium | high | no | test quality | internal/pseudo/pseudo.go:390 | missing-ac-test: the general_ci reading in the synthetic display name (uat review) | fixed in 2546c0c (red: the one-reading mutant gives "Us" back for "Uß") |
| F-79 | High | high | yes | security | internal/dump/chunk.go:337 | injection: a keyword lookalike with a non-ASCII letter (`caſe`) opens a block (uat review) | fixed in 54ef05f (red: 4 raw users rows on stdout, 2 false stops, an introducer) |
| F-84 | Medium | low | no | verifier | internal/dump/chunk.go:347 | false-stop: `@end` or `t.end` closes a block that the server keeps open | listed: verifier lead, not reviewed |
| F-58 | Medium | medium | no | security | internal/pseudo/pseudo.go:394 | sensitive-data-exposure: an accented original comes back unaccented | listed, B-003 (the user's uat choice, 2026-11-29): fixed in 268d8cb (red: "José Craig" back), 749f6da (red: "Dominic Nguyễn"), 0dcacc0 (red: "Lißa", U+3000), 5c682ae (red: compatibility letters, latin1 bytes, tailored collations); open: plane-1 letters and marks, 7 charsets |
| F-80 | High | high | yes | security | internal/dump/chunk.go:342 | injection: a CASE word after `@` or `.` opens a block that the server never opens (uat review) | fixed in 94eb70b (red: 7 failing: raw users rows after `@case` and `t.case`, false stops on `@end` and `t.end`, open blocks not stopped; the user's uat choice, 2026-11-29) |
| F-82 | High | high | yes | security | internal/dump/set.go:142 | injection: a variable name that MySQL 8.4's general_ci equates with sql_mode passes (uat review) | fixed in dbc21b0 (red: 7 of 9 failing, raw users rows after lookalike variable names; the user's uat choice, 2026-11-29) |
| F-83 | Medium | high | no | performance | internal/pseudo/fold.go:301 | target-miss: the byte readings of a large non-ASCII display name exhaust memory (uat review) | fixed in 2cbdb1c (red: an 8 MiB name peaked at 530 and 589 MB of heap, now 41 MB; the user's uat choice, 2026-11-29) |
| F-81 | High | high | yes | security | internal/dump/lexer.go:540 | injection: a 0xA0 byte that a single-byte charset reads as a space joins a word (uat review) | fixed in 27084b8 (red: 5 failing, raw users rows after a 0xA0 or 0xFF in a word), 4ff3dcd (red: 10 failing, `SET NAMES big5\xff` and other trimmed charset names; the user's uat choice, 2026-11-29) |
| F-85 | High | high | no | security | internal/dump/chunk.go:125 | regression: the name after `@` survived a space or comment, so `@ END` and `@x. END` hid a users INSERT (uat fix review) | fixed in 42872fc (red: 6 failing, raw users rows), 3eafa86 |
| F-86 | High | high | no | security | internal/dump/set.go:352 | injection: a charset of DEFAULT, the server's global charset, got the lenient class (uat fix review) | fixed in a5f468b (red: 4 failing, raw users rows) |
| F-87 | High | high | yes | security | internal/dump/set.go:409 | injection: a SET's user-variable saves took effect before its later values, which the servers evaluate first (uat fix review) | fixed in 2572855 (red: 2 failing, raw users rows) |
| F-88 | Medium | high | yes | security | internal/dump/lexer.go:448 | injection: with no charset declared, a 0xA0 inside valid UTF-8 passed (uat fix review) | fixed in 3d55ebf (red: raw users row) |
| F-89 | Medium | high | yes | security | internal/dump/lexer.go:197 | injection: `--` before a byte that a client or server charset reads as a control or space started a comment that the reader did not see (uat fix review) | fixed in 8b1ce1f (red: 4 failing, raw users rows), a651ce7 (red: 12 failing, hebrew, hp8, latin7, and macroman bytes) |
| F-90 | High | high | yes | security | internal/dump/lexer.go:593 | injection: swe7 reads ASCII punctuation as letters, so a word or name ran past where the reader ended it (uat fix review) | fixed in 01780ae (red: 3 failing, raw users rows); its client route through `\C` is F-92 |
| F-91 | Medium | high | no | correctness | internal/dump/chunk.go:174 | regression: a hex or bit literal right after `@` continued the name, so the next END was read as a name (uat fix review) | fixed in 7300f7f (red: 4 body and 5 SET forms) |
| F-92 | High | high | yes | security | internal/dump/lexer.go:230 | injection: `--` before a C0 control byte is a comment to the reader and the server but not to the import client, which runs `\C` after it (uat fix review) | fixed in fedc913 (red: 6 failing, raw users rows after `--` and a control byte; the user's uat choice) |
| F-93 | High | high | yes | security | internal/dump/lexer.go:479 | injection: latin2_czech_cs reads 0x88 to 0x8C and 0x9F as spaces (uat fix review) | fixed in 30dff8b (red: 6 failing, raw users rows after `END` and a czech space byte; 3 high-byte cases) |
| F-94 | High | low | yes | verifier | internal/dump/lexer.go:368 | injection: client commands inside `/*!N\-…*/` and `/*+…*/` comments (verifier lead, not reviewed) | fixed in fd2fe98 (red: 6 failing, raw users rows after a client command inside a `/*!`, `/*M!`, or `/*+` comment); its sandbox-line regression is F-96 |
| F-95 | High | high | no | checker | DoD: README matches the behavior | check-failed: README.md's restore limits say "4096 user variables" and count long names, while the code counts assignments and leaves names over 64 characters out | fixed in 3383ade (the README's restore item now says what set.go counts; checked by reading) |
| F-97 | Medium | medium | yes | security | internal/dump/lexer.go:676 | injection: a MySQL dollar-quoted `$$…$$` routine body that the reader does not model hides a statement (uat fix review) | listed, B-004 (the user's uat choice: new findings of this review go to the reader-hardening row) |
| F-96 | High | high | no | spec/intent | internal/dump/lexer.go:50 | ac-not-met: the F-94 fix stopped the `/*!999999\- enable the sandbox mode */` first line of every mariadb-dump 11.4.2 export (uat fix review) | fixed in fced324 (red: exit 1 at line 1 of an 11.4.2 dump) |
| F-98 | High | medium | yes | security | internal/dump/lexer.go:404 | injection: the exempt sandbox line inside a USE under a delimiter that starts with `/` lets the mariadb client end the statement early and run a hidden users INSERT (uat fix review) | listed, B-004 (the user's uat choice: new findings of this review go to the reader-hardening row) |
