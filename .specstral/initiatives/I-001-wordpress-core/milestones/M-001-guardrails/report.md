---
id: M-001
changelog:
  - "Added: `wanonymizer --version` prints the version of the tool."
---

## Summary

Built: the Go module with `wanonymizer --version`; `make check`, `make tools`, `make workflows`, and `make snapshot`; the CI workflow with five checks; the release workflow, GoReleaser, and Dependabot. The GitHub environment `release` exists: the owner approves each release, and only `v*` tags can use it. `main` was already protected as AC-10 asks.

Open: F-21, a Medium finding for the release of I-001. Two releases that are approved within a few minutes can leave the older version in the Homebrew recipe.

For the next sessions:

- The commands are in `testing.md`. The targets of the release and the forbidden packages are in `scripts/check-deps.sh`. A library that contains one of these packages cannot be used.
- A new library also needs a look for `syscall` and `os.StartProcess`, which the no-network check does not see.
- `make sites` does not exist yet: M-002 creates it.
- The publish steps ran only against a fake GitHub server. The build proof, the Homebrew install, and the approval step run for the first time at the release of I-001.

## Checklist

- [x] T-01: add the Go module, `cmd/wanonymizer` with its tests, `LICENSE`, `README.md`, and `.gitignore`
- [x] T-02: add `scripts/install-tools.sh` and `make tools`
- [x] T-03: add `make check`, `.golangci.yml`, and `scripts/check-deps.sh`
- [x] T-04: add `.goreleaser.yaml`, `make snapshot`, and the check of the dry run
- [x] T-05: add the CI workflow, its decision script, and the zizmor settings
- [x] T-06: add the release workflow and `.github/dependabot.yml`
- [x] review (2 fix rounds; skipped: test quality: guard unit, no AC tests; performance: no code per item of growing data; UI/a11y: no UI; agent instructions: no prompt or agent file changed)
- [x] verify AC-01 to AC-05, AC-08, AC-11, AC-12: the `checker` ran the check of each AC with the cases of the test design on macOS: pass. AC-02 and AC-08 on Linux: the jobs `make check (Linux)` and `release dry run` of pull request 1: pass.
- [x] verify AC-06: pull request 1 shows five green checks, at 249358f and at 4c56204. The first macOS job got no machine from GitHub within 15 minutes, so 4c56204 moves the check to an Intel Mac (D-12). Temporary pull request 2, with a failing test and an action without a hash: `make check (Linux)`, `test (macOS)`, and `workflow files` red for these reasons, `govulncheck` and `release dry run` green.
- [x] verify AC-07: the decision script gave the right answer in 22 of 22 cases. Temporary pull request 3, with one Markdown change: all five checks skipped. After its base branch changed to `main` (F-01), all five ran and passed. Both temporary pull requests are closed, and their branches are deleted.
- [x] verify AC-09: actionlint, zizmor, and the read of the workflow: pass. Live writes after the user's yes: the environment `release` with the owner as reviewer, and its limit to `v*` tags. Both were read back: one reviewer, `stefanoginella`, and one entry, `v*`, type `tag`.
- [x] verify AC-10: the protection of `main` as GitHub returns it: a pull request with 0 approvals, admins included, no forced push, no deletion, no linear history. It was already set, so no live write was needed.
- [x] verify F-02, F-05, F-20: a full `goreleaser release` against a fake GitHub server on the local computer, with made-up tokens: pass.
- [x] verify Definition of Done: `make sites` skipped: M-002 creates it. No rule and no pack in this unit.
- [x] verify `specstral check M-001`: 0 errors.

## Blockers

- F-21: Two releases that are approved within a few minutes can leave the older version in the Homebrew recipe. Choices: (a) accept it and approve one release at a time; a later release, or a second run of the newer one, repairs the recipe; (b) add a `concurrency` group to the release job; by default, a third waiting tag then cancels the second one, and the setting that avoids this (`queue: max`) is refused by actionlint 1.7.12.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | correctness, security, spec/intent | .github/workflows/ci.yml:6 | edge-path: a changed base branch of a pull request starts no new run, so skipped checks stay passed on a pull request that now holds code | fixed in b19b086 (proof: temporary pull request 3) |
| F-02 | Medium | medium | no | data/API contract, correctness | .goreleaser.yaml:46 | breaking-change: a pre-release tag such as `v1.0.0-rc.1` replaces the stable version in the Homebrew recipe, and GitHub shows it as a normal release | fixed in b19b086 (red: on a fake GitHub server, v1.0.0-rc.1 is written into the recipe) |
| F-03 | Medium | high | no | documentation quality | README.md:23 | doc-wrong: a Go before 1.21 does not download the version of `go.mod`; it stops with an error | fixed in b19b086 |
| F-04 | Medium | high | no | security, correctness | scripts/check-deps.sh:35 | insecure-default: the no-network check does not see code that is compiled only with cgo, which `go install` includes by default | fixed in b19b086 (red: `make check` exits 0 with a `net` import under `//go:build cgo`) |
| F-05 | Medium | high | no | correctness, security | .github/workflows/release.yml:38 | edge-path: a release that fails after the upload cannot be finished by a second run, so the build proof or the Homebrew recipe stays missing | fixed in b19b086 (red: on a fake GitHub server, the second run stops at the upload with status 422) |
| F-06 | Medium | high | no | correctness | .github/workflows/release.yml:38 | wrong-result: with two `v*` tags on one commit, an approved run for one tag can publish the other | fixed in b19b086 (red: with the tags v0.90.0 and v0.9.0 on one commit, the dry run builds 0.90.0) |
| F-07 | Low | high | no | documentation quality | README.md:22 | doc-missing: the checks also need a Git checkout and `curl` | fixed in b19b086 |
| F-08 | Low | high | no | documentation quality | README.md:26 | doc-wrong: `make tools` must run again after a pinned version changes, not once | fixed in b19b086 |
| F-09 | Low | high | no | documentation quality | README.md:27 | doc-wrong: the list of `make check` leaves out the check of `go.mod` | fixed in b19b086 |
| F-10 | Low | medium | no | documentation quality, spec/intent | README.md:7 | constitution-break: the README does not say that some personal data can stay in the new dump | fixed in b19b086 |
| F-11 | Low | high | no | security | scripts/check-deps.sh:12 | insecure-default: the script header and `architecture.md` promise more than the package list proves; `syscall` is not on it (AC-04 fixes the list) | fixed in b19b086 |
| F-12 | Low | high | no | documentation quality | .specstral/architecture.md:18 | doc-wrong: `govulncheck` has no `make` target | fixed in the close commit |
| F-13 | Low | high | no | documentation quality | .specstral/architecture.md:65 | doc-missing: the Go services and Sigstore are not in the list of external services | fixed in the close commit |
| F-14 | Low | medium | no | documentation quality | .specstral/architecture.md:59 | doc-missing: the Go version in `go.mod` also changes by hand | fixed in the close commit |
| F-15 | Low | medium | no | security | .github/workflows/release.yml:7 | broken-access: the release job does not check that the tagged commit is on `main` or passed the checks; the owner's approval is the only barrier | listed |
| F-16 | Low | high | no | security | Makefile:70 | insecure-default: zizmor runs offline (AC-09), so it does not notice a hash that is not the version in the comment | listed |
| F-17 | Low | medium | no | security | .golangci.yml:16 | sensitive-data-exposure: the lint rule against leftover prints does not cover the package `log` | listed |
| F-18 | Low | high | no | data/API contract | cmd/wanonymizer/main.go:43 | contract-undocumented: exit code 1, when the output cannot be written, is in no document | listed |
| F-19 | Low | medium | no | spec/intent | .specstral/initiatives/I-001-wordpress-core/milestones/M-001-guardrails/plan.md:27 | plan-drift: T-05 names zizmor settings, but the build adds none, because zizmor asks for a full hash by default | listed (+10 more Low) |
| F-20 | Medium | high | no | correctness | .goreleaser.yaml:47 | edge-path: a second run of an older release, after a newer one is published, puts the older version back into the Homebrew recipe | fixed in 249358f (red: on a fake GitHub server, the second run of 0.9.0 writes 0.9.0 over 0.9.1) |
| F-21 | Medium | medium | no | correctness | .github/workflows/release.yml:45 | edge-path: when two release runs are active at the same time, both read the tap before either one writes, so the older version can still replace the newer one in the Homebrew recipe | blocker |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-09 | A pre-release tag such as `v1.0.0-rc.1` publishes its files on GitHub as a pre-release and does not change the Homebrew recipe (F-02) | The tap has one recipe, for the stable version | A second recipe for pre-releases; refuse such tags |
| D-10 | A second run of a failed release replaces the files that the first run uploaded (F-05) | Else the build proof or the Homebrew recipe stays missing until someone deletes the files by hand. The second run also needs the owner's approval | Never replace a published file |
| D-11 | The release job reads the version in the Homebrew recipe before it publishes, and leaves a newer one as it is (F-20). It stops when it cannot read the tap | A late or second run of an older release would put the old version back | Compare with the tags of the repository: a tag pushed by mistake would then block the recipe |
| D-12 | The check `test (macOS)` runs on `macos-26-intel` | GitHub has few free Macs with an Apple chip: these jobs waited 5, 10, and over 15 minutes, and the last one failed. The Intel Mac waited 1 minute, measured once. The owner's Mac tests the Apple chip | `macos-latest`; no macOS check on pull requests |

## Not added

- Stop the older CI run when a pull request gets a new commit: it saves only machine time.
- Keep the cases of `scripts/markdown-only.sh` as a test in `make check`: the plan allows only the Go tests of AC-01, and no defect is behind it.
- A check that the tools in `bin/` have the pinned versions: no wrong result was seen; the README and `testing.md` say when to run `make tools` again.
- Release builds that give the same bytes each time (`-trimpath`, `mod_timestamp`): no problem is behind it.

## Learnings

- A macOS job that gets no machine from GitHub within about 15 minutes fails with "not acquired by Runner". That is no defect in the code: `gh run rerun <run> --failed` repeats only that job.
- `github_urls` in the GoReleaser settings points a full release to a fake server, so the publish steps can be tried without a tag, a token, or a live write.
- zizmor 1.34.0 was one day old when it was pinned. The wait of 7 days (D-03) covers only the versions that Dependabot proposes.
