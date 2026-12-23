---
id: Q-015
title: tester guide and project files
type: docs
rigor: lean
status: released
spec_hash: c6d78373a4533d047701b64c985f88686ba081a22d69e6a53d950791e691c91e
changelog:
  - "Added: a guide to test the tool on the dump of a real site, a guide for contributors, a security policy, a code of conduct, and a pull request template."
---

## Spec

The repository is public, but a visitor does not find how to test the tool on a real dump, how to contribute, or where to report a security problem, and the GitHub description still says "[Work In Progress]". This quick adds a tester guide and the project files that GitHub shows to visitors, and corrects what the docs say about the test commands. The program does not change. Takes B-057, B-079, B-084, and B-093.

### Acceptance criteria

- AC-01: `docs/tester-guide.md`, linked from `README.md`, tells step by step how to try the tool on the dump of a real site, where to look for personal data that stayed, how to check that the copy works, and how to report the result with made-up values only, when a reader wants to test the tool.
- AC-02: `CONTRIBUTING.md`, linked from `README.md`, tells how to report a problem or an idea, which changes need an issue first, how to set up the project, change it with tests and docs, run the checks, and open a pull request, and links to the guide for a new pack, when a reader wants to contribute.
- AC-03: `SECURITY.md` tells that only the newest release gets fixes, which problems to report in private and which in a public issue, how to send a private report, and what answer to expect, when a reader finds a security problem.
- AC-04: `CODE_OF_CONDUCT.md` tells which behavior is expected and where to report a violation, and `.github/PULL_REQUEST_TEMPLATE.md` asks for the change and its reason, the issue, the checks that ran, and a confirmation that no real data is in it, when a person joins the project or opens a pull request.
- AC-05: `docs/development.md` tells what `make test-race` and `make test-memory` run, and names every memory test that `make check` runs without the race detector, when a reader runs only a part of the checks.
- AC-06: The GitHub page of the repository shows the description of D-07 and the topics of D-08, when a visitor opens it.

## Route

quick

## Checklist

- [x] AC-01: `docs/tester-guide.md`, linked from `README.md` (78bf0e5, c32f4ec, 2761e33; read against the AC; its commands ran on made-up dumps with the macOS and the GNU tools)
- [x] AC-02: `CONTRIBUTING.md`, linked from `README.md` (ee5f316, c32f4ec; read against the AC; `go test -short ./...` and `make fmt tidy build` ran in a fresh clone)
- [x] AC-03: `SECURITY.md` (3b62712; read against the AC, D-02, and D-05; the private report form is turned on)
- [x] AC-04: `CODE_OF_CONDUCT.md` and `.github/PULL_REQUEST_TEMPLATE.md` (f504f12; read against the AC; the code of conduct differs from the original only in the places that it names)
- [x] AC-05: the test targets and the memory tests in `docs/development.md` (5cf64ec; the ten names are those of `test-memory` in the `Makefile`)
- [x] AC-06: the GitHub description and topics: the command of D-09 ran once on 2026-12-23, and `gh repo view --json description,repositoryTopics` shows the text of D-07 and the ten topics of D-08
- [x] review (lean, lens set docs, 1 reviewer: 6 findings, 4 Medium and 2 Low; fix round 1: c32f4ec; re-review 1 closed them and found F-07; fix round 2: 2761e33; re-review 2 closed it, no new finding; F-06 is proven by reading only, no WordPress network ran)
- [x] verify (`make check` passed: exit 0, started at f5cb367; `go test -short ./...` passed again at 2761e33; `README.md` has 200 lines and links to both pages; Definition of Done: no rule and no behavior changed, so no new golden dump; CI of draft PR #27, run 51432962102 at 2761e33: green, the Markdown-only path; skipped: step 6 of the tester guide, the check of a real copy, as it has no command of its own and links to the recipes that Q-014 ran)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | documentation quality | docs/tester-guide.md:206 | doc-wrong: step 5 says not to report a name, a street, or a phone number in digits only, without the exception for a field that a name hint covers | fixed in c32f4ec |
| F-02 | Medium | high | no | documentation quality | docs/tester-guide.md:186 | doc-example-broken: the command cuts the definition of a table with more than 8 lines, and step 7 copies from it | fixed in c32f4ec |
| F-03 | Medium | high | no | documentation quality | docs/tester-guide.md:328 | doc-example-broken: `cut` stops on macOS at a byte that is not valid UTF-8 | fixed in c32f4ec |
| F-04 | Medium | medium | no | documentation quality | CONTRIBUTING.md:97 | doc-missing: nothing on the tests that compare with recorded outputs, which a contributor must not record again; the fixer saw four or five of them fail in two worktrees with a changed output | fixed in c32f4ec |
| F-05 | Low | high | no | documentation quality | docs/tester-guide.md:123 | doc-unclear: a value after character 300 of a row does not show | fixed in c32f4ec |
| F-06 | Low | medium | no | documentation quality | docs/tester-guide.md:246 | doc-wrong: on a network, the Users screen of one site does not list every user | fixed in c32f4ec |
| F-07 | Medium | high | no | documentation quality | docs/tester-guide.md:301 | doc-wrong: a comment or a default value in a copied `CREATE TABLE` can hold real data, and step 7 did not say so (found by the re-review of c32f4ec) | fixed in 2761e33 |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The reader of the tester guide is a person who tries the tool on a dump of a real site and reports what stays or breaks. | The user's choice: the row came with the public launch work (b9ba20a). | A guide for a person who tests a website on the finished copy, or one page for both. |
| D-02 | Personal data that stayed in the output is a public bug, with made-up values. A private report is for a replacement that can be reversed, a real value in a report or an error, a dump that attacks the tool, and a changed release file. | The user's choice: `.github/ISSUE_TEMPLATE/bug_report.yml` already offers this public report. | Every leak in private, or only a leak that a built-in rule missed. |
| D-03 | The code of conduct is Contributor Covenant 3.0 (https://www.contributor-covenant.org/version/3/0/, read on 2026-12-23, CC BY-SA 4.0), and a violation goes to the private report form of the repository. | The user's choice of the contact: the form is turned on, and it publishes no address. | A public email address, or GitHub's own report function only. |
| D-04 | Q-014 is released before the build of this quick. The build starts with a merge of `main` into this branch, so that the new pages can link to `docs/recipes.md` and `docs/plugin-guide.md`. | The user's choice: both quicks change the list of pages in `README.md`, which is at its limit of 200 lines (Q-013.AC-01). | Release both together: the links do not work on this branch, and the README has a conflict at the release. |
| D-05 | `SECURITY.md` promises no fixed time for an answer: one person maintains the project and answers as soon as possible. | The user's choice: a promise that is not made cannot be broken. | A first answer within 7 or 14 days. |
| D-06 | `CONTRIBUTING.md` asks for an issue before the work on a new pack or a new behavior. A small fix, a test, or a docs change can come as a pull request at once. | The user's choice: the plugin guide already asks this for a new pack (Q-014 D-02). | An issue before every change, or before none. |
| D-07 | The GitHub description: "Replaces or removes the personal data and keys that it finds in WordPress and WooCommerce SQL dumps, for local debugging and development. Works offline." | The user's choice: it says the same as the start of `README.md`. | The text of the packages in `.goreleaser.yaml`, or the old text without "[Work In Progress]". |
| D-08 | The GitHub topics: `wordpress`, `woocommerce`, `mysql`, `mariadb`, `sql-dump`, `anonymization`, `data-masking`, `privacy`, `cli`, `golang`. | The user's choice: the constitution forbids legal labels, so `gdpr` is no topic. | The same ten and `gdpr`, or five topics. |
| D-09 | The build runs this live write once, for AC-06: `gh repo edit stefanoginella/wanonymizer --description "<the text of D-07>" --add-topic wordpress,woocommerce,mysql,mariadb,sql-dump,anonymization,data-masking,privacy,cli,golang`. | The user said yes to this exact command at gate 1, on 2026-12-23. | The user runs it as a manual action. |
