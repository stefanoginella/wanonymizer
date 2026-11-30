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

## AC tests

- f279d97: go test -count=1 ./... → 11 failing in cmd/wanonymizer (core tables have no rules yet, so their rows are removed: templates differ at the first kept key-table row; no ruled_tables, key_tables, or unreadable_values in the report; no D-02, D-03, D-04, D-09 not-checked lines; the first-pass memory test finds no names), and internal/rewrite fails to build (no non-test Go files)

## Blockers

- Gate 3: the user asked to stop before the first implementer (2026-11-30). Start T-01?
- Gate 3: `specstral check` finds no test that names M-003.AC-03: the AC-03 cases are in `cmd/wanonymizer/core_test.go`, but its comment at line 51 names `M-003.AC-01, AC-02, AC-03, …`, and the check reads only full IDs. Add `M-003.AC-03` there in a tag-only AC-test commit (spec amendment, new approval)?

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-14 | New `--report` JSON keys under `"format": 1`: `ruled_tables` (the shape of `users_tables`), `key_tables` (`name`, `rows`, `rows_kept`, `rows_rewritten`, `rows_removed_by_rule`, `rows_removed_without_rule`, `keys_without_rule[{name,rows}]`, `other_keys_without_rule{keys,rows}`), and `unreadable_values[{table,key,values}]` | Set by the AC-test commit; new keys do not raise `format` (`architecture.md`) | One flat `tables` list for every kind: a reader cannot tell key counts from column counts |
| D-15 | A key row counts as rewritten when its key's rule replaces or empties, also when the value is empty or NULL | Counts follow the pack, so a user can audit them against it | Count only changed values: the counts depend on the data |
| D-16 | termmeta and blogmeta are key tables with no core key: their rows count as removed without a rule | The report names each key, as for any key table (constitution: never silent) | A plain table without a rule: its keys are not named |
| D-17 | `image_meta.keywords` is emptied element by element (`a:2:{i:0;s:0:"";i:1;s:0:"";}`); no element is removed | No element added or removed keeps every `r:`/`R:` slot in place (plan, `internal/rewrite`) | An empty array: changes the structure |
| D-18 | The multisite `wp_usermeta` keys of other sites (`wp_2_capabilities`, `wp_2_user_level`) are core keys and kept; the pack needs a pattern such as `{prefix}*capabilities` | WordPress stores them in the network's one usermeta table; AC-01 keeps every core key | `{prefix}capabilities` alone: the site-2 roles are removed and those users lose access |
| D-19 | A double-serialized value with a broken inner length is unreadable only when a rule's path goes through that string; with no rule it passes as a plain string | The rewriter reads a string as serialized only when a path enters it (plan) | Read every inner string: values that happen to look serialized are emptied |
