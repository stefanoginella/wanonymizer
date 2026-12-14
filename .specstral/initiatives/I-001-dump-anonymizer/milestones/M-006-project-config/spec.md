---
id: M-006
title: project config
type: feature
rigor: strict
uat: no
status: building
spec_hash: 0cc37868284d0b3b3c82f47786db84d05ac69481365959f3a0664942de386351
ac_test_commits:
  - 7945060eccf6006bd8b9f3bbe6ccedab755207bf 136676b3dc2c
  - ce86d27c49e2fe64950760dc7142e484c8811bdb 0cc37868284d
---

## Goal

A WordPress developer, agency, or support team whose site runs custom plugins and tables covers them with a few lines of project config, without waiting for a new release of the tool. The config comes in two files (I-001 D-03): a committed one with rules for custom tables, columns, and keys in the pack format, plus a whole-table choice to keep, sweep, or empty; and a local one, never committed, with the always-anonymize and never-anonymize word lists, which can hold personal data. The same format lets anyone write a pack, so the docs explain both.

## Scope

- `anonymize --config FILE`: reads the committed config file, and the local file beside it (D-05).
- The committed file: tables, columns, keys, and serialized and JSON fields in the pack format (`format: 1`), merged with the built-in packs; a config rule replaces a built-in rule (D-02); a whole-table choice `keep`, `sweep`, or `empty` (D-01); a file that names no table is valid.
- Table matching: the longest suffix that fits a dump table wins, for built-in and config tables alike (D-03, roadmap B-020).
- The local file: the always-anonymize list (D-06, D-07) and the never-anonymize list (D-08).
- The report: the config files read, the tables with a whole-table choice, the built-in rules the config replaced, and counts of always and never hits; never a word of the lists.
- Load errors of either file stop the run before any output, with the file and the line, and with no word of the local file.
- `docs/packs.md`: the pack format and the two config files, with examples and the `.gitignore` advice (D-04, D-09); a short README section and the `--help` text point to it.

## Out of scope

- Packs loaded from a URL or a registry (I-001 scope).
- A run-time check that the local file is ignored by git (D-09).
- A kind per always entry, regular expressions in the lists, and a never entry that also stops a rule (D-06, D-08).
- Several committed config files, `extends`, and environment variables inside a config.
- `--strict` emptying the unnamed fields of a ruled serialized or JSON value (roadmap B-024).
- Replacing the site domain as a feature: `wp search-replace` stays the advice; an always entry changes a domain only by its own words (D-07).

## Acceptance criteria

- AC-01: The config's column, key, and serialized and JSON field rules replace the canary values of a custom plugin table and of a plugin column and a plugin key added to core tables, and the report (text and JSON) names the config file and each such table as ruled, when `anonymize --config FILE` runs on a fixture dump as a FILE and on stdin; a run without `--config` gives the same output as before M-006, also with a `wanonymizer.yaml` in the working directory.
- AC-02: A dump table takes the rules of the longest pack or config suffix that its name ends in, when several fit: `wp_acme_postmeta` with the meta columns gets the config table `acme_postmeta`, and `wp_postmeta` keeps the core rules, in the same run.
- AC-03: A config table with `empty` keeps its CREATE TABLE and has no rows, with and without `--strict`; one with `sweep` keeps its rows, swept, also under `--strict`; one with `keep` comes out byte for byte, an email in it included, with and without `--strict`; and the report names each with its choice, when the config sets them.
- AC-04: A config rule for a column, key, or field that a built-in pack rules otherwise (for example `keep` on a core column, `remove` on a kept core key) applies in place of the built-in rule, and the report names each replaced built-in rule by table suffix and column, key, or field, when the config holds it.
- AC-05: Each whole-word or whole-phrase occurrence of an always entry, in any ASCII case, becomes the same filler text of the entry's length in bytes throughout the run (in plain values, inside serialized values with correct `s:` lengths, inside JSON values, in a `keep` table, and in `siteurl`), an occurrence inside a longer word stays, two runs give different filler, and the report counts the replacements, when the local file lists the entry.
- AC-06: An email, phone number, IP address, known user's value, or hinted value equal to a never entry, in any ASCII case, stays where the sweep would replace it, while a rule still replaces the same value in a ruled column, and the report counts the kept values, when the local file lists the entry.
- AC-07: No entry of the local file appears on stderr, in the JSON report, or in an error message; a config file or local file that fails to load (unreadable YAML, unknown key, unknown rule, wrong `format`, an entry in both lists, a missing `--config` file) stops the run with exit 1, `wanonymizer: <file>:<line>: <reason>` (or `wanonymizer: <file>: <reason>` without a line), and no output written, when the run gets such a file.
- AC-08: `docs/packs.md` documents every key of the pack format and of both config files, gives the `.gitignore` line for `*.local.yaml` with its reason, and each YAML example in it loads with `--config`; the README links to it and `anonymize --help` names `--config`, when a reader opens them.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A config table can take one of three whole-table choices: `sweep` (kept and swept, also under `--strict`), `empty` (no rows in the output, its CREATE TABLE kept, also without `--strict`), and `keep` (byte for byte, no sweep, also under `--strict`); the report names each such table with its choice | The user's choice (2026-12-12): `keep` fits a big log or cache table the user knows holds no personal data, and saves sweep time | `sweep` and `empty` only: every value still passes the sweep, but a clean big table still costs sweep time |
| D-02 | A config rule for a column, key, or field that a built-in pack rules otherwise replaces the built-in rule, and the report names each built-in rule that the config replaced | The user's choice (2026-12-12): fixing a site without a release includes a wrong or too-strict built-in rule; the report keeps it from being silent | The load fails, as between packs: a wrong built-in rule waits for a release. Only a stricter rule wins: every rule needs a place in a strictness order |
| D-03 | A dump table that the names of several pack or config tables fit takes the table with the longest suffix: `wp_acme_postmeta` takes a config table `acme_postmeta`, `wp_postmeta` keeps core's (settles roadmap B-020). No two built-in suffixes end in each other, so no built-in output changes | The user's choice (2026-12-12): the longer name is the one written for that table | Exact full table names in the config: one line per multisite site. Today's first-match order with `--prefix`: B-020 stays |
| D-04 | The docs on writing a pack and the two config files are `docs/packs.md`, with examples, linked from a short README section | The user's choice (2026-12-12): the format reference is long and read by pack authors, not by every user | README sections: one place, a few hundred more lines in a 1,700-line README |
| D-05 | `--config FILE` names the committed config file; the local file is the file of the same name with `.local` before the extension in the same folder (`wanonymizer.yaml`, `wanonymizer.local.yaml`), read when it exists. Without `--config`, a run reads no config. The report names the files it read | The user's choice (2026-12-12). Every dump tool read takes its config by a flag and none looks in the working directory (myanon `-f`, nxs-data-anonymizer `-c`, pynonymizer `-s`, gdpr-dump positional; READMEs and wiki read 2026-12-12); none has a `.local` file | Two flags (`--config`, `--local-config`): the local file anywhere, two flags per run. Files found in the working directory: the output changes with the folder |
| D-06 | Each entry of the always-anonymize list gets filler text from the run key, of the entry's length in bytes (one filler word for a one-word entry), the same for that entry everywhere in the run | The user's choice (2026-12-12): any kind of word with a one-line list, and the links between rows stay; the same length keeps column limits and `s:` lengths | A kind per entry with its realistic replacement, as Presidio's deny list takes a type (presidio 2.2.366, read 2026-12-12): a longer list. A fixed marker: no links, broken-looking names |
| D-07 | An always-anonymize entry matches as a whole word or phrase, in ASCII without case, in every string value of the output (inside serialized and JSON values, in `keep` tables, and in the site domain too); the docs warn that an entry in the domain changes the domain | The user's choice (2026-12-12): a brand in a URL is the same leak. Presidio's deny list matches a whole word, case-insensitive (pattern_recognizer.py, 2.2.366, read 2026-12-12) | The site domain left out: the brand stays in every link. A substring anywhere: hits inside unrelated words |
| D-08 | The never-anonymize list stops only the sweep: a value that the sweep would replace (an email, a phone number, an IP address, a known user's value, or a hinted value) and that equals an entry, in ASCII without case, stays; rules still replace it | The user's choice (2026-12-12). Presidio's allow list only filters detections (analyzer_engine.py, 2.2.366, read 2026-12-12), and a config rule `keep` keeps a ruled value (D-02) | Also the rules: one line weakens a built-in rule |
| D-09 | The gitignore advice is in the docs only: `docs/packs.md` and the README give the line `*.local.yaml` and its reason, and the docs' example config starts with that comment | The user's choice (2026-12-12): the tool reads no git state, and a check without git would guess. No dump tool read has a local file; gdpr-dump and Greenmask advise environment variables for secrets (read 2026-12-12) | A run-time warning when the local file sits in a git work tree and no `.gitignore` names it: a partial reading of gitignore rules that can warn wrongly or miss |

## Amendments

- D-19: A config table takes a built-in table whole, in place of build decision D-10, when it gives an `action` on a built-in suffix (for example `- suffix: users` with `action: keep`) or when its suffix ends in a built-in suffix (`wp_users`, `acme_postmeta`, by the longest suffix of D-03): the built-in rules of that table do not apply to the dump tables it takes, and the report (text and JSON `config_overrides`) lists each built-in table taken, by its suffix and `table`, with the config suffix that takes it. A config table with the same suffix and no action still merges rule by rule (D-02). The user's choice (2026-12-14), after review findings F-02, F-12, and F-14: a whole-table choice fits the big log and session tables of built-in packs, and a takeover that the report does not name is silent.
- D-20: The always filler keeps the entry's shape: an ASCII letter becomes an ASCII letter, a non-ASCII letter becomes a non-ASCII letter of the same UTF-8 byte length (one that cp1252 holds when the entry's letter does), and every other character stays; the lists match in the statement's charset (UTF-8, or cp1252 for latin1), so one entry has one filler text in the run, of the entry's length in bytes in each charset (AC-05) and of its length in characters (D-06's column fit). The user's choice (2026-12-14), after review findings F-01 and F-18; it was build decision D-16, and the AC-05 tests that required an ASCII-only filler change with it.
