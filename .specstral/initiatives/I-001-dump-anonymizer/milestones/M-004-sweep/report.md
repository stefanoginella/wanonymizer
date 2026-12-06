---
id: M-004
changelog:
  - "Changed: the rows of tables and keys that no rule names, the columns that a pack does not name, and the values that a rule keeps (post content, kept options and meta) are now kept and swept, instead of removed or kept unchecked: emails, phone numbers, public IP addresses, provider keys and tokens, whole values of known users, and fields whose name holds a hint word are replaced or emptied, and every other byte stays."
  - "Added: the sweep reads inside PHP-serialized and JSON values, their keys included, and keeps their lengths and escapes valid; a value that cannot be read is emptied and counted."
  - "Added: `--strict` removes what no rule names: the rows of tables and keys without a rule, and the strings, hex, and bit values of columns that no pack names."
  - "Added: UNIQUE and PRIMARY KEY columns keep distinct values after the sweep, so the output still imports."
  - "Added: the report lists each swept table, key, and column with the values that each detector changed, the `--strict` counts, and what the sweep does not find."
  - "Added: release archives and packages ship THIRD_PARTY_NOTICES with the licenses of the code built into the binary."
---

## Summary

M-004 (feature, strict, uat: yes) builds the sweep: `internal/sweep` (emails, phones on nyaruka/phonenumbers, public IPs, Betterleaks fixed-prefix tokens plus a `whsec_` rule, known users, name hints), the string-leaf and key walk of serialized and JSON values in `internal/rewrite`, the wiring in `internal/anonymize` (rows and keys without a rule kept and swept, unnamed columns and kept values swept, UNIQUE columns kept distinct), `--strict`, and the report sections. Tasks T-01 to T-13 are done (0d281f5..823f96d). AC-test commits: 54f97f9, 939602c (D-24), a58355d (D-25), fa387ef (D-28). Spec amendments D-24, D-25, D-27, D-28 were approved at gate 3; build decisions D-15 to D-33 are below.

The review found 76 findings, with each row's full text and evidence in [report-findings.md](report-findings.md). Two fix rounds (9d45ad8..b9f4ee9, f7bcef7..c17d246) closed the rest. Open blockers for `uat`: F-73 (a gate-3 question on keys under a secret hint, which an AC test keeps), F-75 and F-76 (the revised D-32 hint rule: settings whose last word is not a setting word take a hint, and an outer phone hint keeps nested names). AC-08 is the manual import check: `cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md`.

## Checklist

- [x] T-01: `internal/pseudo` replacement kinds for the sweep: same-shape phone (D-06) and the name-hint kinds (0d281f5: `Generator.Phone(orig, country)`; name kinds reuse FirstName, LastName, Name; pseudo tests pass under -race, vet and lint clean; later-task AC tests still red)
- [x] T-02: `internal/sweep` email, IP, and token detectors (Betterleaks v1.10.1 generator, patterns, MIT notice) and the name-hint list (809865b: 229 Betterleaks rules kept, 0 dropped for RE2; sweep tests pass but the phone test (T-03); vet, lint, deps, tidy, build clean outside internal/rewrite (T-04))
- [x] T-03: phone detector on `nyaruka/phonenumbers/v2` (D-05) with its region list; `make check` with the D-08 deny check (d9b8fb5: phonenumbers v2.1.0 and protobuf v1.36.11; every AC-02 and AC-04 sweep test passes; gofmt, tidy, build, the D-08 deny check on 6 targets and the host pass; vet and lint clean outside internal/rewrite (T-04); stripped binary +3.3 MB)
- [x] T-04: `internal/rewrite` string-leaf walk for serialized and JSON values, with a fuzz target (c806159: `rewrite.Walk`, `rewrite.WalkJSON`; rewrite tests pass under -race; fuzz by hand 2 min each: walk 49.9M, keep 45.3M, read-back 98.3M execs, no failure; gofmt, vet, lint, tidy, build, deps clean)
- [x] T-05: wire the sweep into `internal/anonymize` (kept rows, unnamed columns, kept values, known users, unreadable values, length cut) (79008a1, d2c9368, 840bd17, 162d67a, 49aad1b: every golden template matches but one cell that T-10 fixes; make fmt, vet, lint, tidy, build, deps clean; cmd tests still red wait on T-06, T-07, T-08, T-10)
- [x] T-10: the M-003 unnamed-column regression test to the swept result (D-01, D-24); the email and IP hints stay as built (D-18) (772b3f3: the test passes at HEAD with no production change; gofmt, vet, lint clean; T-07 keeps `acme_owner_email` named in the text block of `wp_options` and in `swept_columns`)
- [x] T-11: faster phone detector: the matcher on windows around digit runs only (21bd997: same matches as before on 111,105 fixture cases and 4.3M generated strings, 0 differences; sweep.Value on phone-dense rows 0.22 to 1.15 MB/s (170 B), 0.29 to 1.29 MB/s (1 KB); make check passes)
- [x] T-06: `--strict` (D-02) in the CLI and the engine (6874ea4: strict golden tests and `--help` pass in all 8 runs; fmt, vet, lint, tidy, build, deps clean; strict report assertions wait on T-07)
- [x] T-07: `internal/report` swept and strict sections, the `swept` class, the new not-checked lines (07c030c: `go test -race ./...` passes but the 64 MB memory test (T-08); make check steps clean on 6 targets and the host)
- [x] T-08: golden dumps and templates, plugin canaries, memory tests at 128 MB (D-14), swept-table memory test, throughput (D-13) (templates and canaries in 54f97f9, memory tests in a58355d; 7ec69db: `TestAnonymizeSweepsALargePluginTableInBoundedMemory`, 144 MB swept table, peak heap 15 MB, 5.4 s, skipped under -short and -race (112 s under race); make check passes; throughput in `## Learnings`)
- [x] T-12: skip the phone matcher for ISO dates and datetimes inside text (bd0e8aa: 0 differences against ab6af8b on 5,633,805 inputs; 1 GB mix 5.4 to 13.9 MiB/s; make check passes)
- [x] T-09: README, `architecture.md`, `testing.md`, `glossary.md` (c17202c: README sweep, name hints, --strict, limits, speed and memory, report; root help; Betterleaks notice in the 6 archives (goreleaser check and make snapshot pass); architecture.md, testing.md, glossary.md by the session; make check passes)
- [x] T-13: `packs/core.yaml` comments; third-party license notices in the archives and the .deb and .rpm packages (9649370, 6797237: comments only in the pack; THIRD_PARTY_NOTICES in the 6 archives and the 2 .deb and 2 .rpm packages, byte-equal in a snapshot; CI archive-file check updated; make check, goreleaser check, make snapshot pass)
- [x] review (lenses: spec/intent, correctness, security, simplicity, test quality, performance, data/API contract, documentation quality, each with a follow-up reviewer on its unread files; skipped: UI/a11y: no UI, agent instructions: no prompt or agent file changed; 2 fix rounds with re-reviews; open: F-73, F-75, F-76 in `## Blockers`)
- [x] verify (checker at 6fa0f59: make check exit 0; go test -race -count=1 ./... and go test -count=1 ./... with memory tests pass (peak heap 67, 30, 17 MB under 128 MB); DoD: goldens with canaries, README name-hint list equals NameHints(), --strict and report docs, THIRD_PARTY_NOTICES, pack comments; fuzz 60 s on 3 rewrite and 4 dump targets, no failure; specstral check 0 errors; AC-test commits 54f97f9 and fa387ef red as recorded, 939602c and a58355d green by design; visual check skipped: no UI; CI on draft PR #1 at aad0506 green (make check Linux, tests macOS and Windows, govulncheck, actionlint and zizmor, release dry run); note: packs/packs.go:122-124 still says an unnamed column is not checked, a Low left for the user)

## AC tests

- 54f97f9: go test -short ./... → 28 failing in cmd/wanonymizer (rows without a rule still removed, `-strict` not defined, report class still `not_checked`, `rows_removed_without_rule` > 0); internal/sweep has no non-test files; internal/rewrite: undefined `rewrite.Walk`, `rewrite.WalkJSON`
- 939602c: go test -race -run TestAnonymizePrefixGivesRulesOnlyToTheCoreTablesOfThatPrefix ./cmd/wanonymizer/ → green: the code already gives the hinted serialized `email` field of `wp_sitemeta` row 49 the email replacement (D-24, gate 3)
- a58355d: go test -race -run 'TestAnonymizeStreamsALargeDumpInBoundedMemory|TestAnonymizeFirstPassKeepsMemoryBounded' ./cmd/wanonymizer/ → green: T-01 to T-07 already keep and sweep rows without a rule under 128 MB (peak heap 63 MB and 27 MB; D-25, gate 3)
- fa387ef: go test -short -count=1 ./... → 11 failing, each a review decision not built yet (D-27 kept values vs known users, D-29 unique columns, D-30 whsec_, D-31 secret hints and nested strings, D-32 hint words at the end of a name, D-33 strict hex and bit literals); the review-gap tests (F-32, F-33, F-37, F-38, F-41 to F-51) green: the code already does what they check (D-28)

## Blockers

- F-75: the revised D-32 setting-word list is closed, so settings whose last word is not on it take the hint (WooCommerce endpoints emptied, `woocommerce_email_from_name` given an email, `REMOTE_ADDR` given an IP); open after fix round 2.
- F-76: a phone hint on an outer name outranks the name and address hints of nested fields, and names, cities, and streets there stay; open after fix round 2.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | correctness | internal/anonymize/anonymize.go:1409 | wrong-result | fixed in 44b238e |
| F-02 | High | high | no | spec/intent | internal/anonymize/sweep.go:88 | ac-not-met | fixed in 2810a36 |
| F-03 | High | high | no | security | internal/sweep/hints.go:113 | sensitive-data-exposure | fixed in 2810a36 |
| F-04 | High | high | no | data/API contract | internal/anonymize/anonymize.go:897 | contract-undocumented | fixed in 23a97a5, cda4827 |
| F-05 | High | high | no | security | internal/rewrite/walk.go:92 | sensitive-data-exposure | fixed in 98f99a8 |
| F-06 | Medium | high | no | spec/intent | internal/sweep/phone.go:352 | ac-not-met | fixed in d7c4acb |
| F-07 | Medium | high | no | spec/intent | internal/sweep/ip.go:45 | ac-not-met | fixed in d33ebb9 |
| F-08 | Medium | medium | no | spec/intent | internal/anonymize/anonymize.go:1567 | ac-not-met | fixed in 62eef91 |
| F-09 | Medium | medium | no | spec/intent | report.md:42 | ac-not-met | rejected |
| F-10 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:1126 | contract-undocumented | fixed in d12811e |
| F-11 | Medium | high | no | spec/intent | internal/anonymize/sweep.go:101 | edge-path | fixed in 5238fa5 |
| F-12 | Medium | high | no | correctness | internal/sweep/sweep.go:104 | edge-path | fixed in 57df4a9 |
| F-13 | Medium | medium | no | correctness | internal/sweep/hints.go:101 | wrong-result | fixed in 17fb0a5 |
| F-14 | Medium | medium | no | correctness | internal/sweep/ip.go:54 | wrong-result | fixed in d33ebb9 |
| F-15 | Medium | high | no | security | internal/sweep/ip.go:40 | sensitive-data-exposure | fixed in d33ebb9 |
| F-16 | Medium | high | no | security | internal/sweep/sweep.go:334 | sensitive-data-exposure | fixed in c0bbe71 |
| F-17 | Medium | high | no | security | internal/sweep/token.go:68 | sensitive-data-exposure | fixed in 5c79910 |
| F-18 | Medium | high | no | security | internal/anonymize/anonymize.go:1499 | sensitive-data-exposure | fixed in 1e635c4 |
| F-19 | Medium | high | no | security | internal/anonymize/anonymize.go:656 | insecure-default | fixed in f77c6ea, 2810a36 |
| F-20 | Medium | high | no | performance | internal/sweep/phone.go:99 | quadratic | fixed in f0c6f75 |
| F-21 | Medium | high | no | performance | internal/sweep/ip.go:51 | quadratic | fixed in d33ebb9 |
| F-22 | Medium | high | no | performance | internal/report/report.go:908 | quadratic | fixed in 9dfd707 |
| F-23 | Medium | high | no | data/API contract | internal/sweep/hints.go:11 | breaking-change | fixed in 1b48586 |
| F-24 | Medium | high | no | data/API contract | internal/sweep/sweep.go:312 | breaking-change | fixed in 1b48586 |
| F-25 | Medium | high | no | data/API contract | internal/pseudo/phone.go:37 | breaking-change | fixed in 1b48586 |
| F-26 | Medium | high | no | documentation quality | README.md:738 | doc-wrong | fixed in 4bb8fa0 |
| F-27 | Medium | high | no | documentation quality | README.md:956 | doc-wrong | fixed in 98ad963 |
| F-28 | Medium | high | no | documentation quality | THIRD_PARTY_NOTICES:37 | doc-wrong | fixed in 17fb838 |
| F-29 | Medium | high | no | documentation quality | scripts/gen-token-patterns.py:61 | ac-not-met | fixed in 870c96a |
| F-30 | Medium | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md:31 | doc-wrong | fixed in fa387ef |
| F-31 | Medium | high | no | spec/intent | internal/sweep/tokens_gen.go:223 | ac-not-met | fixed in 6b19bb0 |
| F-32 | Medium | high | no | spec/intent | cmd/wanonymizer/core_test.go:99 | plan-drift | fixed in fa387ef |
| F-33 | Medium | high | no | spec/intent | cmd/wanonymizer/testdata/wp-single-7.1.sql:400 | plan-drift | fixed in fa387ef |
| F-34 | Medium | high | no | correctness | internal/sweep/tokens_gen.go:199 | edge-path | fixed in 5c79910 |
| F-35 | Medium | high | no | security | internal/report/report.go:637 | sensitive-data-exposure | fixed in 00b6800 |
| F-36 | Medium | high | no | security | internal/report/report.go:71 | sensitive-data-exposure | rejected |
| F-37 | Medium | high | no | test quality | cmd/wanonymizer/testdata/mysqldump-8.4.prefix-wp2.want.sql:129 | tautological-assertion | fixed in fa387ef |
| F-38 | Medium | high | no | test quality | cmd/wanonymizer/core_report_test.go:136 | missing-ac-test | fixed in fa387ef |
| F-39 | Medium | high | no | test quality | cmd/wanonymizer/swept_memory_test.go:43 | skip-marker | fixed in abce1ee |
| F-40 | Medium | high | no | test quality | cmd/wanonymizer/edge_cases_test.go:214 | missing-ac-test | rejected |
| F-41 | Medium | high | no | test quality | cmd/wanonymizer/helpers_test.go:500 | missing-ac-test | fixed in fa387ef |
| F-42 | Medium | high | no | test quality | internal/sweep/sweep_test.go:293 | shape-only-assertion | fixed in fa387ef |
| F-43 | Medium | high | no | test quality | internal/sweep/sweep.go:257 | missing-ac-test | fixed in fa387ef |
| F-44 | Medium | high | no | test quality | internal/sweep/sweep_test.go:263 | missing-ac-test | fixed in fa387ef |
| F-45 | Medium | high | no | test quality | internal/anonymize/sweep.go:63 | missing-ac-test | fixed in fa387ef |
| F-46 | Medium | high | no | test quality | internal/rewrite/json.go:388 | missing-ac-test | fixed in fa387ef |
| F-47 | Medium | high | no | test quality | internal/anonymize/anonymize.go:1017 | missing-ac-test | fixed in fa387ef |
| F-48 | Medium | high | no | test quality | internal/sweep/ip.go:55 | missing-ac-test | fixed in fa387ef |
| F-49 | Medium | high | no | test quality | internal/sweep/sweep.go:178 | missing-ac-test | fixed in fa387ef |
| F-50 | Medium | high | no | test quality | internal/sweep/sweep.go:304 | missing-ac-test | fixed in fa387ef |
| F-51 | Medium | high | no | test quality | cmd/wanonymizer/testdata/mysqldump-replace-latin1.want.sql:74 | missing-ac-test | fixed in fa387ef |
| F-52 | Low | high | no | documentation quality | README.md:672 | doc-wrong | fixed in 46a6a5e |
| F-53 | Low | high | no | documentation quality | README.md:825 | doc-wrong | fixed in 46a6a5e |
| F-54 | Low | high | no | documentation quality | README.md:833 | doc-missing | fixed in 46a6a5e |
| F-55 | Low | high | no | documentation quality | README.md:1038 | doc-wrong | fixed in 46a6a5e |
| F-56 | Low | high | no | documentation quality | README.md:919 | doc-wrong | fixed in 46a6a5e |
| F-57 | Low | high | no | documentation quality | .specstral/architecture.md:31 | doc-unclear | fixed in c4deee1 |
| F-58 | Low | high | no | simplicity | internal/anonymize/anonymize.go:417 | naming | fixed in 46a6a5e |
| F-59 | Low | medium | no | security | internal/anonymize/sweep.go:27 | sensitive-data-exposure | fixed in 73ecdd3 |
| F-60 | Low | medium | no | security | internal/sweep/email.go:14 | sensitive-data-exposure | fixed in b5cd6c6 |
| F-61 | Low | high | yes | security | internal/report/report.go:469 | sensitive-data-exposure | listed |
| F-62 | Low | medium | no | data/API contract | internal/anonymize/anonymize.go:698 | breaking-change | listed |
| F-63 | Low | high | no | simplicity | cmd/wanonymizer/swept_memory_test.go:157 | duplicate-logic | listed |
| F-64 | Low | medium | no | simplicity | internal/anonymize/sweep.go:106 | duplicate-logic | listed |
| F-65 | Low | low | no | simplicity | internal/sweep/token.go:79 | unneeded-code | listed |
| F-66 | High | high | no | security | internal/sweep/hints.go:123 | sensitive-data-exposure | fixed in 71974d1 |
| F-67 | Medium | high | no | security | internal/sweep/ip.go:76 | sensitive-data-exposure | fixed in 7bfc608 |
| F-68 | Medium | high | no | security | internal/sweep/sweep.go:197 | sensitive-data-exposure | fixed in a67eee7 |
| F-69 | Medium | medium | no | security | scripts/gen-token-patterns.py:104 | sensitive-data-exposure | rejected |
| F-70 | Medium | high | yes | security | internal/rewrite/walk.go:163 | sensitive-data-exposure | fixed in 30432c2 |
| F-71 | Medium | high | no | correctness | internal/sweep/hints.go:75 | regression | fixed in 71974d1 |
| F-72 | Medium | high | no | correctness | internal/sweep/token.go:97 | edge-path | fixed in 4c57859 |
| F-73 | Medium | medium | no | security | internal/anonymize/sweep.go:173 | sensitive-data-exposure | accepted: D-34, keys under a secret hint are field names and stay; the value detectors still cut a token, email, or IP key (F-05); the user's choice in uat, 2026-12-06 |
| F-74 | Medium | medium | no | correctness | internal/sweep/sweep.go:328 | edge-path | fixed in 121f95d |
| F-75 | Medium | high | no | correctness | internal/sweep/hints.go:136 | regression | blocker |
| F-76 | Medium | high | no | security | internal/sweep/hints.go:141 | sensitive-data-exposure | blocker |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | Name hints (D-04) apply only to names that no rule names: unnamed columns, keys without a rule, and fields inside swept values; a value that a rule keeps is swept by the value detectors only | Kept core settings such as `require_name_email`, `admin_email_lifespan`, and `welcome_email` hold no personal data under their hint word, and a hint replacement breaks them (AC-08, M-003 kept values) | Hints on every swept name: WordPress settings break |
| D-16 | The bare word `key` is not a hint; `api_key` and the other key compounds of D-04 are | `meta_key`, `cache_key`, and `option_name` style columns hold names, not secrets | `key` as a hint: every meta and cache key emptied |
| D-17 | "Fixed-prefix" (D-11) leaves out Betterleaks' semi-generic rules (a provider word, then `=`, then a value: 185 rules), the `skipReport` rules (43), the generic rules (4), and the rules of one file type (4); 229 rules are kept; review round 1 (F-29, 870c96a) also left out the rules that find a value by a provider word before it, leaving 220, plus the project-owned `whsec_` rule of D-30 | The name hints of D-04 cover a value found by its name, and an assignment shape matches config text in post content | Keep the semi-generic rules: more hits on plain text |
| D-18 | An email- or IP-hinted field gets the hint's replacement whatever its value, a D-10 email and a D-07 kept address (`127.0.0.1`) included (spec D-24) | AC-04: a hint replaces "whatever its value"; IP-named plugin fields mostly hold visitor addresses | Keep D-10 emails and D-07 addresses under a hint too: 8 AC tests break (gate 3, the user chose the hints, 2026-12-05) |
| D-19 | The hint list adds `your_name` (Contact Form 7's default field) and `tel`, and `license_key` as a secret | Within the D-04 kinds: a full name, a phone, and a key; AC-08 asks for keys emptied | Only the words of D-04: CF7 names and license keys stay |
| D-20 | The phone matcher stays at VALID (D-05) with a post-filter: 7 or more digits; not inside a longer letter or digit run; a number without `+` is no bare digit run and is grouped as its region writes it (EXACT_GROUPING, or STRICT_GROUPING with the region's first group on its own); overlapping matches: the longest wins | At VALID alone, India's metadata matches 2024–2026 Unix timestamps and Spain's matches ZIP+4 `90210-1234`, which AC-02 keeps | Leniency STRICT_GROUPING: a departure from D-05, and it still matches `90210-1234` |
| D-21 | Withdrawn at gate 3 (2026-12-06, F-08): the fields that no rule names inside a value that rules rewrite field by field (`_wp_attachment_metadata`) are swept after the rewrite, only those no rule touched, as D-01 says | The user's choice: file names and plugin fields there can hold emails | Keep D-21 as a departure from D-01 |
| D-22 | A whole MySQL date, datetime, or time value is not swept, and a digits-only part skips the phone matcher; the known-user index holds a SHA-256 of each lower-cased value, and a value longer than the longest indexed one is not looked up | The matcher ran 15 regions over each datetime (446 s for the first-pass memory test); the index then grows with the number of users only | Match every value: 10-minute test timeouts, and memory that grows with long display names |
| D-23 | In `sweep.Value`, secret and address hints empty first, then known users, then the other hints, then the detectors; a value that a hint changes counts under each detector that finds something in it, and as a name hint only when none does | AC-07 pins `acme_ip_log` (`8.8.4.4`) as one IP change | Count every hinted change as a name hint |
| D-26 | Replaces M-004.D-14: memory grows with each distinct email that the sweep replaces (about 590 B of heap each, stored so that equal addresses get equal replacements with no clash); the 128 MB ceiling holds for the memory tests, whose swept-table test draws its emails from a fixed pool; the README and the testing.md risk row name the growth | The user's choice at gate 3 (2026-12-05): the no-clash rule of the email replacement stays for every email | B: swept emails made from the run key with no stored entry (memory flat, rare clashes); C: the tables in a temporary file (I/O, and originals on disk) |
| D-29 | Replaces M-004.D-07 for UNIQUE and PRIMARY KEY columns: the sweep reads the keys of each CREATE TABLE; in such a column a secret or address hint writes a distinct filler per original, phone and IP replacements are redrawn on a clash, and past the 768 documentation IPv4 addresses the extra ones come from `198.18.0.0/15` (non-routable benchmarking range) | The user's choice at gate 3 (2026-12-06, F-23 to F-25): duplicate keys fail the import of AC-08 | Document the limit only |
| D-30 | Replaces M-004.D-11 in part: one project-owned rule finds Stripe `whsec_` webhook secrets beside the generated Betterleaks patterns | The user's choice at gate 3 (2026-12-06, F-31): D-08 names `whsec_`, and Betterleaks' fixed-prefix rules have none | Drop `whsec_` from what the sweep promises |
| D-31 | The secret hints add `pass`, plurals (`passwords`, `tokens`, `secrets`, `api_keys`), one-word compounds (`apitoken`, `secretkey`, `accesstoken`), and key compounds (`mail_key`, `encryption_key`, `auth_key`); a hint on a column, key, or field covers every string under it (F-02, F-03) | AC-04 and AC-08 (keys and passwords empty): WP Mail SMTP keeps `smtp.pass` and `wp_mail_smtp_mail_key`; `user_pass` of another prefix's users table is emptied too, which makes the help's "no password works" true (F-19) | The D-04 words only |
| D-32 | A name hint matches its words anywhere in the name, unless the name's last word names a setting (a fixed list: type, enabled, disabled, color, colour, label, template, subject, heading, format, mode, style, position, size, width, height, font, …), so `email_type`, `geo_ip_enabled`, `email_base_color`, `secret_question_label` keep their values while `secret_key`, `address_line_1`, `phone_mobile`, `woocommerce_email_from_address` keep their hints | F-13: setting names replaced flags and choices; F-66, F-71: the first form (hint words must end the name, fix round 1) dropped secret, address, and email names | Hint words must end the name (fix round 1); whole words anywhere (plan Approach) |
| D-33 | With `--strict`, hex and bit literals in a column that the pack does not name are emptied too | F-18: D-02 lets through nothing without a rule, and a blob written as hex holds text | Keep them as the sweep does (Scope: only string values are swept) |
| D-34 | Replaces M-004.D-31 in part: under a secret hint, the keys of a serialized array and the property names of a JSON object or a serialized object keep their names, and only the value detectors run on them (F-05); every string value under the hint is still emptied; the README names the limit | The user's choice in uat (2026-12-06, F-73): such keys are field names (`live`, `smtp`, `user_tokens`), emptying them makes keys clash and changes the structure that AC-05 keeps, and a token, email, or IP used as a key is still cut | Empty every key under a secret hint (a spec and AC-test change); empty only keys that look like data (a guess) |

## Learnings

- D-13 throughput on a generated ~1 GB dump (FILE, `-o`, 3 runs, median, this machine): before the sweep (aaf00f9) 218 MB/s, 47.8 MB RSS; before T-11 3.99 MB/s, 301.6 MB RSS; at 7ec69db 3.92 MiB/s and 424.7 MB RSS with ISO dates in post text, 16.2 MiB/s with word dates (23.1 MiB/s without the 210 MB plugin table of 402,634 distinct emails and phones). Each phone-like span, and each ISO date inside text, costs about 140 µs in the phone matcher; plain text sweeps at about 280 MB/s. At bd0e8aa (T-12), on a 1,032,062,089-byte dump of the same mix with ISO dates in every post paragraph: 13.87 MiB/s and 559.6 MB peak RSS (ab6af8b on the same dump: 5.42 MiB/s); without the plugin table's rows 18.34 MiB/s and 183.3 MB. Date ranges, dotted dates, 6-digit time fractions, and a date after `(`, `[`, or `+` still go through the matcher.
- Name-hint rules for plugin settings regressed twice in the fix rounds (F-66, F-71, F-75, F-76): a list of real plugin option names (WooCommerce, WPForms, Ninja Forms, FluentSMTP, WP Mail SMTP) as test cases would have caught each one before review.
