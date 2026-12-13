---
id: M-006
---

## Checklist

- [ ] T-01: `packs`: the longest-suffix match of D-03 for `Matched` and `ColumnsUnknown`, with tests; roadmap B-020 settled
- [ ] T-02: `packs`: the config document load (override merge returning the replaced rules, D-02), the `action:` table key with its load checks (D-01), a config with no table valid; format tests; architecture.md lists the new key and the override rule
- [ ] T-03: `internal/config`: reading `--config` and its `.local` sibling, the local file format and its checks, load errors with `<file>:<line>` and no value from either list
- [ ] T-04: `cmd/wanonymizer` and `internal/anonymize`: the `--config` flag, help, usage errors, the config pack and lists into the run; the whole-table actions; the report keys `config_files`, `table_actions`, `config_overrides` in text and JSON
- [ ] T-05: the always list: the filler kind in `internal/pseudo`, the whole-word matcher, its use on every string value that leaves the run, and the `always_replaced` count
- [ ] T-06: the never list in `internal/sweep` and the `never_kept` count
- [ ] T-07: `docs/packs.md`, the README section, `testing.md`, and `architecture.md`
- [ ] review
- [ ] verify

## AC tests

- 7945060: go test -short ./cmd/wanonymizer/ ./packs/ → 12 failing in cmd/wanonymizer (`--config` is not a flag: exit 2; `docs/packs.md` missing), packs_test does not build (no `packs.LoadWithConfig`, `packs.Override`); green by design: the AC-01 contrast that a run without `--config` ignores a `wanonymizer.yaml` in the working directory
