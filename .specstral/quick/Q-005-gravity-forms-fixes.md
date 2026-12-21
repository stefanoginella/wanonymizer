---
id: Q-005
title: gravity forms fixes
type: feature
rigor: strict
status: done
spec_hash: 5b2c84fb2e1b71fc2518b4a73f2488cf61d1370c4ad7582ca23b091f0efbd98c
ac_test_commits:
  - 616944aff3afd64368258b53cd4dd5b6baeffb06 5b2c84fb2e1b
changelog:
  - "Security: A Gravity Forms radio answer that a visitor typed in the Other choice no longer stays in the copy: a radio value that is not a choice of its field becomes filler, and the README explains why Gravity Forms refuses the copy's `example.com` emails and names the filter that allows them."
---

## Spec

Two Gravity Forms gaps on the copy. First, a radio field with an Other choice keeps the visitor's typed answer in both modes: the pack keeps every radio value (`packs/gravity-forms.yaml:295`), and the reader reads only each field's ID and type (`internal/forms/gravity.go:21-43`), not its choices (B-048). The fix: the reader also reads the choices of each radio field, and a radio value that is no configured choice of its field gets filler of its byte length, in entries (`gf_entry_meta`) and in drafts (`gf_draft_submissions`), whether the field's Other choice is on or not; a value that is a choice is kept and swept as before. Second, Gravity Forms 2.9.15 and later reject a front-end email value that holds `@example.com` or `@domain.com` with a validation error ("The email address entered is invalid."), on every Email field, and every email replacement of the run is at `example.com`, so on the copy a user whose replaced email is prefilled in a Gravity Forms email field cannot submit (B-038). The PHP filter `gform_email_field_rejectable_values` changes that list (source: `includes/fields/class-gf-field-email.php`, `is_email_rejected()`, Gravity Forms 2.9.15 and 3.2.3.1, read 2026-12-21). Another replacement domain would change the documented output of every email, which is a breaking change, so the quick adds a note to the README instead: what happens on the copy, and the filter that turns the check off there. Source: B-038, B-048 of `.specstral/roadmap.md`

### Acceptance criteria

- AC-01: A Gravity Forms radio value that is no choice of its field becomes filler of its byte length, and a value that is a choice is kept, when a default or `--strict` run reads the entries and drafts of a form whose radio field has an Other choice.
- AC-02: The README tells that Gravity Forms rejects a submission whose email is at `example.com` on the copy, and names the filter `gform_email_field_rejectable_values` that turns the check off, when a reader reads its Gravity Forms part.

## Route

quick

## Checklist

- [x] AC-01: a radio value that is no choice of its field becomes filler, a choice is kept (2a62258)
- [x] AC-02: the README names the Gravity Forms email check and its filter (e29233e)
- [x] review (skipped: UI/a11y: no UI; agent instructions: no prompt, skill, agent, AGENTS.md, or CLAUDE.md change)
- [x] verify (CI green on PR #13, run 50809098394; checker at d817a8b: `make check` exit 0, also `go test -race -count=1 ./...` uncached; the Definition of Done met; `specstral check Q-005` 0 errors; AC-test commit 616944a red, 2 failing as recorded; no running-environment check applies: the DDEV import checks are `uat`'s)

## AC tests

- 616944a: go test -count=1 -run 'TestAGravityFormsRadioValueThatIsNoChoiceOfItsFieldBecomesFiller|TestTheReadmeGravityFormsPartNamesTheEmailCheckAndItsFilter' ./cmd/wanonymizer/ → 2 failing: AC-01, default and --strict, the 7 radio values that are no choice stay as they were, no filler; AC-02, the README's Gravity Forms section names neither example.com nor gform_email_field_rejectable_values

## Blockers

- F-15: no test checks that a typed radio answer with a non-ASCII byte under SET NAMES latin1 still becomes filler (the raw-bytes reading `Where.Alt` of 5d226e2 could keep it); open after fix round 2. The verifier's test `TestQ005RadioTypedNonASCIIUnderLatin1BecomesFiller` (a typed `M\xfcller` beside the choice `Caf\xe9`) passes on HEAD and fails on the mutant: its text is kept in `.specstral/.local/tmp/q005_radio_latin1_typed_repro_test.go` (git-ignored); add it as `cmd/wanonymizer/q005_radio_latin1_typed_repro_test.go`, or accept the gap.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | correctness | internal/forms/forms.go:280 | edge-path: under SET NAMES latin1, a gf_entry_meta radio value that is a choice with a non-ASCII character becomes filler: the entry's cp1252 bytes are compared with the UTF-8 choices of display_meta (also reported by spec/intent, data/API contract, test quality) | fixed in f196783 (red: entry 1 (choice Café): "Inci", want it kept as "Caf\xe9") |
| F-02 | Medium | low | no | correctness | internal/forms/gravity.go:66 | edge-path: a choice is matched by exact bytes, but Gravity Forms trims a posted value and stores `&` where kses wrote `&amp;` in display_meta, so a real choice can become filler (also reported by spec/intent, data/API contract) | fixed in a5512bb (red: 2 failing: a trimmed choice value and a choice text with its entity decoded gave Input other; tags refuted: class-gf-field-radio.php allow_html() returns true) |
| F-03 | Low | high | no | documentation quality | README.md:974 | doc-missing: the docs do not say that a choice the admin later renamed or removed becomes filler in older entries, as the choices come only from the current gf_form_meta definition (also data/API contract) | fixed in 838df51 (verifier: confirmed, lowered from Medium: D-01 intends it, no leak) |
| F-04 | Low | high | no | documentation quality | README.md:1029 | doc-wrong: "every email address that the run writes is at example.com"; a kept address at a reserved domain is written too | fixed in 838df51 |
| F-05 | Low | medium | no | documentation quality | README.md:1031 | doc-unclear: "in any case" reads as letter case or as every situation | fixed in 838df51 |
| F-06 | Low | low | no | documentation quality | README.md:1033 | doc-wrong: the claims on case, no setting, the preview page, and the filter variants are not in the spec's source | rejected: the research of 2026-12-21 read them in `class-gf-field-email.php` 2.9.15 and 3.2.3.1: `stripos`, an empty list under `GFCommon::is_preview()`, `gf_apply_filters` with the form and field variants, no setting |
| F-07 | Low | medium | no | documentation quality | docs/packs.md:1515 | doc-missing: the "In short" summary still says choices are kept, with no word on the radio filler | fixed in 838df51 |
| F-08 | Low | high | no | documentation quality | internal/forms/forms_test.go:212 | doc-wrong: the test comment says a choice of "a revision" counts; the run reads no gf_form_revisions definition | fixed in 838df51 |
| F-09 | Low | medium | no | performance | internal/anonymize/forms.go:795 | unbounded-read: every plain form entry value of every reader is copied once more for the choice check | listed (no memory target missed: peaks within noise) |
| F-10 | Low | medium | no | performance | internal/anonymize/forms.go:1180 | unbounded-read: the draft decisions map keys hold a copy of each string leaf | listed |
| F-11 | Low | high | no | test quality | internal/anonymize/forms.go:1180 | missing-ac-test: no test of a JSON object that holds a radio key twice (a mutant keyed by path only survives) | listed |
| F-12 | Medium | medium | yes | security | packs/contact-form-7.yaml:147 | sensitive-data-exposure: a Contact Form 7 radio or checkbox tag with `free_text` keeps the typed text | listed, B-067 |
| F-13 | Low | low | yes | correctness | internal/anonymize/forms.go:774 | edge-path: a typed answer that parses as JSON or serialized data with no string (`[612345678]`) is not filled | listed |
| F-14 | Medium | high | no | correctness | internal/anonymize/charset.go:92 | regression: under SET NAMES latin1, a radio choice stored as UTF-8 bytes (a double-encoded site) is read as cp1252 and becomes filler since f196783; it was kept before (re-review of fix round 1) | fixed in 5d226e2 (red: entry 1 (choice Café): "Autea", want it kept as 43 61 66 c3 a9) |
| F-15 | Medium | high | no | test quality | internal/forms/forms.go:292 | surviving-mutant: no test checks that a typed latin1 answer with a non-ASCII byte still becomes filler now that the raw-bytes reading (`Where.Alt`) can keep a value; the mutant `w.Alt == ""` passes the whole suite (re-review of fix round 2) | blocker (verifier: confirmed; a test that kills the mutant is ready, green on HEAD, red on the mutant) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every radio field: any value that is no configured choice becomes filler | The user's choice: it also catches a typed answer of a form whose Other choice was turned off later | Only fields whose Other choice is on: such a typed answer would stay |
| D-02 | The radio rule stays in the pack: the reader gives a value that is no choice the input `other`, and the pack maps `radio: {"other": filler, "*": keep}` | The pack format and the reader table already allow a named input; no format change | A fixed filler in the engine for a radio value that is no choice: a rule in code, against "a pack is data" |

## Learnings

- A check that compares an entry value with text from a definition must read both in one charset: display_meta JSON decodes to UTF-8, while a latin1 entry value holds cp1252 bytes, or UTF-8 bytes on a double-encoded site.
- Gravity Forms trims a posted value and can store `&` where display_meta holds `&amp;`, so a choice match must trim both sides and decode the choice's entities.
