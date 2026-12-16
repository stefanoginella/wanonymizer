---
id: R-006
title: name source files
date: 2026-12-08
---

## Summary

Question: what does a generator script of the M-010 name lists find in the five source files of [R-005](R-005-name-sources.md): URL, format, case, accents, compound names?

Answer, by one researcher agent on 2026-12-08, from the live files downloaded that day: no source gives display-ready names. SSA and Census are ASCII by nature (Census also strips `O'` and spaces: `OBRIEN`, `DELACRUZ`, `MCDONALD`); INSEE given names keep accents but inconsistently (`ELODIE` and `ÉLODIE` are two rows); INSEE surnames have no accents; INE strips every vowel accent (`JOSE`, `GARCIA`) and keeps Ñ and Ç. INE files are legacy binary `.xls`. ssa.gov answers 403 to a script; a Wayback capture works. Confidence high for formats, columns, and case.

## Sources by file

| Source | URL (status 2026-12-08) | Format | Case and marks | Notes |
|---|---|---|---|---|
| SSA given names | `https://www.ssa.gov/oact/babynames/names.zip`: 403 (Akamai) to curl and fetch. Mirror: `https://web.archive.org/web/20261127055533id_/https://www.ssa.gov/oact/babynames/names.zip`: 200, 7,860,026 bytes. data.gov lists only the ssa.gov URL | zip of `yob1880.txt` to `yob2025.txt` and `NationalReadMe.pdf` (data as of 2026-03-01); lines `Olivia,F,13544`, no header, CRLF, ASCII | Title case; every name of 105,966 matches `[A-Za-z]+`: no accent, hyphen, apostrophe, or space | Counts under 5 left out; a name can appear under both sexes |
| Census 2010 surnames | `https://www2.census.gov/topics/genealogy/2010surnames/names.zip`: 200, 12,874,389 bytes, Last-Modified 2016-12-15 | zip of `Names_2010Census.csv` and `.xlsx`; CSV UTF-8, CRLF, header `name,rank,count,prop100k,cum_prop100k,pctwhite,…`, 162,255 lines | ALL UPPER, every name `[A-Z]+`; punctuation stripped: `OBRIEN`, `DELACRUZ`, `DESANTIS`, `MCDONALD`, `MUNOZ`, `NUNEZ` | Skip the last row `ALL OTHER NAMES`; `(S)` in suppressed percent columns; the Top1000 file is not in this zip |
| INSEE given names | `https://www.insee.fr/fr/statistiques/fichier/8894961/prenoms-2024-nat_csv.zip`: 200, 1.77 MB (also `prenoms-2024-liste_csv.zip`, `prenoms-2024.parquet`) | `prenoms-2024-nat.csv`: UTF-8, CRLF, `;`, header `sexe;prenom;periode;valeur`, 711,070 lines; sex 1 male, 2 female; years 1900-2024; counts rounded to 5 | UPPER; accents kept but inconsistent: totals `EMILIE` 193,750 vs `ÉMILIE` 5,530, `ELODIE` 156,845 vs `ÉLODIE` 3,705, `ZOÉ` 67,985 vs `ZOE` 4,805, `JOSÉ` 59,020 vs `JOSE` 195, `HÉLÈNE` 281,815. Of the top 1,000 by total: 131 accented, 43 hyphenated (`JEAN-PIERRE`), none with a space or apostrophe (rarer ones have one: `A'LIA`) | Skip the row `RARES` (and `RARES-IONUT` in the list file); a script merges variants by their accent-free form and picks the spelling |
| INSEE surnames | `https://www.insee.fr/fr/statistiques/fichier/3536630/noms2008nat_txt.zip`: 200, 3.0 MB (also `_dbf.zip`, `noms2008dep_txt.zip`) | `noms2008nat_txt.txt`: ASCII, CRLF, TAB, 218,984 lines; header `NOM` and 11 decade columns `_1891_1900` to `_1991_2000`, no total | UPPER, no accents at all; spaces, hyphens, and apostrophes kept: `LE GALL`, `DE LA CROIX`, `D'ANGELO`, `O'BRIEN`, `MARTIN-BELLET`; variants coexist (`LE GALL`, `LEGALL`) | Skip `AUTRES NOMS`; top by sum: MARTIN 250,013, BERNARD, THOMAS, PETIT, ROBERT |
| INE given names | `https://www.ine.es/daco/daco42/nombyapel/nombres_por_edad_media.xls`: 200, 5.15 MB, Last-Modified 2023-05-16; Padrón at 2022-01-01 | binary `.xls` (BIFF), sheets `Hombres` and `Mujeres`, 7 header lines, columns Orden, Nombre, Frecuencia, Edad Media; about 27,458 male and 28,300 female names | UPPER; vowel accents stripped (`JOSE`, `MARIA`, `JESUS`, `ANGEL`); Ñ and Ç kept (`IÑIGO`, `BEGOÑA`, `LLORENÇ`); compound names are their own rows with a space (`MARIA CARMEN` 636,109, `JOSE ANTONIO`) beside `MARIA` 568,535; in the top 1,000, 324 male and 276 female names hold a space; no hyphens; 8 with an apostrophe or stray punctuation | Go's standard library cannot read `.xls`; the agent read it through LibreOffice |
| INE surnames | `https://www.ine.es/daco/daco42/nombyapel/apellidos_frecuencia.xls`: 200, 14.86 MB, Last-Modified 2026-04-23; Padrón at 2025-01-01 | binary `.xls`, sheets `Apellidos >=100` (27,660 rows) and `Apellidos >=20 y <=99`; columns Orden, Apellido, count as first surname, count as second, both surnames equal, two helper columns | UPPER; vowel accents stripped (`GARCIA`, `ALVAREZ`); Ñ and Ç kept (`MUÑOZ`, `PEÑA`); particles with spaces (`DE LA CRUZ`, `DEL RIO`); top 1,000: 24 with a space, 38 with Ñ or Ç | Ranked by first-surname count (GARCIA 1,446,937 first, 1,468,824 second); the page `nombyapel2.htm` still mentions 2015 data |

## Open

- Whether ssa.gov serves `names.zip` to a script with another User-Agent.
- Whether the Census Top1000 file has its own URL.
- The meaning of INE's helper surname columns, and whether INE has a given-name list newer than 2022-01-01.
