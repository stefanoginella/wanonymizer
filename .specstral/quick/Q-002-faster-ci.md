---
id: Q-002
title: faster CI
type: guard
rigor: strict
status: released
spec_hash: 412eb101b26ec25211ea9f117774fb04f8ba46808747a2e305fd2a902f3fdca8
changelog:
  - "Changed: CI checks a pull request or a push to main that changes only Markdown in about 2 minutes, and the full checks run the Linux steps side by side, so they no longer wait about 23 minutes."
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
- [x] review (lenses spec/intent, correctness, security, simplicity, performance; skipped: test quality: guard unit, no tests; UI/a11y: no UI; data/API contract: no public interface or stored format; agent instructions: no prompt files; documentation quality: no user-facing behavior or doc. Fix round 1 d81dd07, re-review closed F-01, F-02, F-04, F-06; F-11, F-12 refuted)
- [x] verify (checker: `make check` passed (race 422.6s, memory 270.4s); `bin/actionlint` only the known SC2337 of B-009; `bin/zizmor` no findings; `make -n check` identical to e8ad610; `specstral check Q-002` clean. AC-01: draft PR #8 (README wording only) took the short path, all 5 required checks green, run 50627331585 in 1m52s; draft PR #9 (a broken README anchor) failed `TestTheDocsSayThatTheToolReadsOnlyAFileAndLinkToLiveHeadings` and turned `make check (Linux)` red, run 50627359347; both closed, branches deleted. AC-02: the script on 07697fa printed true, on 1f563b9 (Go) and on an all-zero, empty, or unknown base false; the push path on main waits on the manual action. AC-03: draft PR #7 run 50627258736 all green; the Linux jobs and the gate done in 12m04s (race 11m35s, memory 9m14s, static 3m53s), against 23 before; the whole run 16m17s, set by the unchanged Windows job (16m01s; 13 to 16.5 min in the last 4 runs), B-056)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | correctness | .github/workflows/ci.yml:50 | regression: a push to main compares only with the previous tip, so a Markdown-only push after a cancelled or red code push turns main green with no full check of that code (also reported by the security lens) | fixed in d81dd07 (verifier: confirmed; D-01; proof: the step's API query run read-only for main returned 95be8d1, and the script on 95be8d1..main printed true; the job token's `actions: read` is proven only by the first push run on main, a manual action) |
| F-02 | Medium | medium | no | spec/intent | .github/workflows/ci.yml:190 | ac-not-met: when the `changes` job fails, the full-check jobs are skipped (implicit `success()`), so 4 required checks show green without running | fixed in d81dd07 (verifier: confirmed; proof: the gate's shell run on 6 sample `needs` cases, a failed `changes` among them, red where a Linux job did not succeed) |
| F-03 | Medium | high | no | security | .github/workflows/ci.yml:52 | broken-access: a pull request runs its own copy of `scripts/ci-docs-only.sh`, so an edit of it can skip the full checks | rejected: a pull_request run takes ci.yml from the same merge commit (ci.yml:15 "pull_request:"), so that author could already edit ci.yml or the Makefile (e8ad610:ci.yml:39 "run: make check"); the edit is a non-Markdown change in the reviewed diff, and the run is read-only (ci.yml:18 "contents: read") |
| F-04 | Low | medium | no | correctness | .github/workflows/ci.yml:85 | edge-path: the gate runs with `always()` on a cancelled run and turns red, not cancelled | fixed in d81dd07 (`!cancelled()`; F-11 and F-12 verifiers: a waiting `runs-on` job of a cancelled run ends `cancelled`, which blocks a merge) |
| F-06 | Low | low | no | security | .github/workflows/ci.yml:48 | insecure-default: nothing checks that a pull request's checkout is a two-parent merge commit before it diffs `HEAD^1` | fixed in d81dd07 (proof: `git rev-parse --verify --quiet` of d81dd07^2 exits 1, of 95be8d1^2 exits 0) |
| F-11 | Medium | low | no | correctness | .github/workflows/ci.yml:106 | regression: with `!cancelled()`, a cancelled run may report the gate skipped, which passes the ruleset | rejected: a waiting `runs-on` job of a cancelled run ends `cancelled` (astral-sh/uv runs 50600170971, 50550136598), and a cancelled required check blocks the merge; the gate has ci.yml:108 "runs-on: ubuntu-latest" |
| F-12 | Medium | medium | no | security | .github/workflows/ci.yml:106 | insecure-default: a run cancelled while `changes` runs may report all 5 required checks skipped | rejected: all 5 required jobs are `runs-on` jobs (ci.yml:108, :218, :243, :265, :283), which end `cancelled` when a run is cancelled before they start (astral-sh/uv run 50550136598) |
| F-05 | Low | low | no | security | .github/workflows/ci.yml:15 | broken-access: a base change of a pull request starts no new run, so a short-path result computed against another base stays | listed |
| F-07 | Low | high | no | simplicity | scripts/ci-docs-only.sh:28 | duplicate-logic: the empty or all-zero base check repeats what the rev-parse check decides | listed: an explicit guard with its own message (+3 more Low: F-08 the empty-list check, F-09 the output normalisation in ci.yml:53, F-10 a static-job failure goes red only when the slowest Linux job ends) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A push to main compares with the head commit of the last successful push run of `ci.yml` on the branch, read from the GitHub API with the job token (`actions: read`); any failure or empty answer runs the full checks. | F-01: the previous tip may be a cancelled or red run, so a Markdown-only push could hide unchecked code; a short-path run succeeds only from a green base, so each green tip had its code fully checked. | Full checks on every push to main (drops B-055); no `cancel-in-progress` for push runs (a red run before a Markdown-only push still turns main green). |

## Learnings

- A matrix job skipped by a job-level `if:` reports its name with the matrix value unexpanded, so a required check named after a matrix value needs a plain job.
- A waiting `runs-on` job of a cancelled run ends `cancelled`, not `skipped`, so `!cancelled()` on a gate job still blocks a merge (F-11 verifier, astral-sh/uv runs).
