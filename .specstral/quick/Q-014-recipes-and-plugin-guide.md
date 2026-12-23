---
id: Q-014
title: recipes and plugin guide
type: docs
rigor: lean
status: building
spec_hash: 86ac414a83c5c3cbfc9fa6a63097987df5e2cd900bb841a2b56d0cf1ec5667c5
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
- [ ] review
- [ ] verify

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The guide asks that a pull request for a new pack holds four parts: the pack, its line in `packs/packs.go`, a Go test with made-up values, and its docs. The guide gives a small test to copy. | The user's choice: the Definition of Done asks for a test of each rule. | Take only the pack and a made-up dump, and let the maintainer write the rest. |
| D-02 | The guide asks for an issue with the "Idea" form before the work on a new pack. | The user's choice: `.github/ISSUE_TEMPLATE/idea.yml` already asks for a plugin that the tool does not cover, and an early no saves the contributor's time. | A pull request with no issue before it. |
| D-03 | The multisite recipe needs the command that changes the domain of a network, so this quick tries it on a test network and corrects `docs/restored-copy.md` where it is wrong. The line of the run report on the domain stays as it is, in B-103. | A recipe with a command that nobody tried can leave the copy on the live domain. A change of the report is a change of the program, not of the docs. | Leave B-103 whole, and give the untried command in the recipe. |
