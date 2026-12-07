---
id: R-005
title: name sources
date: 2026-12-07
---

## Summary

Question: which official or openly licensed sources publish frequency lists of given names and surnames that wanonymizer may ship, as a derived word list in an MIT binary, for a `--locale` flag (I-001 D-18)? About 500 to 1,000 names per list are enough; the names become ASCII.

Answer, by one researcher agent on 2026-12-07 (web, primary pages where they loaded):

- Both lists, licence fit, confidence high: **US** (SSA baby names, CC0 on data.gov; Census 2010 surnames, a US federal work), **FR** (INSEE, Licence Ouverte 2.0, credit "Source : Insee"), **ES** (INE, CC BY 4.0), **IE** (CSO, CC BY 4.0; surnames of babies only).
- Given names only, licence fit: **GB** (ONS England and Wales, OGL v3.0), **AU** (state registries on data.gov.au, CC BY 3.0 AU where shown), **CA** (Quebec only, CC BY 4.0). No official surname list in GB, AU, or CA.
- Licence not confirmed: **BE** (Statbel, both lists, CC BY 4.0 or 2.0), **AT** (given names only), **IT** (ISTAT has an interactive tool and no bulk file; surnames only from cities), **BR** (IBGE, both lists since the 2022 census, licence unknown, one gov.br page shows CC BY-ND 3.0).
- Not usable: **CH** (BFS terms "OPEN-BY-ASK": commercial use needs permission), **DE** (no national source; only city first-name lists under dl-de/by-2-0, no surnames), **NL** (lookup databases, no bulk download or open licence), **IN** (no official source).
- CC BY and Licence Ouverte need a credit line: a `THIRD_PARTY_NOTICES` entry per source.

## Sources by locale

| Locale | Given names | Surnames | Licence | Confidence |
|---|---|---|---|---|
| US | SSA "Baby names from social security card applications", https://www.ssa.gov/oact/babynames/names.zip, 1880-2025, one `yobYYYY.txt` per year, names under 5 a year left out | Census 2010, https://www2.census.gov/topics/genealogy/2010surnames/names.zip (HTTP 200, 12,874,389 bytes, Last-Modified 2016-12-15): 162,253 surnames with 100 or more people; top 1,000: `Names_2010Census_Top1000.xlsx` | SSA: CC0 1.0 per https://catalog.data.gov/dataset/baby-names-from-social-security-card-applications-national-data (modified 2026-05-08); Census: no licence stated, a US federal work | high; ssa.gov answered 403 to the agent's fetch, so its file rests on the data.gov record |
| FR | INSEE "Fichier des prénoms", births 1900-2024, https://www.insee.fr/fr/statistiques/8894961 (2025-07-09), CSV or Parquet zip, about 711,000 rows, counts rounded to 5 | INSEE "Fichier des noms", births 1891-2000, https://www.insee.fr/fr/statistiques/3536630 (2018-05-22), Txt or dBase zip, 218,982 names, under 30 grouped as "AUTRES NOMS" | Licence Ouverte / Open Licence 2.0 (Etalab), the insee.fr default, https://insee.fr/fr/information/2008466 (2026-04-13); credit "Source : Insee" | high |
| ES | INE "Apellidos y nombres más frecuentes", Padrón Continuo at 2025-01-01, https://www.ine.es/daco/daco42/nombyapel/nombyapel2.htm (2026-04-23): a list of given names with 20 or more people (its file URL not found; `nombres_mas_frecuentes.xls` and `nombres_por_fecha.xls` exist) | Same page: `apellidos_frecuencia.xls` (about 14.9 MB), surnames with 20 or more people | CC BY 4.0 per INE's legal notice, https://www.ine.es/dyngs/AYU/index.htm?cid=125; credit "Elaboración propia con datos extraídos del sitio web del INE" | high |
| IE | CSO PxStat VSA50 (boys) and its girls' table, 3 or more, 1964 on, CSV, https://ws.cso.ie/public/api.restful/PxStat.Data.Cube_API.ReadDataset/VSA50/CSV/1.0/en | CSO VSA110, surnames of babies with 10 or more, same URL pattern | CC BY 4.0 per https://data.gov.ie/en_GB/dataset/vsa110-surnames-of-babies-in-ireland-with-10-or-more-occurrences (2026-02-27) | high |
| GB | ONS "Baby names in England and Wales, 1996 to 2025" (2026-07-09), XLSX, https://www.ons.gov.uk/peoplepopulationandcommunity/birthsdeathsandmarriages/livebirths/datasets/babynamesinenglandandwalesfrom1996; NRS Scotland full list since 1974 (licence unverified) | none found | OGL v3.0 (ONS page) | high for ONS |
| AU | State top-100 lists on https://data.gov.au/data/dataset/popular-baby-names (for example NSW 1952-2024, SA 1944-2024) | none found | CC BY 3.0 AU where shown, not checked per page | medium |
| CA | Retraite Québec "Banque de prénoms", 1980-2025, CSV, https://www.donneesquebec.ca/recherche/dataset/banque-de-prenoms-garcons | none found | CC BY 4.0 | medium |
| BE | Statbel first names by municipality, https://statbel.fgov.be/en/open-data/first-names-total-population-municipality | Statbel "Top 10,000 family names", yearly XLSX, https://statbel.fgov.be/en/themes/population/family-names-and-first-names/family-names | Free for commercial use; the licence PDFs say CC BY 4.0 (French) and CC BY 2.0 (Dutch) | low: the pages answered with a CAPTCHA |
| AT | Statistik Austria OGDEXT_VORNAMEN_1, newborns, 2025 edition (2026-07-09), https://www.statistik.at/en/services/tools/data-access/open-data | none found | "Personal and commercial purposes" under its usage terms; licence not read | low |
| IT | ISTAT "Contanomi", newborns since 1999, interactive only, https://www.istat.it/it/dati-analisi-e-prodotti/contenuti-interattivi/contanomi | Only cities (Modena top 50, Matera 2020 CSV, Pisa 2006) | ISTAT: "Creative Commons 4.0", variant unconfirmed; cities unconfirmed | low |
| BR | IBGE "Nomes no Brasil", 2010, API https://servicodados.ibge.gov.br/api/docs/nomes?versao=2 | IBGE 2nd edition (2025-11-04, Census 2022): more than 200,000 surnames, no bulk file found | Unknown; one gov.br page shows CC BY-ND 3.0, a problem for a derived list | low |
| CH | BFS first names, https://opendata.swiss/en/perma/26925049@bundesamt-fur-statistik-bfs | BFS "Nachnamen der ständigen Wohnbevölkerung" (2025-08-28) | "OPEN-BY-ASK": commercial use needs the owner's permission | medium: excluded |
| DE | Only cities (Leipzig, Essen) under "Datenlizenz Deutschland Namensnennung 2.0", each with its own years and layout | none found | dl-de/by-2-0; compatibility with MIT not checked | medium: no national source |
| NL | Meertens Voornamenbank and the CBG Familienamenbank: lookup databases on the BRP register | same | No bulk download, no open licence found | medium: not usable |
| IN | none official; research sets from electoral rolls (arXiv 2209.03089, naampy) and IndicNames-1.5M without frequencies | none official | unknown | low |

## Open

- Statbel's current licence, and its surname file format and count.
- Statistik Austria's licence and name count.
- The file URL of INE's given names with 20 or more people, and the count of INE's lists.
- The NRS Scotland licence.
- The IBGE licence and a bulk-file URL.
- Whether an official Dutch, Indian, or German surname list exists, and the variant of ISTAT's licence.
- Whether the SSA file downloads without the bot block that the agent met.
