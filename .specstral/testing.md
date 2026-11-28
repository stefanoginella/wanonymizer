# Testing

## Test levels

| Level | What it tests | Tool |
|---|---|---|
| Unit | One package from its public functions: the tokenizer, the rewriter, the replacement values, each detector | `go test`, table tests |
| Property | Pure logic on generated input: a dump or a serialized value that passes through unchanged rules is byte-identical, and a rewritten one stays valid | Go fuzz tests (`go test -fuzz`) |
| Golden dump | The CLI through its real entry point on synthetic fixture dumps seeded with canary values: no canary value is in the output, and the output matches the expected dump | `go test`, fixtures in `testdata/` |

## Not tested

- A real import into WordPress in CI: the user tests the import by hand on a local WordPress for now (I-001 D-10; a deferred row in `roadmap.md`).
- The behavior of MySQL, MariaDB, and WordPress themselves: they have their own tests.

## Commands

- `make tools`: installs the pinned golangci-lint, GoReleaser, actionlint, and zizmor into `bin/` (versions in `scripts/install-tools.sh`).
- `make check`: gofmt, go vet, golangci-lint, `go mod tidy -diff`, tests with the race detector, the build, and the dependency check of M-001 D-08. Vet, lint, and the dependency check run once per release target (`scripts/each-target.sh`) and once on the host (M-001 D-13).
- `make snapshot`: the release build into `dist/`, publishing nothing.
- `go test ./...`: all tests.
- `go test -short ./...`: all tests but the memory tests, which stream a generated 512 MB INSERT and 50,000 users through `run` with the peak heap under 64 MB, and the capped tokens of M-002 report D-24 (5 to 15 s each under `-race`, by machine).
- `go test -run <name> ./internal/<package>/`: one test.
- `go test -run '^$' -fuzz <Fuzz…> ./internal/dump/`: one fuzz target of the tokenizer and writer (four: every byte read back, the same through a split reader, a byte-identical copy, a replaced value decoding to itself); CI replays only their seeds, so run them by hand after a change to `internal/dump`; committed seeds that once failed are in `internal/dump/testdata/fuzz/`.

## Fixtures

- `cmd/wanonymizer/testdata/<tool>.sql`: synthetic dumps written by hand from [R-003](research/R-003-dump-formats.md), for the inputs of M-002 D-06 (mysqldump 8.4, mariadb-dump 11.8, phpMyAdmin 5.2, Adminer, UpdraftPlus, and a REPLACE and INSERT IGNORE dump in latin1; MySQL 9.x and MariaDB 11.4 have no fixture of their own, R-003 found the same syntax). Each puts a canary value in every ruled users column (in three fixtures the plugin column holds a bit or hex value with no text canary; the inline dumps of `cmd/wanonymizer` report tests cover each literal form), and holds a second users table with another prefix, a plugin column, and a table without a rule.
- `cmd/wanonymizer/testdata/<tool>.want.sql`: the expected template of each dump: kept bytes literal, each replaced value a `{{…}}` placeholder that `internal/testutil` checks against its style, length, and the D-10 relations (M-002 report D-12).
- `cmd/wanonymizer/testdata/uat/`: the manual checks that `uat` runs, such as the import into MySQL or MariaDB (M-002.AC-06).
- Tests call `run` with a seeded random reader (`internal/testutil`), so one seed gives one output; the shipped binary always uses `crypto/rand`.

## Test paths

- `**/*_test.go`
- `**/testdata/**`
- `internal/testutil/**`

## Risks

| Risk | P | I | P×I | Protection |
|---|---|---|---|---|
| A rule pack misses a column or a key, and personal data stays in the output | 3 | 3 | 9 | Golden dumps with a canary value in every column and key of the fixture; the sweep as a second net |
| The sweep misses personal data in a table or key without a rule | 3 | 3 | 9 | Detector tests per pattern; the report names every swept table; `--strict` empties them |
| A rewritten value breaks the dump: a serialized length, an escape, a charset | 3 | 2 | 6 | Property tests on round trips; golden dumps |
| A replacement value can be reversed or confirmed by a guess | 2 | 3 | 6 | Tests that two runs give different values, and that no output equals a plain hash of its input |
| An original value appears in a log, a report, or an error | 2 | 3 | 6 | Golden-dump tests scan stderr and the report for canary values |
| Memory grows without limit on a multi-GB dump with one INSERT per table | 2 | 2 | 4 | A test with a generated large statement under a memory limit |
| WooCommerce tax or shipping rules stop matching after the rewrite | 2 | 2 | 4 | Golden dumps that keep the fields the rules match on; the user's manual import test |
| A tampered release binary reaches users | 1 | 3 | 3 | Checksums and build provenance attestations on each release; actions pinned by commit SHA; actionlint and zizmor on the workflows; CI and release files are sensitive paths (M-001 D-06, D-07, D-09) |
