---
id: R-002
title: site versions and exports
date: 2026-12-30
---

## Summary

Question: which versions of the official Docker images can the core test site pin, and how does a script make an export with each of the five tools?

Answer: all six images have current tags for amd64 and arm64. MySQL 8.4 and MariaDB 11.8 are supported long-term versions. Each tool can be run by a script: three on the command line, and phpMyAdmin and Adminer through their web forms with plain HTTP requests. Two combinations fail without a fix: `wp db export` from the `wordpress:cli` image against MySQL 8.4, and `mysqldump` 8.4 against MariaDB.

Two research agents read this from sources on 2026-12-30. Nothing was run. The first build must confirm the steps for phpMyAdmin and Adminer.

## Versions on 2026-12-30

- WordPress 7.2 (2026-12-08): `wordpress:7.2.0-php8.3-apache`, the default variant. PHP 8.2 to 8.6 exist. PHP 8.3 has security support until 2027-12-31.
- WP-CLI 3.0.1 (2026-12-01): `wordpress:cli-3.0.1-php8.3`.
- MySQL: `mysql:8.4.13`, support until April 2029 (extended: April 2032). 9.7 is the newer long-term version. Support of 8.0 ended in April 2026.
- MariaDB: `mariadb:11.8.10`, support until 2028-06-04. Also `10.11.20` (until 2028-02-16), `11.4.14` (until 2029-05-29), and `12.3.4` (until 2029-06-12).
- `phpmyadmin:5.2.3` and `adminer:6.3.4`.

Share of WordPress sites: MariaDB 10.11 20.7%, 11.8 17.2%, 11.4 11.1%, 10.6 6.9%; MySQL 8.0 11.5%, 5.7 10.8%, 8.4 10.7%, 5.5 3.3%.

Docker Hub: the GitHub docs say that its download limit does not apply to GitHub-hosted runners. Users reported 429 errors there on 2026-10-09 and 10, with no known cause. Elsewhere the limit without a login is 100 downloads in 6 hours per address.

## Command-line exports

- `mysql:8.4` contains `mysqldump` and no `mariadb-dump`. `mariadb:11.x` contains `mariadb-dump` and no `mysqldump`.
- `mysqldump` as a user without the `PROCESS` right reports an error about tablespaces. Fix: `--no-tablespaces`, or grant the right.
- `mysqldump` 8.4 against MariaDB fails on `COLUMN_STATISTICS`. Fix: `--column-statistics=0`.
- `wordpress:cli` contains the MariaDB client 11.8, also under the name `mysqldump`. So `wp db export` writes a MariaDB dump, also against MySQL.
- `wp db export` and other `wp db` commands against MySQL 8.4 fail with `Plugin caching_sha2_password could not be loaded`. Fix: a derived image that adds the Alpine package `mariadb-connector-c`.
- `wp db export` adds `--skip-ssl-verify-server-cert` itself. A direct call of the MariaDB client to MySQL 8.4 needs this option.

## phpMyAdmin 5.2.3 export through HTTP

One cookie file for all requests.

1. GET `/index.php`, and read the hidden fields `token` and `set_session`.
2. POST `/index.php?route=/` with these two, `pma_username`, `pma_password`, and `server=1`. When the image has `PMA_USER` and `PMA_PASSWORD` set, there is no login.
3. GET `?route=/database/export&db=<db>`.
4. POST every field of the form `dump` to `?route=/export`, as a browser does: hidden and text fields, selected options, checked boxes and radios, with the hidden `sql_*` fields and `table_select[]`, `table_structure[]`, and `table_data[]`. A `sql_*` option that is not sent counts as off, so a short list of fields gives another export than the default.

The expected defaults are `quick_or_custom=quick`, `what=sql`, and `output_format=sendit`.

## Adminer 6.3.4 export through HTTP

1. GET `/`, and read `token`.
2. POST `/` with `token`, `auth[driver]=server`, `auth[server]`, `auth[username]`, `auth[password]` (not empty), and `auth[db]`.
3. GET `?server=<host>&username=<user>&db=<db>&dump=`, and read the new `token` and the table names.
4. POST to the same address: `token`, `output=text`, `format=sql`, `db_style=`, `table_style=DROP+CREATE`, `data_style=INSERT`, and `tables[]` and `data[]` for each table.

## Unknown

- Whether the phpMyAdmin request gives the same bytes as an export from a browser.
- Whether phpMyAdmin and Adminer fail on one of the two servers. No report of it was found.

## Sources

Read on 2026-12-30:

- https://github.com/docker-library/official-images/tree/master/library: tags and architectures.
- https://wordpress.org/download/releases/ and https://github.com/wp-cli/wp-cli/releases: versions.
- https://www.oracle.com/us/assets/lifetime-support-technology-069183.pdf (2026-12-04), https://mariadb.org/about/maintenance-policy/, and https://www.php.net/supported-versions.php: support dates.
- https://api.wordpress.org/stats/mysql/1.0/: shares. MySQL and MariaDB are in one list, so the split between them was made by version number.
- https://docs.github.com/en/actions/reference/limits, https://github.com/orgs/community/discussions/209949, and https://docs.docker.com/docker-hub/usage/: download limits.
- https://github.com/phpmyadmin/phpmyadmin/tree/QA_5_2 and https://github.com/phpmyadmin/docker/blob/master/config.inc.php: the forms and the login.
- https://github.com/vrana/adminer/tree/v6.3.4: the forms.
- https://github.com/docker-library/wordpress/issues/862 and https://github.com/docker-library/wordpress/pull/1035 (2026-12-07): the missing plugin.
- https://github.com/wp-cli/db-command/blob/v3.1.0/src/DB_Command.php: the options of `wp db export`.
- https://dev.mysql.com/doc/refman/8.4/en/mysqldump.html and https://github.com/mage-os/github-actions/issues/399: the errors of `mysqldump`.

Confidence: high for versions, dates, and image contents; medium for the export steps.
