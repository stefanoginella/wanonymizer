---
id: M-006
---

## Checklist

- [x] T-01: `packs`: the longest-suffix match of D-03 for `Matched` and `ColumnsUnknown`, with tests; roadmap B-020 settled (fc2412e)
- [x] T-02: `packs`: the config document load (override merge returning the replaced rules, D-02), the `action:` table key with its load checks (D-01), a config with no table valid; format tests; architecture.md lists the new key and the override rule (1785700; architecture.md at T-07)
- [x] T-03: `internal/config`: reading `--config` and its `.local` sibling, the local file format and its checks, load errors with `<file>:<line>` and no value from either list (6dce5d6)
- [x] T-04: `cmd/wanonymizer` and `internal/anonymize`: the `--config` flag, help, usage errors, the config pack and lists into the run; the whole-table actions; the report keys `config_files`, `table_actions`, `config_overrides` in text and JSON (379977d)
- [x] T-05: the always list: the filler kind in `internal/pseudo`, the whole-word matcher, its use on every string value that leaves the run, and the `always_replaced` count (80f8cdf)
- [x] T-06: the never list in `internal/sweep` and the `never_kept` count (67abfa8)
- [x] T-07: `docs/packs.md`, the README section, `testing.md`, and `architecture.md` (de0aab7; architecture.md area files `structure.md` and `pack-format.md`)
- [ ] review
- [ ] verify

## AC tests

- 7945060: go test -short ./cmd/wanonymizer/ ./packs/ → 12 failing in cmd/wanonymizer (`--config` is not a flag: exit 2; `docs/packs.md` missing), packs_test does not build (no `packs.LoadWithConfig`, `packs.Override`); green by design: the AC-01 contrast that a run without `--config` ignores a `wanonymizer.yaml` in the working directory

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-10 | A config `action: keep` or `empty` on a table that a built-in pack already rules is a load error, as for any table whose merged rules hold column, key, `when`, address, or `locations` rules (B-025) | The plan's load check (`keep` and `empty` take no rules) applied to the merged table; the spec's ACs and D-01 name custom tables | The action replaces the whole built-in table: a second override path beside D-02, with no AC |
| D-11 | A table with an `action`, no match columns, and no column rules is `Matched` by its name alone, also when the dump gives no column names | A one-line config table of suffix and action must cover a custom table without a CREATE TABLE before its rows, instead of stopping the run as `ColumnsUnknown` | `ColumnsUnknown` as for every named table: a config line that stops runs on dumps without column lists |
| D-12 | Every pack load error is a `packs.LoadError` with the YAML line, and the YAML library's message is rebuilt from names and fixed reasons | The constitution forbids an original value in an error, and the library's message can quote a value | Pass the library's message through, as `Load` did before: a value of a config document can reach stderr |
| D-13 | The always matcher is our own Aho-Corasick automaton in `internal/always`, folding ASCII case as it reads, with no new dependency | The constitution and `scripts/check-deps.sh` keep the shipped graph to two modules, and the automaton is about 200 lines | A published Aho-Corasick module: a third runtime dependency in a tool that handles personal data |
