---
id: Q-014
title: recipes and plugin guide
type: docs
rigor: lean
status: released
spec_hash: 86ac414a83c5c3cbfc9fa6a63097987df5e2cd900bb841a2b56d0cf1ec5667c5
changelog:
  - "Added: Two pages in `docs/`: recipes with every step from the export to a copy that is safe to open, for six common cases, and a guide to write rules for a plugin, for one site or as a built-in pack. The docs also give the right commands to change the domain of a network."
---

## Spec

The pages of `docs/` explain each flag and each key of the rule format, but no page shows a whole task from start to end. A new recipes page gives the commands for the most common cases. A new guide tells step by step how to support a plugin, a theme, or custom tables: first for one site with a project config, then as a built-in pack for everyone. `docs/packs.md` stays the reference of the format. The program does not change. Takes B-082 and B-083.

### Acceptance criteria

- AC-01: `docs/recipes.md`, linked from the README's list of pages, gives the commands in order, from the export to a copy that is safe to open, each tried on a test site, and what to check in the report, when a reader has one of these cases: a local developer copy, a run on the server so that the raw dump never leaves it, a multisite, a shop, a site with a custom plugin, or a run with `--strict`.
- AC-02: `docs/plugin-guide.md`, linked from the README's list of pages and from `docs/packs.md`, tells step by step how to find the data of a plugin, a theme, or a custom table, write its rules in a project config, test them with made-up data, and check the result, with one example that goes through every step, when a reader's site has data without rules.
- AC-03: `docs/plugin-guide.md` tells step by step how to turn such a config into a built-in pack and open a pull request: what to do before the work, the files to add or change, the test that the pack needs, and the checks to run, when a reader wants to contribute the rules.

## Route

quick

## Checklist

- [x] AC-01: docs/recipes.md, the six cases, each run from the export to a login on a test site (d9165f8; [R-019](../research/R-019-recipe-and-pack-guide-runs.md); `scp` and `ssh` were replaced by copies in one container)
- [x] AC-02: docs/plugin-guide.md, from finding the data to checking the result (f01870a; one made-up plugin through every step, with the real output of the tool)
- [x] AC-03: docs/plugin-guide.md, from a config to a built-in pack and a pull request (2c50e7c; the steps followed with a made-up pack in a worktree: its test passes, and fails for each replacing rule set to `keep`)
- [x] review (lean, lens set docs, 1 reviewer: 8 findings, 5 Medium and 3 Low; fix round 1: 058f905; re-review 1 closed them and found F-09; fix round 2: 0a093a0; re-review 2 closed it, no new finding)
- [x] verify (`make check` passed: exit 0, started at 660dc37, the doc tests again at 0a093a0; the 3 YAML examples load with `--config`; README.md has 200 lines and links to both pages, docs/packs.md to the guide; AC-01 to AC-03 read against the pages; Definition of Done: no rule changed, so no new golden dump; CI of draft PR #26, run 51415178685 at 6908f90: green, the Markdown-only path; skipped: `scp` and `ssh` to a real server, no such server; the restart of the multisite recipe with active plugins, checked by reading only)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | documentation quality | docs/recipes.md:254 | doc-missing: the multisite recipe leaves out two safety steps of the first case: turn off plugins that send email through a service of their own, and the warning on must-use plugins and drop-ins | fixed in 058f905 (read against `docs/restored-copy.md`, step 3) |
| F-02 | Medium | high | no | documentation quality | docs/recipes.md:65 | doc-wrong: "no `out.sql`" does not show a failed second run into the same folder, as the output of the first run is still there; the guide has the same gap | fixed in 058f905 (each of the 8 commands run as a first and a later run, failing and working: R-020) |
| F-03 | Medium | medium | no | documentation quality | docs/plugin-guide.md:226 | doc-unclear: the made-up test dump and the real dump have the same name, `dump.sql`, so a reader can overwrite the only copy of the raw dump | fixed in 058f905 (the example run again from step 1 to step 7; both dumps unchanged: R-020) |
| F-04 | Medium | medium | no | documentation quality | docs/recipes.md:272 | doc-unclear: the multisite recipe does not say what to do when the local server has no HTTPS | fixed in 058f905 (run on a network with subdomains and on one with folders: R-020) |
| F-05 | Medium | high | yes | documentation quality | docs/packs.md:1267 | doc-wrong: "The always list" gives `wp search-replace` without `--all-tables-with-prefix`, against the corrected `docs/restored-copy.md` | fixed in 058f905 (no other copy of the command without the flag in `docs/` or `README.md`) |
| F-06 | Low | medium | no | documentation quality | docs/recipes.md:119 | doc-wrong: the count of places that are left is wrong when the new domain contains the old one | fixed in 058f905 (run on a network with folders: R-020) |
| F-07 | Low | high | no | documentation quality | docs/plugin-guide.md:465 | doc-missing: the table of pages that a new pack changes leaves out the load order in "Writing a pack" and the list of kinds in "What the report shows" of `docs/packs.md` | fixed in 058f905 (read against `docs/packs.md`) |
| F-08 | Low | medium | no | documentation quality | docs/recipes.md:32 | doc-wrong: `mkdir -p -m 700` does not make an existing folder private | fixed in 058f905 (run on macOS and Linux: R-020); the same line in `README.md` and `docs/input.md` is B-108 |
| F-09 | Medium | high | no | documentation quality | docs/recipes.md:316 | doc-missing: "To start again, import `out.sql` again" does not say that the import turns the payment and email plugins on again, so later commands and the first page load run them (re-review 1) | fixed in 0a093a0 (read against `docs/restored-copy.md`; the full restart did not run with active plugins) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The guide asks that a pull request for a new pack holds four parts: the pack, its line in `packs/packs.go`, a Go test with made-up values, and its docs. The guide gives a small test to copy. | The user's choice: the Definition of Done asks for a test of each rule. | Take only the pack and a made-up dump, and let the maintainer write the rest. |
| D-02 | The guide asks for an issue with the "Idea" form before the work on a new pack. | The user's choice: `.github/ISSUE_TEMPLATE/idea.yml` already asks for a plugin that the tool does not cover, and an early no saves the contributor's time. | A pull request with no issue before it. |
| D-03 | The multisite recipe needs the command that changes the domain of a network, so this quick tries it on a test network and corrects `docs/restored-copy.md` where it is wrong. The line of the run report on the domain stays as it is, in B-103. | A recipe with a command that nobody tried can leave the copy on the live domain. A change of the report is a change of the program, not of the docs. | Leave B-103 whole, and give the untried command in the recipe. |
