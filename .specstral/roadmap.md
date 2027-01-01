# Roadmap

## Next

- WooCommerce: a shop test site and a WooCommerce pack, with orders in both storage forms, then its common extensions one at a time.
- Form plugins: a test site with forms, then one pack per plugin. The plugins of the real exports set the order.
- More plugin packs: a test site with many common free plugins, then one pack at a time, such as mail logs and security plugins.

## Later

- Reversible pseudonymization: a mode that can turn the replacements back. It needs a decision to change the "Irreversible" rule of `constitution.md`.
- Other files: logs of WordPress, WooCommerce, servers, and hosts, then Markdown, text, and CSV files, with the same list of known values.

## Backlog

- B-001: Follow new versions of plugins and themes that change the database, as M-002 D-14 does for WordPress: read the code changes between two versions, rebuild the test site, and compare the list of names. Each pack can name the plugin versions that it was tested with, and the report can warn about a newer one. A premium plugin needs a person with a license. Source: user. (added 2026-12-30)
- B-003: Build the reader and writer for values inside JSON data, also JSON and serialized data inside each other, and rules for fields inside JSON in the pack format. The plan of I-001 had it in M-004, but no core table needs such a rule (M-004 D-01). M-005 needs it first, to replace known values there. Source: user. (due M-005) (added 2027-01-01)
- B-004: Add a schema file (JSON Schema) for the pack format, so that an editor shows mistakes and suggests names while a person writes the project config. A test must keep it equal to the loader. Source: user. (due M-007) (added 2027-01-01)

## Manual actions

- I-001: At the confirmation question of `/specstral:release I-001`, change the version from 0.1.0 to 0.9.0 (I-001 D-04). Specstral proposes 0.1.0 because the repository has no tag.
- I-001: Approve the waiting release job on GitHub only after the GitHub release with the changelog notes exists. In the other order, the release of Specstral stops after the tag and cannot resume.
- I-001: After I-001 is merged, make the six checks required on `main`: `make check (Linux)`, `test (macOS)`, `test sites`, `govulncheck`, `workflow files`, and `release dry run` (M-001 D-01).
