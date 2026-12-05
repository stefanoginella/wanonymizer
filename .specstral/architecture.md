# Architecture

## Target

- An open-source project (MIT) for WordPress developers, agencies, and support teams, who run it on their own machines and servers.

## Stack

- Go 1.27, one static binary per OS and CPU.
- One module outside the standard library: `go.yaml.in/yaml/v4` v4.0.0, which reads the packs (M-002 D-05).
- No fake-data library with locales exists for Go ([R-001](research/R-001-prior-art.md)): the tool ships its own word lists.

## Structure

- `cmd/wanonymizer/`: the CLI entry point: the verb dispatcher and flags on the standard `flag` package, and `run(args, stdin, stdout, stderr, random)`, which tests call with a seeded random reader (M-002 D-08).
- `internal/anonymize/`: one run: on a regular file, a first pass over the users tables (M-003 D-09); it reads tokens from `internal/dump`, matches tables through `packs`, asks `internal/pseudo` for replacements and `internal/rewrite` for fields inside serialized values, removes the rows of tables without a rule and of keys without a rule or with `remove`, counts into `internal/report`, and writes through `internal/dump`.
- `internal/dump/`: the SQL dump tokenizer (a statement allowlist; gzip detected by its first bytes) and writer (whole tokens; the failure line; `-o` and `--report` through a temp file renamed on success).
- `internal/report/`: the run report, text on stderr and JSON with `--report`; its API takes table names, column names, and counts, never a value.
- `internal/rewrite/`: rewriting fields inside PHP-serialized values, double serialization included, by field path; an unreadable value returns `ErrUnreadable` for the caller to empty (M-003 D-05). JSON values come in M-005 (M-003 D-13).
- `internal/pseudo/`: the run key and the replacement values: HMAC-SHA256 of the run key, the rule kind, and the original; the ASCII word lists.
- `internal/sweep/`: the detectors for data without a rule (not built yet: M-004).
- `packs/`: the built-in rule packs, as YAML files embedded in the binary (`core.yaml`: every core table of WordPress 7.1, single site and multisite, M-003), the strict decode (`go.yaml.in/yaml/v4`, unknown keys rejected), and the table matcher (M-002 D-07, report D-20).

## Boundaries

- The data flow is one stream: `internal/dump` reads statements, the rules of the matching packs pick a replacement for each value, `internal/dump` writes the result.
- Only `internal/dump` reads the input and writes the output. Only `internal/pseudo` holds the run key.
- A pack is data, not code: the built-in packs and the project config use the same format.
- The CLI rule (M-002 D-01): `wanonymizer <verb> [flags] [args]`. Long flags in `--kebab-case`; a one-letter alias only for the most common (`-o`, `-h`); flags before or after the arguments. A FILE argument absent or `-` means stdin. Exit 0 on success, 1 when the run fails (parse, read, or write error), 2 on a usage error (usage on stderr). `--help` prints the usage to stdout; `--version` and `--help` stay on the root; `--version` prints `wanonymizer <version>`. Errors read `wanonymizer: <input>:<line>: <kind>: <reason>` for a statement, `wanonymizer: <input>: <reason>` for an open or read error, `wanonymizer: <input>: <output>: <reason>: <cause>` for a create or write error (`<output>` is `stdout`, the `-o` path, or the `--report` path), and `wanonymizer: <reason>` then the usage for a usage error; `<input>` is the FILE as given or `stdin`, and no error holds a value from the dump (M-002 report D-15).
- The `--report` JSON is versioned by `"format": 1` with the keys of M-002 report D-13 and of M-003 report D-14 (`ruled_tables`, `key_tables`, `unreadable_values`); a key that is removed or changes meaning raises `format`, and a new key or a new `not_checked` line does not. The pack YAML is versioned by `format: 1` (keys `format` and `tables`; per table `suffix`, `match`, `user`, `columns`, `keys`, and `when`; `keys` holds `key`, `value`, and `rules`, a map from a key name (exact, `*`, or a leading `{prefix}`) to a rule or to `serialized:`, a map from a field path to a rule; each `when` block holds `column`, `value`, and `columns`; one rule per column, key, or field from the fixed list of `packs/packs.go`, `remove` only for a key, and `empty-all` only for a serialized field (M-003 report D-44)); unknown keys are rejected, so any new key raises `format`, and the project config (M-006) shares the format (M-003 D-06).

## Data storage

- None of its own: a SQL dump in (a file or stdin), a SQL dump out, and a run report.
- The project config is two files: one that can be committed (rules for custom plugins, tables, and columns), and a local one that is never committed (the always and never word lists).

## Access

- None: a local command-line tool with no sign-in.

## Environments

- Local: the user runs the binary on a laptop or on a server over SSH.
- CI: GitHub Actions on each push and pull request: `make check` on Linux, the tests on macOS and Windows, govulncheck, the workflow linters, and a release dry run ([M-001](initiatives/I-001-dump-anonymizer/milestones/M-001-guardrails/spec.md) D-07). Vet, lint, the dependency check, and govulncheck run per release target and on the host ([M-001 report](initiatives/I-001-dump-anonymizer/milestones/M-001-guardrails/report.md) D-13).
- Release: a workflow on a pushed `v*` tag runs GoReleaser: binaries for macOS, Linux, and Windows on amd64 and arm64, `checksums.txt` with a GitHub build provenance attestation for each file it lists, .deb and .rpm files, and a Homebrew cask in `stefanoginella/homebrew-tap` (M-001 D-03, D-05, D-06). A tag with a prerelease suffix gives a GitHub prerelease and leaves the cask alone (M-001 report D-14). `go install github.com/stefanoginella/wanonymizer/cmd/wanonymizer@latest` also works.

## External services

- GitHub (the repository, Actions, Releases, Dependabot, artifact attestations, and the Homebrew tap repository): credentials are GitHub Actions secrets. It has no test mode: a release or a tap update is a live write that waits for the user's yes. Attestations of a public repository are signed through the public Sigstore instance, and their log is public.
- CI only: govulncheck queries vuln.go.dev.
- None at run time: the tool works offline.

## Background work

- None: each run reads one dump and ends.

## Logs and monitoring

- None: errors and the text run report go to stderr, and `--report FILE` also writes the report as JSON: what was replaced, emptied, kept, removed, and not checked. Neither holds an original value. There is no progress output.
