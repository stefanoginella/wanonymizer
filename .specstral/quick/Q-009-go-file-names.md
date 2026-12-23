---
id: Q-009
title: Go file names without IDs
type: guard
rigor: strict
status: released
spec_hash: b00d69842d204304bf92cf3ca1255702f3ea830f3a6011f3d9ca3da414a31ae8
changelog:
  - "Changed: For contributors, the names of the Go tests say what each test checks and hold no internal IDs, and the import check runs with `-run '^Test(MariaDBImport|StrictKey)'`; the program is the same."
---

## Spec

143 Go test files start with the ID of the finding, milestone, or quick that they came from (39 `f…`, 55 `m…`, 49 `q…`), and 91 Go test functions hold such an ID in their name. A reader who does not know the IDs cannot tell from the name what a file tests. Each of these files gets a name that says its area and behavior, for example `f28_wpforms_city_default_repro_test.go` becomes `wpforms_city_default_repro_test.go`, and each of these functions loses its ID. The ID stays in a comment of the file, so the way back to the record is kept. A rule in `.specstral/testing.md` keeps new files the same. The program and what the tests check do not change. Test data files, the names of test helpers, and the old records in `.specstral/initiatives/`, `.specstral/quick/`, and `.specstral/research/` stay as they are. Source: the user's request of 2026-12-21.

### Acceptance criteria

- AC-01: No Go file has the ID of a finding, milestone, quick, or decision in its name, each renamed file names its old ID in a comment, and `.specstral/testing.md` holds the naming rule, when the files of the repository are listed. Check: a search of `git ls-files '*.go'` for an ID finds nothing; a search of each renamed file for its ID finds it; `specstral check` gives 0 errors.
- AC-02: No Go test function has such an ID in its name, and each command that selects tests by name (the import check in CI and in the README, `make test-memory`) runs the same tests as before, when the tests run. Check: a search of the test functions for an ID finds nothing; `go test -list` with the new patterns gives the same 5 import tests and 10 memory tests; CI's `check-import` job runs the 5 import tests.
- AC-03: The same number of tests runs in each package, all pass, and no test expectation differs from before, when the full checks run. Check: the test functions counted per package before and after (1,019 in all); `make check`; the diff of the Go files holds only file names, function names, and comments, and the places where a test names a renamed file, function, or test pattern.

## Route

quick

## Checklist

- [x] AC-01: no ID in a Go file name, the old ID in a comment, the naming rule in `testing.md` (b8019c0: 143 renames with no other change; e2c13f5: comments only; the rule and the new names in `testing.md` in this commit)
- [x] AC-02: no ID in a test function name, and each selection by name runs the same tests (3c84374: 91 functions; `go test -list`: the import pattern `^Test(MariaDBImport|StrictKey)` gives the 5 import tests, the Makefile's pattern 10; CI's `check-import` job in verify)
- [x] AC-03: the same number of tests per package, all pass, no expectation changed (1,019 test functions in 19 folders, each folder as at 17eb791; `make check` passed on 3c84374's tree; the only changed code lines besides the 91 function names are the 2 test names in `scripts/import_workflow_test.go`; `make check` again in verify)
- [x] review (lenses spec/intent, correctness, security, simplicity, documentation quality; skipped: test quality: guard unit, no tests; performance: no program code; UI/a11y: no UI; data/API contract: no public interface or stored format; agent instructions: no prompt files. 5 Low findings, no Medium or higher; fix round 1 daad97d, 70bbf60, 7f37862, 7f942a6; the re-review closed F-01 to F-05, the security re-review found nothing)
- [x] verify (checker at 4870680: `make check` exit 0, and the race tests again without the test cache; the Definition of Done met; `specstral check Q-009` 0 errors; the checks of AC-01 to AC-03 pass; the import check with the image that CI pins: 5 of 5 tests ran, none skipped. CI on PR #20, run 51043563884 at 4870680: every job green, `check-import` included (14 s of imports), but `test (macos-latest)` skipped: GitHub gave it no runner ("not acquired by Runner of type hosted", B-094), and its commands `go test -short ./...` and `go build ./...` pass on a local macOS arm64)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Low | high | no | correctness | cmd/wanonymizer/secret_settings_repro_test.go:12 | doc-wrong: the comment above the test states the old defect as the behavior, against the new function name and the assertions; the same in `hint_last_word`, `setting_suffix`, `token_cut_whole` (`internal/sweep/`), and `nf_addon_license` (`cmd/wanonymizer/`) (also reported by spec/intent, simplicity, documentation quality) | fixed in daad97d (3 more files with the same defect fixed too, and 3 comments in 2 files that called the code before Q-007 "today") |
| F-02 | Low | high | no | correctness | internal/sweep/phone_outranks_nested_repro_test.go:12 | naming: the file name says that the phone hint outranks the nested hints, and the test checks the opposite (also reported by spec/intent) | fixed in 7f37862 (now `nearest_hint_decides_repro_test.go`; `hint_last_word_repro_test.go` had the same defect and is now `hint_before_last_word_repro_test.go`) |
| F-03 | Low | medium | no | correctness | .github/workflows/ci.yml:231 | edge-path: nothing says that the name of a new import test must match `^Test(MariaDBImport\|StrictKey)`; with another name, its import runs in no CI job and no check fails (also reported by spec/intent, simplicity, documentation quality) | fixed in 70bbf60 (the comment of `importContainer`) and 7f942a6 (`testing.md`) |
| F-04 | Low | medium | no | simplicity | .specstral/testing.md:13 | unneeded-code: the rule that a reproduction test's file ends in `_repro_test.go` is in no AC, and 13 older files do not follow it | fixed in 7f942a6 (the sentence is removed) |
| F-05 | Low | high | no | documentation quality | internal/sweep/nested_setting_repro_test.go:26 | doc-unclear: `F-82` stands there without its milestone, against the new naming rule | fixed in daad97d |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | This quick changes only the names. The split of the `packs/` folder is a quick of its own, after this one | One quick has one concern. The split also moves the pack loader to `internal/`, so another Go program can no longer import it, and that needs its own decision | Both in one quick: up to 6 ACs, a second session for the build, and a harder review |
| D-02 | One rule for every ID: no finding, milestone, quick, or decision ID in a Go file name or a test function name. The 86 test helper names with an ID (`q008GFCases`) stay | One rule is easy to follow and to check. The helper names are seen only inside the test code | Only file names; or only finding and quick IDs, which leaves 4 test functions with an ID |
| D-03 | The naming rule goes in `.specstral/testing.md` | All 143 files are tests, and the agent that writes tests reads this file, not `structure.md` | `.specstral/architecture/structure.md` |

## Learnings

- A `go test -run` pattern that matches no test passes with exit code 0. After a change of a test name or a pattern, count the tests with `go test -list`.
- `git grep -E` on macOS does not support `\b`: it finds nothing and gives no error. Use `git grep -P`.
- `anonymizeDump` takes the name of the test as its random seed: 14 renamed tests now run with other values, and all pass.
