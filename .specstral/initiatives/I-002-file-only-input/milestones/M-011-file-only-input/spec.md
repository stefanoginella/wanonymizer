---
id: M-011
title: file only input
type: feature
rigor: strict
uat: no
status: building
spec_hash: f54b786dab7106ad3eebe38fd39aaf424eb5c9047cc76ae20b186fb1a5010e19
ac_test_commits:
  - 6d546aab382c5b64d0ba2dfffceb57559b302ad9 4110b95d63eb
  - 68edb4571ae61ccf49933830c3653159b3e02fce f54b786dab71
---

## Goal

wanonymizer reads a dump from a FILE or from stdin, and on stdin, a pipe, a FIFO, or a `/dev` path it reads it once, with no first pass: profile and comment names do not match their users, the sweep knows only the users read so far, shop addresses can be drawn before their tax and shipping rules, and form entry values before their form definitions are filler. This one-pass mode is a weaker second mode that every pack, test, and README section has to serve, and it holds its own bugs (B-042: a config users table that takes `users` draws two users per row on stdin). With v0.0.1 installed by no one, this milestone makes the run read only a regular file, plain or gzip, and refuse every other input before it reads a byte, so every run gets the first pass; the one-pass mode goes with its code, report lines and keys, tests, fixtures, and docs (B-043, B-042). Output to stdout stays, and no FILE run changes its output dump. It is for every user of the tool, and for the next packs, which serve one mode only.

## Scope

- The refusal by I-002 D-01, in the wording of D-03: no FILE, or `-`, is a usage error (exit 2); a path that is not a regular file (a pipe, a FIFO, a directory, a device, any path under `/dev` by D-04, a descriptor path under `/proc`) is an open error (exit 1).
- The one-pass branches of `internal/anonymize`, `internal/report`, `internal/dump`, and the shop and form state removed, and the stdin check of `-o` and `--report`; what a FILE run still needs (a FILE without a posts row, fail-closed reads) stays.
- The report: the text line of I-002 D-02 and the other one-pass lines (the stdin names advice, the sweep's known-users line, the addresses-before-rules line and its advice) go; the JSON keys `addresses_replaced_before_rules` and `form_values_filled_before_definition` go at `format: 1` (I-002 D-03, D-04).
- The stdin tests and fixtures: `forms.stdin.want.sql`, the `STDIN_SIM_FILE` of `gen-forms.py`, the stdin runs of the golden, base, cores, and locale tests, and the stdin entries of the M-009 base archives (D-01).
- A new base archive of the FILE outputs before this milestone, for AC-03 (D-02).
- Docs: `anonymize --help`, the README (its intro, the input lines with the unpack note of D-05, the section `FILE, stdin, and the names`, the report lines, the error examples, the advice to run on the server), `docs/packs.md`, the CLI rule and data-flow lines of `architecture.md`, `pack-format.md`, `testing.md`, and the vision line on piping a dump.

## Out of scope

- Output to stdout, and gzip input: both stay.
- Any change to the rules or the replacements of a FILE run.
- Reading xz, bzip2, zstd, or zip dumps: none is read today, and none is added (D-05 only documents how to unpack them).

## Acceptance criteria

- AC-01: `wanonymizer anonymize` exits 2, prints `wanonymizer: anonymize needs a dump FILE; it does not read stdin` and then the usage to stderr, writes nothing to stdout, reads no byte of stdin, and leaves no `-o` or `--report` file, when it gets no FILE or `-` as its FILE, also with a dump waiting on stdin and with other flags before or after it.
- AC-02: `wanonymizer anonymize` exits 1 at once, prints `wanonymizer: <input>: cannot open the input: not a regular file; save the dump to a file first` with the input as given, reads no byte of it, leaves no `-o` or `--report` file, and ends stdout as M-002.AC-04 says for an input that cannot be read, when FILE names a pipe, a FIFO (also one with no writer), a directory, a device, any path under `/dev` (`/dev/stdin`, `/dev/fd/3` also with a regular file behind it, a regular file under `/dev/shm`), a descriptor path under `/proc` (`/proc/self/fd/0`), or a symlink to one of them; a symlink to a regular file elsewhere is read as that file.
- AC-03: The output dump and the text and JSON reports equal those that the tool before this milestone gives under the same seeded run key, but for the report lines and keys of AC-04, when each golden fixture of `cmd/wanonymizer/testdata/` and each generator mix runs as a FILE, by default and with `--strict`; also as a gzip FILE and with `-o` in place of stdout (supersedes M-003.AC-01) (supersedes M-003.AC-02) (supersedes M-003.AC-08) (supersedes M-004.AC-03) (supersedes M-006.AC-01) (supersedes M-008.AC-06) (supersedes M-009.AC-02) (supersedes M-010.AC-01) (supersedes M-010.AC-06).
- AC-04: The text report prints no line on a one-pass read (names drawn on their own, the users that the sweep knew so far, addresses replaced before the rules, form entry values filled before their form definition), and the JSON report has no `addresses_replaced_before_rules` and no `form_values_filled_before_definition` and stays at `format: 1`, while `addresses_kept_by_rule`, `form_values_without_type`, and their text lines stay as before, when a FILE run meets users, shop addresses, and form entry values (supersedes M-003.AC-07) (supersedes M-005.AC-07) (supersedes M-008.AC-04).
- AC-05: `wanonymizer anonymize --help`, the README, and `docs/packs.md` say that the tool reads a dump file, plain or gzip, and refuses stdin, `-`, a pipe, and a `/dev` path, with no other stdin line and no link to a removed README section; the README tells a user to unpack an xz, bzip2, zstd, or zip dump to a file first, and a user whose raw dump must not leave the server to make the dump and run the tool there, when a reader looks for how to give the tool a dump.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The M-009 base archives (`m009-base.tar.gz`, `m009-base-mixes.tar.gz`) are rewritten once without their stdin entries, each FILE entry byte for byte as before (checked against the archives at the merge base); the never-re-recorded rule stays for every FILE entry | The user's choice: no dead entries in the repo | Keep the archives as they are and skip their stdin entries in the tests (no rewrite, but dead entries stay) |
| D-02 | AC-03 compares with a new base archive of the FILE outputs and reports of every golden fixture and generator mix, by default and with `--strict`, recorded under a seeded run key from the tree before any code change of this milestone, byte for byte in `make check`, never re-recorded | Only a byte compare catches a changed name or count that a template placeholder or the M-009 base allowances let through; about 1 MB of testdata | A test that builds the tree before M-011 in a worktree (slow, needs git, outside `make check`); the existing templates and base compares only |
| D-03 | The refusal wordings: `wanonymizer: anonymize needs a dump FILE; it does not read stdin` (exit 2, then the usage) and `wanonymizer: <input>: cannot open the input: not a regular file; save the dump to a file first` (exit 1) | A user who piped a dump learns the fix from the error, without the README | Short forms: `no FILE given` and `not a regular file` |
| D-04 | Every path under `/dev` is refused, a regular file under `/dev/shm` too | One rule that is easy to state: `/dev/fd/N` with a file behind it shares its read offset, and a `/dev/shm` user can copy the dump elsewhere | Read a regular file under `/dev/shm`: a longer rule in code, help, and README |
| D-05 | The README tells a user with an xz, bzip2, zstd, or zip dump to unpack it to a file first, with one example | Piping was their only way in, and the refusal names no format | Say nothing: the user meets the refusal with no next step |

## Amendments

- D-06: AC-test fixes from the review (gate 3, user's yes 2026-12-18), the ACs unchanged: F-07, `signal_test.go` signals once stdout holds the first users row and checks the stdout prefix again; F-09, the AC-02 "FIFO with a writer" case writes the dump into the FIFO before the runs and reads all of it back after; F-10, the AC-05 docs test refuses an unpack piped into anonymize and requires "to a file" or a later run on the unpacked file.
