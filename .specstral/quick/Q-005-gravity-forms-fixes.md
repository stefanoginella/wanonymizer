---
id: Q-005
title: gravity forms fixes
type: feature
rigor: strict
status: building
spec_hash: 5b2c84fb2e1b71fc2518b4a73f2488cf61d1370c4ad7582ca23b091f0efbd98c
ac_test_commits:
  - 616944aff3afd64368258b53cd4dd5b6baeffb06 5b2c84fb2e1b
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
- [ ] review
- [ ] verify

## AC tests

- 616944a: go test -count=1 -run 'TestAGravityFormsRadioValueThatIsNoChoiceOfItsFieldBecomesFiller|TestTheReadmeGravityFormsPartNamesTheEmailCheckAndItsFilter' ./cmd/wanonymizer/ → 2 failing: AC-01, default and --strict, the 7 radio values that are no choice stay as they were, no filler; AC-02, the README's Gravity Forms section names neither example.com nor gform_email_field_rejectable_values

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every radio field: any value that is no configured choice becomes filler | The user's choice: it also catches a typed answer of a form whose Other choice was turned off later | Only fields whose Other choice is on: such a typed answer would stay |
