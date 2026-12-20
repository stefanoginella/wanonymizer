---
id: Q-002
title: faster CI
type: guard
rigor: strict
status: building
spec_hash: 412eb101b26ec25211ea9f117774fb04f8ba46808747a2e305fd2a902f3fdca8
---

## Spec

CI takes about 23 minutes on every pull request and every push to main, also when only Markdown changed: the Linux job `make check (Linux)` runs every step in a row (the `-race` tests about 11 minutes, the memory tests without `-race` about 9, vet and lint about 3), and a release commit holds a macOS runner (`.github/workflows/ci.yml`; run 50613438468: Windows 13 minutes, macOS 1.5). A pull request or a push to main whose changed files are all Markdown runs the Go tests once in short mode, which the doc tests of `README.md` and `docs/packs.md` are part of, and skips the other checks; any other change, or a change list that CI cannot read, runs the full checks, with the Linux steps of `make check` split into jobs that run side by side. The 5 checks that the ruleset "Require checks on main" requires keep their names and report a result on every run, so the ruleset needs no change, and `make check` on a dev machine runs the same steps as before. It takes B-053, B-054, and B-055.

### Acceptance criteria

- AC-01: A pull request whose changed files all end in `.md` gets the 5 required checks green in under 5 minutes, and `make check (Linux)` red when a doc test fails, when it is opened or updated. Check: two scratch draft pull requests on the quick branch (a README wording change; a broken README anchor), `gh pr checks`.
- AC-02: A push to main whose changed files all end in `.md` takes the same short path, and a change to any other file, or a change list that cannot be read, takes the full checks, when CI starts. Check: the change-list step run by hand on 07697fa (short), on a code commit and on an unknown base (full); `actionlint` and `zizmor` pass.
- AC-03: The full checks finish in about 13 minutes instead of about 23, all green, with `make check (Linux)` red when any Linux step fails, and `make check` passes on a dev machine, when a pull request changes code. Check: the quick's draft pull request, `gh run view --json jobs`; `make check`.

## Route

quick

## Checklist

- [x] AC-01: a Markdown-only pull request gets the short path, all 5 required checks green (cfd5e3f; check in verify)
- [x] AC-02: a Markdown-only push to main takes the short path; any other change, or an unreadable list, the full checks (cfd5e3f: the push wiring and the fallbacks came with AC-01; check in verify)
- [x] AC-03: the full checks split into side-by-side Linux jobs, about 13 minutes (a17ad0c; check in verify)
- [ ] review
- [ ] verify
