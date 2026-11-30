---
id: M-003
---

## Checklist

- [ ] T-01: `packs/` format 1 additions of D-06 (keys, patterns, remove, serialized paths, when blocks, new rule names), loader tests, the pack-format line of `architecture.md`
- [ ] T-02: `internal/rewrite`, the serialized reader and writer with field paths, double serialization, and the unreadable cases; unit, fuzz, and PHP-seed tests
- [ ] T-03: `internal/pseudo` kinds name, first and last name, nickname, ip, filler, post-password
- [ ] T-04: `internal/anonymize` keys tables, when rules, serialized rules with D-05 emptying, report counts; `internal/report` additions of D-12 and AC-07
- [ ] T-05: `internal/anonymize` first pass over a regular file (D-09), user maps, prefix link, stdin fallback; memory test
- [ ] T-06: `packs/core.yaml`: every table, column, key, and pattern of the spec's Scope from R-004
- [ ] T-07: golden fixtures, README, `testing.md`, and the AC-09 procedure in `cmd/wanonymizer/testdata/uat/`
- [ ] review
- [ ] verify
