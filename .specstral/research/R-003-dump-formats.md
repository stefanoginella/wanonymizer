---
id: R-003
title: dump formats
date: 2026-11-27
---

## Summary

Question: what syntax do the default SQL dumps of a WordPress site hold that a stream tokenizer must read, for mysqldump (MySQL 8.4 LTS, 9.x), mariadb-dump (11.4, 11.8 LTS), `wp db export`, phpMyAdmin 5.2, Adminer, and UpdraftPlus? Read from each tool's source on 2026-11-27; no dump was run, because no client is installed here.

Answer: all of them write single-quoted strings with backslash escapes, and none writes doubled quotes by default. Beyond that they differ in the INSERT form (with or without a column list, rows on one line or one per line, tabs between values), the binary forms (`_binary '…'`, `0x…`, `X'…'`, `b'…'`), the comments (`-- `, `#`, `/*!NNNNN … */`, the MariaDB sandbox line), the trigger blocks (`DELIMITER ;;` or `$$`), and the size at which a new INSERT starts (50,000 bytes to ~1 MB; one oversized row is its own INSERT of any size). INSERT is the only default statement that carries rows; UPDATE, REPLACE, INSERT IGNORE, and ON DUPLICATE KEY UPDATE appear only with export options. UpdraftPlus is the only one that writes gzip by default, perhaps as several gzip members. M-002 D-06 uses these facts.

## mysqldump, mariadb-dump, and wp db export

- `wp db export` (WP-CLI db-command v3.1.0, released 2026-11-26) runs mariadb-dump when the server is MariaDB and that binary is on the PATH, else mysqldump, falling back to mariadb-dump. Flags: `--no-defaults`, `--no-tablespaces`, and `--skip-column-statistics` when the binary lists it (MySQL); `--default-character-set=utf8mb4` only when DB_CHARSET is `utf8` and the posts table is utf8mb4. No `--single-transaction`, `--hex-blob`, `--routines`, or `--complete-insert`. It strips no line.
- INSERT: `--opt` is on, so `INSERT INTO \`t\` VALUES (..),(..);` with no column list. A statement ends before `--net-buffer-length` (default 1024*1024-1025 = 1,047,551 bytes); a single row larger than that is its own INSERT of any size. A column list appears only with `-c`, for MariaDB INVISIBLE or system-versioned columns, and (MySQL, not read) generated columns; stock WordPress has none. `LOCK TABLES \`t\` WRITE;` and `/*!40000 ALTER TABLE \`t\` DISABLE KEYS */;` come before the rows, the reverse after. `--replace` and `--insert-ignore` change the keyword; both are off by default.
- Escapes: the dumper sets `@@SQL_MODE=''` on its connection and uses `mysql_real_escape_string`, so strings are always `'…'` with `\0 \n \r \\ \' \" \Z`; multibyte lead bytes are copied whole. The server's NO_BACKSLASH_ESCAPES does not reach the dump. The header sets `SQL_MODE='NO_AUTO_VALUE_ON_ZERO'` (MariaDB adds `--compatible` modes).
- Binary: MySQL 8.4 and 9.x write `_binary '…'` for non-empty charset-63 columns (BINARY, VARBINARY, BLOB, BIT, GEOMETRY). MariaDB 11.4 writes plain `'…'`; 11.8 also writes GEOMETRY, BIT, and VECTOR as `0x…`. `--hex-blob` gives bare `0x…`, and an empty value is `''`. WordPress core has no BLOB column; plugins can add them.
- First and last lines: mariadb-dump line 1 is `/*M!999999\- enable the sandbox mode */ ` (trailing space, no `;`), or `/*!999999\- …*/` on some 11.4.2+ releases (which release changed it is unknown). Then `-- MySQL dump` or `-- MariaDB dump` comments and `/*!40101 SET … */;` or `/*M!… */;` lines. The end is `/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;`, a blank line, and `-- Dump completed on YYYY-MM-DD HH:MM:SS` (`-- Dump completed` with `--skip-dump-date`, absent with `--skip-comments`). Comments and conditional comments are single-line.
- Triggers are on by default: `DELIMITER ;;`, the body in `/*!50003 CREATE … TRIGGER … */;;`, then `DELIMITER ;`. Plain WordPress has no triggers. `--routines` and `--events` are off by default; MariaDB `--system=users` uses `DELIMITER |`.

## phpMyAdmin 5.2

- Release 5.2.3 (2025-10-08), branch QA_5_2. INSERT is "both": `INSERT INTO \`t\` (\`a\`, \`b\`) VALUES` then one row per line `(v, v),`, ending in `;`. A new INSERT starts past `sql_max_query_size` = 50,000 bytes (0 = no split).
- Strings: mysqli `escapeString`, backslash escapes (`\\ \' \n \r \0 \Z`). Numbers unquoted, NULL bare, an empty string `''`. Binary: `hex_for_binary` is on, so `0x…` (empty is `''`); BIT is `b'0101'`.
- Header: `-- ` comments (phpMyAdmin SQL Dump, versions, host, time), `SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";`, `START TRANSACTION;`, `SET time_zone = "+00:00";`, the `/*!40101 SET @OLD_…*/;` lines, and `/*!40101 SET NAMES utf8mb4 */;`. Footer: `COMMIT;` and the three `/*!40101 SET …=@OLD_… */;` restores. No `#` comments. No compression by default (zip and gzip are options).
- Other statements: CREATE TABLE stand-ins for views, triggers and routines in `DELIMITER $$ … DELIMITER ;`. Row data outside INSERT only when the user picks UPDATE or REPLACE (`sql_type`), or INSERT IGNORE or DELAYED.

## Adminer

- Release v6.3.1 (2026-11-20). Default style INSERT, format SQL, output shown in the browser; gzip is an option.
- Per table `INSERT INTO \`t\` (\`a\`, \`b\`) VALUES`, then `\n(v,\tv)` per row (a tab between values), joined by `,` and ending in `;`, packed up to about 1,048,576 bytes per statement.
- Strings: backslash escapes (`real_escape_string`); numbers unquoted. BLOB and binary values that are not valid UTF-8 are `X'hex'`; valid UTF-8 blobs are ordinary quoted strings.
- Header: `-- Adminer <ver> MySQL <server> dump`, `SET NAMES utf8;`, `SET time_zone = '+00:00';`, `SET foreign_key_checks = 0;`, `SET sql_mode = 'NO_AUTO_VALUE_ON_ZERO';`. No START TRANSACTION or COMMIT. Footer: `-- YYYY-MM-DD HH:MM:SS UTC`.
- Options: TRUNCATE, `INSERT … ON DUPLICATE KEY UPDATE` (the INSERT+UPDATE style), and `DELIMITER ;;` blocks for triggers, routines, and events.

## UpdraftPlus

- Release 1.26.16 (stable tag). The `…-db.gz` file is always gzip (`gzopen` when available), optionally encrypted; its per-table pieces may be several gzip members (read from the code, not tested).
- Header: `#` comments (`# WordPress MySQL database backup`, `# Site info: …`, `# Generated: …`, `# ----`), `/*!40101 SET @OLD_CHARACTER_SET_CLIENT=…*/;`, `SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;`, `/*!40101 SET NAMES <charset> */;`, `/*!40101 SET foreign_key_checks = 0 */;`. Footer: the restores of the character set, collation, and SQL mode. No START TRANSACTION or COMMIT.
- Per table: `# Table structure of table \`x\``, `DROP TABLE IF EXISTS`, the SHOW CREATE TABLE text ending ` ;`, and `# End of data contents of table \`x\``. Rows: `INSERT INTO \`t\` VALUES ` (no column list, except for invisible columns), rows `(v, v),\n (v, v);`, flushed after about 512 KB; one oversized row makes the statement larger.
- Strings: backslash escapes for `\\` and `\'`, plus `\0 \n \r \Z`. Binary-typed columns `0x<hex>`, BIT `b'..'`, integers unquoted.
- Tables over 8,000 rows go through the mysqldump binary when one is found: mysqldump style with `--extended-insert --add-drop-table --skip-comments --skip-set-charset`, its `LOCK TABLES` and `DISABLE KEYS` lines, and mysqldump's own binary form (no `--hex-blob`). Triggers and routines come after all tables, in `DELIMITER ;;` blocks.

## Unknown

- The MariaDB release that first wrote `/*M!999999\-` instead of `/*!999999\-`.
- Whether MySQL adds a column list for generated columns (those lines were not read).
- Whether the UpdraftPlus mysqldump path is common on shared hosts, and its install count.
- Every fact here comes from source code, not from a live export; phpMyAdmin users can change the defaults in the export form.

## Sources

- https://github.com/mysql/mysql-server/blob/8.4/client/mysqldump.cc and the trunk copy (undated, HEAD read 2026-11-27): net buffer default, `_binary`, header and footer, trigger DELIMITER; trunk (9.x) matches 8.4 on these points.
- https://github.com/mysql/mysql-server/blob/8.4/mysys/charset.cc (undated): the escape set.
- https://github.com/MariaDB/server/blob/11.4/client/mysqldump.c and https://github.com/MariaDB/server/blob/11.8/client/mysqldump.cc (undated, HEAD read 2026-11-27): sandbox line, hex and blob logic, defaults, `SET @@SQL_MODE`.
- https://mariadb.org/mariadb-dump-file-compatibility-change/ (2024-05-17): the sandbox line and the affected releases.
- https://github.com/wp-cli/db-command/blob/main/src/DB_Command.php and https://github.com/wp-cli/wp-cli/blob/main/php/utils.php (undated; db-command v3.1.0, 2026-11-26): binary choice and flags. https://developer.wordpress.org/cli/commands/db/export/ (undated).
- https://raw.githubusercontent.com/phpmyadmin/phpmyadmin/QA_5_2/libraries/classes/Plugins/Export/ExportSql.php and `libraries/classes/Config/Settings/Export.php` (undated; release 5.2.3, 2025-10-08).
- https://raw.githubusercontent.com/vrana/adminer/master/adminer/include/adminer.inc.php, `dump.inc.php`, and `drivers/mysql.inc.php` (master, undated; v6.3.1 published 2026-11-20).
- https://plugins.svn.wordpress.org/updraftplus/trunk/backup.php and `readme.txt` (undated; stable tag 1.26.16).
