---
id: M-001
title: guardrails
type: guard
rigor: strict
uat: no
status: defined
spec_hash: 93e0a37b87557546d164f131251a3dff6a74c0106097b2be31a29c24b7af2f15
---

## Goal

The later milestones run under automated checks from their first commit. The repository gets a Go program that only prints its version, one command that runs all local checks, the same checks on GitHub for each pull request, and a release path that is tested without publishing. It is for the owner and the agents that build the next milestones: a defect in format, code, workflow, or release setup shows before a merge instead of reaching a user who runs the tool on raw personal data.

## Scope

- The Go module `github.com/stefanoginella/wanonymizer`, and `cmd/wanonymizer`, which prints its version.
- `make check`, `make tools` (installs the pinned check tools), and `make snapshot` (the release dry run).
- A check that the tool, with all libraries in it, contains no package of the list in AC-04 (network, databases, plugins, starting other programs).
- GitHub Actions for each pull request and each push to `main`: Linux, macOS, known vulnerabilities, workflow files, and the release dry run. A pull request that adds or changes only Markdown files skips the slow checks.
- The release workflow for a pushed `v*` tag, with an approval step. It is written and checked here, but not run.
- Two live settings on GitHub: the protection of `main`, and the environment `release`. They take three commands, and each command needs the user's yes in `build`.
- Weekly Dependabot updates, the MIT license, and a short README.
- The test suite runs in `make check` and in GitHub Actions, not in a pre-commit hook.
- Until I-001 is merged, `main` holds no workflow and no Dependabot file, so the checks run only on pull requests whose branch holds the workflow, and Dependabot is not active yet.

## Out of scope

- A real release and the Homebrew token: the release of I-001.
- The five checks as a condition for a merge into `main`: a manual action after I-001 is merged (D-01).
- Reading a dump, and the form of the command line for it: M-003.
- `make sites`, `cmd/sitecheck`, and any check that needs Docker: M-002.
- The install steps, also the command that removes the macOS block from a downloaded file: M-010.
- Windows, `.deb`, and `.rpm` files: not in this release (I-001 D-14, D-15).
- Automatic updates of the check tools that `make tools` installs: they change by hand.

## Acceptance criteria

- AC-01: `wanonymizer --version` prints one line, `wanonymizer <version>`, on stdout and exits with 0. The version has no leading `v`: it is the release version in a release build, else the version that Go recorded in the build, else `devel`. A call with no argument, an unknown option, or any other argument prints the usage on stderr, nothing on stdout, and exits with 2. Check: `go test ./cmd/wanonymizer`.
- AC-02: `make check` runs the format check, vet, lint, the check of `go.mod`, all tests with the race detector, the build, and the no-network check, and exits with 0, when it runs after `make tools` on a clean checkout. Check: `make check` on macOS and in the Linux job.
- AC-03: `make check` exits with a non-zero code and its output shows the step that failed, when a file is not formatted, vet or lint reports a problem, `go.mod` is not tidy, a test fails, or the code does not compile. Check: `make check` in a temporary worktree, once for each of these defects.
- AC-04: `make check` fails and names the forbidden package and the package that imports it, when the tool or a library in it contains `net`, `net/http`, `crypto/tls`, `os/exec`, `database/sql`, or `plugin` on any of the four release targets. Check: `make check` in a temporary worktree, once with such an import in a file for all systems, and once in a file for Linux on arm64 only.
- AC-05: `make tools` installs golangci-lint, GoReleaser, actionlint, and zizmor in their pinned versions into `bin/`; it stops with an error and does not install the file, when a download does not match the checksum in the repository. Check: `make tools`, then again in a temporary worktree with one changed checksum.
- AC-06: A pull request shows five green checks: `make check (Linux)`, `test (macOS)`, `govulncheck`, `workflow files`, and `release dry run`; the check that finds a defect is red, when the pull request has one. Check: `gh pr checks` on the pull request of I-001, and on a temporary draft pull request with a failing test and an action that is not pinned to a commit hash.
- AC-07: The five checks are skipped, which GitHub counts as passed, when a pull request only adds or changes Markdown files outside `testdata/` and `testsites/`. They run in full, when it changes any other file, deletes or renames a file, or when the list of changed files cannot be read, and on each push to `main`. Check: the script that decides this, on one example of each pull request case, and `gh pr checks` on a temporary draft pull request with one Markdown change.
- AC-08: The release dry run builds one `.tar.gz` file each for macOS and Linux on amd64 and arm64, with `LICENSE`, `README.md`, and the program in it, a checksum file that matches them, and the Homebrew recipe, with no token set and nothing published. The program for the system of the run (Linux on amd64 in the job) prints the version of the dry run. The dry run fails, when a file is missing, a release setting is deprecated, or the no-network check covers other targets than the release. Check: `make snapshot`, and the job `release dry run`.
- AC-09: The release workflow starts only on a pushed `v*` tag, and its one job waits for the owner's approval before its first step. Only this job can write to the repository and read the Homebrew token. It is set up to publish the files of AC-08, a build proof for each, and the Homebrew recipe, and to keep the notes of a GitHub release that already exists. Each action in all workflows is pinned to a full commit hash. Check: `bin/actionlint`, `bin/zizmor --offline --strict-collection .`, a read of the workflow against this AC, `gh api repos/stefanoginella/wanonymizer/environments/release`, which shows the owner as reviewer, and `gh api repos/stefanoginella/wanonymizer/environments/release/deployment-branch-policies`, which shows one entry: `v*`, type `tag`.
- AC-10: GitHub accepts a change of `main` only through a pull request, and refuses a forced push and a deletion of `main`, for every user, the owner included; no second reviewer is needed, and merge commits stay allowed. Check: `gh api repos/stefanoginella/wanonymizer/branches/main/protection`, which shows a pull request with 0 approvals, admins included, forced pushes and deletions off, and no linear history.
- AC-11: Dependabot is set to look each week for new versions of the GitHub Actions and the Go modules, and to propose a version only when it is at least 7 days old. Check: `bin/zizmor --offline --strict-collection .` reads `.github/dependabot.yml` with no finding, and the file holds both entries.
- AC-12: `LICENSE` holds the MIT license with the copyright holder `Stefano Ginella`, and `README.md` says what the tool will do, that it cannot read a dump yet, and how to run the checks. The README does not say "GDPR-compliant" and does not guarantee "anonymous". Check: read both files, and `git grep -n -i -E 'gdpr|anonymous' -- README.md`.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Protection of `main` now: a pull request for everyone, no second reviewer, no forced push, no deletion. The five checks become a condition only after I-001 is merged, as a manual action | The user's choice. `main` holds no workflow before that merge, so the checks could never report there and small fixes could not merge. Specstral waits for green checks before it merges I-001 | Require the checks now; the owner can bypass; no protection |
| D-02 | GitHub also runs `govulncheck`, `actionlint`, and `zizmor`, and Markdown-only pull requests take a short path | The user's choice: all three | Leave out one or more of them |
| D-03 | Dependabot weekly, for versions that are at least 7 days old. The check tools change by hand | The user's choice; the old project used it | Monthly in groups; by hand |
| D-04 | `make check` refuses packages for network, databases, plugins, and starting programs in the tool and in all its libraries | The user's choice: it enforces "No network" and "Read-only" of `constitution.md`. A library that contains one cannot be used | Check only our own code; review only |
| D-05 | The macOS programs are not signed. The Homebrew recipe removes the macOS block after the install | The user's choice: no paid account and no more secrets. GoReleaser documents this way (https://goreleaser.com/customization/publish/homebrew_casks/, 2026-12-30) | Sign with Apple; no macOS program files |
| D-06 | A release waits for the owner's approval in the GitHub environment `release`, which also holds the Homebrew token | The user's choice: a tag pushed by mistake does not publish | Publish at once |
| D-07 | The public interface now is only `--version`, with exit code 2 for a wrong call. The arguments are read with the Go standard library, so `-version` works the same. The tool has no other library yet | One sensible option for one flag. M-003 decides the form of the dump command and can change the parser | A command-line library such as cobra |
| D-08 | The license names `Stefano Ginella` as the copyright holder | The user's choice, as an exception to the rule of `AGENTS.md` against personal data in files | `stefanoginella`; `The wanonymizer authors` |
