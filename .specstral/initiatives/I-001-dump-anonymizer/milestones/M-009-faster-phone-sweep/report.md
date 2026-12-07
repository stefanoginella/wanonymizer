---
id: M-009
---

## Checklist

- [x] T-01: the dump generator (`scripts/gendump`) with its mixes, and the speed-floor script; the baseline measured on the base commit (91ef89b: AC-07 tests pass; vet, lint, tidy, build, deps clean; baseline on 16 cores, 1 GiB, seed 1, median of 3: phone-dense 5.31 MiB/s, phone-dense-no-plugin 12.52 MiB/s; `scripts/speed-floor.sh f9d5840` exits 1 at ratio 1.00 on both mixes, AC-03's red run)
- [ ] T-02: `internal/phonenumbers` as the v2.1.0 copy, its MIT notice, `UPSTREAM.md`, the `THIRD_PARTY_NOTICES` entry; `internal/sweep` on the copy; the published module test-only and denied in `scripts/check-deps.sh`
- [ ] T-03: #286, #287, and our check before the extension regex carried into the copy, one reviewed commit each, recorded; the differential test against the published v2.1.0
- [ ] T-04: `FindNumbersInRegions` in `phoneSpans`; the matched calling code reused in the phone-hinted path
- [ ] T-05: the bounded cache of phone-window matches
- [ ] T-06: the ordered parallel detection pipeline in `internal/anonymize`, bounded in bytes
- [ ] T-07: the memory tests at 256 MB with larger inputs, the cache-filling memory test, each at 1 and 16+ cores (D-02)
- [ ] T-08: the upstream-watch program and workflow
- [ ] T-09: the speed-floor check, the README speed section, `architecture.md` and `testing.md`
- [ ] review
- [ ] verify

## AC tests

- 285c2d1: go test -count=1 -timeout 30m ./... and WANONYMIZER_SPEED_FLOOR_BASE=f9d5840 go test -count=1 -run TestSpeedFloor ./scripts/ → AC-03 red: scripts/speed-floor.sh missing; AC-05 red: the graph lacks internal/phonenumbers, no UPSTREAM.md, no notice entry; AC-06 and AC-07 red: undefined `run` in scripts/upstreamwatch and scripts/gendump, no workflow; AC-08 red: README lacks GOMAXPROCS, 256 MB, the mixes; the differential test red: no internal/phonenumbers; AC-01 (40 fixture cases, 5,000 sweep.Value records), AC-02, and AC-04 green: they pin the base tree's output and memory by construction (D-04)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-04 | Two AC-test commits. The first holds every AC test, with the AC-01 expected outputs of the golden fixtures recorded on the base tree. The AC-01 expected outputs of the generator's mixes come in a second AC-test commit right after T-01, recorded on the tree that has the generator and no change to the anonymizer | The generator is AC-07's production code, so it comes after its AC tests; the expected outputs must come from the anonymizer before this milestone, and the plan puts the generator first for that | The generator before the AC-test commit: production code before its tests. Inputs from a throwaway generator: not the generator's mixes that AC-01 names |
| D-05 | AC-03's AC test is a Go test that runs `scripts/speed-floor.sh` when `WANONYMIZER_SPEED_FLOOR_BASE` names the base ref, and skips itself otherwise | D-03: CI and `make check` do not run the speed floor; the test still traces AC-03 to its check, and its red run is the script on the base tree | No test for AC-03: the AC is untraced. A test of the ratio arithmetic only: proves no speed |
| D-06 | The phone-dense mix puts a name, an email, a 555 phone, a date, and a message in every plugin form entry, so its base speed is 5.31 MiB/s, below M-004's 13.9 MiB/s on its own dump; the README's "before" figures are the generator's, not M-004's | The floor compares both trees on the same dump (D-03), and a form entry with a name is the common case on a shop | A lighter mix tuned to M-004's figure: faster numbers on a less typical dump |
