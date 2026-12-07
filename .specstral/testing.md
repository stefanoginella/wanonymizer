# Testing

## Test levels

| Level | What it tests | Tool |
|---|---|---|
| Unit | One package from its public functions: the tokenizer, the rewriter and its string-leaf walk, the replacement values, each detector of `internal/sweep` | `go test`, table tests |
| Property | Pure logic on generated input: a dump or a serialized value that passes through unchanged rules is byte-identical, and a rewritten one stays valid | Go fuzz tests (`go test -fuzz`) |
| Golden dump | The CLI through its real entry point on synthetic fixture dumps seeded with canary values: no canary value is in the output, and the output matches the expected dump | `go test`, fixtures in `testdata/` |

## Not tested

- A real import into WordPress in CI (I-001 D-10; a deferred row in `roadmap.md`): `uat` runs the import checks of `cmd/wanonymizer/testdata/uat/` instead, on a throwaway DDEV WordPress site (below).
- The behavior of MySQL, MariaDB, and WordPress themselves: they have their own tests.

## Commands

- `make tools`: installs the pinned golangci-lint, GoReleaser, actionlint, and zizmor into `bin/` (versions in `scripts/install-tools.sh`).
- `make check`: gofmt, go vet, golangci-lint, `go mod tidy -diff`, tests with the race detector, the build, and the dependency check of M-001 D-08. Vet, lint, and the dependency check run once per release target (`scripts/each-target.sh`) and once on the host (M-001 D-13).
- `make snapshot`: the release build into `dist/`, publishing nothing.
- `go test ./...`: all tests.
- `go test -short ./...`: all tests but the memory tests, each with an input larger than its 256 MB peak-heap ceiling and each run at 1 core and at 16 or more (M-009 D-02, AC-04): a generated 512 MB INSERT of a table without a rule, kept and swept, and 50,000 users (`memory_test.go`, about 60 s under `-race`); the first-pass test (`core_memory_test.go`: a FILE of about 326 MB whose usermeta rows and comments come before their 10,000 users; names matching their users, every row counted; about 2 minutes under `-race`); a 320 MB swept plugin table with an email from a pool of 10,000 and a phone number in every row (`swept_memory_test.go`, about 14 s); 1,000,000 rows of repeated texts whose phone windows fill the 64 MiB match cache past its bound (`cache_memory_test.go`, about 21 s); and the 512 MB table without a rule after the 50,000 users, the order AC-04 names (`memory_users_first_test.go`, about 6 s). The last three skip under `-race`, so `make test` runs them once more without it; and the capped tokens of M-002 report D-24 (5 to 15 s each under `-race`, by machine).
- `go test -run <name> ./internal/<package>/`: one test.
- `go run ./scripts/gendump -size 1GiB -mix phone-dense -seed 1 -o FILE`: a synthetic dump of a size and mix (`phone-dense`, `phone-dense-no-plugin`); emails at `mail.test` and 555 phone numbers only (I-001 D-21).
- `scripts/speed-floor.sh BASE_REF`: the speed floor of M-009 D-03 (AC-03): builds BASE_REF in a worktree under `.specstral/.local/tmp/`, runs both binaries 3 times on the 1 GiB phone-dense dump, and exits 1 under 4 times the base; `WANONYMIZER_SPEED_FLOOR_MIX`, `_SIZE`, and `_SEED` change the dump. About 15 minutes on the 16-core build machine (the base runs alone take about 10); `make check` and CI do not run it. `WANONYMIZER_SPEED_FLOOR_BASE=<ref> go test -timeout 60m -run TestSpeedFloor -v ./scripts/` runs it as its AC test (go test's default 10-minute timeout is too short). It needs an external `time` program (`/usr/bin/time`, the `time` package on Debian and Ubuntu).
- `go test ./internal/phonenumbers/`: the copy's own tests and the differential test against the published v2.1.0 per region of M-004 D-05 (about a minute); run it after each upstream sync. The copy's `regexcache` test fails on a second run in one process (`-count 2`), as on v2.1.0 itself (upstream #290).
- `go test -run '^$' -fuzz <Fuzz…> ./internal/dump/`: one fuzz target of the tokenizer and writer (four: every byte read back, the same through a split reader, a byte-identical copy, a replaced value decoding to itself); CI replays only their seeds, so run them by hand after a change to `internal/dump`; committed seeds that once failed are in `internal/dump/testdata/fuzz/`.
- `go test -run '^$' -fuzz <Fuzz…> ./internal/rewrite/`: one fuzz target of the serialized rewriter and its walk (three: `FuzzRewriteKeepsEveryByteWithNoRule`, any value it reads comes out byte-identical with no rule; `FuzzRewriteReadsBackAReplacedString`, a replaced string reads back with its new `s:` length; `FuzzWalkKeepsEveryByteWhenNothingChanges`, a serialized or JSON value walked with no change comes out byte-identical); CI replays only their seeds (`internal/rewrite/testdata/cases/`, `unreadable/`, `walk/`, and inline values), so run them by hand, a few minutes each, after a change to `internal/rewrite`.

## Fixtures

- `cmd/wanonymizer/testdata/<tool>.sql`: synthetic dumps written by hand from [R-003](research/R-003-dump-formats.md), for the inputs of M-002 D-06 (mysqldump 8.4, mariadb-dump 11.8, phpMyAdmin 5.2, Adminer, UpdraftPlus, and a REPLACE and INSERT IGNORE dump in latin1; MySQL 9.x and MariaDB 11.4 have no fixture of their own, R-003 found the same syntax). Each puts a canary value in every ruled users column (in three fixtures the plugin column holds a bit or hex value with no text canary; the inline dumps of `cmd/wanonymizer` report tests cover each literal form), and holds a second users table with another prefix, a plugin column, and a table without a rule.
- `cmd/wanonymizer/testdata/<tool>.want.sql`: the expected template of each dump: kept bytes literal, each replaced value a `{{…}}` placeholder that `internal/testutil` checks against its style, length, and the D-10 relations (M-002 report D-12).
- `cmd/wanonymizer/testdata/wp-single-7.1.sql` and `wp-multisite-7.1.sql`: synthetic WordPress 7.1 dumps written by hand from [R-004](research/R-004-wp-core-data.md): every core table of a single site in mysqldump order (usermeta and comments before users) plus a second install `hand_` in hand order with a 20-character `comment_content`; and a two-site network with its global tables and a second network in `wp_sitemeta`. A canary in every ruled column and key, keys without a rule, unreadable serialized values, and a table without a rule; since M-004 also plugin tables, plugin keys in each table of keys, and plugin columns with canaries of every detected kind (emails, phones, IPs, tokens, known users, name hints) next to text that no detector should change. Token canaries are `@@token-*@@` markers that `cmd/wanonymizer/helpers_test.go` builds from parts at run time, so that no whole key-shaped string is in the repo. Their `.want.sql` templates (`wp-multisite-7.1.prefix-wp2.want.sql` for `--prefix wp_2_`, `*.strict.want.sql` for `--strict`) use the placeholders of `internal/testutil` (M-003: `first`, `last`, `nick`, `author`, `ip4`, `ip6`, `filler`, `postpass`, `serlogins`, `serlogins2`; M-004: `phone`, `known`, `url`, `cut`, `any`, and the in-value spans `~email`, `~ip4`, `~ip6`, `~phone`, `~first`, `~last`, `~author`, `~n`).
- `cmd/wanonymizer/testdata/m009-base.tar.gz` and `m009-base-mixes.tar.gz`: the output dumps and reports of the tree before M-009 for every golden fixture and for two 1 MiB generator dumps (`m009-mix-*.sql.gz`, input digests pinned), default and `--strict`, FILE and stdin, compared byte for byte (M-009.AC-01); `internal/sweep/testdata/m009-base-values.jsonl.gz`: `sweep.Value` results of 5,000 phone-like strings from the same tree. They are never re-recorded: a change of output is a spec change.
- `cmd/wanonymizer/testdata/sweep-known-users.sql`: plugin tables before and after a users table, holding users' whole values in other cases, for the known users of M-004.AC-03 on FILE and stdin.
- `internal/rewrite/testdata/`: seeds made by PHP's own `serialize()`: `cases/<name>.in` and `.want` (a value and the value after the rules of `cases.json`) and `unreadable/<name>.ser` (values that cannot be read whole, M-003 D-05), and `walk/<name>.in`, `.want`, and `.leaves` with `walk.json` (the string leaves a walk visits and the value after it, M-004). `gen-seeds.php` makes them (`php gen-seeds.php` in that folder, PHP 8.x); CI does not run PHP, so the outputs are committed.
- `cmd/wanonymizer/testdata/uat/`: the import checks that `uat` runs (M-002.AC-06, M-003.AC-09, M-004.AC-08). The session runs them itself on DDEV, with no person needed: a throwaway WordPress project in a `mktemp -d` folder (`ddev config --project-type=wordpress`, the database of the WordPress release that the check names, here MariaDB 11.8), WordPress and its plugins set up with `ddev wp` (wp-cli in the web container), synthetic data only, the binary built from the branch, the output imported into a second, empty database of the same project, and wp-admin checked by `ddev wp` and HTTP requests; afterwards `ddev delete -O -y` and the folder removed. A user can run the same checklist by hand on a local site.
- Tests call `run` with a seeded random reader (`internal/testutil`), so one seed gives one output; the shipped binary always uses `crypto/rand`.
- A test helper that two test files of one package need (a CREATE TABLE text, a heap sampler, a set of documentation ranges) lives once, in a shared `*_test.go` file or in `internal/testutil`, never copied (M-003 F-59, F-62, F-64).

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
| Memory grows without limit on a multi-GB dump with one INSERT per table | 2 | 2 | 4 | Tests with a generated large statement and a large swept table under a memory limit; memory grows only with users and with the distinct emails replaced, about 600 B to 800 B each (M-004 report D-26) |
| The patched phone library, the cache, or the parallel sweep finds other numbers than the published matcher, or the output changes with the number of cores | 2 | 3 | 6 | A differential test against the published `nyaruka/phonenumbers` v2.1.0 matcher on the fixtures and on generated strings; a test that one core and many give byte-identical output under a seeded run key |
| A replacement IPv4 address of the wider pool is refused by WordPress, WooCommerce, or a plugin | 2 | 2 | 4 | The ddev import check of I-001 D-13, with `198.18.0.0/15` as the fallback |
| WooCommerce tax or shipping rules stop matching after the rewrite | 2 | 2 | 4 | Golden dumps that keep the fields the rules match on; the user's manual import test |
| A tampered release binary reaches users | 1 | 3 | 3 | Checksums and build provenance attestations on each release; actions pinned by commit SHA; actionlint and zizmor on the workflows; CI and release files are sensitive paths (M-001 D-06, D-07, D-09) |
