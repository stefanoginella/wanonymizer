---
id: M-004
---

## Checklist

- [ ] T-01: `internal/pseudo` replacement kinds for the sweep: same-shape phone (D-06) and the name-hint kinds
- [ ] T-02: `internal/sweep` email, IP, and token detectors (Betterleaks v1.10.1 generator, patterns, MIT notice) and the name-hint list
- [ ] T-03: phone detector on `nyaruka/phonenumbers/v2` (D-05) with its region list; `make check` with the D-08 deny check
- [ ] T-04: `internal/rewrite` string-leaf walk for serialized and JSON values, with a fuzz target
- [ ] T-05: wire the sweep into `internal/anonymize` (kept rows, unnamed columns, kept values, known users, unreadable values, length cut)
- [ ] T-06: `--strict` (D-02) in the CLI and the engine
- [ ] T-07: `internal/report` swept and strict sections, the `swept` class, the new not-checked lines
- [ ] T-08: golden dumps and templates, plugin canaries, memory tests at 128 MB (D-14), swept-table memory test, throughput (D-13)
- [ ] T-09: README, `architecture.md`, `testing.md`, `glossary.md`
- [ ] review
- [ ] verify

## AC tests

- 54f97f9: go test -short ./... → 28 failing in cmd/wanonymizer (rows without a rule still removed, `-strict` not defined, report class still `not_checked`, `rows_removed_without_rule` > 0); internal/sweep has no non-test files; internal/rewrite: undefined `rewrite.Walk`, `rewrite.WalkJSON`

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | Name hints (D-04) apply only to names that no rule names: unnamed columns, keys without a rule, and fields inside swept values; a value that a rule keeps is swept by the value detectors only | Kept core settings such as `require_name_email`, `admin_email_lifespan`, and `welcome_email` hold no personal data under their hint word, and a hint replacement breaks them (AC-08, M-003 kept values) | Hints on every swept name: WordPress settings break |
| D-16 | The bare word `key` is not a hint; `api_key` and the other key compounds of D-04 are | `meta_key`, `cache_key`, and `option_name` style columns hold names, not secrets | `key` as a hint: every meta and cache key emptied |
