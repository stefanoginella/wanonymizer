---
id: M-008
---

## Checklist

- [x] T-01: the `forms` block and the `file-url` rule in the pack format, with their load errors, `architecture/pack-format.md`, `docs/packs.md`, and the format tests
- [x] T-02: `internal/forms`, the five readers of definitions and entry keys, with unit tests on the R-011 and R-012 shapes
- [x] T-03: the run's form state: definitions in the first pass and on stdin per site, entry values by kind in rows, keys, and JSON, the D-06 and D-12 filler and counts, form addresses through the M-005 address code and hold, and `file-url` in `internal/pseudo`
- [ ] T-04: the Gravity Forms pack
- [ ] T-05: the WPForms pack
- [ ] T-06: the Contact Form 7 and Flamingo pack
- [ ] T-07: the Fluent Forms pack
- [ ] T-08: the Ninja Forms pack
- [ ] T-09: the report lines and the packs line, the README, and the uat import check `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`
- [ ] review
- [ ] verify

## AC tests

- 684ae25: go test -count=1 -timeout 25m -run '^(TestForms.*|TestTheReportsNameTheFormPacksAmongThePacksWithRules|TestTheReportsNameEveryPackAndTheKeptGatewayIDsOnlyAfterAnExtensionRow|TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture|TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix|TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory)$' ./cmd/wanonymizer/ → 19 failing: no form packs (canaries, IPs, and phones stay; entry values not ruled by kind; file names kept; logs and notes keep their text; no report counts); the 4 AC-06 compares fail only on the packs line; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-008.AC-07-import-check.md`

## Blockers

- Gate 3: an email address inside free text (the Gravity Forms confirmation `message`, Contact Form 7 `_mail` `sender` "Name <address>" and `additional_headers` "Reply-To: …\nCc: …\nBcc: …") has no rule of the fixed list that replaces it and keeps the other bytes (the sweep skips RFC 2606 domains such as `mail.test`; `email-list` would replace the whole text). Options: A, a new rule `emails-in-text` (each address in a text gets the run's email replacement, every other byte kept); B, widen `email-list` to replace each address found anywhere in a part; C, the sweep replaces reserved-domain addresses in ruled columns.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-14 | The `name` rule builds a full name of two or more words from its parts in every table: the first-name replacement of the first word and the last-name replacement of the rest, joined by a space (`fullName`, `internal/anonymize/forms.go`, T-03) | AC-02 and AC-04 need one person's full name equal to its first and last parts (WPForms `value`, `first`, `last`) and the same in form and payment rows; no other test changed result | A full name drawn whole: the full name and its parts no longer match, and one person gets two names |
| D-15 | Only a known file extension (a fixed list of upload types, compared without case) is kept by `file-url`, and a folder URL drops its query and fragment (2ac6557) | A word after the last dot (`Ada.Lovelace`) or a query can hold a name; D-04 keeps the file type, not words | Any 1 to 16 letters and digits as the extension: a surname after a dot stays |
