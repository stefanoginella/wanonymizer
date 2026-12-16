---
id: M-008
---

## Summary

Five form packs (Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, Ninja Forms), the `forms` block with its five Go readers (`internal/forms`), the run's form state, and the rules `file-url`, `emails-in-text`, `name-or-email`, `name-and-email`, `email-slug` (T-01 to T-09, D-14 to D-21; spec amendments D-19, D-20, D-22). Every AC test but the AC-07 uat checklist passes at 5471912. AC-test commits: 684ae25, d2e6aad, c65e990.

Review round 1 (16 lens reviewers, 62 verifiers): 114 findings, 48 Medium+ of which 42 confirmed and F-31, F-39, F-45 rejected; F-05 and F-36 lowered. Working files: `.specstral/.local/tmp/m008-dedup.md` (F-## to lens findings), `m008-votes.md` (verdicts), `m008-repros/` (reproduction tests with their target paths), `m008-findings-table.md` (the table to write into `## Blockers

- Gate 3: F-02 was fixed with a new rule `sender-name` (merge tags kept, the text beside them a name) on the five packs' sender-name settings, which the fix implementer took as a major HOW choice: keep it, or another form.
- Gate 3: F-34 was fixed by reading a key set's email in the run, not in the first pass: only the keys after the `email`-ruled key follow that user, so a guest Flamingo message's `_from_name` (written before `_from_email`) gets a name of its own: keep it, or link the whole set (a hold).
- F-21, F-28: a WPForms form post is swept outside its notification rules (a provider field map's `email` reference and a field's `city_default` change, AC-03): narrowing `**.email` needs an object `*` or a key-name pattern in a middle path part, and stopping the sweep needs a new `json:`/`serialized:` key that leaves unruled strings unswept (a pack-format choice).
- F-29: the `nf3_field_meta` settings other than `fields` are still swept (AC-03): keeping them needs a definitions block with `keys: ["*"]`, which the format forbids (a pack-format choice).

## Findings`). Five gate-3 questions are open (`## Blockers`); the confirmed findings without a gate go to fix round 1.

## Checklist

- [x] T-01: the `forms` block and the `file-url` rule in the pack format, with their load errors, `architecture/pack-format.md`, `docs/packs.md`, and the format tests
- [x] T-02: `internal/forms`, the five readers of definitions and entry keys, with unit tests on the R-011 and R-012 shapes
- [x] T-03: the run's form state: definitions in the first pass and on stdin per site, entry values by kind in rows, keys, and JSON, the D-06 and D-12 filler and counts, form addresses through the M-005 address code and hold, and `file-url` in `internal/pseudo`
- [x] T-04: the Gravity Forms pack
- [x] T-05: the WPForms pack
- [x] T-06: the Contact Form 7 and Flamingo pack
- [x] T-07: the Fluent Forms pack
- [x] T-08: the Ninja Forms pack
- [x] T-09: the report lines and the packs line, the README, and the uat import check `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- [ ] review
- [ ] verify

## AC tests

- 684ae25: go test -count=1 -timeout 25m -run '^(TestForms.*|TestTheReportsNameTheFormPacksAmongThePacksWithRules|TestTheReportsNameEveryPackAndTheKeptGatewayIDsOnlyAfterAnExtensionRow|TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory)$' ./cmd/wanonymizer/ → 19 failing: no form packs (canaries, IPs, and phones stay; entry values not ruled by kind; file names kept; logs and notes keep their text; no report counts); the 4 AC-06 compares fail only on the packs line; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- d2e6aad: go test -count=1 -run 'TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestReportClassesAColumnByItsWhenRulesToo' ./cmd/wanonymizer/ → 2 failing (D-19): the base compares fail only on the packs line (no CF7 pack yet); the post_content class passes; TestReportClassesAColumnByItsWhenRulesToo passes
- c65e990: go test -count=1 -timeout 20m -run 'TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestForms' ./cmd/wanonymizer/ → red (D-20, D-22): the post_name class lines pass, the base compares fail only on the packs line (no Fluent Forms or Ninja Forms pack yet); the inbound 310 post_name is kept, D-22 wants it emptied
- d6a7e1d: go test -count=1 -run 'TestForms|TestTheReportsNameTheFormPacks' ./cmd/wanonymizer/ → 6 failing (D-23, D-24): the Fluent Stripe pm_ ID kept (F-27), wpforms_protected_files not matched and its file name kept (F-42), the GF file row key not the SHA-512 of the new URL (F-44), both draft uuids emptied (D-24); the F-09 canaries and the uat checklist fixes pass or are the AC-07 checklist

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:65 | doc-example-broken: tag is `3.2.3.1` (no v); curl without -f saves 404; archive folder slug differs | fixed in d6a7e1d (D-23; the uat checklist) |
| F-02 | High | high | no | spec/intent | packs/ninja-forms.yaml:95 | ac-not-met: merge tag in a sender-name field becomes a name (AC-03); also gravity-forms.yaml:81, wpforms.yaml:449, fl... | fixed in fbe62fb (the `sender-name` rule, record D-28; red: {wp:site_title} became "Deborah Bartlett") |
| F-03 | High | high | no | spec/intent | packs/gravity-forms.yaml:342 | ac-not-met: gf_draft_submissions uuid is the PRIMARY KEY; two drafts → duplicate key, no import (AC-07); Scope says e... | fixed in f5ef4a7 (D-24, the `hash` rule; red: both uuids "") |
| F-04 | High | high | no | spec/intent | internal/anonymize/forms.go:491 | ac-not-met: Flamingo deleted-field value kept and swept, not D-12 filler, not counted (AC-04) [dup of D3] | fixed in fbe62fb (D-25; red: the deleted tag kept, counts 0) |
| F-05 | Medium | high | no | performance | internal/anonymize/forms.go:1297 | target-miss: every authored post kept twice (Ninja and CF7 posts submitter blocks, no post_type filter); 1M shop_orde... | fixed in fbe62fb (D-25; red: 177 MB against 37 MB) |
| F-06 | High | medium | no | correctness | internal/forms/gravity.go:52 | wrong-result: GF draft `submitted_values/<field>/<input>` nested shape typed by field only: names get whole full name... | fixed in f5ef4a7 (red: submitted_values/1/1.2 "Earl Thornton", 4 untyped) |
| F-07 | High | high | no | security | packs/ninja-forms.yaml:242 | sensitive-data-exposure: other add-on licenses kept byte for byte, also --strict (sweep has no `license` hint) [dup o... | fixed in 1c42095 (D-26, `"*_license": empty-all`; red: two licenses kept, also --strict) |
| F-08 | Medium | high | no | test quality | Makefile:56 | skip-marker: the M-008 memory test never runs in make check or CI | fixed in 9dec937 (the Makefile runs the forms memory tests) |
| F-09 | Medium | high | no | test quality | cmd/wanonymizer/testdata/gen-forms.py:613 | missing-ac-test: notification keys (GF from/replyTo/bcc, Ninja reply_to/bcc, WPForms replyto, Fluent replyTo/cc) hold... | fixed in d6a7e1d (D-23; a canary in every ruled field) |
| F-10 | Medium | high | no | test quality | cmd/wanonymizer/m008_stdin_test.go:31 | missing-ac-test: stdin run scans no canary in stdout/stderr/report | fixed in f797279 (forms_stdin_canary_test.go) |
| F-11 | Medium | medium | no | test quality | cmd/wanonymizer/m008_memory_test.go:71 | missing-ac-test: GF address hold bound never tested (country right after postcode) | fixed in 9dec937 (forms_memory_bounds_test.go, held entry 122 MB) |
| F-12 | Medium | high | no | test quality | internal/anonymize/forms.go:497 | surviving-mutant: Mixed field filler/count untested | fixed in fbe62fb (forms_mixed_type_repro_test.go; green at HEAD, red on the mutant) |
| F-13 | Medium | high | no | test quality | internal/anonymize/forms.go:837 | surviving-mutant: entry set across split INSERTs untested | fixed in f797279 (m008_split_insert_entry_set_repro_test.go; green at HEAD, red on the mutant) |
| F-14 | Medium | high | no | test quality | internal/anonymize/forms.go:1123 | surviving-mutant: latin1 form values untested (3 mutants) | fixed in f797279 (forms_latin1_json_test.go; red on the mutant) |
| F-15 | Medium | medium | no | test quality | internal/anonymize/forms.go:1021 | surviving-mutant: unreadable-with-rules branch untested | fixed in f797279 (red: response kept with its street, 0 unreadable) |
| F-16 | Medium | high | no | test quality | cmd/wanonymizer/m006_docs_test.go:23 | missing-ac-test: docs test not extended for forms keys; forms example not loaded (M-006 AC test file) | fixed in bb8b2e2 (forms_docs_test.go; red: no config forms example) |
| F-17 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:2117 | breaking-change: postmeta submitter link (post author) reaches every postmeta key; WooCommerce legacy order names fol... | fixed in fbe62fb (D-25; red: guest order 501 got the admin's name) |
| F-18 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:2007 | breaking-change: a config key rule on a key a built-in forms entries block reads is ignored silently (forms.go:578 dr... | fixed in 9fdac24 (red: row kept, no override line) |
| F-19 | Medium | high | no | data/API contract | packs/packs.go:2226 | breaking-change: a config overriding the Flamingo contact post_title in a when block now fails to load (email-slug lo... | fixed in 9fdac24 (red: the config load failed) |
| F-20 | Medium | high | no | data/API contract | packs/forms.go:207 | contract-undocumented: a config entries block of another reader on keys replaces a built-in definitions block (docs s... | fixed in 9fdac24 (D-27, the docs follow the code) |
| F-21 | Medium | medium | no | data/API contract | packs/wpforms.yaml:445 | breaking-change: recursive `**.email` reaches non-recipient `email` properties of a WPForms form post (provider field... | blocker |
| F-22 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:337 | doc-example-broken: Mailpit still holds the original site's mails from step 2 | fixed in d6a7e1d (D-23; Mailpit cleared before step 9) |
| F-23 | Medium | high | no | documentation quality | README.md:1048 | / doc-wrong: Ninja `_field_<digits>` on any post becomes filler (no post-type condition, packs/ninja-forms.yaml:165) | fixed in fbe62fb (D-25; red: page 50 `_field_7` filler) |
| F-24 | Medium | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:286 | doc-example-broken: CF7 merge-tag grep passes from other fields | fixed in d6a7e1d (D-23; the stored `_mail` recipient read) |
| F-25 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:227 | doc-unclear: Flamingo inbound, Ninja, Fluent entries lists pass with no entry shown | fixed in d6a7e1d (D-23) |
| F-26 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:242 | doc-unclear: Ninja and Fluent entry checks name no noted replacement | fixed in d6a7e1d (D-23) |
| F-27 | Medium | high | no | spec/intent | packs/fluent-forms.yaml:85 | ac-not-met: D-08 says payment method IDs emptied; template pins pm_ kept (AC-test change?) | fixed in a60c934 and ef4dc64 (D-23; red: pm_ kept in response, payment_note, and drafts) |
| F-28 | Medium | high | no | spec/intent | packs/wpforms.yaml:435 | ac-not-met: a WPForms form definition is swept with name hints (city_default emptied) (AC-03) | blocker |
| F-29 | Medium | high | no | spec/intent | packs/ninja-forms.yaml:55 | ac-not-met: nf3_field_meta settings swept; repeater `value` copy swept while meta_value kept (AC-03) | blocker (the doubled `fields` row fixed in dba45ed; the other `nf3_field_meta` keys still swept) |
| F-30 | Medium | medium | no | spec/intent | packs/wpforms.yaml:128 | ac-not-met: no consent type (gdpr-checkbox) → filler, counted | fixed in 1c93cc2 and f5ef4a7 (`gdpr-checkbox: keep`; red: filler, untyped) |
| F-31 | Medium | medium | no | spec/intent | packs/fluent-forms.yaml:377 | ac-not-met: double opt-in settings have no rule (Scope) | rejected: Fluent Forms 7.0.1 double opt-in stores a field name (`email_field`), no recipient (SettingsService.php:409); the global option is ruled by `_fluentform_*_settings` (fluent-forms.yaml:716) |
| F-32 | Medium | medium | no | spec/intent | packs/gravity-forms.yaml:309 | ac-not-met: Stripe add-on `stripe_creditcard` unmapped → filler, counted | fixed in 1c93cc2 and f5ef4a7 (red: stripe_creditcard filler, untyped) |
| F-33 | Medium | high | no | spec/intent | packs/contact-form-7.yaml:102 | scope-creep: every `_form` postmeta value on any post type kept byte for byte, unswept, also --strict (another plugin... | fixed in fbe62fb (D-25; red: another plugin's `_form` kept unswept) |
| F-34 | Medium | high | no | performance | internal/anonymize/forms.go:1285 | target-miss: email digest for every postmeta set with an email-ruled key (every legacy order); 1M legacy orders: peak... | fixed in fbe62fb (D-25, record D-29; red: 117 MB against 37 MB) |
| F-35 | Medium | high | no | performance | cmd/wanonymizer/m008_memory_test.go:49 | target-miss: memory test has no submitter rows; entry-to-user map (~72 B/entry) unmeasured; passes 256 MB at ~3.3M en... | fixed in 9dec937 (1,000,000 entries with a user: 105 MB) |
| F-36 | Low | high | no | performance | README.md:1839 | target-miss: documented 16 B per entry; measured ~72 B (also testing.md risk row: session fixes) | fixed in fbe62fb and the record commit (the measured cost) |
| F-37 | Medium | high | no | correctness | internal/anonymize/forms.go:484 | edge-path: with no CF7 `_form` in the dump, every postmeta `_field_<letters>` key becomes filler and is counted (pack... | fixed in fbe62fb (D-25; red: `_field_color` filler, counted) |
| F-38 | Medium | low | no | correctness | packs/gravity-forms.yaml:347 | edge-path: GF draft `files` member only swept; original uploaded file name stays (D-04) | fixed in f5ef4a7 (red: Jane-Roe-passport kept) |
| F-39 | Medium | high | no | correctness | internal/testutil/forms.go:21 | wrong-result: FileRedrawError keeps any last-dot part as extension and / folders only; disagrees with D-15 FileURL; w... | rejected: file_url_test.go:77-80 pins D-15 (a mutant that keeps any extension goes red); every helper input has a known extension |
| F-40 | Medium | high | no | security | internal/anonymize/forms.go:625 | insecure-default: WPForms `fields` unreadable by the reader or rejected by the rewriter (lone \ud800, PHP-serialized)... | fixed in 7bf40fc (red: name and message kept, 0 unreadable) |
| F-41 | Medium | medium | no | security | packs/contact-form-7.yaml:30 | sensitive-data-exposure: Flamingo `_fields` key (old dumps, R-011) has no rule | fixed in 337d926 (red: the message text kept) |
| F-42 | Medium | medium | no | security | packs/wpforms.yaml:415 | sensitive-data-exposure: protected file path undoes D-04 [dup of P16] | fixed in 1c93cc2 and f5ef4a7 (D-23; the real columns; red: hash and file kept) |
| F-43 | Medium | low | no | security | packs/wpforms.yaml:107 | sensitive-data-exposure: WPForms value_raw element `name` (original file name) kept; also lines 119, 182, 194, 341, 353 | fixed in 1c93cc2 and f5ef4a7 (red: value_raw/0/name kept) |
| F-44 | Medium | low | no | security | packs/gravity-forms.yaml:152 | sensitive-data-exposure: GF file row key = SHA-512 (of the URL?) kept beside the new name: a guessed name confirmable | fixed in f5ef4a7 (D-23; red: the key not the SHA-512 of the new URL) |
| F-45 | Medium | low | no | security | packs/wpforms.yaml:232 | sensitive-data-exposure: `post_data_raw` entry meta kept and swept | rejected: `post_data_raw` holds only the page URL (WPForms class-process.php:621-622), the same value as `page_url`; Scope keeps and sweeps entry meta |
| F-46 | Medium | low | no | security | packs/gravity-forms.yaml:346 | sensitive-data-exposure: resume token may sit in draft `source_url` (?gf_token=); Fluent fluent-forms.yaml:257 same | fixed in a60c934, f5ef4a7, and dc95803 (the token dropped wherever it sits; red: the token stayed in 4 URL shapes) |
| F-47 | Medium | medium | no | security | cmd/wanonymizer/gf_notification_to_email_test.go:22 | sensitive-data-exposure: toEmail canary checked in stdout only (not in fixture); no stderr/report scan | fixed in f797279 (f47_gf_to_email_canary_test.go) |
| F-48 | Medium | medium | no | security | cmd/wanonymizer/fluent_gateway_feed_secrets_test.go:86 | sensitive-data-exposure: gateway secrets and feed URLs scanned in stdout only; not in fixture | fixed in f797279 (the scan of stderr and the report) |
| F-56 | Low | high | no | simplicity | packs/gravity-forms.yaml:357 | duplicate-logic: types maps copied per table (drift breaks AC-02) | listed |
| F-58 | Low | medium | no | simplicity | internal/anonymize/forms.go:683 | unneeded-code: forms branches for rules no types map uses (nickname draws with nil person) | listed |
| F-60 | Low | high | no | simplicity | internal/anonymize/forms.go:1201 | duplicate-logic: newFormReading vs formsInsert build formBlock (already differ on input) | listed |
| F-66 | Low | medium | no | test quality | cmd/wanonymizer/forms_engine_test.go:134 | shape-only-assertion | listed |
| F-70 | Low | high | no | data/API contract | packs/forms.go:379 | contract-undocumented: a literal rule in a forms type quotes its text in the load error | fixed in bc761e7 (red: the error quoted the literal) |
| F-71 | Low | high | no | data/API contract | packs/forms.go:424 | contract-undocumented: config forms block numbered in the merged list | fixed in bc761e7 (red: the block named "forms 3") |
| F-72 | Low | high | no | data/API contract | .specstral/architecture/pack-format.md:8 | contract-undocumented: report JSON section lacks the two new keys (session fixes: .specstral) | fixed in the record commit (pack-format.md report keys) |
| F-73 | Low | medium | no | data/API contract | docs/packs.md:264 | a name in the run's style and language | fixed in fbe62fb |
| F-74 | Low | low | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:281 | doc-unclear | fixed in d6a7e1d (D-23) |
| F-75 | Low | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:253 | doc-example-broken: no -w http_code | fixed in d6a7e1d (D-23) |
| F-76 | Low | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:267 | doc-unclear: partial GF save | fixed in d6a7e1d (D-23) |
| F-77 | Low | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:180 | doc-unclear: originals list | fixed in d6a7e1d (D-23) |
| F-78 | Low | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:315 | doc-unclear: no count before | fixed in d6a7e1d (D-23) |
| F-79 | Low | high | no | documentation quality | README.md:994 | by the type of the same field in its entry | fixed in 2b6fbd0 |
| F-80 | Low | high | no | documentation quality | docs/packs.md:282 | doc-wrong: file-url keeps only a known extension, drops query | fixed in 2b6fbd0 |
| F-81 | Low | high | no | documentation quality | docs/packs.md:739 | doc-wrong: example differs from the pack it claims to copy | fixed in fbe62fb |
| F-100 | Low | high | no | documentation quality | internal/anonymize/forms.go:948 | doc-wrong: form postcode: any two letters used as a code; a name without a pattern = no country; an invalid original ... | fixed in 2b6fbd0 |
| F-101 | Low | medium | no | documentation quality | internal/anonymize/forms.go:772 | doc-wrong: nickname in forms types never the submitter's login [with S10] | fixed in 2b6fbd0 |
| F-102 | Low | high | no | documentation quality | packs/packs.go:111 | doc-wrong: package doc lacks `payment` | fixed in fbe62fb |
| F-103 | Low | high | no | documentation quality | packs/packs.go:230 | doc-wrong: FileURL doc comment [with D14] | fixed in fbe62fb |
| F-105 | Low | high | no | documentation quality | packs/packs.go:2150 | doc-wrong: doc comment lacks forms types | fixed in 2b6fbd0 |
| F-106 | Low | high | no | security | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:177 | sensitive-data-exposure: uat originals list misses values (message, slug, IP, first names) [with D11] | fixed in d6a7e1d (D-23) |
| F-107 | Low | medium | no | security | cmd/wanonymizer/m008_forms_test.go:66 | sensitive-data-exposure: no test that kept canaries stay out of the reports (M-007 F-48 pattern) | listed (+40 more Low) |
| F-108 | Low | low | no | security | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:148 | insecure-default: uat mails go to unreserved .com domains; only Mailpit guards | fixed in d6a7e1d (D-23) |
| F-111 | Low | medium | no | correctness | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:324 | wrong-result: no runnable Ninja/Fluent submission command | fixed in d6a7e1d (D-23) |
| F-114 | Low | medium | no | test quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:74 | missing-ac-test: HTTP block never checked on the copy | fixed in d6a7e1d (D-23) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-14 | The `name` rule builds a full name of two or more words from its parts in every table: the first-name replacement of the first word and the last-name replacement of the rest, joined by a space (`fullName`, `internal/anonymize/forms.go`, T-03) | AC-02 and AC-04 need one person's full name equal to its first and last parts (WPForms `value`, `first`, `last`) and the same in form and payment rows; no other test changed result | A full name drawn whole: the full name and its parts no longer match, and one person gets two names |
| D-15 | Only a known file extension (a fixed list of upload types, compared without case) is kept by `file-url`, and a folder URL drops its query and fragment (2ac6557) | A word after the last dot (`Ada.Lovelace`) or a query can hold a name; D-04 keeps the file type, not words | Any 1 to 16 letters and digits as the extension: a surname after a dot stays |
| D-16 | A new rule `emails-in-text`: each email address inside a text gets the run's email replacement, and every other byte is kept and still swept, as a `keep` value (M-005 F-22; b8e4030) (the Gravity Forms confirmation `message`, Contact Form 7 `_mail` `sender` "Name <address>" and `additional_headers`) | The user's choice (2026-12-16, gate 3): explicit, and `email-list` keeps its meaning; the sweep skips reserved domains such as `mail.test` | Widen `email-list`: an existing rule changes meaning. The sweep replacing reserved-domain addresses in ruled columns: the base outputs change |
| D-17 | A new forms-block column links a payment to its entry: `wpforms_payments` names the payment ID beside `entry: entry_id`, `wpforms_payment_meta` names `payment_id`, read in the first pass, so the payment rows and the title follow the entry's submitter (D-02) | The user's choice (2026-12-16, gate 3): an exact link by IDs | A submitter found by the original email of the same key set: cannot fix a title that holds only a name, and payment meta would still need a set column |
| D-18 | A new value-dependent rule `name-or-email`: a value with an `@` gets the email rule's replacement, any other the name rule's (`wpforms_payments.title`) | The user's choice (2026-12-16, gate 3): the title is a name or an email by kind (Scope), as `email-or-id` (M-005 report D-29) | Keep `name`: an email title becomes a name. Keep and sweep: a guest's name stays |
| D-21 | A new rule `name-and-email`: each email address in a text gets the email replacement, and each other part (a line, or the text before `<address>`) the name rule's, following the user whom the address names where it is the account name (M-005 D-35); Flamingo inbound `_from` ("Name <address>") and the contact's `post_content` ("address\nName") | The user's choice (2026-12-16, gate 3): one rule for both shapes, one person stays one person (AC-01, AC-02) | Two narrow rules: two rule names. `_from` built from the set's replaced `_from_name` and `_from_email`: a hold, and the contact content still needs a rule. Filler or empty: an AC change |
| D-25 | A `forms` block can name the post types it reads (`post_types`); the first pass reads each post's type, and a postmeta block reads the keys of those posts only; the CF7 definitions block reads `wpcf7_contact_form`, the Flamingo entries `flamingo_inbound` and `flamingo_contact`, Ninja Forms `nf_sub`; on stdin, where postmeta comes before posts, a key keeps today's behavior | The user's choice (2026-12-16, gate 3): it fixes F-04, F-05, F-17, F-23, F-33, F-34, F-37 at once (memory, legacy order names of M-005 D-05, other plugins' keys) | No format change: the memory growth and the legacy order names stay |
| D-26 | A serialized or JSON field path can end in a key-name pattern (`*_license`), matching each key of that level whose name fits | The user's choice (2026-12-16, gate 3): every Ninja Forms add-on license is emptied, future ones too (F-07) | A list of known slugs: misses others. A sweep hint for `license`: touches every table and the base outputs |
| D-27 | A config forms block of another reader whose keys meet a built-in definitions block replaces that block, listed as an override; the docs say so | The user's choice (2026-12-16, gate 3): the code's contract, visible in the report (F-20) | Fail the load: a config could not take a key pattern that meets `_form` |
