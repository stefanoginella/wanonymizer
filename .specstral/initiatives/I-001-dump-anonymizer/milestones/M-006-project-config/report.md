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
| D-11 | A table with an `action`, no match columns, and no column rules is `Matched` by its name alone, also when the dump gives no column names; with `--prefix`, a table of another prefix without column names still stops the run (M-005 D-26) | A one-line config table of suffix and action must cover a custom table without a CREATE TABLE before its rows, instead of stopping the run as `ColumnsUnknown` | `ColumnsUnknown` as for every named table: a config line that stops runs on dumps without column lists |
| D-12 | Every pack load error is a `packs.LoadError` with the YAML line, and the YAML library's message is rebuilt from names and fixed reasons | The constitution forbids an original value in an error, and the library's message can quote a value | Pass the library's message through, as `Load` did before: a value of a config document can reach stderr |
| D-13 | The always matcher is our own Aho-Corasick automaton in `internal/always`, folding ASCII case as it reads, with no new dependency | The constitution and `scripts/check-deps.sh` keep the shipped graph to two modules, and the automaton is about 200 lines | A published Aho-Corasick module: a third runtime dependency in a tool that handles personal data |
| D-14 | When a config rule takes the country of a built-in address out of `keep`, the address is dropped, its city and postcode fields take `empty`, and each changed built-in rule is listed as an override (F-50) | AC-04 and D-02: a config rule replaces the built-in rule and the load does not fail; a city or postcode rule cannot work outside an address, and `empty` leaves nothing of them | The load fails, as it did: D-02's rejected alternative. The city and postcode keep their rules: a load error, as a city rule needs its address |
| D-15 | The always list reads string values only: hex and bit literals keep their bytes (F-51) | D-07 says "every string value", and the project calls hex and bit literals other values (README, report lines); rewriting a blob can change binary data | Rewrite hex too: binary bytes change, and the report's "kept as they are" line is false |
| D-16 | The always and never lists follow the statement's charset (UTF-8, or cp1252 for latin1), and the always filler keeps the entry's shape: an ASCII letter for an ASCII letter, a non-ASCII letter of the same UTF-8 byte length (in cp1252 when the entry's letter is) for a non-ASCII letter, every other character kept (F-01, F-17, F-18, F-19) | One filler text per entry in the run that has the entry's length in bytes in every charset and its length in characters, so AC-05 and D-06's column fit both hold | An ASCII letter per UTF-8 byte: a longer value in characters, and no match in latin1 |
| D-17 | The config's key rules are a tier checked before the built-in key rules: a key that a config rule (exact or pattern) names takes it, and each built-in rule it takes the place of is listed (`key <built-in> for <config>`); a same-length pattern clash is checked only within a tier (F-04) | AC-04: the config rule applies in place of the built-in rule, and the report names it, for exact keys and patterns alike | Exact over pattern as before: a config pattern never applies over a built-in exact key, and a config exact key under a built-in pattern is unlisted |
| D-18 | A column that a config `when` block rules reports the weakest class of its rules (kept, then emptied, then replaced); built-in blocks keep the strongest (F-03) | The report must not call a value replaced when a config block keeps it; built-in classes stay as the M-005 and M-009 base compares pin them | Weakest for all blocks: changes the report of runs without `--config` (AC-01) |
