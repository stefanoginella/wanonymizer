---
id: M-011
---

## Checklist

- [ ] T-01: Refuse every input but a regular file (AC-01, AC-02)
- [ ] T-02: Remove the one-pass report lines and JSON keys (AC-04)
- [ ] T-03: Remove the one-pass branches, the stdin tests and fixtures, and the M-009 archives' stdin entries (AC-03)
- [ ] T-04: The README and `docs/packs.md` (AC-05)
- [ ] review
- [ ] verify

## AC tests

- 6d546aa: go test -short -count=1 -timeout 25m ./cmd/wanonymizer/ ./internal/... → 28 failing, all M-011 AC tests: no FILE and `-` still read stdin (AC-01); non-regular inputs are read, FIFOs block to the 10 s limit, a directory gets the old read error (AC-02); the forms, WooCommerce, extensions, and mix reports still hold the AC-04 keys and lines (AC-03, AC-04); help, README, and docs/packs.md unchanged (AC-05)

## Learnings

- The AC-test commit moved about 120 stdin-fed CLI tests to FILE input, because the tamper check freezes each test file it touches; `display_name_heap_test`'s bound went from 5x to 10x the value + 16 MB, as a FILE run reads the row twice (F-83 peaked at about 530 MB, still caught).
