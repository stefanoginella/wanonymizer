---
id: M-008
---

## Checklist

- [x] T-01: the `forms` block and the `file-url` rule in the pack format, with their load errors, `architecture/pack-format.md`, `docs/packs.md`, and the format tests
- [x] T-02: `internal/forms`, the five readers of definitions and entry keys, with unit tests on the R-011 and R-012 shapes
- [x] T-03: the run's form state: definitions in the first pass and on stdin per site, entry values by kind in rows, keys, and JSON, the D-06 and D-12 filler and counts, form addresses through the M-005 address code and hold, and `file-url` in `internal/pseudo`
- [x] T-04: the Gravity Forms pack
- [x] T-05: the WPForms pack
- [ ] T-06: the Contact Form 7 and Flamingo pack
- [ ] T-07: the Fluent Forms pack
- [ ] T-08: the Ninja Forms pack
- [ ] T-09: the report lines and the packs line, the README, and the uat import check `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- [ ] review
- [ ] verify

## AC tests

- 684ae25: go test -count=1 -timeout 25m -run '^(TestForms.*|TestTheReportsNameTheFormPacksAmongThePacksWithRules|TestTheReportsNameEveryPackAndTheKeptGatewayIDsOnlyAfterAnExtensionRow|TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory)$' ./cmd/wanonymizer/ → 19 failing: no form packs (canaries, IPs, and phones stay; entry values not ruled by kind; file names kept; logs and notes keep their text; no report counts); the 4 AC-06 compares fail only on the packs line; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- d2e6aad: go test -count=1 -run 'TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestReportClassesAColumnByItsWhenRulesToo' ./cmd/wanonymizer/ → 2 failing (D-19): the base compares fail only on the packs line (no CF7 pack yet); the post_content class passes; TestReportClassesAColumnByItsWhenRulesToo passes

## Blockers

- Gate 3: Flamingo inbound `_from` ("Name <address>") and the contact's `post_content` ("address\nName") need their name part replaced too (AC-01 canary, AC-02); no rule does it (committed: `emails-in-text`, the name stays). Options: A, one new rule `name-and-email` (each address the email replacement, each other part, a line or the text before `<address>`, the name rule, following the user the address names); B, two narrow rules; C, build `_from` from the set's replaced `_from_name` and `_from_email` (a hold; the contact content still needs A or B); D, filler or empty (an AC change).
- Gate 3: AC-test fix: `cmd/wanonymizer/core_report_test.go` and `m005_base_allow_test.go` keep `post_name` in the kept class, but the Flamingo contact slug rule (`email-slug`, D-03) in a `when` block classes `post_name` replaced in every dump with a posts table (M-003 F-06); no output value changes. The proposed fix (`.specstral/.local/tmp/m008-post-name-allowance.diff`) moves `post_name` from kept to replaced in the report only, as D-19.
- Gate 3: scope: the Flamingo inbound message's `post_name` is a slug of its subject, which Scope turns into filler, but the slug is kept (a name in a subject stays). Options: A, empty it; B, filler; C, a slug made again from the filler title; D, keep and sweep (as today).

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-14 | The `name` rule builds a full name of two or more words from its parts in every table: the first-name replacement of the first word and the last-name replacement of the rest, joined by a space (`fullName`, `internal/anonymize/forms.go`, T-03) | AC-02 and AC-04 need one person's full name equal to its first and last parts (WPForms `value`, `first`, `last`) and the same in form and payment rows; no other test changed result | A full name drawn whole: the full name and its parts no longer match, and one person gets two names |
| D-15 | Only a known file extension (a fixed list of upload types, compared without case) is kept by `file-url`, and a folder URL drops its query and fragment (2ac6557) | A word after the last dot (`Ada.Lovelace`) or a query can hold a name; D-04 keeps the file type, not words | Any 1 to 16 letters and digits as the extension: a surname after a dot stays |
| D-16 | A new rule `emails-in-text`: each email address inside a text gets the run's email replacement, and every other byte is kept and still swept, as a `keep` value (M-005 F-22; b8e4030) (the Gravity Forms confirmation `message`, Contact Form 7 `_mail` `sender` "Name <address>" and `additional_headers`) | The user's choice (2026-12-16, gate 3): explicit, and `email-list` keeps its meaning; the sweep skips reserved domains such as `mail.test` | Widen `email-list`: an existing rule changes meaning. The sweep replacing reserved-domain addresses in ruled columns: the base outputs change |
| D-17 | A new forms-block column links a payment to its entry: `wpforms_payments` names the payment ID beside `entry: entry_id`, `wpforms_payment_meta` names `payment_id`, read in the first pass, so the payment rows and the title follow the entry's submitter (D-02) | The user's choice (2026-12-16, gate 3): an exact link by IDs | A submitter found by the original email of the same key set: cannot fix a title that holds only a name, and payment meta would still need a set column |
| D-18 | A new value-dependent rule `name-or-email`: a value with an `@` gets the email rule's replacement, any other the name rule's (`wpforms_payments.title`) | The user's choice (2026-12-16, gate 3): the title is a name or an email by kind (Scope), as `email-or-id` (M-005 report D-29) | Keep `name`: an email title becomes a name. Keep and sweep: a guest's name stays |
