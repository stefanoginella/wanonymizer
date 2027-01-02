## Approach

- One source for each check: the `Makefile` holds the commands, and the GitHub jobs call the same `make` targets. Why: a local pass and a GitHub pass then mean the same.
- Start from the files of the old project at tag v0.8.2 (`../wanonymizer-old`: `Makefile`, `scripts/`, `.golangci.yml`, `.goreleaser.yaml`, `.github/`), and take only what an AC needs. Left out: Windows, `.deb` and `.rpm`, memory and import jobs, the upstream watch, and the notices of third-party code. Why: they worked on GitHub, but most of their size served code that this project does not have. A notices file comes with the first library in the tool.
- `cmd/wanonymizer`: `main` calls one function that gets the arguments, stdout, and stderr, and returns the exit code. The release build sets the version; without it, the program reads the version that Go recorded, so `go install ...@v0.9.0` prints `wanonymizer 0.9.0`, the same text as the release build.
- `scripts/check-deps.sh` reads the package list of the built tool (`go list -deps`) once for each of the four release targets, not the source text. Why: this also finds a package that a library imports, and a file for one system is invisible to a check on another. The script holds the list of targets, and the dry run compares it with the targets that GoReleaser built, so the two lists cannot drift. `net/netip` and `net/url` stay allowed: they only read text, and later milestones need them for IP addresses and links. Tests are not in the package list, so they can start the built program.
- Vet, lint, and `govulncheck` run once, on the system of the run. Why: the owner's Mac and the Linux job together cover both systems, and a run for each target makes each `make check` much longer.
- `scripts/install-tools.sh` downloads golangci-lint, GoReleaser, actionlint, and zizmor in pinned versions, with every SHA-256 value in the repository. Why: a checksum file from the same download page changes together with a changed file. `govulncheck` has no ready-made program, so its GitHub job installs it with `go install` in a pinned version, which the Go checksum database protects. It runs only on GitHub, because it needs the network.
- The Go version in `go.mod` is the newest stable release at build time. An older local Go downloads it by itself.
- The CI workflow has one first job that decides between the short and the full path, and one job for each of the five checks. The first job compares the whole pull request with its base, so an earlier code change in the same pull request keeps the full path. A push to `main` always takes the full path. Why: this needs no lookup of earlier runs, which the old workflow had.
- GitHub counts a skipped job as passed. So the five jobs run in full when the first job fails: only a clear "Markdown only" skips them. A run that a person cancels while the first job runs also leaves them skipped. This is accepted, because only a user with write access can do it.
- The token of the CI workflow can only read. The five checks use no secret. Why: a pull request from a stranger runs this workflow.
- The macOS job runs `go test -short` without the race detector, then the build. Why: macOS machines on GitHub are scarce, and the Linux job already has the race detector.
- The release job runs `make tools` and `bin/goreleaser release --clean`. Why: it is the same checked file as in the dry run, and the job that holds the token has one action less. It uses no cache, because another run could have written it. The approval, the token, and the limit to `v*` tags are in the environment `release` (D-06).
- Order of a release: Specstral's `release` pushes the tag and creates the GitHub release with the changelog notes. The owner approves the waiting job only after that. GoReleaser then adds its files and keeps the notes (`release.mode: keep-existing`). Why: in the other order, Specstral finds a release that already exists, and its release cannot resume after the tag.
- Work of the `build` session itself, not of an implementer, because an implementer never pushes, never writes to a live service, and never edits `.specstral/`:
  1. Before the review: update `architecture.md` and `testing.md` to the real state.
  2. After the push of the branch and its draft pull request: prove AC-06 and AC-07 with two temporary draft pull requests against the initiative branch, from branches named `tmp-ci-red` and `tmp-ci-markdown`, so that Specstral does not take them for a unit. Record their numbers and results in the `verify` item, close them, and delete the two branches.
  3. Ask for each live command on its own, with the exact command, by the live-write rule: create the environment `release` with the owner as reviewer; limit it to `v*` tags; protect `main`. The protection is the branch protection that Specstral's `setup` uses (`PUT .../branches/main/protection`), with no required checks. Run each one after its yes, and read it back. After a no, the command becomes a manual action.

## Tasks

- T-01: Add the Go module, `cmd/wanonymizer` with `--version` and the usage error, its tests, `LICENSE`, `README.md`, and the build folders in `.gitignore`.
- T-02: Add `scripts/install-tools.sh` and `make tools`, with the pinned versions and checksums.
- T-03: Add the `Makefile` with `make check`, `.golangci.yml`, and `scripts/check-deps.sh`. Try each defect of AC-03 and AC-04 in a temporary worktree.
- T-04: Add `.goreleaser.yaml`, `make snapshot`, and the script that checks the content of the dry run.
- T-05: Add the CI workflow with the short path and the five checks, its decision script, and the zizmor settings.
- T-06: Add the release workflow and `.github/dependabot.yml`.

## Test design

A `guard` unit has no AC tests: each AC names its check. The only Go tests are those of AC-01, which also give `make check` a real test to run.

- AC-01: command level, on the built program. Cases: a release version set at build time; a build without it, whose output equals the version that `go version -m` shows for the file, without the `v`; a build with `-buildvcs=false`, which prints `wanonymizer devel`; no argument; an unknown option; a file name. Each case checks stdout, stderr, and the exit code.
- AC-02: run on macOS and Linux, each from a fresh checkout. Edge: a folder path with a space.
- AC-03: one defect per run, seven runs: format, vet, lint, `go.mod`, test, data race, compile error. Each run must fail at its own step; the compile error fails at the first step that compiles. The worktree is removed after.
- AC-04: two runs. The case for Linux on arm64 proves that the check reads every target and not only the host. Risk: raw personal data leaves the computer.
- AC-05: a good run, and a run with one changed checksum. After the bad run, `bin/` must not hold that tool.
- AC-06: the real pull request is green. The temporary one with a failing test and an unpinned action shows a red `make check (Linux)`, `test (macOS)`, and `workflow files`, and a green `govulncheck` and `release dry run`.
- AC-07: the decision script on made-up commits. Short path: a changed `.md` file; an added `.md` file. Full path: `.md` and `.go`; only `.go`; a deleted `.md`; a `.go` file renamed to `.md`; a `.md` file in `testdata/`; a `.md` file in `testsites/`; an unknown base commit. Then one real run on GitHub.
- AC-08: the dry run itself checks the names, the content, the checksums, the targets, and the printed version. Two temporary changes must make it fail: one target removed, and one deprecated release setting. Risk: a changed release file reaches users (P×I 3).
- AC-09: the two workflow checkers, a read of the file against each sentence of the AC, and the environment as GitHub returns it. The publish steps run for the first time at the release of I-001. Risk: a changed release file reaches users (P×I 3).
- AC-10: the protection of `main` as GitHub returns it. No test push to `main`, because a wrong setting would let it through.
- AC-11 and AC-12: the checks that the ACs name. That Dependabot really runs shows only after I-001 is merged.
