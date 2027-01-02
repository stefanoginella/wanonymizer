# Testing

## Test levels

| Level | What it tests | Tool |
|---|---|---|
| Unit | One package through its public functions | `go test`, table tests |
| Property | Pure logic on generated input: with no rule, the output equals the input byte for byte; a changed serialized or JSON value stays readable | Go fuzz tests |
| Export | The command through its real entry point, on the committed exports of the test sites and on the dump fixtures of the old project | `go test`, no Docker |
| Site | The two counts: planted values that stay in the output, and checks that fail in a WordPress copy that runs on the output without network access | `cmd/sitecheck` with Docker |
| Real exports | The private exports: the run ends, the output imports, and a cell-by-cell compare shows no wrong change | `cmd/sitecheck`, run by hand |

## Test sites

- A script builds each site from nothing. The data goes in through WordPress or the plugin itself (WP-CLI, HTTP requests, forms), never as SQL rows. Why: then WordPress writes the odd values itself.
- A new pack extends an existing site when it can. It gets a new site only when its plugin conflicts with a plugin there or needs another setup. Why: the number of sites stays small (about 5 are planned).
- Each site has a list of its planted values, and each value names the plugin it belongs to. Most are unique, so a search is exact. Some are common words and repeated names on purpose, such as a login `info` or a person named `Rose Paris`.
- Each site also has a list of harmless values that must stay.
- Each site has a list of the changes that the spec expects (`changes.json`), written by hand and never from the pack. Each other change is a failed check.
- The exports come from mysqldump, mariadb-dump, `wp db export`, phpMyAdmin, and Adminer. Which tool exports which server is in D-08 of M-002.
- A planted value that no built part covers yet has an open mark with its milestone. The milestone that covers it removes the mark.

## Not tested

- UpdraftPlus dumps: not in the first release.
- Windows: not a target.
- The behavior of MySQL, MariaDB, and WordPress: they have their own tests.

## Commands

- `make tools`: installs the pinned check tools into `bin/`. Run it once before the other commands, and again after a version in `scripts/install-tools.sh` changes.
- `make check`: format, vet, lint, the check of `go.mod`, all tests without Docker with the race detector, build, and the no-network check. Each step is also a target of its own, such as `make test`.
- `make test-short`: the tests of the macOS job on GitHub, without the race detector and without the test with a dump of 1 GB.
- `go test -run '^$' -fuzz FuzzCopyWithoutARule -fuzztime 3m ./internal/dump`: the property test on generated input. Run it after a change of the reader, and also `-fuzz FuzzRowsThatStayKeepTheirBytes`, which changes and removes rows. `make check` runs only its fixed inputs.
- `go test -run '^$' -fuzz FuzzChangedValueCanBeReadAgain -fuzztime 3m ./internal/rewrite`: the same for serialized values. Run it after a change of `internal/rewrite`.
- `make workflows`: checks the files of GitHub Actions with actionlint and zizmor.
- `make snapshot`: the release dry run. It builds the release files into `dist/`, checks them, and publishes nothing.
- `make sites`: runs the tool on each committed export of the core site, and prints both counts for the output. A stopped run makes the export red. `SITE=<folder>` names another site. Needs Docker with Compose 2.23.1 or newer, and the network for the first run.
- `make sites-build`: builds the core site from nothing and replaces its committed exports, recorded secrets, media files, and list of names. Run it when the script or a version changes. Needs Docker, and the network when an image is not on the computer.
- `make sites-test`: all tests of `cmd/sitecheck` and `cmd/wanonymizer`, also those that need Docker (build tag `sites`), but not the test with a dump of 1 GB, which `make check` runs. Needs the network at each run, because one test gives the copy a way out. Run `make sites` first on a new computer, because it downloads most of the images.

## Test paths

- `**/*_test.go`
- `**/testdata/**`
- `testsites/**`

## Risks

| Risk | P | I | P×I | Protection |
|---|---|---|---|---|
| A personal value or a secret stays in the output | 2 | 3 | 6 | The first count of each test site; real exports before each release |
| The output does not import, or a serialized or JSON value breaks | 2 | 3 | 6 | Import into a real database, WordPress runs on the output, property tests |
| Harmless data changes, such as amounts, file names, or settings | 3 | 2 | 6 | The check `expected changes`, which compares the original and the output cell by cell; common words among the planted values; the second count |
| The check program misses a problem and shows a false zero | 2 | 3 | 6 | On an unchanged export, it must find every planted value; it shares no code with the tool |
| Memory or time grows without a limit | 2 | 2 | 4 | A generated dump with very many users and comments, and rows of almost 64 MB, under a memory limit |
| An original value appears in a report or an error | 1 | 3 | 3 | The tests search the report and stderr for the planted values |
| A replacement can be turned back | 1 | 3 | 3 | Two runs give different replacements |
| A changed release file reaches users | 1 | 3 | 3 | Checksums and a build proof; pinned GitHub Actions |
