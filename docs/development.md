# Development

This page tells how to build and check wanonymizer, and which code and
lists of others the binary holds.

You need Go 1.27.5 or later, `make`, and `curl`. On Linux and Windows,
you also need a C compiler (such as gcc) for `go test -race`: the race
detector needs cgo there. macOS needs none. The speed-floor check,
`scripts/speed-floor.sh`, also needs a `time` program on the `PATH`, not
only the shell's keyword: `/usr/bin/time`, which macOS has, or on
Debian and Ubuntu the `time` package.

- `make tools` downloads the pinned versions of golangci-lint,
  GoReleaser, actionlint, and zizmor into `./bin/` (gitignored), each
  checked against its SHA-256 first, and replaces the copies that are
  there. It runs on macOS and Linux. The Makefile uses `./bin/` before
  the tools on your `PATH`.
- `make check` runs every check, fast to slow, and stops at the first
  failure: `gofmt -l` on the `.go` files that `./...` walks,
  `go vet ./...`, `golangci-lint run`, `go mod tidy -diff` (fails when
  `go.mod` or `go.sum` would change), `go test -race ./...` and then,
  without the race detector, the memory tests of a large swept table,
  of the phone-match cache, and of a large table after 50,000 users,
  which skip themselves under it,
  `go build -o /dev/null ./...`, and a dependency check that fails when
  the binary's package graph holds `net`, `net/http`, `crypto/tls`,
  `os/exec`, `database/sql`, the tests' `internal/testutil`, or a
  package of the published `github.com/nyaruka/phonenumbers/v2`, which
  only a test links.
  `go vet`, `golangci-lint`, and the dependency check run once per
  release target (macOS, Linux, and Windows, each on amd64 and arm64),
  with `CGO_ENABLED=0` as the release builds, then once more on your
  system with cgo as `go env` sets it, as `go install` builds: code
  built only for another system is checked, and so is code built only
  with cgo for your system. A file built both only with cgo and only
  for another system is not checked yet.
- The import tests import each golden fixture of
  `cmd/wanonymizer/testdata/` and its default and `--strict` outputs
  into MariaDB 11.8, each into a new database; CI runs them on each
  full check. They skip while `WANONYMIZER_IMPORT_CONTAINER` is unset,
  so `make check` needs no Docker. To run them, start a MariaDB 11.8
  container whose root user has an empty password, wait until it
  accepts connections, and name it in that variable. CI pins the image
  by its digest in `.github/workflows/ci.yml`; the `mariadb:11.8` tag
  below can be a later 11.8 patch release, so use CI's image to run
  what CI runs:

  ```sh
  docker run --detach --name wanonymizer-mariadb \
    --env MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1 mariadb:11.8
  ready=no
  for _ in $(seq 60); do
    if docker exec wanonymizer-mariadb \
      healthcheck.sh --connect --innodb_initialized; then
      ready=yes; break
    fi
    sleep 2
  done
  if [ "$ready" = yes ]; then
    WANONYMIZER_IMPORT_CONTAINER=wanonymizer-mariadb \
      go test -count=1 -run '^Test(MariaDBImport|StrictKey)' ./cmd/wanonymizer/
  else
    echo "MariaDB was not ready after 2 minutes" >&2
  fi
  docker rm --force wanonymizer-mariadb
  ```

- MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 have an import test of
  their own, which you start by hand: CI does not run it. It imports
  the default and `--strict` outputs of each version's dump into a
  server of that version. The dumps are in `cmd/wanonymizer/testdata/`,
  written by its `gen-older-versions.py`. Start a container of the
  version whose root user has an empty password, wait until it accepts
  connections, and name it in the version's variable:
  `WANONYMIZER_IMPORT_MYSQL_5_7`, `WANONYMIZER_IMPORT_MYSQL_8_0`,
  `WANONYMIZER_IMPORT_MARIADB_10_6`, or
  `WANONYMIZER_IMPORT_MARIADB_10_11`. A version whose variable is unset
  is skipped:

  ```sh
  docker run --detach --name older-mysql \
    --env MYSQL_ALLOW_EMPTY_PASSWORD=1 mysql:8.0
  for _ in $(seq 60); do
    docker exec older-mysql \
      mysql -h127.0.0.1 -uroot -e 'SELECT 1' && break
    sleep 2
  done
  WANONYMIZER_IMPORT_MYSQL_8_0=older-mysql \
    go test -count=1 -run '^TestQ012' ./cmd/wanonymizer/
  docker rm --force older-mysql
  ```

  The check connects over TCP (`-h127.0.0.1`), because during its first
  start the image runs a temporary server that answers on the socket
  only. For MariaDB, set `MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1` and use
  the client `mariadb`.

- `make snapshot` builds the release into `./dist/` (archives,
  packages, checksums, and the cask) and publishes nothing.

## Code and lists in the binary

The key and token patterns of the sweep, in
`internal/sweep/tokens_gen.go`, are adapted from the rules of
[Betterleaks](https://github.com/betterleaks/betterleaks) v1.10.1,
Copyright (c) 2026 Zachary Rice, under the MIT License. Its notice is
in [`internal/sweep/LICENSE-betterleaks`](../internal/sweep/LICENSE-betterleaks),
and each release archive holds it as `LICENSE-betterleaks`.

[`THIRD_PARTY_NOTICES`](../THIRD_PARTY_NOTICES) holds the notices of the
code compiled into the binary: Betterleaks; `internal/phonenumbers`, the
copy of the Go module `github.com/nyaruka/phonenumbers/v2` v2.1.0 with
the changes that it carries, and the parts of libphonenumber that it
holds under the Apache License 2.0; the Go modules
`google.golang.org/protobuf` and `go.yaml.in/yaml/v4`, each with its
version; the sources of the name lists of `--locale`, compiled in
`internal/pseudo/names_en.go`, `names_fr.go`, and `names_es.go`: the
SSA and the Census Bureau, INSEE ("Source : Insee"), INE, and
Wikidata, each with its license (see
[Realistic names](core.md#realistic-names)); and the Go standard library.
Each release archive holds
it, and the .deb and .rpm packages install it in
`/usr/share/doc/wanonymizer/`.
