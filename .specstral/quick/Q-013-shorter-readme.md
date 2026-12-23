---
id: Q-013
title: shorter README
type: docs
rigor: strict
status: building
spec_hash: 7e77e73674f1ebfae5dc7dc2e4841374c7f3a4b0b708885262c2e398fe8c5955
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
- [ ] review
- [ ] verify

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Ten new pages beside `docs/packs.md`: `install.md`, `usage.md` (flags, exit codes, speed), `input.md` (the dumps that it reads, what a run stops on), `core.md` (WordPress core, names, the first pass), `woocommerce.md`, `forms.md`, `sweep.md`, `report.md`, `restored-copy.md` (turn off, domain, login), and `development.md`. Each part of `### What it does not cover yet` goes to the page of its topic. | judgment: one page per question that a reader has, each short enough to search on GitHub. | One `docs/reference.md` of about 2,300 lines: as hard to read as the README today. |
| D-02 | The README keeps, in short, the facts that M-011.AC-05 asks of it (a file only, no stdin, unpack first, run on the server) and the post password `wanonymizer-post`. | A first run fails without the first ones, and a tester needs the password. | Move them too, and supersede M-011.AC-05, a part of which is about `--help`. |
| D-03 | The release archives keep `README.md` as their only doc; the README names the full address of the `docs/` folder once. | The links to `docs/` do not work inside an unpacked archive; the one to `docs/packs.md` has this limit today. | Add `docs/` to the archives: a change to the release files (`.goreleaser.yaml`, `ci.yml`), not a docs change. |
| D-04 | From B-081, the README takes: what the tool does in the first lines, one command with its result before the install section, a short install section, links to a page at the place where its topic comes up, and pages named by topic. It keeps its own limits section and one line per page in the list. It has no contents list of its own, as GitHub makes one from the headings. | The READMEs of ripgrep, gitleaks, age, wal-g, golang-migrate, lazygit, and pynonymizer, read on 2026-12-23: all 7 say first what the tool does, 5 have install in the README (gitleaks in 20 lines), 5 name their pages by topic. Only ripgrep has a limits section and none has a line per page; both stay by judgment: a user of this tool must know what it leaves in the output, and 11 pages need more than their names. | A plain list of links, or links in the text only, as most of the 7 do. |
| D-05 | `docs/restored-copy.md` gives two constants for `wp-config.php` and one small must-use plugin, which turn off all three, and the `wp plugin deactivate` command for payment plugins. | R-016: the constants alone leave core's email on, and Action Scheduler runs without WP-Cron. | The constants only: shorter, but the copy still sends email. |
