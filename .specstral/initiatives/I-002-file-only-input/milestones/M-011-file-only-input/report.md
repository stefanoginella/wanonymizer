---
id: M-011
changelog:
  - "Removed: **Breaking:** `wanonymizer anonymize` no longer reads stdin. Give the dump as a FILE, plain or gzip; no FILE, `-`, or an empty FILE is a usage error (exit 2)."
  - "Changed: **Breaking:** a FILE that is not a regular file (a pipe, a FIFO, a directory, a device, any path under `/dev`, a `/proc` descriptor, or a link to one) is refused before a byte is read, with exit 1."
  - "Changed: every run reads the dump twice, so profile and comment names, known users, shop addresses, and form values always get their full rules."
  - "Removed: **Breaking:** the JSON report keys `addresses_replaced_before_rules` and `form_values_filled_before_definition` and their text lines, which only a run on stdin could make non-zero; the report stays at `format: 1`."
  - "Changed: the README tells you to unpack an xz, bzip2, zstd, or zip dump to a file first, and how to keep a raw dump on the server in a private folder."
---

## Summary

M-011 makes wanonymizer read only a regular dump file, plain or gzip: no FILE, `-`, or an empty FILE is a usage error (exit 2), and a pipe, FIFO, directory, device, any path under /dev (by identity, every link hop), or a /proc descriptor path is an open error (exit 1). The input is opened once; the first pass and the run each read it through their own section reader. The one-pass mode, its report lines, the JSON keys `addresses_replaced_before_rules` and `form_values_filled_before_definition`, the stdin tests and fixtures, and the M-009 archives' stdin entries are gone; FILE outputs match the M-011 base byte for byte. Tasks T-01 to T-04 are done; review round 1 fixed F-01 to F-06 and seven Lows. The user approved three AC-test fixes at gate 3 (spec D-06, AC-test commit 68edb45). Verify and CI on draft PR #5 are green. F-13, a Windows rooted-path test whose run CI does not show, went to the backlog at release (B-045); B-044 on the backlog.

## Checklist

- [x] T-01: Refuse every input but a regular file (AC-01, AC-02): 1ac28ef; AC-01, AC-02, and the help test of AC-05 pass; the Linux-only and Windows AC-02 cases wait for CI
- [x] T-02: Remove the one-pass report lines and JSON keys (AC-04): 7269c25; AC-03 and AC-04 pass
- [x] T-03: Remove the one-pass branches, the stdin tests and fixtures, and the M-009 archives' stdin entries (AC-03): f03be50; the AC-03 base compare green throughout, memory tests pass; D-01 proof: `m009-base.tar.gz` 60 of 120 entries kept, `m009-base-mixes.tar.gz` 12 of 24, each kept entry equal to the archive at 56f70a9 (header fields and bytes), no stdin entry left
- [x] T-04: The README and `docs/packs.md` (AC-05): d70e178, with the stdin comments of five pack files (comments only); all tests pass (`go test -short ./...`)
- [x] review: 8 lenses (spec/intent, correctness, security, simplicity, test quality, performance, data/API contract, documentation quality) plus a second test-quality reviewer for the moved tests; 13 verifiers; fix round 1 (aabc1b5..1f563b9, 63c6c1b) and round 2 (fe66966, 6e7831f), each re-reviewed (combined, plus security for round 1); F-07, F-09, F-10 wait on the Gate 3 blocker, F-13 on a Windows run (skipped: UI/a11y: no UI; agent instructions: no prompts, skills, or agent files)
- [x] verify: checker at 7422fec: make check pass (gofmt; vet, lint, deps on 6 targets and host; tidy; go test -race; memory tests without -race; build); DoD: no rule changed (comments only under packs/, internal/pseudo), README and pack docs match; specstral check M-011 0 errors; AC-test commit 6d546aa red: 28 failing, all M-011 AC tests, behavior missing; each AC has passing tests naming its ID (15 tests, 81 PASS, no skip). Not run here: the Linux-only and Windows-only AC-02 tests and the F-13 Windows test (build-tagged); CI on draft PR #5 green at 2d8c22e and again at 0fd4287 after the D-06 AC-test fixes (make check (Linux) 18m41s, test (windows-latest) 16m9s): make check (Linux) 20m27s, test (windows-latest) 16m14s, test (macos-latest), govulncheck, actionlint and zizmor, release dry run; the Windows job runs without -v, so it does not show whether F-13 subtest ran or skipped

## AC tests

- 6d546aa: go test -short -count=1 -timeout 25m ./cmd/wanonymizer/ ./internal/... → 28 failing, all M-011 AC tests: no FILE and `-` still read stdin (AC-01); non-regular inputs are read, FIFOs block to the 10 s limit, a directory gets the old read error (AC-02); the forms, WooCommerce, extensions, and mix reports still hold the AC-04 keys and lines (AC-03, AC-04); help, README, and docs/packs.md unchanged (AC-05)
- 68edb45: go test -count=1 -race -run 'TestASignalRunsTheFailurePath|TestAnonymizeRefusesAnInputThatIsNotARegularFile|TestTheReadmeTellsHowToUnpackADumpAndToRunOnTheServer|TestTheDocsSayThatTheToolReadsOnlyAFileAndLinkToLiveHeadings' ./cmd/wanonymizer/, then go test -short ./... → green: the code already meets the fixed tests of D-06 (F-07, F-09, F-10), which only strengthen them; each failed its mutant when proposed

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | correctness | internal/dump/input.go:100 | edge-path: on a case-insensitive volume `/DEV/fd/N` and `/DEV/stdin` pass the /dev rule; the open shares the read offset, so the first pass reads nothing: exit 0 with 0 known users and canaries kept (also data/API contract, security) | fixed in aabc1b5 (red: 4 failing: /DEV/fd/N, /Dev/fd/N, /DEV/stdin exit 0; 0 known users) |
| F-02 | High | high | no | correctness | internal/dump/input.go:95 | edge-path: a relative symlink to /dev/fd/N, and on Linux any link to /dev/stdin or /dev/fd/N (resolved through /proc/self/fd to the file), is not refused | fixed in aabc1b5 (red: macOS 1 failing, relative link exit 0, offset 904; Linux container 3 of 3) |
| F-03 | Medium | medium | no | correctness | cmd/wanonymizer/anonymize.go:180 | edge-path: an empty FILE argument exits 1 with `wanonymizer: : cannot open the input` instead of the AC-01 usage error (also data/API contract) | fixed in ae0ec6d (red: 1 failing: exit 1, empty input name) |
| F-04 | High | high | no | spec/intent | internal/anonymize/anonymize.go:1055 | scope-creep: a users row over 64 MiB before its URL: the run no longer stopped where the first pass did, streamed the whole dump, and wrote later tables' original values of users the sweep never learned (raised from Medium: original values on stdout) | fixed in ad1260d (red: 2 failing: 68,158,363 bytes after the users INSERT, `rcnry_later_login` on stdout); stdout and stderr equal to the base binary's |
| F-05 | Medium | medium | no | security | internal/anonymize/anonymize.go:1975 | sensitive-data-exposure: the first pass reopened the input by name, so a dump renamed over the path during the run left the run's users unknown to the sweep; a first-pass open error streamed the whole dump | fixed in aabc1b5 (one open, each pass its own section reader); test 79caeb7 (red at 635be89: 19 of 20 rename delays leaked `jdoe`) |
| F-06 | Medium | medium | no | documentation quality | README.md:108 | doc-unclear: the server example wrote the raw dump into the current folder, usually the public web root, with no delete step | fixed in 943ac0d |
| F-07 | Medium | high | no | test quality | cmd/wanonymizer/signal_test.go:83 | tautological-assertion: on FILE input the signal lands in the first pass; stdout holds only the failure lines, which the new regex and the canary check accept | fixed in 68edb45 (AC-test fix, D-06) |
| F-08 | Medium | high | no | test quality | cmd/wanonymizer/m011_not_regular_linux_test.go:115 | tautological-assertion: the Linux offset check of /proc/self/fd/N cannot fail (a new open file description) | rejected: quote not found: cmd/wanonymizer/m011_not_regular_linux_test.go:115 (the line is :30) |
| F-09 | Medium | medium | no | test quality | cmd/wanonymizer/m011_not_regular_unix_test.go:109 | conditional-assertion: the FIFO-with-a-writer case never has data in the FIFO during the runs; a mutant that reads before its check passed | fixed in 68edb45 (AC-test fix, D-06) |
| F-10 | Medium | medium | no | test quality | cmd/wanonymizer/m011_docs_test.go:248 | missing-ac-test: a README that pipes `xz -dc` into anonymize passes the AC-05 docs tests | fixed in 68edb45 (AC-test fix, D-06) |
| F-11 | Low | low | no | correctness | internal/dump/input.go:51 | edge-path: a path swapped to a FIFO with no writer between the stat and the open blocks the open (also security) | listed |
| F-12 | Low | medium | no | security | internal/dump/input.go:41 | broken-access: on macOS a link swapped to /dev/fd/N after the check passes the kind checks | listed (the one open of aabc1b5 keeps both passes on their own offsets) |
| F-13 | Low | medium | no | data/API contract | internal/dump/input.go:99 | contract-undocumented: on Windows a rooted `\dev\site.sql` was refused as a /dev path | listed, B-045 |
| F-14 | Low | high | yes | data/API contract | .specstral/architecture/pack-format.md:20 | contract-undocumented: the pack format was said not frozen | fixed in 63c6c1b |
| F-15 | Low | high | yes | documentation quality | .specstral/architecture/pack-format.md:21 | doc-wrong: known users "on a FILE input" | fixed in 63c6c1b |
| F-16 | Low | high | yes | documentation quality | .specstral/architecture/structure.md:6 | doc-wrong: the first pass "on a regular file" | fixed in 63c6c1b |
| F-20 | Low | high | no | simplicity | internal/dump/input.go:114 | unneeded-code: the nil-file guard of `Close` was the stdin case | fixed in aabc1b5 (it now marks a reader from `Again`) |
| F-21 | Low | medium | no | simplicity | internal/anonymize/anonymize.go:1975 | duplicate-logic: two adjacent first-pass blocks | fixed in 1f563b9 |
| F-22 | Low | high | no | simplicity | internal/anonymize/anonymize.go:879 | unneeded-code: `r.first` tested last | fixed in 1f563b9 |
| F-23 | Low | high | no | simplicity | internal/anonymize/anonymize.go:461 | naming: the modeKeep comment said its rows are read | fixed in 1f563b9 |
| F-24 | Low | high | no | simplicity | internal/report/report.go:564 | unneeded-code: `FormValuesWithoutType(n)` always got 1 | fixed in 1f563b9 |
| F-26 | Low | medium | no | performance | cmd/wanonymizer/display_name_heap_test.go:92 | target-miss: the bound doubled to 10x for a wrong reason; the measured FILE peak is 7.2x (also test quality) | listed |
| F-30 | Low | medium | yes | security | cmd/wanonymizer/anonymize.go:191 | insecure-default: `>> dump.sql` on stdout appends to the run's own input | listed |
| F-32 | Medium | high | yes | correctness | internal/anonymize/anonymize.go:839 | edge-path: a users table that a config sweeps whole (`action: sweep`) writes the stopping row's earlier values when the first pass stops partway through it | listed, B-044 (its comment corrected in 6e7831f) |
| F-31 | Low | high | no | test quality | cmd/wanonymizer/cli_test.go:67 | assertion-cannot-fail: "second FILE after -" now passes on the `-` refusal alone | listed (+7 more Low: F-17, F-18, F-19, F-25, F-27, F-28, F-29, unused stdin parameters, frozen tests, or pre-existing) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-07 | live write after the merge: `git push origin v0.1.0` (the Release workflow: GitHub release, packages, Homebrew cask) | The user's yes at the release gate | Keep the tag local and push it by hand |

## Learnings

- The AC-test commit moved about 120 stdin-fed CLI tests to FILE input, because the tamper check freezes each test file it touches; `display_name_heap_test`'s bound went from 5x to 10x the value + 16 MB; a FILE run peaks at up to 7.2x (also on the base tree), as the first pass keeps what it learns, not because the two passes overlap (they do not), so the 10x bound has more headroom than needed (F-26; F-83 peaked at about 530 MB, still caught).
