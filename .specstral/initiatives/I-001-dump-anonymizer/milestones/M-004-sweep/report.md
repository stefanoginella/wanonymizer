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

The review found 76 findings, with each row's full text and evidence in [report-findings.md](report-findings.md). Two fix rounds (9d45ad8..b9f4ee9, f7bcef7..c17d246) closed the rest. Open blockers for `uat`: F-73 (a gate-3 question on keys under a secret hint, which an AC test keeps), F-75 and F-76 (the revised D-32 hint rule: settings whose last word is not a setting word take a hint, and an outer phone hint keeps nested names). AC-08 is the manual import check: `cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md`. In `uat` (2026-12-06) the user decided the blockers in rounds (D-34 to D-39); four uat fix rounds (68224d4..bcad21e) closed F-75 to F-86 (D-38 withdrawn); see `## UAT log`; the user accepted M-004 on 2026-12-07. AC-08 ran in the session on ddev (WordPress 7.1, MariaDB 11.8, CF7 6.2.6 with Flamingo 2.6.4, WP Mail SMTP 4.10.5, synthetic data) and passed every step at 2eadb4d, 5adbf6a, and bcad21e; Flamingo's submitter names stay outside hinted fields (B-007).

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
| F-75 | Medium | high | no | correctness | internal/sweep/hints.go:136 | regression | fixed in f78d483 (red: 4 failing: endpoints emptied, from_name given an email, REMOTE_ADDR given an IP) |
| F-76 | Medium | high | no | security | internal/sweep/hints.go:141 | sensitive-data-exposure | fixed in df261ab (red: 7 failing: first_name, last_name, city, street kept under acme_phone_book; inner kinds lost under email, IP, first-name hints) |
| F-77 | Medium | high | no | correctness | internal/sweep/hints.go:179 | regression | fixed in 5b8dd0f (red: 5 failing: force_from_email and prevent_sender_email_override given emails, generate_password and default_customer_address emptied, validation-email given an email) |
| F-78 | Medium | high | no | security | internal/sweep/hints.go:166 | sensitive-data-exposure | rejected: the field's own hinted name decides (spec.md:46 "whose name is on the README's name-hint list holds that kind's replacement"; README.md:847-848 "unless a nearer name holds a hint of its own"); the kept digitless value is F-81 |
| F-79 | Medium | high | no | security | internal/sweep/hints.go:194 | sensitive-data-exposure | fixed in c30e656, 5adbf6a (red: 11 failing: hide_my_site_password, default_api_key, default_address, api_key_override and the others kept; D-37) |
| F-80 | Medium | medium | no | security | internal/sweep/hints.go:114 | sensitive-data-exposure | fixed in c30e656 (red: the same test: api_key_override, smtp_password_override, secret_key_only, license_key_force kept; D-37) |
| F-81 | Medium | high | no | spec/intent | internal/sweep/sweep.go:263 | ac-not-met | accepted: a phone hint replaces only the digits of a value (D-06), so a value with no digit stays and flags such as "on" under a `phone` key are kept; the README names the limit (187c750); the user's choice in uat, 2026-12-06 |
| F-82 | Medium | high | no | correctness | internal/sweep/hints.go:181 | wrong-result | accepted: the D-38 stop that fixed it (4fcf6c9) was reverted for F-85 (3d6e12e); a setting text nested under a hinted field name takes the hint until M-008 names those fields, and the README names the limit; the user's choice in uat, 2026-12-06 |
| F-83 | Medium | medium | no | correctness | internal/sweep/hints.go:73 | edge-path | accepted: D-39, name hints apply inside kept values; form merge tags under a hinted name wait for M-008; the README names the limit (187c750); the user's choice in uat, 2026-12-06 |
| F-84 | Medium | low | no | verifier | internal/anonymize/sweep.go:165 | wrong-result | accepted: D-39 (the user's choice in uat, 2026-12-06) |
| F-85 | Medium | high | no | security | internal/sweep/hints.go:192 | sensitive-data-exposure | fixed in 3d6e12e (red: 8 failing: names and street parts under billing_address, to_address, an email list, and default/label keys kept; D-38 withdrawn) |
| F-86 | Medium | high | no | correctness | internal/sweep/hints.go:206 | wrong-result | fixed in bcad21e (red: 7 failing: hide_email_address "yes" given an email, show_ip_address "yes" an IP; D-37) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | Name hints (D-04) apply only to names that no rule names: unnamed columns, keys without a rule, and fields … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-16 | The bare word `key` is not a hint; `api_key` and the other key compounds of D-04 are | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-17 | "Fixed-prefix" (D-11) leaves out Betterleaks' semi-generic rules (a provider word, then `=`, then a value … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-18 | An email- or IP-hinted field gets the hint's replacement whatever its value, a D-10 email and a D-07 kept … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-19 | The hint list adds `your_name` (Contact Form 7's default field) and `tel`, and `license_key` as a secret | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-20 | The phone matcher stays at VALID (D-05) with a post-filter: 7 or more digits; not inside a longer letter or … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-21 | Withdrawn at gate 3 (2026-12-06, F-08): the fields that no rule names inside a value that rules rewrite field … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-22 | A whole MySQL date, datetime, or time value is not swept, and a digits-only part skips the phone matcher; the … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-23 | In `sweep.Value`, secret and address hints empty first, then known users, then the other hints, then the … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-26 | Replaces M-004.D-14: memory grows with each distinct email that the sweep replaces (about 590 B of heap each … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-29 | Replaces M-004.D-07 for UNIQUE and PRIMARY KEY columns: the sweep reads the keys of each CREATE TABLE; in … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-30 | Replaces M-004.D-11 in part: one project-owned rule finds Stripe `whsec_` webhook secrets beside the … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-31 | The secret hints add `pass`, plurals (`passwords`, `tokens`, `secrets`, `api_keys`), one-word compounds … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-32 | A name hint matches its words anywhere in the name, unless the name's last word names a setting (a fixed … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-33 | With `--strict`, hex and bit literals in a column that the pack does not name are emptied too | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-34 | Replaces M-004.D-31 in part: under a secret hint, the keys of a serialized array and the property names of a … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-35 | Replaces M-004.D-32 in part: the ending setting words add endpoint, name, id, page, notifications, origins … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-36 | Replaces the first-kind-of-the-list rule of D-31's path walk: inside a nested value, the nearest name with a … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-37 | Replaces M-004.D-35 in part: the lead words and the endings override, force, only mark a setting only for a name … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-38 | Withdrawn in uat (2026-12-06, F-85, 3d6e12e): an inner setting name no longer stops an outer hint; D-36 holds … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |
| D-39 | Replaces M-004.D-15 in part: the fields inside a value that a rule keeps (post_content, kept options, `signups.meta`) get name hints … | [report-decisions.md](report-decisions.md) | [report-decisions.md](report-decisions.md) |

## UAT log

- bug: blocker F-75, plugin settings whose last word is no setting word took a name hint → fixed in f78d483 (red: 4 failing: endpoints emptied, from_name given an email, REMOTE_ADDR given an IP)
- bug: blocker F-76, an outer phone hint kept nested names and addresses → fixed in df261ab (red: 7 failing: names, city, street kept under acme_phone_book)
- bug: uat fix review F-77, settings whose last word is a hint word took the hint → fixed in 5b8dd0f (red: 5 failing: force_from_email given an email, generate_password emptied)
- bug: blockers F-79, F-80, lead words and the endings override, force, only dropped secret and address hints → fixed in c30e656 (red: 11 failing: hide_my_site_password, default_api_key, default_address kept)
- bug: blocker F-82, a nested setting name took the outer hint → fixed in 4fcf6c9 (red: 1 failing: validation_rules.email.message became an email)
- bug: uat fix review F-85, the F-82 stop let nested setting names uncover names and street parts under address and email hints → fixed in 3d6e12e, F-82 accepted (red: 8 failing: billing_address name, to_address name, default line1 kept)
- bug: uat fix review F-86, the word address in email_address and ip_address names blocked the lead words → fixed in bcad21e (red: 7 failing: hide_email_address "yes" given an email)
- accepted: 2026-12-07

## Learnings

- D-13 throughput on a generated ~1 GB dump (FILE, `-o`, 3 runs, median, this machine): before the sweep (aaf00f9) 218 MB/s, 47.8 MB RSS; before T-11 3.99 MB/s, 301.6 MB RSS; at 7ec69db 3.92 MiB/s and 424.7 MB RSS with ISO dates in post text, 16.2 MiB/s with word dates (23.1 MiB/s without the 210 MB plugin table of 402,634 distinct emails and phones). Each phone-like span, and each ISO date inside text, costs about 140 µs in the phone matcher; plain text sweeps at about 280 MB/s. At bd0e8aa (T-12), on a 1,032,062,089-byte dump of the same mix with ISO dates in every post paragraph: 13.87 MiB/s and 559.6 MB peak RSS (ab6af8b on the same dump: 5.42 MiB/s); without the plugin table's rows 18.34 MiB/s and 183.3 MB. Date ranges, dotted dates, 6-digit time fractions, and a date after `(`, `[`, or `+` still go through the matcher.
- In uat the name-hint rules for plugin settings regressed four more times (F-77, F-79, F-80, F-85, F-86): each name-only exception that kept a setting also kept data or a secret somewhere. A rule pack that names a plugin's fields is the lasting fix, so the packs (M-005, M-008) and M-006's word lists should take over the remaining edges, not more exceptions in `internal/sweep/hints.go`.
- Name-hint rules for plugin settings regressed twice in the fix rounds (F-66, F-71, F-75, F-76): a list of real plugin option names (WooCommerce, WPForms, Ninja Forms, FluentSMTP, WP Mail SMTP) as test cases would have caught each one before review.
