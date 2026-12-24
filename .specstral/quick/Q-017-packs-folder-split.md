---
id: Q-017
title: pack files apart from their loader
type: guard
rigor: strict
status: done
spec_hash: 13fbee6324a3619402d801698817fdcc6be549e172179eb693238a5833f5367a
changelog:
  - "Changed: For contributors, the code that loads the rule packs is now in `internal/packs/`, and `packs/` holds their YAML files; the program is the same. Another Go program can no longer import the loader as `github.com/stefanoginella/wanonymizer/packs`."
---

## Spec

`packs/` holds three kinds of files together: the 12 YAML files of the built-in packs, the 6 Go files that load them (the loader), and their 18 Go test files. A reader cannot see at once what is data and what is code. The loader and its tests move to `internal/packs/`, and `packs/` keeps the YAML files and one small Go file that embeds them, because Go can embed files only from the folder of the Go file or below it. The program, its output, and what the tests check do not change. Another Go program can no longer import the loader as `github.com/stefanoginella/wanonymizer/packs`; the user accepts this (D-01). The old records in `.specstral/initiatives/`, `.specstral/quick/`, and `.specstral/research/` and the released entries of `CHANGELOG.md` stay as they are. Source: the user's request of 2026-12-21.

### Acceptance criteria

- AC-01: `packs/` holds only the 12 YAML files and one Go file that embeds them, and `internal/packs/` holds the 6 loader files and their 18 test files, when the files of the repository are listed. Check: `git ls-files packs internal/packs`; git shows each moved file as a rename.
- AC-02: The program gives the same output, report, and errors as before, when the full checks run. Check: `make check`; the same number of test functions before and after (1,040, of which the 58 of the loader move with it); the diff of the Go files changes only import lines, the access to the embedded files, and comments, and no test expectation.
- AC-03: Each doc, comment, and rule that names the loader names its new place, when a reader or a tool follows it: `docs/plugin-guide.md`, `docs/packs.md`, the header comments of the YAML files, the architecture files, `testing.md`, and `internal/packs/**` in the sensitive paths of `constitution.md` and in the review paths of `.coderabbit.yaml`. Check: a search for a loader file under `packs/` finds only `internal/packs/` outside the old records; the link test of the docs passes; `specstral check` gives 0 errors.

## Route

quick

## Checklist

- [x] AC-01: the YAML files and the embedding file in `packs/`, the loader and its tests in `internal/packs/` (efcb6a4: git shows the 24 moved files as renames, 92% to 100% alike; the only new file is `packs/embed.go`)
- [x] AC-02: the same output, report, errors, and tests (`make check` exit 0 on the tree of efcb6a4; `go test -list` gives the same 1,049 names before and after on macOS; besides the import lines, the Go diff changes only the access to the embedded files and one comment; `make check` again in verify)
- [x] AC-03: the docs, comments, and rules name the new place (304a407: 10 YAML headers, only comment lines changed, `docs/plugin-guide.md`, one test comment, and `.coderabbit.yaml`; the files of `.specstral/` in the close commit; the search finds no old path outside the old records and the released changelog; the doc tests pass; `specstral check` gives 0 errors. `docs/packs.md` named no loader file, and links the load order since 57da31c)
- [x] review (lenses spec/intent, correctness, security, simplicity, documentation quality, data/API contract, agent instructions; skipped: test quality: guard unit, no tests; performance: no changed program logic; UI/a11y: no UI. 10 findings: 9 Low, 1 Medium, which is older than this unit, B-125; fix round 1 57da31c; the re-review closed F-01, F-02, and F-04 to F-07, the security re-review found nothing)
- [x] verify (checker at 57da31c: `make check` exit 0; the Definition of Done met; the checks of AC-01 to AC-03 pass; 1,040 test functions before and after, the same count in each package; `specstral check Q-017` 0 errors. CI on PR #29, run 51624002478 at 57da31c: every job green, `check-import` included, but `test (macos-latest)`: GitHub gave it no runner ("not acquired by Runner of type hosted", B-094), and its commands `go test -short ./...` and `go build ./...` pass on a local macOS arm64)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Low | high | no | documentation quality | .specstral/architecture/structure.md:6 | doc-wrong: the entry of `internal/anonymize/` names the loader only as `packs`, which is now the folder with no matcher (also reported by spec/intent, correctness, agent instructions; reported as Medium, lowered by its verifier) | fixed in the close commit |
| F-02 | Low | high | no | documentation quality | internal/anonymize/anonymize.go:2 | doc-wrong: the package comment names the loader only as `packs`, beside packages named by path (reported as Medium, lowered by its verifier, which found no other comment with the fault) | fixed in 57da31c |
| F-03 | Medium | high | yes | security | internal/packs/packs.go:903 | sensitive-data-exposure: a load error of a config `when` block prints the value that the block tests, such as an email | listed, B-125 (its verifier reproduced it; a fix would change an error text, against AC-02) |
| F-04 | Low | low | no | agent instructions | .coderabbit.yaml:48 | prompt-contradiction: the new review instruction says that every unmatched table leaks, but the constitution says that it is swept or emptied, and reported | fixed in 57da31c |
| F-05 | Low | high | no | data/API contract | .specstral/quick/Q-017-packs-folder-split.md:36 | contract-undocumented: nothing carries the end of the Go import to the release text | fixed in the close commit (the changelog entry names it) |
| F-06 | Low | medium | no | data/API contract | packs/embed.go:12 | contract-undocumented: `packs` can still be imported with its new variable `Files`, and nothing says whether others may use it | fixed in 57da31c (the package comment; D-01 in the close commit) |
| F-07 | Low | medium | no | documentation quality | docs/packs.md:1449 | doc-unclear: the page names a list in "the code", and its linked folder no longer holds that list | fixed in 57da31c |
| F-08 | Low | high | yes | simplicity | internal/packs/packs.go:756 | unneeded-code: only tests call `Core` | listed |
| F-09 | Low | high | yes | simplicity | internal/packs/packs.go:604 | unneeded-code: only tests call `RowRule` | listed |
| F-10 | Low | high | yes | documentation quality | docs/packs.md:1484 | doc-wrong: "`format: 1` until the first release", but the first release was v0.0.1 | listed |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The loader moves to `internal/packs/`, and the user accepts that other Go programs can no longer import it (2026-12-24). So the routing rule "No breaking change" passes. The changelog entry names this. The package `packs` can still be imported, but it holds only the embedded YAML files, for this module only | It separates the YAML files from the code and the tests, and all other shared packages are in `internal/`. No doc names the Go package, and the repository has 0 stars and 0 forks, so no user of it is known | The YAML files in `packs/builtin/`, with the loader still public: Go files and tests stay together, and about 27 doc links change; or `/specstral:plan` |
| D-02 | This quick adds `internal/packs/**` to the sensitive paths of `constitution.md`, a file that only `setup` and `plan` write | The rule `packs/**` covers the loader today, and the move must not take the loader off the list | A `Rule:` backlog row: the loader is not on the list until the next `/specstral:plan` |
| D-03 | One commit holds the moves and the changed import lines | A commit with only the moves does not build, because the imports still name the old folder. git shows each moved file as a rename in the one commit too | The moves in a commit of their own, as in Q-009, where the moved files still built |

## Learnings

- After a Go package moves, a search for its file paths is not enough. Comments and docs can name the package by its bare folder name (`through packs`), so search for that name too.
- When a package leaves a folder that keeps a package of the same name, an old name does not fail: it now points to the wrong package.
