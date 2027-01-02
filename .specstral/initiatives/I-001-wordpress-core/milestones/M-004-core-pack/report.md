---
id: M-004
changelog:
  - "Added: rules for the 12 tables of a single WordPress site. Names, emails, web addresses, and IP addresses are replaced by invented ones, and keys, passwords, sessions, and other secrets are emptied or removed. Names and emails inside texts stay, so the copy is not safe to share yet."
  - "Changed: a table that no rule covers keeps its structure and loses its rows. There is no way to keep the rows yet."
  - "Added: a report that names each changed table, and each column, option, and key without a rule. In a terminal, it has colors."
  - "Added: `--report <file>` also writes the report as JSON."
---

## Summary

Built: one built-in pack (`packs/wordpress.yaml`) with the rules for the 12 tables of a single site, its loader and counts (`internal/packs`), changes inside PHP-serialized values (`internal/rewrite`), IP addresses, browsers, and passwords (`internal/replace`), whole rows and removed rows in the reader (`internal/dump`), and the report as text and JSON (`internal/report`). `sitecheck` has the check `expected changes` with the list `testsites/core/changes.json`. `make sites` gives zero for both counts on all eight exports, with 240 planted values and 49 open marks (29 for M-005, 20 for M-008).

Nothing is open. In `uat`, the user kept F-50 as a known limit: the report shows a rare form of an address in the name of an option. The README names it.

For the next sessions:

- The user chose a ninth rule, `password` (D-15), and the database in the report (D-16). The accepted changes of the spec are D-13, D-14, D-17, and D-18.
- The names with `*` in the report were the weakest part: two fix rounds, and each one missed a form. A new form needs a test with many made-up names.
- A new rule needs a planted value, an entry in `testsites/core/changes.json`, the lists in `cmd/wanonymizer/core_rules_test.go`, and a new build of the test site.
- The facts for later milestones are in `## Learnings`.

## Checklist

- [x] T-01: change `internal/dump`: whole rows, removed rows, tables without a rule, text limits, and the character set of a table
- [x] T-02: add `internal/rewrite` for serialized values, with its fuzz test
- [x] T-03: add IP addresses and browsers to `internal/replace`
- [x] T-04: add `internal/packs` and `packs/wordpress.yaml`, connect them, and remove `internal/users`
- [x] T-05: add `internal/report`: the text with its colors, the JSON, the names with `*`, and `--report`
- [x] T-06: measure memory and time: the dump of AC-10 needs about 20 s and 210 MB on an M4 Max. Rows of almost 64 MB and reports with very many keys needed more than 1 GB, which e3605bc fixes: now at most 807 MB and 73 s in all measured cases
- [x] T-07: add the check `expected changes` to `sitecheck`, and `testsites/core/changes.json`
- [x] T-08: add the missing planted values, remove the marks `M-004`, build the site again, and adapt `scripts/sites.sh`
- [x] T-09: update the README, `testsites/README.md`, `architecture.md`, and `testing.md`
- [x] review: 8 lenses, 3 more reviewers for files that were not read, 25 findings with a verifier or a panel, 2 fix rounds, each with a re-review (skipped: UI/a11y: no UI; agent instructions: no prompt or agent file changed; no second reviewer for generated files, such as the packed exports and the license texts)
- [x] verify, by the `checker` at 9c44eed: `make check`, all tests again without the cache (225 pass), `make test-short`, `make workflows`, `make snapshot`, `make sites`, `make sites-test`, and three fuzz tests for 3 minutes each: pass. The four AC-test commits red: pass. AC-10: 19.7 s and 209 MB. AC-12: both counts are zero for 8 of 8 exports, 240 of 240 values found, 49 open values, no mark `M-004`. The README example gives exactly its text. GitHub, pull request 1, run 53281325592 at 9c44eed: all six checks green

## AC tests

- f0bd6b8: `go test ./...`, and for the Docker tests `make sites-test` → 60 tests fail without Docker and 13 more with it: the program changes only the users table, `--report`, `packs/wordpress.yaml`, `testsites/core/changes.json`, and the check `expected changes` do not exist, and the marks `M-004` are still there; `internal/packs` and `internal/rewrite` do not exist yet
- daf889e: `go test -short -count=1 ./cmd/... ./internal/...` → 1 test fails in 2 cases: the pack has no rule for `unsychronised_lyric` (the correction D-13)
- bbab349: `go test -short -count=1 ./cmd/... ./internal/...`, and for the Docker tests `make sites-test` → 13 tests fail without Docker and 1 with it: the rules of D-14 and D-15, the database in the report (D-16), and planted values without an open mark (F-38) are missing (the amendments D-14 and D-17)
- bc768d8: `go test -short -count=1 ./cmd/... ./internal/...` → 3 tests fail: a post password keeps its old form (the amendment D-18)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | security | internal/report/names.go | sensitive-data-exposure: a phone number, an IPv4 address, or a hardware address with hyphens, underscores, or colons in the name of an option or key is shown, such as `acme_420-555-0142` (also found by the implementer of T-05) | fixed in dfcb93b and 9c44eed (red: 5 of 5 cases, then 27 names: the number is shown) |
| F-02 | Medium | high | no | spec/intent | packs/wordpress.yaml | ac-not-met: WordPress up to 5.2 stored the lyrics of an audio file with the old tag format ID3v2.2 under the misspelled name `unsychronised_lyric`. The pack has no rule for it, so the text stays (found by the implementer of T-08) | fixed in 4401d62 (red: the AC test of daf889e) |
| F-03 | High | high | no | spec/intent, security | packs/wordpress.yaml:393 | ac-not-met: WordPress stores the address of a feed a second time in the field `error` of `widget_rss`. It stays, also with a secret token, and the report does not say so | fixed in 4401d62 (red: 3 of 3 cases: the address stays) |
| F-04 | Medium | high | no | spec/intent | packs/wordpress.yaml:408 | ac-not-met: WordPress can store a username and a password in `connectors_{type}_{id}_application_password`. The pack has no rule for it, so the secret stays. The report names the option | fixed in 4401d62 (red: the username and password stay) |
| F-05 | Medium | high | no | data/API contract, security, correctness | internal/dump/statements.go:334 | sensitive-data-exposure: when a dump makes the same table a second time, the report forgets all about the first one, but its rows stay in the output | fixed in dfcb93b (red: 2 of 3 cases: the first tables are not named) |
| F-06 | Medium | high | no | data/API contract | internal/report/report.go:32 | contract-undocumented: in a dump with two databases, tables with the same name cannot be told apart in the text and the JSON | fixed in dfcb93b (red: the AC tests of bbab349), D-16 |
| F-07 | Medium | high | no | documentation quality | README.md:230 | doc-missing: the list of what can still stay leaves out the settings of a theme, the cached pages of other sites, and web addresses of other sites | fixed in e681c7c |
| F-08 | Low | high | no | documentation quality, data/API contract | packs/wordpress.yaml:11 | doc-wrong: the comment about the format says that each column of `match` needs a rule, but the loader refuses one for the column of the values of `keys` | fixed in 4401d62 |
| F-09 | Medium | high | no | security | packs/wordpress.yaml:548 | sensitive-data-exposure: `dashboard_widget_options` of an old site holds feed addresses in the form of `widget_rss`. They stay, and the rule `keep` hides them from the report | fixed in 4401d62 (red: the addresses and tokens stay) |
| F-10 | Medium | high | no | security | packs/wordpress.yaml:184 | sensitive-data-exposure: a post password that is made of a name gets the same invented words as that name in other places, so a reader can find the real password | fixed in 4401d62 (red: 3 of 3 passwords are found), D-15 |
| F-11 | Medium | high | no | security | internal/packs/run.go:247 | insecure-default: the counts of keys with a rule have no limit, so a dump made on purpose, with very many tables, needs several GB of memory | listed: known limit in the README (e681c7c), by the stop rule; M-006 measures a large network |
| F-12 | Medium | high | no | correctness | internal/packs/run.go:288 | wrong-result: in a latin1 table that WordPress reads over a UTF-8 connection, a serialized value with an accent counts as not readable and becomes empty, although PHP reads it | fixed in 4401d62 (red: the image data and the widget become empty). A dump in latin1 of a site that uses UTF-8 is a known limit in the README (9c44eed) |
| F-13 | Medium | high | no | correctness | cmd/sitecheck/changes.go:198 | wrong-result: the list of expected changes names the whole cell of a serialized value, so a `widget_rss` that the tool empties or damages fails no check | fixed in 4401d62 and 8facedd (red: 2 of 2 cases: no failed check) |
| F-14 | Medium | high | no | test quality | cmd/wanonymizer/unfinished_output_test.go:158 | missing-ac-test: no test sees an unfinished file that stays when another file takes the name of the output or report during the run | fixed in 639ee4d (the code was right; red with broken code) |
| F-15 | Medium | high | no | test quality | cmd/wanonymizer/report_file_test.go:456 | missing-ac-test: no test sees that the text and the warnings are missing when the report file fails at the end | fixed in 639ee4d (the code was right; red with broken code) |
| F-16 | Medium | high | no | test quality | cmd/wanonymizer/shown_names_test.go:23 | missing-ac-test: no test has a name that starts with the personal part, or that is only a hash or a number | fixed in 639ee4d (the code was right; red with broken code) |
| F-17 | Medium | high | no | test quality | cmd/wanonymizer/printed_text_test.go:196 | missing-ac-test: no test has a table that only loses rows and has no changed value | fixed in 639ee4d (the code was right; red with broken code) |
| F-18 | Medium | high | no | test quality | cmd/wanonymizer/adminer_binary_values_test.go:73 | missing-ac-test: no test has a bit, point, or vector value of Adminer in a row that stays, since tables without a rule lose their rows | fixed in 639ee4d (the code was right; red with broken code) |
| F-19 | Medium | high | no | test quality | cmd/wanonymizer/unfinished_output_test.go:46 | missing-ac-test: no test looks at how the report file is written: its unfinished name, the mode 0600 over an old report, and a signal | fixed in 639ee4d (the code was right; red with broken code) |
| F-20 | Medium | high | no | test quality | cmd/wanonymizer/core_values_test.go:242 | missing-ac-test: no test has a row that must go and whose value is empty | fixed in 639ee4d (the code was right; red with broken code) |
| F-21 | Low | high | no | documentation quality, data/API contract, spec/intent | README.md:92 | doc-unclear: small mistakes in the README: what the `check` line counts, the stop at too many names, `does not name its key`, the invented logins, the address of the site, the colors, the first build, the example with `copy.sql`, character sets such as gbk, and four facts about the JSON | fixed in e681c7c |
| F-22 | Low | high | no | documentation quality, data/API contract | packs/wordpress.yaml:5 | doc-wrong: small mistakes in the comment about the format: the names `users` and `options` have a meaning, a digit can stay at its place, `serialized` is only for a key, other forms of `url` and `browser`, letter case, and the columns that must be in `match` | fixed in 4401d62 |
| F-23 | Low | high | no | documentation quality | testsites/README.md:333 | doc-unclear: the steps for a new media field leave out the list in the tests, and the step for a new name does not fit comment types and post types | fixed in e681c7c |
| F-24 | Low | high | no | documentation quality, test quality | .specstral/architecture.md:41 | doc-wrong: two lines in `architecture.md` and one in `testing.md` are wrong or not complete: equal replacements, the license file, and the second fuzz test of the reader | fixed in the close commit |
| F-25 | Low | high | no | test quality | cmd/wanonymizer/report_file_test.go:391 | missing-ac-test: no test has the reasons of a refused report, `[]` in the JSON, an empty `NO_COLOR` in a terminal, 10 keys with `keep`, an empty `where`, a missing table in `expected changes`, and the line of a wrong row in a table with rules | fixed in 639ee4d, 8facedd, and 4401d62 (the code was right; red with broken code) |
| F-26 | Low | high | no | correctness | cmd/sitecheck/changes.go:80 | edge-path: an entry of `changes.json` with `"where": null` is for each row | fixed in 8facedd (red: `null` is accepted) |
| F-27 | Low | high | no | spec/intent | packs/wordpress.yaml:562 | ac-not-met: `{taxonomy}_children` and `default_term_{taxonomy}` have no rule, so the report names options of WordPress itself | listed: the patterns of 4401d62 also hid options of plugins (F-49), and a line about a harmless option is the smaller harm |
| F-28 | Low | high | no | security | packs/wordpress.yaml:468 | sensitive-data-exposure: `recently_edited` holds full server paths, which can have a login name in them | fixed in 4401d62 (red: the AC test of bbab349) |
| F-29 | Low | high | no | security | cmd/sitecheck/contents.go:189 | sensitive-data-exposure: the gap of F-01 also exists in the own code of `sitecheck` | fixed in 8facedd and 9c44eed (red: the number is shown, then 12 of 23 names) |
| F-30 | Low | medium | no | documentation quality | .gitignore:5 | doc-missing: git does not ignore the `report.json` of the README example | fixed in e681c7c |
| F-31 | Low | medium | no | simplicity | testsites/core/record/secrets.php:14 | speculative-option: the parameter `$open` is `null` in each call | fixed in 4401d62 |
| F-32 | Low | medium | no | performance | cmd/sitecheck/contents.go:86 | unbounded-read: the check `expected changes` keeps a hash of each cell of both databases in memory. A real export of 3.5 GB would need about 36 GB | listed: a fact for M-009 |
| F-33 | Low | high | no | simplicity | internal/dump/rows.go:185 | speculative-option: `dump.Copy` without rules is used only by tests | listed |
| F-34 | Low | high | no | simplicity | cmd/sitecheck/changes.go:220 | duplicate-logic: a missing table or column fails both `structure` and `expected changes` | listed |
| F-35 | Low | medium | no | simplicity | internal/packs/run.go:319 | unneeded-code: the code for a value that is serialized two times could be replaced by making it empty | listed (+9 more Low) |
| F-36 | Medium | high | no | security | cmd/wanonymizer/report_forms_test.go:21 | missing-ac-test: no test sees that the text on stderr escapes control characters in the names of columns, changed and kept tables, and other objects | fixed in 639ee4d (the code was right; red with broken code) |
| F-37 | Low | medium | no | security | cmd/wanonymizer/comment_addresses_test.go:64 | sensitive-data-exposure: a test makes 2,000 IPv4 addresses outside the ranges for documentation | fixed in bbab349 |
| F-38 | Low | high | no | test quality | testsites/core/planted.json:1141 | missing-ac-test: each planted value in the title and the caption of the photo has an open mark, so no value tests these two rules in `make sites` | fixed in 4401d62 (red: the AC test of bbab349) |
| F-39 | Low | high | no | test quality | testsites/core/fill/media.php:238 | missing-ac-test: the site stores the audio file in another way than an upload in the admin pages, which also copies the title, album, and artist into the texts of the post | listed: a fact for M-005; the README names it |
| F-40 | Low | medium | no | test quality | testsites/core/harmless.json:196 | missing-ac-test: the media data of the photo has no harmless value, so its loss fails no check. It is the gap of F-13 in another cell | listed: an AC test empties this cell on purpose, and `make check` compares each part of it |
| F-41 | Low | high | no | test quality | testsites/core/planted.json:1905 | missing-ac-test: `setting.rss_link` also stands in a cached feed, and the list does not name this place | fixed in 4401d62 |
| F-42 | Medium | high | no | correctness | cmd/wanonymizer/core_values_test.go:217 | wrong-result: three cases of the AC-01 test pass when the tool does not change `first_name`, `nickname`, or `mailserver_login`, because the old value already has the wanted form | fixed in bbab349 (red on a pack that keeps the three values) |
| F-43 | Medium | high | no | correctness | cmd/wanonymizer/php_reads_values_test.go:64 | edge-path: PHP never reads a new serialized value with an accent, although AC-04 names this case | fixed in bbab349 (the code was right) |
| F-44 | Low | high | no | correctness | cmd/wanonymizer/core_rules_test.go:371 | wrong-result: the compare of serialized values does not see a lost empty list, another class, or another type of a key | fixed in bbab349 |
| F-45 | Low | high | no | correctness | cmd/wanonymizer/core_rules_test.go:331 | wrong-result: the check of a browser over all dumps accepts an empty text for a known browser | fixed in bbab349 |
| F-46 | Low | high | yes | correctness | cmd/wanonymizer/dump_reader_test.go:362 | wrong-result: the helper that looks for a word that stays does not see the old word with one more letter | fixed in bbab349 |
| F-47 | Low | medium | no | correctness | cmd/wanonymizer/emptied_tables_import_test.go:13 | edge-path: the import test leaves out the old dump `mysqldump-replace-latin1` and does not say why | fixed in bbab349 (both servers import it) |
| F-48 | Medium | high | no | security | internal/replace/replace.go | sensitive-data-exposure: a post password of only signs, such as `!!!`, stays as it is, because the new rule `password` changes only words and digits | fixed in 463688a and 9c44eed (red: the AC tests of bc768d8), D-18 |
| F-49 | Medium | high | no | security | packs/wordpress.yaml:596 | sensitive-data-exposure: the pattern `*_children` also fits options of plugins, which then stay with no word in the report | fixed in 9c44eed (red: 2 of 2 cases: the option is not named) |
| F-50 | Medium | high | no | security | internal/report/names.go:14 | sensitive-data-exposure: a hardware address that touches a word with no sign between them is shown when its part there has no digit, such as `sensorcd:ab:12:ef:ab:cd`. The same is true for some short IPv6 addresses, such as `acme_2a02::abseen`. Fix round 2 brought this in | accepted: no known plugin makes such a name, WordPress itself does not, and the new dump is not affected. Known limit in the README (e33a1d9) |
| F-51 | Low | high | no | correctness | internal/report/names.go:50 | edge-path: one option or key name of 62 MB with many short parts needs about 2.8 GB of memory. Only a dump made on purpose has this | listed: by the stop rule, no WordPress column has room for such a name. Known limit in the README (e33a1d9) |
| F-52 | Low | high | no | spec/intent | README.md:108 | ac-not-met: the report shows an IPv6 or hardware address in full when it has no digit at all, such as `acme_face::cafe`, and the README did not name this case | fixed in bbb3eec: known limit in the README, as for F-50 |
| F-53 | Low | high | yes | test quality | cmd/wanonymizer/dump_reader_test.go:375 | wrong-result: `TestSevenColumnsOfEachUserAreChangedInEachDump` fails by chance about once in 13,000 runs (calculated), when an invented word equals another word of the same old value. GitHub run 53284854044 had this: `hina@kotori-mail.test` became `kotori@example.com`. It is no leak: in a run with 20 million keys, this word came up 43 times, and about 39 are expected for each word of six letters | listed: very rare, and a change would make the test less strict. Run the failed check again when the message names an invented word like this one |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | The pack format has a ninth rule, `password`, and `post_password` uses it. Its words have nothing in common with the words of other values (replaces M-004.D-06 in the number of rules) | The user's choice. With the rule `name`, a reader could compare the public names of the live site with the copy, and find a password that is made of them (F-10) | Keep it as a known limit |
| D-16 | For a dump with two or more databases, the text shows `shop.wp_options`, and the JSON entries have the field `database` (adds to the contract of M-004.D-07) | The user's choice. Without it, two sites look the same in the report (F-06), and the JSON has no release yet | Keep it as a known limit |

## Not added

- A way to keep the value of an option only when it holds just numbers, for names such as `genre_children`: it needs a tenth rule, and the price without it is one harmless line in the report (F-27, F-49).
- A check that compares the license text of Go with the one in `THIRD_PARTY_LICENSES`: a person looks at it when the Go version changes, as `architecture.md` says.
- The notices of single files in the source of Go, such as `memmove` for amd64: the release files hold only the main license of Go.
- The very old option `mods_<theme name>`: WordPress moves it to `theme_mods_*`, and the report names it.
- A planted value for the audio file as the admin pages store it: F-39, a fact for M-005.

## UAT log

- accepted: 2027-01-02

## Learnings

- M-005: at a normal upload, WordPress copies the title, album, and artist of an audio file into the title and text of the media page (F-39). An artist is no user or commenter, so the first pass must also collect the values of the media fields, or this stays a known limit.
- M-006: `delete_blog_hash` is a secret that WordPress writes into `options` only in a network, and it has no rule. A network with more than about 11,100 sites stops with `unknown statement`, and with `--report`, about 4,000 sites need 1 GB of memory (F-11). The pack does not know the prefix of a table, so patterns such as `*capabilities` also fit keys of plugins.
- M-009: the check `expected changes` keeps a hash of each cell in memory, about 36 GB for a real export of 3.5 GB (F-32). The list of replacements passes 1 GB at about 29 million different values, by a calculation.
- The tests of `cmd/wanonymizer` build the program in a second command. To try broken code, set the overlay in the environment (`GOFLAGS=-overlay=<file>`). With `go test -overlay`, the test runs on the right code and passes for the wrong reason.
- Reviewers who broke the code on purpose found most of the missing tests, and a real WordPress in Docker showed what it stores in rare cases, such as the error text of a feed.
