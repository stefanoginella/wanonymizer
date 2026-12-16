---
id: M-008
changelog:
  - "Added: built-in packs for Gravity Forms 3.2.3.1, WPForms Lite 2.0.5.3 and Pro, Contact Form 7 6.2.6 with Flamingo 2.7.0, Fluent Forms 7.0.1 free and Pro, and Ninja Forms 3.16.3: form entries, drafts, notes, notification settings, payment data, and plugin keys are replaced, emptied, or kept by rules, not left to the sweep."
  - "Added: each form entry value gets the replacement of its field's kind (a name, an email, a phone, an address with the country kept, filler for free text, a new file name for an upload), read from the form definitions in the dump."
  - "Added: on stdin, an entry value whose form definition comes later in the dump becomes filler, and the report counts these values and the values with no known field type."
  - "Added: the pack format's `forms` block and the rules `file-url`, `emails-in-text`, `name-or-email`, `name-and-email`, `email-slug`, and `sender-name` (a notification's sender name keeps its merge tags)."
  - "Changed: the report's packs line names the five form packs, and the README's lines on WPForms and Fluent Forms data follow the new packs."
---

## Summary

Five form packs (Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, Ninja Forms), the forms block with its five Go readers (internal/forms), the run's form state, and the rules file-url, emails-in-text, name-or-email, name-and-email, email-slug, sender-name (T-01 to T-09; record D-14 to D-34; spec amendments D-19, D-20, D-22 to D-24, D-33). AC-test commits: 684ae25, d2e6aad, c65e990, d6a7e1d, 12904a0. Two commits of fix round 1 (1c93cc2, 2c69ed5) do not build or test; later commits fix them.

Review: 16 lens reviewers, a second pass, 72 verifiers, 2 fix rounds with re-reviews; 125 findings, F-31, F-39, F-45 rejected, the rest fixed or listed. The full rows: [the findings detail](report-findings.md). Verify at 0e2a6a9 passed make check, specstral check, and every AC-test commit's red run, and failed the docs DoD item on F-119 to F-122, which verify fix loop 1 fixed (e11d62d to e3c4d96). Verify at bd2b6eb failed the golden-dump canary item (F-123) and the docs item (F-124), which verify fix loop 2 fixed (8891743, 44141e1), but for three template keys without a canary: F-125, a blocker. Then uat (AC-07 on DDEV, F-125). Working files are in .specstral/.local/tmp/ (m008-dedup.md, m008-votes.md, m008-repros/, m008-checker/).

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
- [x] review (16 lens reviewers in round 1, a second pass on unread files, 72 verifiers, 2 fix rounds, 2 re-reviews of each round; skipped: UI/a11y: no UI; agent instructions: no prompts, skills, agent files, AGENTS.md, or CLAUDE.md changed); F-119 to F-122 fixed in verify fix loop 1, F-123 and F-124 in verify fix loop 2
- [x] verify: the checker's run at 0e2a6a9 failed the docs DoD item (F-119 to F-122, fixed in verify fix loop 1, e11d62d to e3c4d96); its run at bd2b6eb failed the golden-dump canary item (F-123) and the docs item (F-124), fixed in verify fix loop 2 (8891743, 44141e1); its run at 8139f20 passed the full make check (go build and check-deps included), `go test -race -count=1 ./...` (19 packages), the docs item, specstral check (0 errors, 0 warnings), and the five AC-test commits (684ae25, d2e6aad, c65e990, d6a7e1d red, 12904a0 green by design; runs reused from 0e2a6a9, no AC test file changed since), and failed the golden-dump canary item on three `wpforms-template` keys: F-125, a blocker after both fix loops; CI green on 058b81a (run 49832167796: make check on Linux, tests on macOS and Windows, release dry run); AC-07 not run: the uat session runs it

## AC tests

- 684ae25: go test -count=1 -timeout 25m -run '^(TestForms.*|TestTheReportsNameTheFormPacksAmongThePacksWithRules|TestTheReportsNameEveryPackAndTheKeptGatewayIDsOnlyAfterAnExtensionRow|TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory)$' ./cmd/wanonymizer/ → 19 failing: no form packs (canaries, IPs, and phones stay; entry values not ruled by kind; file names kept; logs and notes keep their text; no report counts); the 4 AC-06 compares fail only on the packs line; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- d2e6aad: go test -count=1 -run 'TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestReportClassesAColumnByItsWhenRulesToo' ./cmd/wanonymizer/ → 2 failing (D-19): the base compares fail only on the packs line (no CF7 pack yet); the post_content class passes; TestReportClassesAColumnByItsWhenRulesToo passes
- c65e990: go test -count=1 -timeout 20m -run 'TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestForms' ./cmd/wanonymizer/ → red (D-20, D-22): the post_name class lines pass, the base compares fail only on the packs line (no Fluent Forms or Ninja Forms pack yet); the inbound 310 post_name is kept, D-22 wants it emptied
- d6a7e1d: go test -count=1 -run 'TestForms|TestTheReportsNameTheFormPacks' ./cmd/wanonymizer/ → 6 failing (D-23, D-24): the Fluent Stripe pm_ ID kept (F-27), wpforms_protected_files not matched and its file name kept (F-42), the GF file row key not the SHA-512 of the new URL (F-44), both draft uuids emptied (D-24); the F-09 canaries and the uat checklist fixes pass or are the AC-07 checklist
- 12904a0: go test -count=1 -run 'TestForms|TestTheReportsNameTheFormPacks' ./cmd/wanonymizer/ → green: the code already reads a `_field_` value of a post of unknown type as a form entry value on stdin (D-32, fix round 2), so page 12's value is filler and the stdin count 5 (D-33)
- 68e15e9: none (uat checklist) → green: checklist text only (D-36); the uat run of 2026-12-16 at 41558a7 passed every step with these changes

## Blockers

- Gate 3: correct the AC-07 checklist again (D-37), as c5a133d does? It fixes F-126 and F-127 of the uat fix review: the CF7, Ninja Forms, and Fluent Forms submissions of step 9 use `uat@example.com` again, as the uat run did (only Gravity Forms needs `uat@example.org`), and a count check follows the Fluent Forms notification copy (prints `1`), as the run checked it. The CLI records one AC-test commit per approval, so c5a133d needs its own.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:65 | doc-example-broken: tag is `3.2.3.1` (no v); curl without -f saves ... | fixed in d6a7e1d |
| F-02 | High | high | no | spec/intent | packs/ninja-forms.yaml:95 | ac-not-met: merge tag in a sender-name field becomes a name (AC-03)... | fixed in fbe62fb |
| F-03 | High | high | no | spec/intent | packs/gravity-forms.yaml:342 | ac-not-met: gf_draft_submissions uuid is the PRIMARY KEY; two draft... | fixed in f5ef4a7 |
| F-04 | High | high | no | spec/intent | internal/anonymize/forms.go:491 | ac-not-met: Flamingo deleted-field value kept and swept, not D-12 f... | fixed in fbe62fb and 7b5cc06 |
| F-05 | Medium | high | no | performance | internal/anonymize/forms.go:1297 | target-miss: every authored post kept twice (Ninja and CF7 posts su... | fixed in fbe62fb |
| F-06 | High | medium | no | correctness | internal/forms/gravity.go:52 | wrong-result: GF draft `submitted_values/<field>/<input>` nested sh... | fixed in f5ef4a7 |
| F-07 | High | high | no | security | packs/ninja-forms.yaml:242 | sensitive-data-exposure: other add-on licenses kept byte for byte, ... | fixed in 1c42095 |
| F-125 | High | high | no | checker | DoD golden-dump canary item | check-failed: after fix loop 2, the `wpforms-template` post's D-34 ... | fixed in 655ae2b |
| F-126 | Low | high | no | spec/intent | spec.md:87 | scope-creep: step 9 submissions moved to example.org beyond D-36 | blocker |
| F-127 | Low | medium | no | test quality | M-008.AC-07-import-check.md:158 | missing-ac-test: no check of the Fluent copy step | blocker |
| F-08 | Medium | high | no | test quality | Makefile:56 | skip-marker: the M-008 memory test never runs in make check or CI | fixed in 9dec937 |
| F-09 | Medium | high | no | test quality | cmd/wanonymizer/testdata/gen-forms.py:613 | missing-ac-test: notification keys (GF from/replyTo/bcc, Ninja repl... | fixed in d6a7e1d |
| F-10 | Medium | high | no | test quality | cmd/wanonymizer/m008_stdin_test.go:31 | missing-ac-test: stdin run scans no canary in stdout/stderr/report | fixed in f797279 |
| F-11 | Medium | medium | no | test quality | cmd/wanonymizer/m008_memory_test.go:71 | missing-ac-test: GF address hold bound never tested (country right ... | fixed in 9dec937 |
| F-12 | Medium | high | no | test quality | internal/anonymize/forms.go:497 | surviving-mutant: Mixed field filler/count untested | fixed in fbe62fb |
| F-13 | Medium | high | no | test quality | internal/anonymize/forms.go:837 | surviving-mutant: entry set across split INSERTs untested | fixed in f797279 |
| F-14 | Medium | high | no | test quality | internal/anonymize/forms.go:1123 | surviving-mutant: latin1 form values untested (3 mutants) | fixed in f797279 |
| F-15 | Medium | medium | no | test quality | internal/anonymize/forms.go:1021 | surviving-mutant: unreadable-with-rules branch untested | fixed in f797279 |
| F-16 | Medium | high | no | test quality | cmd/wanonymizer/m006_docs_test.go:23 | missing-ac-test: docs test not extended for forms keys; forms examp... | fixed in bb8b2e2 |
| F-17 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:2117 | breaking-change: postmeta submitter link (post author) reaches ever... | fixed in fbe62fb |
| F-18 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:2007 | breaking-change: a config key rule on a key a built-in forms entrie... | fixed in 9fdac24 |
| F-19 | Medium | high | no | data/API contract | packs/packs.go:2226 | breaking-change: a config overriding the Flamingo contact post_titl... | fixed in 9fdac24 |
| F-20 | Medium | high | no | data/API contract | packs/forms.go:207 | contract-undocumented: a config entries block of another reader on ... | fixed in 9fdac24 |
| F-21 | Medium | medium | no | data/API contract | packs/wpforms.yaml:445 | breaking-change: recursive `**.email` reaches non-recipient `email`... | fixed in 2936838 |
| F-22 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:337 | doc-example-broken: Mailpit still holds the original site's mails f... | fixed in d6a7e1d |
| F-23 | Medium | high | no | documentation quality | README.md:1048 | / doc-wrong: Ninja `_field_<digits>` on any post becomes filler (no... | fixed in fbe62fb and 7b5cc06 |
| F-24 | Medium | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:286 | doc-example-broken: CF7 merge-tag grep passes from other fields | fixed in d6a7e1d |
| F-25 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:227 | doc-unclear: Flamingo inbound, Ninja, Fluent entries lists pass wit... | fixed in d6a7e1d |
| F-26 | Medium | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:242 | doc-unclear: Ninja and Fluent entry checks name no noted replacement | fixed in d6a7e1d |
| F-27 | Medium | high | no | spec/intent | packs/fluent-forms.yaml:85 | ac-not-met: D-08 says payment method IDs emptied; template pins pm_... | fixed in a60c934 and ef4dc64 |
| F-28 | Medium | high | no | spec/intent | packs/wpforms.yaml:435 | ac-not-met: a WPForms form definition is swept with name hints (cit... | fixed in 2936838 |
| F-29 | Medium | high | no | spec/intent | packs/ninja-forms.yaml:55 | ac-not-met: nf3_field_meta settings swept; repeater `value` copy sw... | fixed in f8dda52 |
| F-30 | Medium | medium | no | spec/intent | packs/wpforms.yaml:128 | ac-not-met: no consent type (gdpr-checkbox) → filler, counted | fixed in 1c93cc2 and f5ef4a7 |
| F-31 | Medium | medium | no | spec/intent | packs/fluent-forms.yaml:377 | ac-not-met: double opt-in settings have no rule (Scope) | rejected |
| F-32 | Medium | medium | no | spec/intent | packs/gravity-forms.yaml:309 | ac-not-met: Stripe add-on `stripe_creditcard` unmapped → filler, co... | fixed in 1c93cc2 and f5ef4a7 |
| F-33 | Medium | high | no | spec/intent | packs/contact-form-7.yaml:102 | scope-creep: every `_form` postmeta value on any post type kept byt... | fixed in fbe62fb |
| F-34 | Medium | high | no | performance | internal/anonymize/forms.go:1285 | target-miss: email digest for every postmeta set with an email-rule... | fixed in fbe62fb |
| F-35 | Medium | high | no | performance | cmd/wanonymizer/m008_memory_test.go:49 | target-miss: memory test has no submitter rows; entry-to-user map (... | fixed in 9dec937 |
| F-36 | Low | high | no | performance | README.md:1839 | target-miss: documented 16 B per entry; measured ~72 B (also testin... | fixed in fbe62fb |
| F-37 | Medium | high | no | correctness | internal/anonymize/forms.go:484 | edge-path: with no CF7 `_form` in the dump, every postmeta `_field_... | fixed in fbe62fb |
| F-38 | Medium | low | no | correctness | packs/gravity-forms.yaml:347 | edge-path: GF draft `files` member only swept; original uploaded fi... | fixed in f5ef4a7 |
| F-39 | Medium | high | no | correctness | internal/testutil/forms.go:21 | wrong-result: FileRedrawError keeps any last-dot part as extension ... | rejected |
| F-40 | Medium | high | no | security | internal/anonymize/forms.go:625 | insecure-default: WPForms `fields` unreadable by the reader or reje... | fixed in 7bf40fc and 4f2d694 |
| F-41 | Medium | medium | no | security | packs/contact-form-7.yaml:30 | sensitive-data-exposure: Flamingo `_fields` key (old dumps, R-011) ... | fixed in 337d926 |
| F-42 | Medium | medium | no | security | packs/wpforms.yaml:415 | sensitive-data-exposure: protected file path undoes D-04 [dup of P16] | fixed in 1c93cc2 and f5ef4a7 |
| F-43 | Medium | low | no | security | packs/wpforms.yaml:107 | sensitive-data-exposure: WPForms value_raw element `name` (original... | fixed in 1c93cc2 and f5ef4a7 |
| F-44 | Medium | low | no | security | packs/gravity-forms.yaml:152 | sensitive-data-exposure: GF file row key = SHA-512 (of the URL?) ke... | fixed in f5ef4a7 |
| F-45 | Medium | low | no | security | packs/wpforms.yaml:232 | sensitive-data-exposure: `post_data_raw` entry meta kept and swept | rejected |
| F-46 | Medium | low | no | security | packs/gravity-forms.yaml:346 | sensitive-data-exposure: resume token may sit in draft `source_url`... | fixed in a60c934, f5ef4a7, and dc95803 |
| F-47 | Medium | medium | no | security | cmd/wanonymizer/gf_notification_to_email_test.go:22 | sensitive-data-exposure: toEmail canary checked in stdout only (not... | fixed in f797279 |
| F-48 | Medium | medium | no | security | cmd/wanonymizer/fluent_gateway_feed_secrets_test.go:86 | sensitive-data-exposure: gateway secrets and feed URLs scanned in s... | fixed in f797279 |
| F-115 | Medium | high | no | correctness | packs/forms.go:425 | regression: a forms type map whose only input is `value` fails to l... | fixed in a6b55f2 |
| F-116 | Medium | high | yes | correctness | packs/fluent-forms.yaml:692 | wrong-result: the email summary option's settings become email addr... | fixed in 1de2e06 |
| F-117 | Medium | high | no | security | internal/anonymize/forms.go:264 | insecure-default: on a FILE, a form entry key of a post with no pos... | fixed in 7b5cc06 |
| F-118 | Medium | high | no | security | internal/anonymize/anonymize.go:2977 | sensitive-data-exposure: `sender-name` keeps a bracketed or braced ... | fixed in 0aef699 |
| F-119 | Medium | high | no | correctness | internal/anonymize/forms.go:174 | regression: posts before postmeta: a known page's `_field_` key is ... | fixed in e11d62d |
| F-120 | Medium | high | no | spec/intent | internal/anonymize/anonymize.go:3030 | ac-not-met: the sender-name tag grammar rejects real tags (GF `{Pho... | fixed in c76e6dc and 6cb4809 |
| F-121 | Medium | high | no | security | packs/wpforms.yaml:469 | sensitive-data-exposure: `sweep: false` keeps an address typed into... | fixed in 6c0f438 (record D-34) |
| F-122 | Medium | medium | no | security | packs/wpforms.yaml:464 | sensitive-data-exposure: `sweep: false` keeps add-on keys and the l... | fixed in cedd99d and e3c4d96 (record D-34) |
| F-123 | Medium | high | no | checker | DoD golden-dump canary item | check-failed: the D-34 WPForms keys of fix loop 1 have no canar... | fixed in 8891743 but for 3 template keys, F-125 |
| F-124 | Medium | high | no | checker | DoD README and pack docs item | check-failed: the docs say any GF label is a tag; a label with `@`... | fixed in 44141e1 (record D-35) |
| F-56 | Low | high | no | simplicity | packs/gravity-forms.yaml:357 | duplicate-logic: types maps copied per table (drift breaks AC-02) | listed |
| F-58 | Low | medium | no | simplicity | internal/anonymize/forms.go:683 | unneeded-code: forms branches for rules no types map uses (nickname... | listed |
| F-60 | Low | high | no | simplicity | internal/anonymize/forms.go:1201 | duplicate-logic: newFormReading vs formsInsert build formBlock (alr... | listed |
| F-66 | Low | medium | no | test quality | cmd/wanonymizer/forms_engine_test.go:134 | shape-only-assertion | listed |
| F-70 | Low | high | no | data/API contract | packs/forms.go:379 | contract-undocumented: a literal rule in a forms type quotes its te... | fixed in bc761e7 |
| F-71 | Low | high | no | data/API contract | packs/forms.go:424 | contract-undocumented: config forms block numbered in the merged list | fixed in bc761e7 |
| F-72 | Low | high | no | data/API contract | .specstral/architecture/pack-format.md:8 | contract-undocumented: report JSON section lacks the two new keys (... | fixed in the record commit (pack-format.md report keys) |
| F-73 | Low | medium | no | data/API contract | docs/packs.md:264 | a name in the run's style and language | fixed in fbe62fb |
| F-74 | Low | low | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:281 | doc-unclear | fixed in d6a7e1d |
| F-75 | Low | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:253 | doc-example-broken: no -w http_code | fixed in d6a7e1d |
| F-76 | Low | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:267 | doc-unclear: partial GF save | fixed in d6a7e1d |
| F-77 | Low | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:180 | doc-unclear: originals list | fixed in d6a7e1d |
| F-78 | Low | high | no | documentation quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:315 | doc-unclear: no count before | fixed in d6a7e1d |
| F-79 | Low | high | no | documentation quality | README.md:994 | by the type of the same field in its entry | fixed in 2b6fbd0 |
| F-80 | Low | high | no | documentation quality | docs/packs.md:282 | doc-wrong: file-url keeps only a known extension, drops query | fixed in 2b6fbd0 |
| F-81 | Low | high | no | documentation quality | docs/packs.md:739 | doc-wrong: example differs from the pack it claims to copy | fixed in fbe62fb |
| F-100 | Low | high | no | documentation quality | internal/anonymize/forms.go:948 | doc-wrong: form postcode: any two letters used as a code; a name wi... | fixed in 2b6fbd0 |
| F-101 | Low | medium | no | documentation quality | internal/anonymize/forms.go:772 | doc-wrong: nickname in forms types never the submitter's login [wit... | fixed in 2b6fbd0 |
| F-102 | Low | high | no | documentation quality | packs/packs.go:111 | doc-wrong: package doc lacks `payment` | fixed in fbe62fb |
| F-103 | Low | high | no | documentation quality | packs/packs.go:230 | doc-wrong: FileURL doc comment [with D14] | fixed in fbe62fb |
| F-105 | Low | high | no | documentation quality | packs/packs.go:2150 | doc-wrong: doc comment lacks forms types | fixed in 2b6fbd0 |
| F-106 | Low | high | no | security | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:177 | sensitive-data-exposure: uat originals list misses values (message,... | fixed in d6a7e1d |
| F-107 | Low | medium | no | security | cmd/wanonymizer/m008_forms_test.go:66 | sensitive-data-exposure: no test that kept canaries stay out of the... | listed (+40 more Low) |
| F-108 | Low | low | no | security | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:148 | insecure-default: uat mails go to unreserved .com domains; only Mai... | fixed in d6a7e1d |
| F-111 | Low | medium | no | correctness | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:324 | wrong-result: no runnable Ninja/Fluent submission command | fixed in d6a7e1d |
| F-114 | Low | medium | no | test quality | cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md:74 | missing-ac-test: HTTP block never checked on the copy | fixed in d6a7e1d |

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
| D-28 | A new rule `sender-name` for a form notification's sender name: a merge tag keeps its bytes and the text beside it gets a name; only on the sender-name settings of the five packs (F-02) | The user's choice (2026-12-16, gate 3): AC-03 keeps every merge tag, and the plain `name` rule still replaces a bracketed name in every other column | No new rule: a merge tag in a sender name becomes a name |
| D-29 | A key set with no submitter links only its keys after its `email`-ruled key to that email's user, read in the run, not in the first pass (F-34) | The user's choice (2026-12-16, gate 3): no per-set state in the first pass, so memory does not grow with legacy orders; a guest Flamingo message's `_from_name` gets a name of its own | A hold of each set's rows to link the whole set: more code and memory |
| D-30 | A JSON or serialized path can hold a `*` for each object key (or a key-name pattern) in a middle part, and a `json:`/`serialized:` value can leave the strings that no rule names unswept; the WPForms form post uses both, so it keeps every byte outside its notification rules (F-21, F-28) | The user's choice (2026-12-16, gate 3): AC-03 | Accept and name the risk in the README |
| D-31 | A definitions block can read every key of its set (`keys: ["*"]`), kept byte for byte and not swept; `nf3_field_meta` uses it (F-29) | The user's choice (2026-12-16, gate 3): AC-03 | Accept and name the risk in the README |
| D-32 | A Flamingo or Ninja Forms `_field_` value of a post whose type the run does not know (on stdin, where postmeta comes before posts; on a FILE without that post's wp_posts row) fails closed: it is read as the plugin's entry value, so a value that no definition types is filler and counted (D-06, D-12); another plugin's `_field_` key of such a post is filled too, and the README says so; a post the run knows to be of another type keeps no rule (D-25) | The user's choice (2026-12-16, gate 3): AC-04 holds on stdin, and nothing leaks (F-04, F-23, F-117) | Keep and sweep such values, the risk named in the README: AC-04 not met on stdin |
| D-34 | The WPForms form post (D-30, `sweep: false`) also rules its notification `subject` and `message`, `settings.confirmations.*.message`, and the legacy `notification_subject` and `confirmation_message` with `emails-in-text`; the legacy notification keys (`notification_email`, `notification_fromaddress`, `notification_replyto` email-list, `notification_fromname` sender-name); `payments.paypal_standard.email` email; and empties each key of WPForms' own redaction list at any depth (`**.<key>`: password, form_locker_password, protection_password, secret, client_secret, api_key, access_token, refresh_token, private_key, and the like) | AC-03 (literal addresses of notification and confirmation settings) and the Out-of-scope promise that add-on keys are not kept as they are (F-121, F-122); other unread add-on keys stay unswept in a form definition, named in the README | Sweep the whole form post again: D-30's field references and defaults change |
| D-35 | A braced text with an `@` stays no merge tag in a sender name, also a Gravity Forms field tag whose label holds an `@`; the README and docs/packs.md say so (F-124) | Fail-closed as F-118: such text gets a name, so no address in braces is kept; the copy's mail is blocked, so a broken tag costs little | Accept an `@` in a GF label, as Gravity Forms does: a braced address with a colon and an ID would keep its bytes |

## UAT log

- change: the AC-07 DDEV import check (2026-12-16, at 41558a7) passed every step after six setup workarounds (WordPress 7.2 for Flamingo 2.7.0; DDEV rewrote wp-config.php and dropped the HTTP block; Fluent Forms' contact form had no notification; plain permalinks; Ninja Forms 3.16.3 moved its list to REST; Gravity Forms rejects `@example.com` on a submission) → D-36, fixed in 68e15e9
- bug: F-125, the WPForms template's three D-34 `emails-in-text` keys had no canary → fixed in 655ae2b (red: 9 failing with the three template rules removed: each key kept its canary, FILE, stdin, --strict)
