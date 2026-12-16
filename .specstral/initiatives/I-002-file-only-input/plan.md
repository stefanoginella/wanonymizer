---
id: I-002
title: file only input
status: active
---

## Summary

wanonymizer reads only a regular dump file, plain or gzip, and refuses stdin, `-`, a pipe, a FIFO, and a `/dev` path. Every run then gets the first pass, so names, known users, shop addresses, and form values always get their full rules, and the weaker one-pass mode goes with its code, report counts, advice, tests, and docs. Output to stdout stays. No FILE run changes its output. The README tells a user whose raw dump must not leave the server to run the tool there.

Why now: v0.0.1 has no installed users, so the breaking change costs nothing, and every later pack would otherwise have to serve the one-pass mode too. One milestone, M-011 (feature, strict). Decisions: the exit codes of a refused input (D-01), the text report line (D-02), and the two JSON keys removed in format 1 as a one-time exception to its freeze (D-03, D-04).

## Problem

The tool reads a dump from a FILE or from stdin. On stdin (and a pipe, a FIFO, or a `/dev` path) it reads the dump once, with no first pass, so the profile and comment names do not match their users, the sweep knows only the users read so far, shop addresses can be drawn before their tax and shipping rules, and form entry values before their form definitions are filler. This one-pass mode is a weaker second mode that every pack, test, and README section has to serve, and it holds its own bugs (B-042: a config users table that takes `users` draws two users per row on stdin). Taken from the roadmap: the `## Next` row "Drop stdin input" with B-043 and B-042.

## Outcome

- The user runs `wanonymizer anonymize FILE` on a regular file, plain or gzip, and every run reads it twice: every name, known user, address, and form value gets its full rules.
- stdin, `-`, a pipe, a FIFO, and a `/dev` path are refused before anything is read; the output to stdout stays.
- The README tells a user whose raw dump should not leave the server to run the tool there.

## Scope

- In: the refusal of every input that is not a regular file; the removal of the one-pass mode (its code paths in the run, the report counts, lines, and advice, its tests and fixtures such as `forms.stdin.want.sql`); the README, `docs/packs.md`, the CLI rule of `architecture.md`, the glossary's known user, and the vision line on piping a dump.
- Out: output to stdout, which stays; gzip input, which stays; any change to the rules or the replacements of a FILE run.

## Approach

- `internal/dump` opens only a regular file (the check that `regularFile` makes today, as the gate of the run); the first pass always runs.
- Every branch of `internal/anonymize`, `internal/report`, and the form and shop state that serves a one-pass read goes; what a FILE run still needs (a FILE without a posts row, fail-closed reads) stays.
- The facts of `architecture.md` and its area files change with the code, at build's close.

## Milestones

| ID | Slug | Type | Rigor | Goal | Scope sketch |
|---|---|---|---|---|---|
| M-011 | file-only-input | feature | strict | The run reads only a regular file, plain or gzip, and refuses stdin, `-`, a pipe, a FIFO, and a `/dev` path, so every run gets the first pass and the one-pass mode with its weaker names, sweep, addresses, and form values goes (B-043, B-042). | The refusal by D-01; the one-pass branches of `internal/anonymize`, `internal/report`, and the shop and form state removed; the JSON keys and the text line of D-02 to D-04; the stdin tests and fixtures (`forms.stdin.want.sql`, the `STDIN_SIM_FILE` of `gen-forms.py`, the stdin compares of the M-009 base); the README (section `FILE, stdin, and the names`, the advice to run on the server), `docs/packs.md`, the CLI rule. Out: output to stdout and gzip input stay; no FILE run output changes. |

## Open questions

- M-011: The M-009 base tarballs (`m009-base.tar.gz`, `m009-base-mixes.tar.gz`) hold stdin outputs that are never re-recorded: keep the files as they are and skip their stdin entries, or remove those entries?

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | No FILE, or `-`, is a usage error (exit 2, with the usage); a path that exists but is not a regular file (a pipe, a FIFO, `/dev/stdin`, `/dev/fd/3`) is an open error (exit 1, `wanonymizer: <input>: <reason>`) | The tool learns a path's kind when it opens it, as with a missing file, which is exit 1 today (CLI rule, `architecture.md`) | Every refused input a usage error (exit 2): a bad path would exit unlike a missing one |
| D-02 | The text report drops the line `form entry values filled before their form definition`, which is always 0 on a FILE | A line that is always 0 tells the user nothing; the text report has no format freeze | Keep it at 0 |
| D-03 | The JSON report removes `addresses_replaced_before_rules` and `form_values_filled_before_definition` and stays at `format: 1` | The user's choice: the keys can only be non-zero on stdin | Keep both at 0 in format 1 (the freeze rule of `pack-format.md`); remove both and raise to `format: 2` |
| D-04 | D-03 is a one-time exception to the rule of `pack-format.md` that format 1 froze at the first release (v0.0.1); the rule stays as written for every later change | The user: no one installed v0.0.1, so no script reads the keys | The freeze moves to 1.0.0; raise to `format: 2` |

## Risks

- A FILE run changes while the one-pass branches go: the golden dumps and the M-009 base compares of the FILE runs must stay as they are.
