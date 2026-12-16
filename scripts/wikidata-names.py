#!/usr/bin/env python3
"""Writes scripts/names/wikidata-<locale>.tsv, the Wikidata spellings
that scripts/gen-names.py restores the accents and marks of the name
lists from (M-010 D-05, report D-14, D-15).

Run it with the venv of scripts/gen-names.py, on the same source folder:

    <venv>/bin/python scripts/wikidata-names.py <folder> [--endpoint URL]

--help prints the usage.

It runs one SPARQL query per locale on ENDPOINT, the QLever mirror of
Wikidata (or URL), over the Wikidata items that are a given name, a
male, female, or unisex given name, or a family name: each item's
labels in the locale's language and in mul (Wikidata's label for all
languages, which many name items hold alone), whether its language of
the name (P407) is the locale's, its native labels (P1705) in the
locale's language, and the people with that item as given name (P735)
or family name (P734) and a citizenship (P27) of the locale's country.
QLever gives each client 600 s of query time per hour and answers 429
with a Retry-After past it: the queries are PAUSE seconds apart, and a
429 is retried up to RETRIES times, after its Retry-After or, without
one, BACKOFF seconds. A whole run can take an hour. Wikidata is CC0
1.0. It is a read of a public service at dev
time: the tool itself stays offline, and gen-names.py reads only the
committed tables.

An item gives as spellings its labels in the locale's language (else
its mul labels) and its native labels in the locale's language. Each
table holds one row per key and spelling, tab-separated: the key
(gen-names.py's key(): the form that the locale's files write), the
spelling, and for the given-name items and then the family-name items
with that spelling: the items; those whose language of the name (P407)
is the locale's; those with the spelling as a native label (P1705) in
the locale's language; and their people, summed over the items. A
spelling is kept in NFC, with ' for a typographic apostrophe and its
first letter in upper case (de la Cruz reads De la Cruz), when it is a
name of a list (gen-names.py's valid()) with a lower-case letter, and
when its key is one of the first GIVEN_TABLE_LIMIT keys of a given-name
list per sex or the first SURNAME_TABLE_LIMIT keys of a surname list,
twice the cuts of gen-names.py (GIVEN_PER_SEX, SURNAMES), so that the
table stays small and a change of a cut stays inside it. Rows are sorted by key and spelling in code-point
order. The lines that start with # hold the endpoint, the date, and the
query.
"""

import datetime
import importlib.util
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ENDPOINT = "https://qlever.dev/api/wikidata"
USER_AGENT = "name-list-script/1.0 (dev-time read of name labels)"

# PAUSE: the seconds between two queries; RETRIES: the retries of a
# query answered with 429; BACKOFF: the wait before a retry when the
# 429 has no Retry-After.
PAUSE = 60
RETRIES = 30
BACKOFF = 300

# gen-names.py is loaded by path, and leaves no __pycache__ in scripts/.
sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("gen_names", os.path.join(ROOT, "scripts", "gen-names.py"))
gen = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gen)

GIVEN_TABLE_LIMIT = 2 * gen.GIVEN_PER_SEX
SURNAME_TABLE_LIMIT = 2 * gen.SURNAMES

# LANGUAGES: the label language, the Wikidata item of the language, and
# the item of the locale's country (citizenship, P27).
LANGUAGES = {
    "en": ("en", "Q1860", "Q30"),
    "fr": ("fr", "Q150", "Q142"),
    "es": ("es", "Q1321", "Q29"),
}

GIVEN_CLASSES = ("Q202444", "Q12308941", "Q11879590", "Q3409032")
FAMILY_CLASS = "Q101352"

HEADER = ["?item", "?class", "?label", "?local", "?native", "?people"]

QUERY = """PREFIX wd: <http://www.wikidata.org/entity/>
PREFIX wdt: <http://www.wikidata.org/prop/direct/>
PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
SELECT DISTINCT ?item ?class ?label ?local ?native ?people WHERE {
  VALUES ?class { %(classes)s }
  ?item wdt:P31 ?class ;
        rdfs:label ?label .
  FILTER(LANG(?label) = "%(lang)s" || LANG(?label) = "mul")
  OPTIONAL { ?item wdt:P407 ?local . FILTER(?local = wd:%(qid)s) }
  OPTIONAL { ?item wdt:P1705 ?native . FILTER(LANG(?native) = "%(lang)s") }
  OPTIONAL {
    SELECT ?item (COUNT(DISTINCT ?person) AS ?people) WHERE {
      { ?person wdt:P735 ?item } UNION { ?person wdt:P734 ?item }
      ?person wdt:P27 wd:%(country)s .
    } GROUP BY ?item
  }
}"""


def query(locale):
    lang, qid, country = LANGUAGES[locale]
    classes = " ".join("wd:" + c for c in GIVEN_CLASSES + (FAMILY_CLASS,))
    return QUERY % {"classes": classes, "lang": lang, "qid": qid, "country": country}


def fetch(endpoint, q):
    """Returns the rows of the TSV result of q, without its header; a
    429 is retried (see RETRIES)."""
    req = urllib.request.Request(
        endpoint,
        data=urllib.parse.urlencode({"query": q}).encode(),
        headers={"Accept": "text/tab-separated-values", "User-Agent": USER_AGENT},
    )
    for retry in range(RETRIES + 1):
        try:
            with urllib.request.urlopen(req, timeout=900) as r:
                lines = r.read().decode("utf-8").split("\n")
            break
        except urllib.error.HTTPError as e:
            if e.code != 429 or retry == RETRIES:
                gen.die(f"{endpoint}: HTTP {e.code}")
            after = e.headers.get("Retry-After", "")
            wait = int(after) + 5 if after.isdigit() else BACKOFF
            sys.stderr.write(f"{endpoint}: 429, retry in {wait} s\n")
            time.sleep(wait)
    head = [h.strip() for h in lines[0].split("\t")]
    if head != HEADER:
        gen.die(f"{endpoint}: unexpected result header {lines[0][:80]!r}")
    rows = [line.rstrip("\r").split("\t") for line in lines[1:] if line]
    for row in rows:
        if len(row) != len(HEADER):
            gen.die(f"{endpoint}: unexpected row {row!r:.80}")
    return rows


def literal(field):
    """Returns the text and the language of a TSV literal "text"@lang."""
    text, _, lang = field.rpartition("@")
    if not (text.startswith('"') and text.endswith('"')):
        gen.die(f"unexpected literal {field[:80]!r}")
    return text[1:-1].replace('\\"', '"').replace("\\\\", "\\"), lang


def number(field):
    """Returns the integer of a TSV number field, 0 when it is empty."""
    m = re.fullmatch(r'"?(\d+)"?(\^\^<[^>]*>)?', field.strip())
    if not field.strip():
        return 0
    if not m:
        gen.die(f"unexpected number {field[:80]!r}")
    return int(m.group(1))


def spelling(text):
    """Returns the spelling of a label, or "" when it is none."""
    s = gen.normalize(text)
    if not s:
        return ""
    s = s[0].upper() + s[1:]
    if not gen.valid(s, False) or s.upper() == s:
        return ""
    return s


def table(locale, rows, keys):
    """Returns {(key, spelling): [given items, P407, P1705, people,
    family items, P407, P1705, people]}."""
    lang = LANGUAGES[locale][0]
    items = {}
    for item, cls, label, local, native, people in rows:
        if not item.startswith("<http://www.wikidata.org/entity/Q"):
            continue
        it = items.setdefault(item, {"kinds": set(), "labels": {}, "local": False, "natives": set(), "people": 0})
        it["kinds"].add("family" if cls.endswith("/" + FAMILY_CLASS + ">") else "given")
        text, tag = literal(label)
        it["labels"].setdefault(tag, set()).add(text)
        it["local"] |= bool(local.strip())
        if native.strip():
            it["natives"].add(literal(native)[0])
        it["people"] = max(it["people"], number(people))
    out = {}
    for it in items.values():
        labels = it["labels"].get(lang) or it["labels"].get("mul", set())
        natives = {spelling(n) for n in it["natives"]} - {""}
        for s in ({spelling(t) for t in labels} - {""}) | natives:
            k = gen.key(locale, s)
            if k not in keys:
                continue
            row = out.setdefault((k, s), [0] * 8)
            for kind in it["kinds"]:
                i = 0 if kind == "given" else 4
                row[i] += 1
                row[i + 1] += it["local"]
                row[i + 2] += s in natives
                row[i + 3] += it["people"]
    return out


def write(locale, endpoint, q, rows):
    lang = LANGUAGES[locale][0]
    path = os.path.join(gen.TABLES, f"wikidata-{locale}.tsv")
    w = [
        f"# Wikidata (CC0 1.0) labels in {lang} or mul of given-name and family-name\n",
        "# items, for scripts/gen-names.py; written by scripts/wikidata-names.py.\n",
        f"# endpoint: {endpoint}\n",
        f"# date: {datetime.datetime.now(datetime.UTC).date().isoformat()}\n",
        "# columns: key, spelling; given-name items: all, P407 " + lang + ", P1705 in " + lang + ",\n",
        "#   people; family-name items: all, P407 " + lang + ", P1705 in " + lang + ", people\n",
        "# query:\n",
    ]
    w += ["#   " + line + "\n" for line in q.split("\n")]
    for (k, s), n in sorted(rows.items()):
        w.append("\t".join([k, s, *map(str, n)]) + "\n")
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write("".join(w))
    sys.stderr.write(f"{path}: {len(rows)} rows\n")


USAGE = "usage: wikidata-names.py <source folder> [--endpoint URL]"


def main():
    args = sys.argv[1:]
    if args in (["--help"], ["-h"]):
        print(USAGE)
        return
    endpoint = ENDPOINT
    if len(args) == 3 and args[1] == "--endpoint":
        endpoint = args[2]
    elif len(args) != 1:
        gen.die(USAGE)
    if args[0].startswith("-"):
        gen.die(USAGE)
    lists = gen.read_sources(args[0])
    os.makedirs(gen.TABLES, exist_ok=True)
    for i, locale in enumerate(gen.LOCALES):
        if i:
            time.sleep(PAUSE)
        keys = set(gen.ranked_keys(locale, "given", lists[(locale, "given")], GIVEN_TABLE_LIMIT))
        keys |= set(gen.ranked_keys(locale, "family", lists[(locale, "family")], SURNAME_TABLE_LIMIT))
        q = query(locale)
        write(locale, endpoint, q, table(locale, fetch(endpoint, q), keys))


if __name__ == "__main__":
    main()
