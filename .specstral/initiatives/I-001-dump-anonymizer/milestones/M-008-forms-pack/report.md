---
id: M-008
---

## Summary

Five form packs (Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, Ninja Forms), the `forms` block with its five Go readers (`internal/forms`), the run's form state, and the rules `file-url`, `emails-in-text`, `name-or-email`, `name-and-email`, `email-slug` (T-01 to T-09, D-14 to D-21; spec amendments D-19, D-20, D-22). Every AC test but the AC-07 uat checklist passes at 5471912. AC-test commits: 684ae25, d2e6aad, c65e990.

Review round 1 (16 lens reviewers, 62 verifiers): 114 findings, 48 Medium+ of which 42 confirmed and F-31, F-39, F-45 rejected; F-05 and F-36 lowered. Working files: `.specstral/.local/tmp/m008-dedup.md` (F-## to lens findings), `m008-votes.md` (verdicts), `m008-repros/` (reproduction tests with their target paths), `m008-findings-table.md` (the table to write into `## Findings`). Five gate-3 questions are open (`## Blockers`); the confirmed findings without a gate go to fix round 1.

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
