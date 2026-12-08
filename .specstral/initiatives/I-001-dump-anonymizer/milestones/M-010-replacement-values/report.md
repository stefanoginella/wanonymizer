---
id: M-010
---

## Checklist

- [ ] T-01: name list scripts, Wikidata tables, pinned sources, generated `names_en.go`, `names_fr.go`, `names_es.go`, `THIRD_PARTY_NOTICES` credits; the script run byte for byte (AC-04)
- [ ] T-02: the generator by locale, `uint32` indexes, two surnames for `es`, ASCII login forms, cuts in characters; `--locale` with its usage error and text (AC-01, AC-02)
- [ ] T-03: the connection charset exposed in `internal/dump`; names written in UTF-8, cp1252, or ASCII by charset (AC-03)
- [ ] T-04: IPv4 replacements from `240.0.0.0/4`; the documentation-range and `198.18.0.0/15` draws of the UNIQUE path gone; the sweep keeps `240.0.0.0/4` (AC-05)
- [ ] T-05: README, `architecture.md`, and `testing.md` for `--locale`, the accent rule, the IPv4 pool, and the name sources (AC-06, AC-07)
- [ ] review
- [ ] verify

## AC tests

- 716df71: go test -short ./... → 7 packages fail to build (cmd/wanonymizer, internal/anonymize, internal/phonenumbers, internal/pseudo, internal/sweep, internal/testutil, scripts/gendump): undefined `pseudo.Locale`, `LocaleEN`, `GivenNames`, `Surnames`, and the 3-argument `pseudo.New`; AC-01 to AC-06 red on the missing locale API; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-010.AC-07-import-check.md`

## Blockers

- Gate 3: Wikidata endpoint for `scripts/wikidata-names.py`: query.wikidata.org times out (60 s) on every bulk shape of the D-05 query. (a) the QLever mirror of Wikidata (qlever.dev, same CC0 data and SPARQL, ~10 s per locale, rate-limited), (b) WDQS with a VALUES block of candidate spellings that the script generates, (c) paged WDQS queries (~70 per locale)
- Gate 3: Restoration evidence: labels alone give junk (`Cathérine`, `Ruíz`, `Lísa`), and the strict P407-only rule loses García, López, Martínez, O'Brien. (a) also accept the native label (P1705) in the locale's language, (b) allow only the marks of the locale's spelling system, (c) both, (d) accept the strict rule's losses
- Gate 3: Departure from D-05 (French given names, "an accented spelling of the file wins"): INSEE's rare misspellings win (CATHÉRINE 5 of 357,360 births). (a) an accented spelling wins only at ≥ 1% of its key's births, (b) D-05 as written

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-11 | The name lists are sorted in Go byte order of their UTF-8 strings | One order that a test and the script compute without a collation table | A French or Spanish collation order: a table to keep in step in Python and Go |
| D-12 | The AC-test commit also holds every test-side change the new behavior needs (the `internal/testutil` placeholders, golden templates, and older tests whose expectation an AC of this spec changes) | The tamper check freezes each file of the AC-test commit, and implementers do not change a test's expectation | Implementers update older tests: a weakened expectation can pass unseen |
| D-13 | The AC-06 report compare masks only the `ip` and `name_hint` counts and compares the rest of both reports byte for byte; the plan's "report bytes compared whole" yields to it | In the phone-dense base, one IP-hinted value drew itself from the 768 old addresses and was not counted, so every `240.0.0.0/4` run counts one more: a difference of the IPv4 replacements that AC-06 sets apart | Whole report bytes: no `240.0.0.0/4` run can pass. Re-record the base: forbidden (M-009 D-04) |
