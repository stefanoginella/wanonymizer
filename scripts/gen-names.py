#!/usr/bin/env python3
"""Writes internal/pseudo/names_en.go, names_fr.go, and names_es.go,
the name lists of --locale (M-010 D-05 to D-07, D-11), from the
published name files of each locale and the committed Wikidata tables
scripts/names/wikidata-<locale>.tsv.

Run it with Python 3.11 or later, xlrd (scripts/requirements-names.txt,
for INE's binary .xls files), and gofmt on the PATH, on a folder that
holds the six source files of SOURCES under their file names:

    python3 -m venv <venv>
    <venv>/bin/pip install --require-hashes -r scripts/requirements-names.txt
    <venv>/bin/python scripts/gen-names.py <folder>

--require-hashes installs xlrd only with a SHA-256 that
requirements-names.txt pins. --help prints the usage.

Each file is checked against the SHA-256 that SOURCES pins; a file that
differs stops the run. No source file is committed (INE's surname file
alone is 15 MB): fetch each one from its URL, for example
curl -fL -o <folder>/<file> <url>. SSA's file comes from a Wayback
capture: ssa.gov answers 403 to a script (R-006). The script opens no
connection: the accents come from the committed Wikidata tables, which
scripts/wikidata-names.py writes. It is not part of make check: run it
again for newer files, change SOURCES, and commit its output.

Selection (D-06, D-07):

- Given names: each sex's names summed over the births of GIVEN_YEARS
  (SSA, INSEE; INE publishes counts of living people with no birth
  year, so its counts as published), the first GIVEN_PER_SEX of each
  sex, and a name of both sexes once.
- Surnames: the first SURNAMES of each file by count: Census 2010 and
  INE as published (INE by its count as a first surname), INSEE summed
  over the birth decades of FR_SURNAME_COLUMNS.
- A name is letters, with a single hyphen, apostrophe, or space between
  two of them, at least two letters in all, every letter in cp1252
  (MySQL's latin1, D-03); a given name holds no space. Other rows (INSEE's RARES, a stray mark of INE)
  are left out before the ranking.
- The names of a list are grouped by their key, the accent-free form
  that the locale's files write (key()): INSEE's ELODIE and ÉLODIE are
  one given name, their counts summed. Keys rank by count, a tie by the
  key's code points.

Spelling of a key (D-05; M-010 report D-15, D-16):

1. The most common spelling of the file with a mark that the key drops
   (a tie: the lower code points), in title case, when it holds at
   least OWN_SHARE percent of the key's count: Élodie (ÉLODIE 2.3% of
   the key ELODIE), not Cathérine (CATHÉRINE 5 of 357,360). Only
   INSEE's given names have such variants of one key.
2. Else a spelling of the key in the locale's Wikidata table with
   evidence in the locale (report D-15): an item of that kind of name
   (given name or family name) whose language of the name (P407) is
   the locale's, or that has the spelling as a native label (P1705) in
   the locale's language; when no spelling of the key has evidence in
   items of that kind, evidence in items of the other kind (García:
   the family-name item has P407 Galician, Portuguese, and Basque, the
   given-name item Spanish). A given name's spelling holds no space,
   and each mark of a spelling that the key drops is one of the
   locale's spelling system (MARKS; es: at most one acute vowel per
   word). Of these: the most people (the people of the locale's
   country with an item of that kind and spelling as their name); then
   the most evidence (the P407 items and the P1705 items, summed); then
   one without a mark that the key drops (the file's own letters); then
   the most items; then the lower code points. It wins when it has at
   least the people of the file's own spelling (rule 3): Spain's
   Wikidata people named Ruiz (593) keep Ruiz over Ruíz (9), and
   Oliver (28) over Óliver (5), although each has an item with P407
   Spanish.
3. Else the file's most common spelling in title case: Jean-Pierre,
   Le Gall.

MARKS, the letters with a mark that a Wikidata spelling may restore:

- es: an acute vowel (á é í ó ú), at most one per word, and ü (ñ and ç
  are in INE's files and in the key).
- fr: the French accent set à â æ ç é è ê ë î ï ô œ ù û ü ÿ.
- en: none: an English spelling restores only the case of a letter, an
  apostrophe, a hyphen, and a space (O'Brien, McDonald). SSA and the
  Census write every name without marks, and the English evidence for
  a mark in the table (of 2026-12-08) is junk: Adelé, Alfréd, Érica,
  Lourdès, each one item with P407 English.

Each list is sorted in Go byte order of its UTF-8 strings (report D-11).
"""

import csv
import hashlib
import io
import os
import re
import subprocess
import sys
import unicodedata
import zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TABLES = os.path.join(ROOT, "scripts", "names")
OUT_DIR = os.path.join(ROOT, "internal", "pseudo")

# SOURCES: the file name in the source folder, its URL, and its SHA-256
# as fetched on 2026-12-08.
SOURCES = {
    "ssa": (
        "ssa-names.zip",
        "https://web.archive.org/web/20261127055533id_/"
        "https://www.ssa.gov/oact/babynames/names.zip",
        "cd78e975ed7bb358e018dd62fbe14ced89295e9581c49172ca4eedcb011b3724",
    ),
    "census": (
        "census-2010-names.zip",
        "https://www2.census.gov/topics/genealogy/2010surnames/names.zip",
        "117c41cb4668727b7627b2845b6df3f83eb2a22a1813f42c0ff4bdcab86de135",
    ),
    "insee-given": (
        "prenoms-2024-nat_csv.zip",
        "https://www.insee.fr/fr/statistiques/fichier/8894961/"
        "prenoms-2024-nat_csv.zip",
        "5a61af8b7a1cbc38147c44765543f825f3fbfedec861d485d3c4d9dfa56a3ea4",
    ),
    "insee-surnames": (
        "noms2008nat_txt.zip",
        "https://www.insee.fr/fr/statistiques/fichier/3536630/"
        "noms2008nat_txt.zip",
        "c8693ff69bed32621250f1fc06e71b686e72bba1dbd771055e431d305527cfba",
    ),
    "ine-given": (
        "nombres_por_edad_media.xls",
        "https://www.ine.es/daco/daco42/nombyapel/nombres_por_edad_media.xls",
        "72b7f8d2e77a4681188c9495562c291e4d4db22dc9fe709d65eb3ab3d167a1e8",
    ),
    "ine-surnames": (
        "apellidos_frecuencia.xls",
        "https://www.ine.es/daco/daco42/nombyapel/apellidos_frecuencia.xls",
        "93e894da8e33332a11725bf07295db5607d64e2d40d3a8d3607fcd42f8f2cf28",
    ),
}

GIVEN_YEARS = range(1940, 2006)
FR_SURNAME_COLUMNS = [
    "_1941_1950",
    "_1951_1960",
    "_1961_1970",
    "_1971_1980",
    "_1981_1990",
    "_1991_2000",
]
GIVEN_PER_SEX = 500
SURNAMES = 1000

# OWN_SHARE: the share of a key's count, in percent, that a marked
# spelling of the file needs to win the key (report D-16).
OWN_SHARE = 1

# MARKS: see Spelling of a key. ES_ACUTE: the acute vowels of es.
MARKS = {"en": "", "fr": "àâæçéèêëîïôœùûüÿ", "es": "áéíóúü"}
ES_ACUTE = "áéíóú"

LOCALES = ("en", "fr", "es")

# NAME: letters, with a single hyphen, apostrophe, or space between two.
NAME = re.compile(r"[^\W\d_]+(?:[ '-][^\W\d_]+)*")

# FOLD: the letters outside ASCII that NFD does not split into a base
# letter and a mark, as the files write them.
FOLD = {"Œ": "OE", "Æ": "AE", "Ø": "O", "ß": "SS", "Ð": "D", "Þ": "TH"}


def die(msg):
    """Stops the run with msg, named after the script that runs."""
    sys.stderr.write(os.path.basename(sys.argv[0]) + ": " + msg + "\n")
    sys.exit(1)


def normalize(name):
    """Returns name in NFC, with a typographic apostrophe as '."""
    return unicodedata.normalize("NFC", name.strip()).replace("’", "'")


def valid(name, given):
    """Reports whether name is a name of a list (see Selection)."""
    if not NAME.fullmatch(name) or given and " " in name:
        return False
    try:
        name.encode("cp1252")
    except UnicodeEncodeError:
        return False
    return sum(c.isalpha() for c in name) >= 2


def fold_letter(c):
    """Returns the upper-case ASCII letters of c without its marks."""
    c = c.upper()
    if c in FOLD:
        return FOLD[c]
    return "".join(d for d in unicodedata.normalize("NFD", c) if not unicodedata.combining(d))


def key(locale, name):
    """Returns the key of name: the form that the locale's files write.

    en: the upper-case ASCII letters alone (SSA and Census drop marks,
    apostrophes, hyphens, and spaces: OBRIEN, DELACRUZ). fr: upper case
    without marks, separators kept (INSEE: LE GALL, D'ANGELO). es: upper
    case without the vowels' marks, Ñ and Ç and separators kept (INE:
    MUÑOZ, DE LA CRUZ).
    """
    out = []
    for c in name:
        if locale == "es" and c.upper() in "ÑÇ":
            out.append(c.upper())
        elif c.isalpha():
            out.append(fold_letter(c))
        elif locale != "en":
            out.append(c)
    return "".join(out)


def title(name):
    """Returns name in title case per word part: JEAN-PIERRE, D'ANGELO."""
    return name.title()


def check(folder):
    """Returns the path of each source, after its SHA-256 check."""
    paths = {}
    for src, (file, url, sha) in SOURCES.items():
        path = os.path.join(folder, file)
        try:
            with open(path, "rb") as f:
                got = hashlib.file_digest(f, "sha256").hexdigest()
        except OSError as e:
            die(f"{path}: {e.strerror} (fetch it from {url})")
        if got != sha:
            die(f"{path}: SHA-256 {got}, want {sha} ({url})")
        paths[src] = path
    return paths


def add(counts, name, n):
    counts[name] = counts.get(name, 0) + n


def read_ssa(path):
    """Returns {sex: {name: births}} of SSA's yobYYYY.txt over GIVEN_YEARS."""
    out = {"F": {}, "M": {}}
    with zipfile.ZipFile(path) as z:
        for year in GIVEN_YEARS:
            text = z.read(f"yob{year}.txt").decode("ascii")
            for row in csv.reader(io.StringIO(text)):
                name, sex, n = row
                add(out[sex], name, int(n))
    return out


def read_census(path):
    """Returns {name: count} of Census 2010's surnames."""
    out = {}
    with zipfile.ZipFile(path) as z:
        text = z.read("Names_2010Census.csv").decode("utf-8")
    for row in csv.DictReader(io.StringIO(text)):
        if row["name"] != "ALL OTHER NAMES":
            add(out, row["name"], int(row["count"]))
    return out


def read_insee_given(path):
    """Returns {sex: {name: births}} of INSEE's given names over GIVEN_YEARS."""
    out = {"M": {}, "F": {}}
    sexes = {"1": "M", "2": "F"}
    with zipfile.ZipFile(path) as z:
        text = z.read("prenoms-2024-nat.csv").decode("utf-8")
    for row in csv.DictReader(io.StringIO(text), delimiter=";"):
        period = row["periode"]
        if not period.isdigit() or int(period) not in GIVEN_YEARS:
            continue
        add(out[sexes[row["sexe"]]], row["prenom"], int(row["valeur"]))
    return out


def read_insee_surnames(path):
    """Returns {name: births} of INSEE's surnames over FR_SURNAME_COLUMNS."""
    out = {}
    with zipfile.ZipFile(path) as z:
        text = z.read("noms2008nat_txt.txt").decode("ascii")
    for row in csv.DictReader(io.StringIO(text), delimiter="\t"):
        if row["NOM"] != "AUTRES NOMS":
            add(out, row["NOM"], sum(int(row[c]) for c in FR_SURNAME_COLUMNS))
    return out


def xls_rows(path, sheet):
    """Yields the rows of an INE sheet after its header row Orden."""
    import xlrd  # scripts/requirements-names.txt

    rows = xlrd.open_workbook(path).sheet_by_name(sheet).get_rows()
    for row in rows:
        if row[0].value == "Orden":
            break
    for row in rows:
        yield [c.value for c in row]


def read_ine_given(path):
    """Returns {sex: {name: people}} of INE's given names, as published."""
    out = {"M": {}, "F": {}}
    for sex, sheet in (("M", "Hombres"), ("F", "Mujeres")):
        for row in xls_rows(path, sheet):
            add(out[sex], row[1], int(row[2]))
    return out


def read_ine_surnames(path):
    """Returns {name: people} of INE's surnames by their first-surname count."""
    out = {}
    for row in xls_rows(path, "Apellidos >=100"):
        add(out, row[1], int(row[2]))
    return out


def read_sources(folder):
    """Returns the counts of each list: {(locale, kind): [{name: count}, ...]},
    one dict per sex for the given names and one for the surnames."""
    p = check(folder)
    ssa, insee, ine = read_ssa(p["ssa"]), read_insee_given(p["insee-given"]), read_ine_given(p["ine-given"])
    return {
        ("en", "given"): [ssa["F"], ssa["M"]],
        ("en", "family"): [read_census(p["census"])],
        ("fr", "given"): [insee["F"], insee["M"]],
        ("fr", "family"): [read_insee_surnames(p["insee-surnames"])],
        ("es", "given"): [ine["F"], ine["M"]],
        ("es", "family"): [read_ine_surnames(p["ine-surnames"])],
    }


def group(locale, kind, counts):
    """Returns the keys of counts, by count, each with its total and the
    count of each spelling of the file: [(key, total, {name: count})]."""
    keys = {}
    for name, n in counts.items():
        name = normalize(name)
        if not valid(name, kind == "given"):
            continue
        entry = keys.setdefault(key(locale, name), [0, {}])
        entry[0] += n
        add(entry[1], name, n)
    return sorted(((k, t, names) for k, (t, names) in keys.items()), key=lambda r: (-r[1], r[0]))


def cut(kind):
    return GIVEN_PER_SEX if kind == "given" else SURNAMES


def ranked_keys(locale, kind, lists, limit):
    """Returns the first limit keys of each list of a locale and kind, in
    rank order, a key of two lists once; scripts/wikidata-names.py keeps
    the table rows of these keys."""
    out = []
    for counts in lists:
        for k, _, _ in group(locale, kind, counts)[:limit]:
            if k not in out:
                out.append(k)
    return out


def read_table(locale):
    """Returns {key: [(spelling, (given items, P407, P1705, people),
    (family items, P407, P1705, people))]} of the committed Wikidata
    table of a locale (see scripts/wikidata-names.py)."""
    path = os.path.join(TABLES, f"wikidata-{locale}.tsv")
    out = {}
    with open(path, encoding="utf-8", newline="\n") as f:
        for line in f:
            line = line.rstrip("\n")
            if not line or line.startswith("#"):
                continue
            k, spelling, *n = line.split("\t")
            if len(n) != 8:
                die(f"{path}: unexpected row {line[:80]!r}")
            n = list(map(int, n))
            out.setdefault(k, []).append((spelling, tuple(n[:4]), tuple(n[4:])))
    return out


def marked(locale, name):
    """Reports whether name holds a letter outside ASCII that the key of
    the locale writes in ASCII: É and Œ in fr, á in es (not ñ or ç), any
    letter outside ASCII in en."""
    return any(c.isalpha() and not c.isascii() and key(locale, c).isascii() for c in name)


def restorable(locale, name):
    """Reports whether each mark of name that the key of the locale drops
    is one of MARKS, with at most one acute vowel per word in es."""
    for word in re.split(r"[ '-]", name):
        acute = 0
        for c in word:
            if not marked(locale, c):
                continue
            if c.lower() not in MARKS[locale]:
                return False
            acute += c.lower() in ES_ACUTE
        if locale == "es" and acute > 1:
            return False
    return True


def spelling(locale, kind, k, names, table):
    """Returns the spelling of key k (see Spelling of a key)."""
    own = [(n, s) for s, n in names.items() if marked(locale, s)]
    if own:
        n, s = min(own, key=lambda r: (-r[0], r[1]))
        if 100 * n >= OWN_SHARE * sum(names.values()):
            return title(s)
    given = kind == "given"
    file = title(min(names.items(), key=lambda r: (-r[1], r[0]))[0])
    rows = table.get(k, [])
    people = {s: (g if given else f)[3] for s, g, f in rows}

    def candidates(cols):
        out = []
        for s, g, f in rows:
            items, local, native, _ = cols(g, f)
            if local + native and valid(s, given) and restorable(locale, s):
                out.append((-people[s], -(local + native), marked(locale, s), -items, s))
        return out

    found = candidates(lambda g, f: g if given else f)
    best = min(found or candidates(lambda g, f: f if given else g), default=None)
    if best and people[best[4]] >= people.get(file, 0):
        return best[4]
    return file


def build(locale, kind, lists, table):
    """Returns the sorted list of a locale and kind: the spelling of each
    key in the cut of a list, from the counts of the key's spellings in
    every list of the kind (a given name of both sexes once)."""
    keys, names = set(), {}
    for counts in lists:
        grouped = group(locale, kind, counts)
        keys |= {k for k, _, _ in grouped[: cut(kind)]}
        for k, _, spellings in grouped:
            for s, n in spellings.items():
                add(names.setdefault(k, {}), s, n)
    out = {spelling(locale, kind, k, names[k], table) for k in keys}
    return sorted(out, key=lambda s: s.encode("utf-8"))


def go_strings(names):
    """Returns the Go lines of names, several per line up to 72 columns."""
    lines, line = [], "\t"
    for n in names:
        item = '"' + n + '",'
        if line != "\t" and len(line) + 1 + len(item) > 72:
            lines.append(line)
            line = "\t"
        line += ("" if line == "\t" else " ") + item
    lines.append(line)
    return "\n".join(lines) + "\n"


CREDITS = {
    "en": [
        "Given names: the U.S. Social Security Administration's \"Baby names",
        "from social security card applications - national data\", births of",
        "1940 to 2005 (CC0 1.0). Surnames: the U.S. Census Bureau's",
        "\"Frequently Occurring Surnames from the 2010 Census\" (a work of",
        "the U.S. government).",
    ],
    "fr": [
        "Source : Insee. Given names: \"Fichier des prénoms\" (updated",
        "2025-07-09), births of 1940 to 2005. Surnames: \"Fichier des noms\"",
        "(updated 2018-05-22), births of 1941 to 2000. Licence Ouverte /",
        "Open Licence 2.0.",
    ],
    "es": [
        "Elaboración propia con datos extraídos del sitio web del INE:",
        "\"Apellidos y nombres más frecuentes\", given names of the Padrón",
        "Continuo at 2022-01-01 and surnames of the Padrón Continuo at",
        "2025-01-01 (CC BY 4.0).",
    ],
}


def write(locale, given, surnames):
    up = locale.upper()
    w = ["// Code generated by scripts/gen-names.py; DO NOT EDIT.\n\n"]
    for line in CREDITS[locale]:
        w.append("// " + line + "\n")
    w.append(
        "// Accents and marks restored from the labels and native labels of\n"
        f"// Wikidata items (CC0 1.0): scripts/names/wikidata-{locale}.tsv.\n"
        "// See THIRD_PARTY_NOTICES.\n\n"
        "package pseudo\n\n"
        f"// givenNames{up}: {len(given)} given names, sorted in byte order.\n"
        f"var givenNames{up} = [...]string{{\n"
    )
    w.append(go_strings(given))
    w.append("}\n\n")
    w.append(f"// surnames{up}: {len(surnames)} surnames, sorted in byte order.\n")
    w.append(f"var surnames{up} = [...]string{{\n")
    w.append(go_strings(surnames))
    w.append("}\n")
    path = os.path.join(OUT_DIR, f"names_{locale}.go")
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write("".join(w))
    subprocess.run(["gofmt", "-w", path], check=True)
    sys.stderr.write(f"{path}: {len(given)} given names, {len(surnames)} surnames\n")


USAGE = "usage: gen-names.py <source folder>"


def main():
    args = sys.argv[1:]
    if args in (["--help"], ["-h"]):
        print(USAGE)
        return
    if len(args) != 1 or args[0].startswith("-"):
        die(USAGE)
    lists = read_sources(args[0])
    for locale in LOCALES:
        table = read_table(locale)
        given = build(locale, "given", lists[(locale, "given")], table)
        surnames = build(locale, "family", lists[(locale, "family")], table)
        write(locale, given, surnames)


if __name__ == "__main__":
    main()
