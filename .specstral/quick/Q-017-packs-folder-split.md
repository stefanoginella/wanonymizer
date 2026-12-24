---
id: Q-017
title: pack files apart from their loader
type: guard
rigor: strict
status: defined
spec_hash: 13fbee6324a3619402d801698817fdcc6be549e172179eb693238a5833f5367a
---

## Spec

`packs/` holds three kinds of files together: the 12 YAML files of the built-in packs, the 6 Go files that load them (the loader), and their 18 Go test files. A reader cannot see at once what is data and what is code. The loader and its tests move to `internal/packs/`, and `packs/` keeps the YAML files and one small Go file that embeds them, because Go can embed files only from the folder of the Go file or below it. The program, its output, and what the tests check do not change. Another Go program can no longer import the loader as `github.com/stefanoginella/wanonymizer/packs`; the user accepts this (D-01). The old records in `.specstral/initiatives/`, `.specstral/quick/`, and `.specstral/research/` and the released entries of `CHANGELOG.md` stay as they are. Source: the user's request of 2026-12-21.

### Acceptance criteria

- AC-01: `packs/` holds only the 12 YAML files and one Go file that embeds them, and `internal/packs/` holds the 6 loader files and their 18 test files, when the files of the repository are listed. Check: `git ls-files packs internal/packs`; git shows each moved file as a rename.
- AC-02: The program gives the same output, report, and errors as before, when the full checks run. Check: `make check`; the same number of test functions before and after (1,040, of which the 58 of the loader move with it); the diff of the Go files changes only import lines, the access to the embedded files, and comments, and no test expectation.
- AC-03: Each doc, comment, and rule that names the loader names its new place, when a reader or a tool follows it: `docs/plugin-guide.md`, `docs/packs.md`, the header comments of the YAML files, the architecture files, `testing.md`, and `internal/packs/**` in the sensitive paths of `constitution.md` and in the review paths of `.coderabbit.yaml`. Check: a search for a loader file under `packs/` finds only `internal/packs/` outside the old records; the link test of the docs passes; `specstral check` gives 0 errors.

## Route

quick

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The loader moves to `internal/packs/`, and the user accepts that the public Go package ends (2026-12-24). So the routing rule "No breaking change" passes | It separates the YAML files from the code and the tests, and all other shared packages are in `internal/`. No doc names the Go package, and the repository has 0 stars and 0 forks, so no user of it is known | The YAML files in `packs/builtin/`, with the loader still public: Go files and tests stay together, and about 27 doc links change; or `/specstral:plan` |
| D-02 | This quick adds `internal/packs/**` to the sensitive paths of `constitution.md`, a file that only `setup` and `plan` write | The rule `packs/**` covers the loader today, and the move must not take the loader off the list | A `Rule:` backlog row: the loader is not on the list until the next `/specstral:plan` |
