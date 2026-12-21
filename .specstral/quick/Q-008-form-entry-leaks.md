---
id: Q-008
title: form entry leaks
type: feature
rigor: strict
status: building
spec_hash: 1acb300040128585469916906d93d5430a45be3b4f0df573f1a9878711ded3dd
ac_test_commits:
  - 8263c5ae178e83ca49487a1ff41924b4c3474100 1acb30004012
---

## Spec

A form entry can keep text that a visitor typed in a choice field. A Contact Form 7 `checkbox` or `radio` tag with the `free_text` option stores "Other <typed text>", and the pack keeps every value of these tags (`packs/contact-form-7.yaml`, B-067). Since Q-005, a Gravity Forms `radio` value that is no choice of its field becomes filler, but the pack still keeps every value of the other choice types (`select`, `multiselect`, `checkbox`, and `option`, `shipping`, `product`, and `quantity` fields with choices, B-068). A visitor cannot type in those, but they can hold a value that is not in the form's list ([R-014](../research/R-014-form-choice-values.md)). The fix: the reader also reads the choices of these fields, and a value that is no configured choice of its field becomes filler of its byte length, as a radio value does today; a value that is a choice stays and is swept as before. The quick also adds the missing test that a typed answer with a non-ASCII character still becomes filler in a latin1 dump (B-076). Source: B-067, B-068, B-076 of `.specstral/roadmap.md`

### Acceptance criteria

- AC-01: A Contact Form 7 value of a `checkbox`, `radio`, or `select` tag that is no choice of its tag, such as "Other <typed text>" of a `free_text` tag, becomes filler of its byte length, and a value that is a choice is kept, when a default or `--strict` run reads a site's Flamingo messages.
- AC-02: A Gravity Forms value of a `select`, `multiselect`, `checkbox`, `option`, `shipping`, `product`, or `quantity` field with choices that is no choice of its field becomes filler of its byte length, and a value that is a choice, also stored as `value|price` or in a list of choices, is kept, when a default or `--strict` run reads the entries and drafts of a form.
- AC-03: A typed answer with a non-ASCII character becomes filler and a choice with a non-ASCII character is kept, in a Gravity Forms radio field and in the fields of AC-01 and AC-02, when the dump declares `SET NAMES latin1`.

## Route

quick

## Checklist

- [x] AC-01: a Contact Form 7 choice value that is no choice of its tag becomes filler, a choice is kept (3f651b0)
- [x] AC-02: a Gravity Forms choice value that is no choice of its field becomes filler, a choice is kept (aa6dbb6)
- [x] AC-03: in a latin1 dump, a typed non-ASCII answer becomes filler, a non-ASCII choice is kept (3f651b0 for Contact Form 7, aa6dbb6 for Gravity Forms)
- [ ] review
- [ ] verify

## AC tests

- 8263c5a: go test -count=1 -run 'TestAContactForm7ValueThatIsNoChoice|TestAGravityFormsValueThatIsNoChoice|TestAGravityFormsMultiselectKeepsOnlyChoices|TestATypedLatin1AnswerOfAGravityFormsRadioField|TestALatin1ValueThatIsNoChoice' ./cmd/wanonymizer/ → 5 of 6 test functions failing: each value that is no choice of its field stays as it was, no filler. The sixth, the latin1 radio test of B-076 (AC-03), is green: the radio check of Q-005 already handles it, and the test goes red with the mutant `w.Alt == ""`

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every choice field of both plugins gets the check: a value that is no configured choice of its field becomes filler, also the value of a renamed choice or of a list that a plugin fills at page load | The user's choice: the same rule as Q-005 D-01 for Gravity Forms radio fields, and a list filled at page load can hold persons | Only the fields where a visitor can type (Contact Form 7 `free_text` tags, Gravity Forms radio fields): a value outside the form's list would stay unless the sweep finds it |
| D-02 | A comma-joined Gravity Forms multiselect value stays only when all of it is made of choices; else the whole value becomes filler | Gravity Forms joins the values with commas and escapes none (R-014), so the parts cannot be told apart for certain | Filler only for the part that is no choice: a choice that holds a comma would be cut at the wrong place |
| D-03 | A Gravity Forms `value\|price` is a choice when the part before the last pipe is a choice and the part after it is a plain number; the number is not compared with the choice's price | A price that the admin changed later, or one in another currency format, is still the admin's data, and a plain number holds no typed text | Compare the price too: an old entry of a choice whose price changed would become filler |
