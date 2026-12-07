---
id: M-009
title: faster phone sweep
type: feature
rigor: strict
uat: no
status: building
spec_hash: 614b7af8a9afafe6378f6194a6cee22894197bb5524fd89df21b736076613ef4
ac_test_commits:
  - 285c2d17397cb2720a3f0aff60d811e64620c5ec 614b7af8a9af
---

## Goal

The sweep runs several times faster on dumps full of digits, with the same output, so a shop's multi-GB dump does not take hours. Today a run uses one core, and most of its time goes to the phone matcher: on a generated 1 GB dump with phone numbers in a plugin table and dates in every post, the run reaches about 13.9 MiB/s on a 16-core machine (M-004 report D-13), about 75 s per GB. It is for the WordPress developers, agencies, and support teams who run the tool on a shop's dump before they share it.

## Scope

- An in-repo copy of `github.com/nyaruka/phonenumbers/v2` v2.1.0 under `internal/phonenumbers/`, with its MIT notice, carrying upstream pull requests #286 and #287 and our own check before the extension regex, each reviewed line by line and each its own commit; a record file next to the copy names the base version and each carried change (I-001 D-14, D-20). The binary no longer links the published module.
- The speed-ups of I-001 D-15: the detection of swept values on all CPU cores with the same output as one core (D-01), a bounded cache of the phone matches of a text seen before (D-02), the calling code that detection read reused, and the patched copy. The 15 regions of M-004 D-05 stay, each one run.
- The memory tests' ceiling rises from 128 MB to 256 MB of peak heap, with every input larger than it (D-02).
- The weekly upstream-watch workflow of I-001 D-19.
- The committed dump generator of I-001 D-21, the speed-floor check of D-03, and new speed figures in the README.
- Our extension-regex fix goes upstream as a pull request only on the user's yes in `build`; without a yes, it stays a manual-action row.

## Out of scope

- Fewer regions, or a filter that skips a region whose rules cannot match: declined by the user (I-001 D-15).
- A phone matcher of our own (I-001 D-15).
- A flag for the number of cores (D-01).
- Speed-ups of the tokenizer, the rewriter, and the writer.

## Acceptance criteria

- AC-01: The output dump and the report of `wanonymizer anonymize` are byte-identical to those of the tool before this milestone under the same seeded run key, when the input is each golden fixture of `cmd/wanonymizer/testdata/` and each mix of the generator (AC-07), as a FILE and on stdin, in the default mode and with `--strict`.
- AC-02: The output dump and the report are byte-identical whatever the number of cores the run uses (1, 2, and 16 or more), under the same seeded run key, when the input holds swept values with phone numbers, the same email in many rows, UNIQUE columns, and known users, as a FILE and on stdin.
- AC-03: A run on the generator's phone-dense dump of about 1 GB is at least 4 times as fast as the tool before this milestone, as the median of 3 runs each with a FILE input and `-o` on all cores, when the speed-floor check runs on the build machine (D-03).
- AC-04: The run's peak heap stays under 256 MB, when it sweeps an input larger than 256 MB with 1 core and with 16 or more: a table without a rule after 50,000 users, the first-pass FILE, a swept plugin table with a phone number in every row, and a swept table of distinct repeated texts that fill the cache past its bound.
- AC-05: The shipped binary's package graph holds `internal/phonenumbers` and no package of `github.com/nyaruka/phonenumbers/v2`; the record file next to the copy names the base version v2.1.0 and each carried change with its upstream pull request (or "ours") and its commit; and `THIRD_PARTY_NOTICES` holds the copy's MIT notice and names its carried changes, when the tree is read.
- AC-06: The upstream-watch workflow opens one issue that names what changed, when a carried pull request changed its state or upstream published a release newer than the record file's base; it updates that issue instead of opening a second one while it is open; and it opens none when nothing changed. It runs weekly and on manual start, with no permission beyond reading the repository and writing issues.
- AC-07: The generator writes a synthetic dump of the requested size and mix that `wanonymizer anonymize` reads with exit code 0, the same bytes for the same seed, with emails only at `mail.test` and phone numbers only in the 555 range, when it runs with each of its mixes (at least the phone-dense mix and the same mix without its plugin table).
- AC-08: The README's speed section gives the speeds before and after this milestone for both generator mixes with the machine's core count, says that the run uses all cores and that `GOMAXPROCS` limits them, and states the 256 MB memory figure with the cache bound, when a reader opens it.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The run uses all cores; the Go runtime's `GOMAXPROCS` environment variable limits them, and the README says so. No new flag | The user's choice (2026-12-07): no new CLI surface, and Go since 1.25 follows a container's CPU limit (go.dev/doc/go1.25) | A `--jobs N` flag: one more flag with its usage errors. `--jobs N` with 1 by default: most users never get the speed-up |
| D-02 | The memory tests' ceiling rises from 128 MB to 256 MB of peak heap, each test's input stays larger than it, and the cache of phone matches is bounded at about 64 MB inside it. The memory tests move to AC-04 in its AC-test commit; M-004.AC-01's output results stay with M-004. It changes M-004 D-14 | The user's choice (2026-12-07): more cache hits on large shops with many revisions. Today's tests peak at 67, 30, and 17 MB (M-004 report); the larger inputs add about 30 to 60 s to `make check` under `-race` | 128 MB with a cache of about 16 MB (the recommended option): tests as fast as now, fewer hits. 512 MB with about 128 MB of cache: about twice the extra test time, half a GB on a small server |
| D-03 | A speed floor: on the generator's phone-dense dump of about 1 GB, the run is at least 4 times as fast as the last commit before this milestone's code, median of 3 runs each, FILE input with `-o`, all cores, on the build machine (16 cores). A committed script runs the check; CI does not | The user's choice (2026-12-07): the goal becomes checkable without a timing test on shared CI runners (M-004 D-13) | 2 times: "several times" barely met. No floor, figures only: the goal unchecked |
