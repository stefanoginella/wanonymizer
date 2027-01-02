# Constitution

## Non-negotiables

- No network: the tool opens no connection, with no telemetry and no update check. Why: users run it on raw personal data.
- No original value appears in a log, a report, an error message, or a temporary file. Why: people share and paste these, and they would leak what the output hides.
- Never silent: the report names each table, option, and key without a rule. A parse error, or a statement that the reader does not know, stops the run with a non-zero exit code. A partial output is never presented as complete. Why: the user cannot see a leak in a dump of several GB.
- Read-only: the tool never writes to a database or to its input file. Why: it must be safe to run next to production.
- Irreversible: replacements come from a random key that is made for each run and never stored, never from a plain hash of the original. Why: a plain hash of an email is confirmed by one guess. A later reversible mode needs its own decision to change this rule.
- Only made-up data in the repository, the tests, and the issues: no real personal data and no real secrets. Why: the repository is public.
- No legal labels: the docs and the output never say "GDPR-compliant" and never guarantee "anonymous". They say what the tool changes and what can stay. Why: a legal assessment depends on who receives the copy.
- Real exports stay private: programs that run on them print only counts, table names, and column names. An agent never opens a real export. Its files and its results are never committed. Why: what an agent prints stays in the session transcript.

## Working rules

- Rules first: a leak is fixed with a rule in a pack or in the project config, not with a new detector. Why: a rule acts on one plugin, a detector acts on every site.
- The stop rule: a fix of the fallback sweep needs a failing test site or a failing real export. Exceptions: a proven leak, a crash, and an output that does not import. Every other finding becomes a line in the list of known limits, with no code change. Why: reviews of made-up input always find more, and in the old project each finding became code. This rule also binds every review of a unit.
- The fallback sweep finds a fixed list of formats and field names. A value that is not on the list is not a bug. It never reads code or another language inside a text. All its files together stay under 3,000 lines, tests not counted. Why: the old one grew to 8,763 lines.
- One short or common word (`Rose`, `Paris`, `info`) is never replaced alone. It is replaced only in a field that a rule or a name hint covers, and in a row that also holds another value of the same person. Known values match whole words only. Why: a login `info` changed 9,129 log rows in a real export.

## Definition of Done

- `make check` passes: format, vet, lint, tests, and build.
- `make sites` gives zero for both counts on the core test sites, for the parts that are built so far: the planted values that stay in the output, and the checks that fail in the WordPress copy.
- A unit that adds or changes a rule has a planted value that tests it.
- The README and the docs match the new behavior.
- Before each release: the tool ran on the real exports, and each new finding is fixed or is in the list of known limits.

## Sensitive paths

- `internal/dump/**`: the dump reader and writer; a defect breaks the dump or loses rows.
- `internal/rewrite/**`: the values inside PHP-serialized and JSON data; a defect breaks the value or leaks.
- `internal/replace/**`: the run key and the replacements; a weak replacement can be turned back.
- `internal/known/**`: the known values; a miss leaks, and a wrong match changes harmless data.
- `internal/fallback/**`: the fallback sweep; same risks.
- `packs/**` and `internal/packs/**`: the rules and their loader; a missed column leaks.
- `.github/workflows/**` and `.goreleaser.yaml`: the released binary runs on raw personal data.
