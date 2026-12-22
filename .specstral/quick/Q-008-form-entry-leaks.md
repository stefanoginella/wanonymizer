---
id: Q-008
title: form entry leaks
type: feature
rigor: strict
status: released
spec_hash: 1acb300040128585469916906d93d5430a45be3b4f0df573f1a9878711ded3dd
ac_test_commits:
  - 8263c5ae178e83ca49487a1ff41924b4c3474100 1acb30004012
changelog:
  - "Security: A form value that is not in the form's list of choices now becomes filler, such as the text that a visitor typed beside the last option of a Contact Form 7 field with `free_text`: in Contact Form 7 checkbox, radio, and select fields, and in Gravity Forms select, multiselect, and checkbox fields and option, shipping, product, and quantity fields with choices."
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
- [x] review (8 lenses, 2 fix rounds, 3 re-reviews; skipped: UI/a11y: no UI; agent instructions: no prompt, skill, agent, AGENTS.md, or CLAUDE.md change)
- [x] verify (checker at cc39b07: `make check` exit 0, also uncached under `-race`; the Definition of Done met; `specstral check Q-008` 0 errors; AC-test commit 8263c5a red, 5 of 6 as recorded; CI on PR #18, run 50985679636: every job green but `test (macos-latest)` skipped: GitHub gave it no runner in 2 attempts ("not acquired by Runner of type hosted"), and its commands `go test -short ./...` and `go build ./...` pass on a local macOS arm64; no session check applies: the DDEV import checks are `uat`'s)

## AC tests

- 8263c5a: go test -count=1 -run 'TestAContactForm7ValueThatIsNoChoice|TestAGravityFormsValueThatIsNoChoice|TestAGravityFormsMultiselectKeepsOnlyChoices|TestATypedLatin1AnswerOfAGravityFormsRadioField|TestALatin1ValueThatIsNoChoice' ./cmd/wanonymizer/ → 5 of 6 test functions failing: each value that is no choice of its field stays as it was, no filler. The sixth, the latin1 radio test of B-076 (AC-03), is green: the radio check of Q-005 already handles it, and the test goes red with the mutant `w.Alt == ""`

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | partly | correctness | internal/anonymize/forms.go:806 | wrong-result: under latin1, a Contact Form 7 list whose `s:` counts UTF-8 bytes (`s:5:"Caf\xe9"`) becomes filler whole, its choices too, and is no longer counted as unreadable | fixed in 69d6026 (red: a list of choices became filler whole; panel: 3 confirmed) |
| F-02 | Medium | high | no | data/API contract | internal/forms/forms.go:321 | breaking-change: a config that rules a choice type by input (`checkbox: {"2": empty, "*": keep}`) loses that rule for a value that is no choice | fixed in 69d6026 (red: 3 values ignored the config's input rule; D-04) |
| F-03 | Medium | high | no | data/API contract | internal/anonymize/forms.go:791 | breaking-change: with a config rule such as `select: emails-in-text`, a serialized value that is no choice is emptied, not ruled string by string | fixed in 69d6026 (red: the serialized select value was emptied; D-04) |
| F-04 | Medium | high | no | data/API contract | docs/packs.md:808 | doc-wrong: the example of the pack's blocks shows the old `checkbox: keep`, and no text shows how to rule `other` | fixed in 9ceae19 (red: "Zed old answer" kept with the docs block) |
| F-05 | Medium | high | no | documentation quality | README.md:997 | doc-missing: README and docs/packs.md:706 say that a JSON or serialized value keeps its structure; a value that is no choice becomes filler whole, a JSON list only when it holds strings only | fixed in 9ceae19 |
| F-06 | Medium | high | no | security | internal/anonymize/forms.go:785 | ac-not-met: a plain Contact Form 7 value that is no choice and reads as JSON keeps its numbers and names (also spec/intent, correctness, test quality) | fixed in 69d6026 (red: `[5550100]` and a JSON object kept; D-05) |
| F-07 | Medium | high | no | spec/intent | internal/forms/cf7.go:100 | ac-not-met: under latin1, a Contact Form 7 choice with a no-break space becomes filler (also test quality) | fixed in 69d6026 (red: "Kcnry mon" became filler under latin1) |
| F-08 | Medium | high | no | test quality | cmd/wanonymizer/q008_cf7_choices_test.go:34 | missing-ac-test: Contact Form 7 6.2.6 stores a select as a serialized list; no test covers it | fixed in 69d6026 (test only, green; red with a mutant that skips a select in a list) |
| F-09 | Medium | high | no | test quality | cmd/wanonymizer/q008_latin1_test.go:78 | missing-ac-test: no latin1 test of a draft, a JSON multiselect, or a `value\|price` | fixed in 69d6026 (test only, green; red with the mutant `choiceText(old, cs)` for a JSON string) |
| F-10 | Medium | medium | no | test quality | cmd/wanonymizer/q008_gf_structured_text_test.go:34 | missing-ac-test: no draft with a JSON-like answer that is no choice | fixed in 69d6026 (test only, green; red with a mutant that opens JSON-like draft strings) |
| F-11 | Medium | high | no | correctness | internal/anonymize/forms.go:1211 | regression: a choice whose value is itself JSON or serialized text is rewritten inside (also spec/intent) | fixed in 69d6026 (red: 10 choices rewritten inside; D-05) |
| F-12 | Low | medium | no | correctness | internal/forms/gravity.go:41 | edge-path: `choice\|10.00` is no choice, though D-03 says a plain number (the Medium copy of spec/intent: rejected: quote not found: internal/forms/forms_test.go:285) | fixed in 69d6026 |
| F-13 | Medium | high | no | spec/intent | internal/forms/cf7.go:124 | ac-not-met: a Contact Form 7 choice with a backslash becomes filler: WordPress removes it from the stored value | fixed in 69d6026 (red: "Kcnry AB" became filler) |
| F-14 | Medium | medium | no | correctness | internal/forms/gravity.go:86 | ac-not-met: a product, option, shipping, or quantity field with choices and no `inputType` gets no check (also spec/intent, security) | fixed in 69d6026 (red: 4 values kept), only for a missing or empty `inputType` |
| F-15 | Medium | medium | no | spec/intent | internal/forms/gravity.go:175 | ac-not-met: a checkbox or radio choice value with a raw `&` is stored as `&amp;` and becomes filler (also correctness) | fixed in 69d6026 (red: 3 `&amp;` values became filler) |
| F-16 | Medium | high | no | test quality | docs/packs.md:684 | missing-ac-test: two forms that use one tag name for a checkbox and a radio: a choice of both becomes filler, the docs say it stays | fixed in 69d6026 (red: the choice became filler) |
| F-17 | High | high | yes | security | packs/gravity-forms.yaml:249 | sensitive-data-exposure: Gravity Forms copies a product, option, or shipping value into the entry's `gform_product_info_*` and `submission_data` rows, which stay (also spec/intent, correctness) | listed, B-085 |
| F-18 | Medium | high | yes | security | packs/gravity-forms.yaml:317 | sensitive-data-exposure: the text typed in a product field with a price that the visitor enters stays (also spec/intent) | listed, B-086 |
| F-19 | Medium | high | yes | security | internal/anonymize/forms.go:790 | sensitive-data-exposure: a free-text or deleted field's answer that reads as JSON (`[5550105]`) keeps its numbers and names | listed, B-087 |
| F-20 | Medium | high | yes | security | packs/gravity-forms.yaml:271 | sensitive-data-exposure: the suffix, and a prefix without choices, of a name field are typed text and stay | listed, B-088 |
| F-21 | Medium | high | yes | data/API contract | internal/forms/gravity.go:25 | contract-undocumented: `multi_choice` and `image_choice` are not mapped (each choice becomes filler), a config that maps them gets no `other`, and `post_category` has no check | listed, B-089 |
| F-22 | Low | medium | no | simplicity | internal/forms/gravity.go:33 | naming: `gfProductTypes` holds two facts in one map | fixed in 69d6026 |
| F-23 | Low | medium | no | simplicity | internal/anonymize/forms.go:789 | duplicate-logic: up to three lookups and two copies of one value for one decision (also performance) | fixed in 69d6026 |
| F-24 | Low | high | no | documentation quality | README.md:990 | doc-wrong, 8 places: the price rule and its field types, the pack comment on a field "without choices", the part after a pipe, `data:` beside quoted values, the memory section, other charsets, a JSON list with numbers | fixed in 9ceae19 |
| F-25 | Low | medium | no | test quality | internal/forms/forms_test.go:313 | test-bloat: three cases repeat the golden test; and no test checks that a kept choice is still swept (q008_cf7_choices_test.go:21) | fixed in 69d6026 |
| F-26 | Low | medium | no | simplicity | internal/forms/forms.go:189 | unneeded-code: `lens` copies facts of `choices` | rejected: with it, a cut tries each distinct length once, not each of up to 5,000 choices; the performance lens measured that form as linear |
| F-27 | Low | medium | no | simplicity | cmd/wanonymizer/q008_helpers_test.go:59 | duplicate-logic: `q008PHPList` and `assertNoLatin1Typed` repeat older helpers | listed: AC-test files stay as committed |
| F-28 | Low | medium | no | performance | internal/forms/forms.go:237 | unbounded-read: every choice of every choice field stays in memory, about 140 B each (1M choices: 160 MB); it grows with forms, not entries | listed |
| F-29 | Low | low | no | performance | internal/forms/gravity.go:152 | unbounded-read: a JSON multiselect is parsed twice (about 18% slower on such rows) | listed |
| F-30 | Low | low | yes | test quality | README.md:990 | missing-ac-test: no test that an old choice in `gf_form_revisions` does not count | listed |
| F-31 | Medium | high | yes | security | internal/anonymize/forms.go:609 | ac-not-met: with two tags of one name and two choice types, a Contact Form 7 value that is no choice and reads as JSON keeps its numbers and names (also spec/intent; re-review 1) | fixed in b65c2a9 (red: 4 failing: `[5550100]` and a JSON object kept) |
| F-32 | Medium | high | yes | correctness | internal/anonymize/forms.go:810 | wrong-result: under latin1, the older Flamingo `_fields` value whose `s:` counts UTF-8 bytes becomes filler whole, its choices too; nothing leaks (re-review 1) | listed, B-015 (the general reading limit) |
| F-33 | Medium | medium | yes | security | internal/forms/gravity.go:93 | ac-not-met: choices that a form stores as a JSON object (a PHP list with a gap) are not read: with no `inputType` a value that is no choice stays, else each real choice becomes filler (re-review 1, and a lead of its verifier) | fixed in 24997bc (red: 2 failing: "Rcnry-option old answer\|10" kept, a real choice became filler) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every choice field of both plugins gets the check: a value that is no configured choice of its field becomes filler, also the value of a renamed choice or of a list that a plugin fills at page load | The user's choice: the same rule as Q-005 D-01 for Gravity Forms radio fields, and a list filled at page load can hold persons | Only the fields where a visitor can type (Contact Form 7 `free_text` tags, Gravity Forms radio fields): a value outside the form's list would stay unless the sweep finds it |
| D-02 | A comma-joined Gravity Forms multiselect value stays only when all of it is made of choices; else the whole value becomes filler | Gravity Forms joins the values with commas and escapes none (R-014), so the parts cannot be told apart for certain | Filler only for the part that is no choice: a choice that holds a comma would be cut at the wrong place |
| D-03 | A Gravity Forms `value\|price` is a choice when the part before the last pipe is a choice and the part after it is a plain number; the number is not compared with the choice's price | A price that the admin changed later, or one in another currency format, is still the admin's data, and a plain number holds no typed text | Compare the price too: an old entry of a choice whose price changed would become filler |
| D-04 | A value that is no choice has the input `other` only where its type's map names `other`; with any other map or a plain rule, it keeps its own input and its structure | A project config written for v0.3.2 keeps its rules (F-02, F-03), and the pack format stays `format: 1` | `other` always, falling to the map's `*`: a config that empties an input would keep a value that is no choice |
| D-05 | A value that is a choice is decided whole before its strings are read; a Contact Form 7 value is a list of values only when it is a serialized list of strings, and one that cannot be read is emptied and counted | A choice can itself be JSON text (F-11), and each other value that the run cannot read is emptied and counted (README) | Always string by string: a choice of JSON text changes, and numbers and names in a typed answer stay |
| D-06 | Release v0.3.3 without a result of the CI job `test (macos-latest)` when GitHub gives it no runner; any other CI failure stops the release (the user's choice at the release) | The job got no runner in 2 attempts of run 51010435716 on b5c17c9; every other job is green, `main` does not require it, it was green on 38ddcd5 with the same program code, and its commands pass on a local macOS arm64 | Wait until GitHub has a free macOS runner |

## Learnings

- A check that compares a stored value with a form's definition needs a test per stored form: plain, serialized list, JSON list, JSON text inside JSON, joined by commas, with a price, and each in latin1. Most review findings were a form that no test had.
- WordPress and the plugins change a value between the definition and the entry: `stripslashes` on save, `wp_kses` entities, no-break spaces, PHP lists with a gap that become JSON objects ([R-015](../research/R-015-form-choice-corrections.md)).
- A new input name in a reader (`other`) must not take a value away from a config's own input rule: the config was written for the old names.
