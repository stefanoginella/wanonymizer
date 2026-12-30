# Architecture

No code exists yet. This file holds the decided target; each unit updates its section to the real state.

## Target

- An open-source project (MIT) in a public repository, for WordPress developers, agencies, and support teams, who run it mostly on their own machines.

## Stack

- Go, one static binary per system and CPU, with no cgo. The minimum Go version is set in `go.mod`.
- Packs and the project config are YAML files.
- Test sites: Docker with the official images of WordPress, WP-CLI, MySQL, MariaDB, phpMyAdmin, and Adminer.

## Structure

- `cmd/wanonymizer/`: the command-line tool.
- `cmd/sitecheck/`: the check program of the test sites. It imports no package of the tool. Why: a shared defect would hide itself.
- `internal/dump/`: reads and writes dump statements as a stream.
- `internal/rewrite/`: changes values inside PHP-serialized and JSON data.
- `internal/replace/`: the run key and the replacements.
- `internal/known/`: collects the known values and finds them in other data.
- `internal/fallback/`: the fallback sweep.
- `internal/packs/` and `packs/`: the pack loader, and the built-in packs as YAML.
- `internal/report/`: the report, as text and JSON.
- `testsites/`: one folder per test site: the script that builds it from nothing, the list of its planted values, and its committed exports.

## Boundaries

- The input is a file, plain or gzip, not a pipe. Why: a first pass collects the known values, and a second pass writes the output.
- Order for each value: the rule of a pack or of the config, then the known values, then the fallback sweep. The fallback never sees a value before the known values were replaced in it.
- Only `internal/dump` reads the input and writes the output. Only `internal/replace` holds the run key.
- A pack is data, not code. The project config uses the same format and overrides the built-in packs.
- A table without a rule keeps its `CREATE TABLE` and loses its rows; one config line keeps them. An option or key without a rule stays, and the known values and the fallback clean it.
- The same original value gets the same replacement in the whole dump. A column with a unique key gets a distinct replacement per value.
- The site domain stays; the docs show how to change it with WP-CLI.
- Limits: at most 1 GB of memory, and at most 5 minutes for the largest real export (3.5 GB) on the owner's computer.

## Data storage

- None of its own: a dump file in, a dump file out, and a report. The project config is a YAML file that the user names on the command line.

## Access

- None: a local command-line tool with no sign-in.

## Environments

- Local: macOS and Linux, on amd64 and arm64. Windows is not a target.
- CI: GitHub Actions. `make check` on Linux, a shorter test run on macOS, and `make sites` on each pull request that changes code.
- Release: a pushed `v*` tag builds the binaries, their checksums, and a build proof, and updates the Homebrew entry. `go install` works too.
- The first release is 0.9.0, not 0.1.0. Why: the tags v0.0.1 to v0.8.2 of the old code used the same Go module path, and the public Go module service can keep them for good.

## External services

- GitHub (repository, Actions, Releases) and the Homebrew tap `stefanoginella/homebrew-tap`. Credentials are GitHub Actions secrets. There is no test mode: a release or a tap update is a live write that waits for the user's yes.
- Docker Hub, only to download the images of the test sites.
- None at run time: the tool works offline.

## Background work

- None: each run reads one dump and ends.

## Logs and monitoring

- None: errors and the text report go to stderr, and the report can also be written as JSON. Neither holds an original value.
