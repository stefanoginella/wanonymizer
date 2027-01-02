# Architecture

The tool so far reads a dump, changes the 12 tables of a WordPress site by the rules of a built-in pack, empties each table without a rule, and writes the new dump and a report. The checks, the release setup, the core test site, and its check program (`cmd/sitecheck`) exist. The rest of this file is the decided target; each unit updates its section to the real state.

## Target

- An open-source project (MIT) in a public repository, for WordPress developers, agencies, and support teams, who run it mostly on their own machines.

## Stack

- Go, one static binary per system and CPU, with no cgo. The minimum Go version is set in `go.mod`.
- Packs and the project config are YAML files. They are read with `go.yaml.in/yaml/v4`, the only library of the tool (M-004 D-10).
- Test sites: Docker with the official images of WordPress, WP-CLI, MySQL, MariaDB, phpMyAdmin, and Adminer.

## Structure

- `cmd/wanonymizer/`: the command-line tool. It reads the call, connects the parts, and prints the text on stderr. Exists: `wanonymizer <dump> -o <output> [--report <file>] [--force]` and `--version`. Exit codes: 0 for a complete output, 1 for a stopped run or for a text or report that could not be written, 2 for a wrong call. It sets the Go garbage collector to 25 percent, which needs less memory for a little more time.
- `internal/dump/`: reads and writes dump statements as a stream (`Copy`), and handles the files, gzip, the unfinished files, and the signals (`Files`). A caller gives it a function that returns the rules for the columns of a table. A row of a table with rules goes to the caller as a whole, up to 64 MB. The rows of a table without a rule are read in pieces and not written. It stops at each statement that is not on its fixed list. Its errors are fixed texts with a line number, never bytes of the dump. Known limits, both only in a file changed by hand: rows behind the body of a stored program under a longer delimiter stay as they are (M-003 D-24), and a conditional comment is read as if each server runs it (M-003 F-31). Exists.
- `packs/`: the built-in packs as YAML, and the Go file that embeds them. `packs/wordpress.yaml` has the 12 tables of a single site. Its comments describe the format until M-010. Exists.
- `internal/packs/`: loads a pack, finds the rules for a table by its columns, changes the rows, and counts what happened to each column and key. Exists.
- `internal/rewrite/`: changes texts inside a PHP-serialized value, and keeps the bytes of all other parts. JSON comes in M-005. Exists.
- `internal/replace/`: the run key and the replacements: words, emails, web addresses, IP addresses, passwords, and the short form of a browser. It keeps no value in memory, only short keyed hashes. This list has no limit: about 290 MB for 2 million people with different values, and by a calculation more than 1 GB from about 29 million different values on. Exists.
- `internal/report/`: the report, as text with colors and as JSON, and the names of options and keys with `*`. Exists.
- `Makefile` and `scripts/`: the commands of all checks, and the scripts that they call. The GitHub checks call the same `make` targets, except `govulncheck`, which needs the network and runs only on GitHub. Exists.
- `.github/`: the CI workflow, the release workflow, and the Dependabot settings. `.goreleaser.yaml`: the release files. Exists.
- `cmd/sitecheck/`: the check program of the test sites. It imports no package of the tool. Why: a shared defect would hide itself. It uses only the Go standard library, and starts Docker through the `docker` command. The PHP files of its checks are in `cmd/sitecheck/wordpress/`. Exists.
- `testsites/`: one folder per test site: the script that builds it from nothing, the lists of its planted and harmless values, the list of its expected changes, and its committed exports. `testsites/core/` exists; `testsites/README.md` describes it.

Not built yet:

- `internal/known/`: collects the known values and finds them in other data.
- `internal/fallback/`: the fallback sweep.

## Boundaries

- The input is a file, plain or gzip, not a pipe. Why: from M-005 on, a first pass collects the known values, and a second pass writes the output.
- Order for each value: the rule of a pack or of the config, then the known values, then the fallback sweep. The fallback never sees a value before the known values were replaced in it.
- Only `internal/dump` reads the input and writes the output and the report file. Only `internal/replace` holds the run key.
- A pack is data, not code. The project config uses the same format and overrides the built-in packs.
- A table without a rule keeps its `CREATE TABLE` and loses its rows; one config line keeps them. An option or key without a rule stays, and so does a column without a rule in a table that has rules (M-004 D-04). The report names them, and the known values and the fallback clean them.
- The same original value gets the same replacement in the whole dump, and a name is replaced word by word (M-003 D-03). Two different values of a column get different replacements, with or without a unique key (M-003 D-12). There are two exceptions: many browsers have the same short form, and a text in an IP column that is no address becomes empty. A post password has invented words of its own, which match no name (M-004 D-15).
- The site domain stays; the docs show how to change it with WP-CLI.
- Limits: at most 1 GB of memory, and at most 5 minutes for the largest real export (3.5 GB) on the owner's computer.

## Data storage

- None of its own: a dump file in, a dump file out, and a report. The project config is a YAML file that the user names on the command line.

## Access

- None: a local command-line tool with no sign-in.

## Environments

- Local: macOS and Linux, on amd64 and arm64. Windows is not a target.
- CI: GitHub Actions (`.github/workflows/ci.yml`), on each pull request and each push to `main`. Six checks: `make check (Linux)`, `test (macOS)`, `test sites`, `govulncheck`, `workflow files`, and `release dry run`. A pull request that only adds or changes Markdown files outside `testdata/` and `testsites/` skips them. `test sites` runs `make sites` and `make sites-test`, and stops after 20 minutes.
- `test (macOS)` runs on an Intel Mac, because GitHub has few free Macs with an Apple chip. That chip is tested only by `make check` on the owner's Mac.
- Release (`.github/workflows/release.yml`): a pushed `v*` tag starts one job, which waits for the owner's approval in the GitHub environment `release`. It publishes the binaries, their checksums, and a build proof, and updates the Homebrew entry. A pre-release tag, or a version older than the one in the tap, does not change that entry. The GitHub release with its notes must exist before the approval. `go install` works too.
- Release targets: macOS and Linux, on amd64 and arm64. `scripts/check-deps.sh` and `.goreleaser.yaml` each hold this list, and the release dry run compares them.
- The tool and its libraries contain none of the packages for network, databases, plugins, and starting programs that `scripts/check-deps.sh` lists, with cgo on or off. A library that contains one cannot be used. The check does not see code that opens a connection or starts a program through `syscall` or `os.StartProcess`: a review of each new library looks for that.
- Versions that change by hand: the check tools with their checksums in `scripts/install-tools.sh`, `govulncheck` in `ci.yml`, the Go version in `go.mod`, the WP-CLI image in `testsites/core/Dockerfile`, and the license texts in `THIRD_PARTY_LICENSES`. After a new version of a library, the release dry run is red until this file has its texts. Nothing checks the license text of Go itself. Dependabot proposes the GitHub Actions, the Go modules, and the images in `testsites/core/compose.yaml`. After a new image, a person runs `make sites-build`.
- The first release is 0.9.0, not 0.1.0. Why: the tags v0.0.1 to v0.8.2 of the old code used the same Go module path, and the public Go module service can keep them for good.

## External services

- GitHub (repository, Actions, Releases) and the Homebrew tap `stefanoginella/homebrew-tap`. Credentials are GitHub Actions secrets. There is no test mode: a release or a tap update is a live write that waits for the user's yes.
- Docker Hub and the Alpine package server, only to download the images of the test sites and one package for the WP-CLI image.
- Go module proxy, Go checksum database, and Go vulnerability database: read by the checks and the builds.
- Sigstore, the public log of build proofs: the release job writes one entry that names all release files, and it cannot be deleted. It is a live write of the release.
- None at run time: the tool works offline.

## Background work

- None: each run reads one dump and ends.

## Logs and monitoring

- None: errors and the text report go to stderr, and the report can also be written as JSON. Neither holds an original value.
