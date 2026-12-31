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
- B-002: Decide what the tool does with a column without a rule in a table that has rules, such as a new column of a WordPress update. The "Never silent" rule of `constitution.md` names tables, options, and keys, but not columns, so such a column could stay with no notice (M-002, out of scope). (due M-004) (added 2026-12-30)

## Manual actions

- I-001: At the confirmation question of `/specstral:release I-001`, change the version from 0.1.0 to 0.9.0 (I-001 D-04). Specstral proposes 0.1.0 because the repository has no tag.
- I-001: Approve the waiting release job on GitHub only after the GitHub release with the changelog notes exists. In the other order, the release of Specstral stops after the tag and cannot resume.
- I-001: After I-001 is merged, make the six checks required on `main`: `make check (Linux)`, `test (macOS)`, `test sites`, `govulncheck`, `workflow files`, and `release dry run` (M-001 D-01).
- M-002: Compare one phpMyAdmin export of the core site with an export that a browser makes (the plan of M-002). The settings that the script sends were compared with the export page in a simulated browser and are the same; only a real browser is missing. Steps, tried up to the browser: `docker network create hand`; `docker run -d --name hand-db --network hand -e MARIADB_ROOT_PASSWORD=local -e MARIADB_DATABASE=wordpress mariadb:11.8.10`; `docker run -d --name hand-web --network hand -e PMA_HOST=hand-db -p 127.0.0.1:8099:80 phpmyadmin:5.2.3`; `docker cp testsites/core/exports/mariadb-phpmyadmin.sql.gz hand-db:/tmp/export.sql.gz`; `docker exec hand-db sh -c "gunzip -c /tmp/export.sql.gz | mariadb -uroot -plocal wordpress"`. Open http://127.0.0.1:8099 (user `root`, password `local`), choose the database `wordpress`, then Export, Quick, SQL. Compare the file with the unpacked export: only the host and the time at the start may differ. Then `docker rm -f -v hand-db hand-web` and `docker network rm hand`.
