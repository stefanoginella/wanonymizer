---
id: Q-013
title: shorter README
type: docs
rigor: strict
status: released
spec_hash: 7e77e73674f1ebfae5dc7dc2e4841374c7f3a4b0b708885262c2e398fe8c5955
changelog:
  - "Changed: The README is now short: what the tool does, install, a first run, and what stays in the output. The reference moved to pages in `docs/`, and a new part tells how to turn off email, scheduled tasks, and payments in a restored copy."
---

## Spec

`README.md` has 2,580 lines: install comes at line 2359, and the first screens describe rules, not how to use the tool. The README keeps what a new user needs (the purpose, install, a first run, what to do before the copy starts, and the limits), and the reference moves, with its facts unchanged, to pages in `docs/`. New text tells how to turn off email, scheduled tasks, and payments in a restored copy ([R-016](../research/R-016-restored-copy-off-switches.md)). The program does not change. Takes B-078 and B-081.

### Acceptance criteria

- AC-01: `README.md` has at most 200 lines and holds, in this order, what the tool does and what the 0.x releases are fit for, how to install it on each system, a first run from the export to the import with its commands and a part of its report, what to do before the copy starts, the limits, and a list of the `docs/` pages with one line on what each holds, when a reader opens it (supersedes Q-001.AC-01).
- AC-02: The pages of `docs/` hold every fact of the reference that the README held before, and every link in the README and in the pages finds its file and heading, when a reader looks up a flag, a rule, a limit, or a stop (supersedes M-009.AC-08, Q-005.AC-02, Q-012.AC-04).
- AC-03: `README.md` tells to turn off outgoing email, scheduled tasks, and payments before the first page load and the first `wp` command that loads WordPress, and links to `docs/restored-copy.md`, which gives the exact lines for each, tried on a test site, and what they do not stop, when a reader has imported the output.

## Route

quick

## Checklist

- [x] AC-02: the reference moved to the pages of docs/, every link live (first, so that no fact leaves the README before its page exists; 8957828, a92188c; a script split the old README into 1,421 sentences, rows, and lines: 23 are in no page, each one a planned change of a link, a heading, or a repeated sentence; `TestEveryLinkOfTheDocsFindsItsFileAndHeading` red with a broken file link and a broken anchor, green now)
- [x] AC-03: how to turn off email, scheduled tasks, and payments, tried on a test site (db96e16; each line run without and with its effect, then the whole page once in order, on WordPress 7.2 and WooCommerce 11.4.1: [R-017](../research/R-017-restored-copy-off-switches-runs.md), which corrects one finding of R-016)
- [x] AC-01: README.md in at most 200 lines (63132d9: 200 lines, read from the top; its values and report lines come from one real run on a made-up dump)
- [x] review (lenses of a docs unit, spec/intent and documentation quality; the other lenses do not apply to docs; 16 findings, 5 Medium of this unit confirmed by a verifier each; fix round 1: 710cfd4, 40f76ee, f6ab4e8, e0ad3fd; fix round 2: 548e104; both re-reviews closed their findings)
- [x] verify (checker at 0111aa7: every part of `make check` passed; the Definition of Done met, only comments changed outside the tests; AC-01 to AC-03 read against README.md and docs/, 1,106 old sentences, rows, and lines compared with no lost fact, 215 relative links and none broken, `php -l` clean; the WordPress runs are in R-017 and [R-018](../research/R-018-restored-copy-network-and-must-use-runs.md); CI of draft PR #25, run 51351917649 at 395d6b5: every job green)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | documentation quality | docs/restored-copy.md:63 | doc-wrong: on a network, `wp plugin list --status=active` leaves out the plugins that are active on the whole network (their status is `active-network`), so the reader misses a payment plugin (also reported by spec/intent, with the plugins of the other sites of the network) | fixed in 40f76ee (confirmed on a network with WP-CLI 3.0.1) |
| F-02 | Medium | medium | no | documentation quality | docs/restored-copy.md:57 | doc-unclear: step 3 needs the plugin files in the copy, and no doc says so; in a blank site the list is empty, and a payment plugin is active as soon as its files are copied in | fixed in 40f76ee (confirmed: files copied in after step 3, the plugin ran and its cURL request went out) |
| F-03 | Low | high | no | documentation quality | docs/restored-copy.md:14 | doc-unclear: all three steps are to come before the first `wp` command that loads WordPress, but step 3 is such a command; steps 1 and 2 must come before it | fixed in 40f76ee |
| F-04 | Low | high | no | documentation quality | docs/sweep.md:6 | doc-wrong: the opening says that every value outside the core rules gets the sweep, and leaves out the rules of the other packs and of a project config | fixed in f6ab4e8 |
| F-05 | Low | high | no | documentation quality | docs/forms.md:5 | doc-unclear: "An address as in the comments" in the opening does not say that it is an IP address | fixed in f6ab4e8 |
| F-06 | Low | high | no | documentation quality | README.md:174 | doc-wrong: the changelog link does not work in a release archive either | fixed in 40f76ee |
| F-07 | Low | high | yes | documentation quality | docs/packs.md:4 | doc-wrong: the opening leaves the five form packs out of the list of built-in packs | listed |
| F-08 | Low | low | yes | documentation quality | docs/woocommerce.md:188 | doc-wrong: "paid WooCommerce extensions" is not true of Stripe and PayPal Payments, which are free | listed |
| F-09 | Medium | high | no | spec/intent | docs/restored-copy.md:84 | ac-not-met: the list of what the lines do not stop leaves out limits of R-016: the hosts of an existing `WP_ACCESSIBLE_HOSTS`, a plugin that sends from an earlier `pre_wp_mail` callback, sockets or an SDK with a transport of its own, and incoming requests | fixed in 40f76ee (its verifier confirmed the allowed hosts and other direct connections, and refuted the other two: docs/restored-copy.md:77 covers a mail callback, :32 speaks of outgoing requests only) |
| F-10 | Medium | high | no | spec/intent | cmd/wanonymizer/input_docs_test.go:171 | missing-ac-test: the checks of M-011.AC-05 (no stdin, no pipe into anonymize) read the README and `docs/packs.md`, but not `docs/input.md`, which now holds the full text | fixed in 710cfd4 (red: docs/input.md names stdin in a sentence that does not refuse it, and pipes an unpacked dump into anonymize) |
| F-11 | Low | medium | no | spec/intent | Q-013-shorter-readme.md:17 | plan-drift: M-004.AC-04 speaks of "the README's name-hint list", which is now in `docs/sweep.md`, and is not in the supersedes list of AC-02 | listed: the result of M-004.AC-04 did not change, only the place of its list |
| F-12 | Low | medium | no | spec/intent | .github/workflows/ci.yml:78 | plan-drift: a comment says that the doc tests read `README.md` and `docs/packs.md` only (also reported by documentation quality) | fixed in e0ad3fd |
| F-13 | Medium | high | yes | documentation quality | cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md:44 | doc-wrong: the checklist of M-004 expects that a WPForms entry keeps its name and a digit-only phone, as the sweep does; since M-008 the WPForms pack replaces both | listed, B-102 |
| F-14 | Low | high | yes | documentation quality | cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md:33 | doc-wrong: the same checklist expects name hints on Flamingo's fields, which since M-008 take the rule of their form tag | listed, B-102 |
| F-15 | Low | high | yes | documentation quality | cmd/wanonymizer/input_docs_test.go:24 | doc-wrong: the comment of `mdBlocks` says that it returns slugs, but it returns the titles of the headings | listed |
| F-16 | Medium | high | no | spec/intent | docs/restored-copy.md:65 | ac-not-met: the page does not say that must-use plugins run also with `--skip-plugins`, and that step 3 neither lists nor turns them off; a payment plugin in a copied `mu-plugins` folder still runs (re-review 1) | fixed in 548e104 (confirmed with a must-use plugin whose cURL request went out in each command of step 3; the fix also covers drop-in files and the code of the theme, which its verifier found) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Ten new pages beside `docs/packs.md`: `install.md`, `usage.md` (flags, exit codes, speed), `input.md` (the dumps that it reads, what a run stops on), `core.md` (WordPress core, names, the first pass), `woocommerce.md`, `forms.md`, `sweep.md`, `report.md`, `restored-copy.md` (turn off, domain, login), and `development.md`. Each part of `### What it does not cover yet` goes to the page of its topic. | judgment: one page per question that a reader has, each short enough to search on GitHub. | One `docs/reference.md` of about 2,300 lines: as hard to read as the README today. |
| D-02 | The README keeps, in short, the facts that M-011.AC-05 asks of it (a file only, no stdin, unpack first, run on the server) and the post password `wanonymizer-post`. | A first run fails without the first ones, and a tester needs the password. | Move them too, and supersede M-011.AC-05, a part of which is about `--help`. |
| D-03 | The release archives keep `README.md` as their only doc; the README names the full address of the `docs/` folder once. | The links to `docs/` do not work inside an unpacked archive; the one to `docs/packs.md` has this limit today. | Add `docs/` to the archives: a change to the release files (`.goreleaser.yaml`, `ci.yml`), not a docs change. |
| D-04 | From B-081, the README takes: what the tool does in the first lines, one command with its result before the install section, a short install section, links to a page at the place where its topic comes up, and pages named by topic. It keeps its own limits section and one line per page in the list. It has no contents list of its own, as GitHub makes one from the headings. | The READMEs of ripgrep, gitleaks, age, wal-g, golang-migrate, lazygit, and pynonymizer, read on 2026-12-23: all 7 say first what the tool does, 5 have install in the README (gitleaks in 20 lines), 5 name their pages by topic. Only ripgrep has a limits section and none has a line per page; both stay by judgment: a user of this tool must know what it leaves in the output, and 11 pages need more than their names. | A plain list of links, or links in the text only, as most of the 7 do. |
| D-05 | `docs/restored-copy.md` gives two constants for `wp-config.php` and one small must-use plugin, which turn off all three, and the `wp plugin deactivate` command for payment plugins. | R-016: the constants alone leave core's email on, and Action Scheduler runs without WP-Cron. | The constants only: shorter, but the copy still sends email. |
| D-06 | Release v0.5.0 without a passed CI job `test (macos-latest)` when it fails twice: after a first failure, only this job runs again, once; any other CI failure stops the release | The user's choice at the release. On 76cbcf4 GitHub gave the job no runner (run 51354887167) and every other job that ran passed; `main` does not require the job, it passed on 395d6b5, which differs only in this file, and its two commands pass on a local macOS arm64 | Run the job again until it gets a runner |
