---
id: Q-001
title: README release status
type: docs
rigor: lean
status: released
spec_hash: 020f1c6e4bbba4d0d02876ed7f74318b78e3f98389d1533b9eda122e5d5db8fc
changelog:
  - "Changed: the README says what the 0.x releases are fit for: a copy of a real dump that stays with you, to debug or develop locally, with the output and the reports kept confidential and checked before anyone else gets them."
---

## Spec

The README still says that there is no release, and not to use the tool on real data before the first one (`README.md:3-13`, `:29-30`); its intro describes the tool in the future tense (`:15-25`), and `## Install` says that the first release is not out yet (`:2185`). v0.0.1 and v0.1.0 are out. The README says instead what the released tool is fit for, describes what it does in the present tense, and lists the install channels as published. It takes B-051.

### Acceptance criteria

- AC-01: In README.md, the banner at the top and the first lines of `## Status` name no version but the 0.x releases, link CHANGELOG.md, and say that a release is fit for a copy of a real dump that stays with its user, for local debugging or development, with the output and reports confidential and checked before anyone else gets them, and with no "no release" or "before the first release" line, when a reader opens the README.
- AC-02: In README.md, the intro paragraph says what the tool does in the present tense, with no "is meant to be" or "will", when a reader reads it.
- AC-03: In README.md, `## Install` lists the channels of the published releases, with no line that says the first release is not out, when a reader reads it.

## Route

quick

## Checklist

- [x] AC-01: banner and Status: the 0.x releases fit a developer copy that stays with its user
- [x] AC-02: the intro in the present tense
- [x] AC-03: Install lists the channels of the published releases
- [x] review (lens set docs: F-01 to F-03 fixed in 9e3c324; re-review closed all three)
- [x] verify (read README.md: AC-01 banner :3-11 and Status :27-29, AC-02 intro :13-23, AC-03 Install :2184; no stale or legal-label wording by `git grep`; `make check` passed; `specstral check Q-001` clean; CI of draft PR #6 green)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | medium | no | spec/intent | README.md:27 | ac-not-met: the first lines of `## Status` point to the banner for the use and the check that AC-01 asks them to say | fixed in 9e3c324 (AC-01 says the banner and the Status lines each say it) |
| F-02 | Low | medium | no | spec/intent | README.md:5 | ac-not-met: the banner checks only the output, where D-01 checks the output and the reports | fixed in 9e3c324 |
| F-03 | Low | high | no | documentation quality | README.md:32 | doc-unclear: the Status rewrap left a short line before unreflowed lines | fixed in 9e3c324 |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The README says a release is fit for a developer copy of a real dump that stays with its user; the output and reports are confidential and checked before anyone else gets them. | The v0.1.0 external review: a successful exit cannot prove a copy safe for another recipient, and names and street addresses without a pattern stay. | Real dumps to share after a check; test and synthetic dumps only. |
| D-02 | The status names no version: "the 0.x releases", with a link to CHANGELOG.md. | A version number in the README goes stale at each release, which is the bug B-051 is. | Name v0.1.0. |
