---
id: M-010
---

## Checklist

- [x] T-01: name list scripts, Wikidata tables, pinned sources, generated `names_en.go`, `names_fr.go`, `names_es.go`, `THIRD_PARTY_NOTICES` credits; the script run byte for byte (AC-04) (d136624; `.specstral/.local/tmp/venv-names/bin/python -I scripts/gen-names.py .specstral/.local/tmp/names-src` rerun by the session on d136624: `git diff --exit-code` clean, byte for byte; en 976 given / 1,000 surnames, fr 992 / 1,000, es 999 / 1,000; the AC-04 properties pass in a throwaway check, its Go test compiles after T-02; es holds García, López, Martínez, Núñez; fr Émilie, Élodie, Hélène; none of Cathérine, Ruíz, Óliver, Lísa; Diégo, Angélo, Préscillia, Stève, Stéphen pass D-16's 1% bar from the INSEE file)
- [ ] T-02: the generator by locale, `uint32` indexes, two surnames for `es`, ASCII login forms, cuts in characters; `--locale` with its usage error and text (AC-01, AC-02)
- [ ] T-03: the connection charset exposed in `internal/dump`; names written in UTF-8, cp1252, or ASCII by charset (AC-03)
- [ ] T-04: IPv4 replacements from `240.0.0.0/4`; the documentation-range and `198.18.0.0/15` draws of the UNIQUE path gone; the sweep keeps `240.0.0.0/4` (AC-05)
- [ ] T-05: README, `architecture.md`, and `testing.md` for `--locale`, the accent rule, the IPv4 pool, and the name sources (AC-06, AC-07)
- [ ] review
- [ ] verify

## AC tests

- 716df71: go test -short ./... → 7 packages fail to build (cmd/wanonymizer, internal/anonymize, internal/phonenumbers, internal/pseudo, internal/sweep, internal/testutil, scripts/gendump): undefined `pseudo.Locale`, `LocaleEN`, `GivenNames`, `Surnames`, and the 3-argument `pseudo.New`; AC-01 to AC-06 red on the missing locale API; AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-010.AC-07-import-check.md`

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-11 | The name lists are sorted in Go byte order of their UTF-8 strings | One order that a test and the script compute without a collation table | A French or Spanish collation order: a table to keep in step in Python and Go |
| D-12 | The AC-test commit also holds every test-side change the new behavior needs (the `internal/testutil` placeholders, golden templates, and older tests whose expectation an AC of this spec changes) | The tamper check freezes each file of the AC-test commit, and implementers do not change a test's expectation | Implementers update older tests: a weakened expectation can pass unseen |
| D-13 | The AC-06 report compare masks only the `ip` and `name_hint` counts and compares the rest of both reports byte for byte; the plan's "report bytes compared whole" yields to it | In the phone-dense base, one IP-hinted value drew itself from the 768 old addresses and was not counted, so every `240.0.0.0/4` run counts one more: a difference of the IPv4 replacements that AC-06 sets apart | Whole report bytes: no `240.0.0.0/4` run can pass. Re-record the base: forbidden (M-009 D-04) |
| D-14 | `scripts/wikidata-names.py` queries the QLever mirror of Wikidata (`https://qlever.dev/api/wikidata`), and each table records the endpoint and the query date | The user's choice (2026-12-08): query.wikidata.org times out at 60 s on every bulk shape of the query; QLever has the same CC0 data and SPARQL, about 10 s per locale | Candidate spellings looked up on query.wikidata.org: spellings outside the script's rules are missed. Paged WDQS queries: about 70 per locale at the time limit |
| D-15 | A Wikidata spelling replaces the source's letters only with evidence in the locale: an item whose language of the name (P407) is the locale's or whose native label (P1705) is in the locale's language, and only with the marks of the locale's spelling system (es: one acute vowel per word, ü, ñ; fr: its accent set) | The user's choice (2026-12-08): labels alone give junk (`Cathérine`, `Ruíz`, `Lísa`), and P407 alone loses García, López, O'Brien | P407 only: Spanish surnames without accents. Labels alone: junk spellings |
| D-16 | French given names: an accented spelling of the INSEE file wins its key only when it holds at least 1% of the key's births (replaces M-010.D-05, its "an accented spelling of the file wins") | The user's choice (2026-12-08): INSEE holds rare misspellings (CATHÉRINE 5 of 357,360 births) that would win as written; 1% keeps Émilie, Élodie, Zoé, Hélène, Clément | D-05 as written: Cathérine, Thiérry, Jéssica in the list |
| D-17 | The Wikidata tables take the label in the locale's language, else the item's `mul` label; a `mul` native label is no D-15 evidence | Many surname items (López, Fernández, Gutiérrez) carry only a `mul` label, so the table missed them | Locale-language labels only: López and Fernández without accents |
| D-18 | Among spellings with D-15 evidence, the one with the most people (P734 or P735 with citizenship P27 of the locale's country) wins, and it replaces the source's letters only with at least as many people as they have | Junk items with P407 Spanish still passed D-15 (Ruíz 9 people against Ruiz 593, Óliver 5 against Oliver 28) | D-15 evidence alone: Ruíz, Óliver, Ígor, Gonzáles in the lists |
| D-19 | When no spelling of a key has D-15 evidence among items of its own kind (given or family name), items of the other kind count; en allows no letter outside ASCII (case, apostrophe, hyphen, space only) | García's family-name item has P407 Galician, Portuguese, and Basque, only its given-name item Spanish; the only English evidence for a mark is junk (Adelé, Érica) | Own-kind evidence only: García without its accent. Marks in en: Érica and Lourdès |
