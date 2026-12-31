## Approach

Two parts that share only data files: the build of the site in `testsites/core/`, and the check program in `cmd/sitecheck/`.

### The build: `make sites-build`

- `testsites/core/compose.yaml` holds the services: MySQL, MariaDB, WordPress, WP-CLI, phpMyAdmin, and Adminer, each with an exact version (D-05, R-002). A small image of our own adds the package `mariadb-connector-c` to the WP-CLI image. Why: else `wp` commands on the database fail against MySQL 8.4 (R-002).
- One shell script runs the same steps for each of the three builds. It starts from empty volumes, installs WordPress, fills the site, makes the exports, and removes the containers. The latin1 build differs only in the character set of the database and of `DB_CHARSET`.
- Our own `wp-config.php` leaves out the keys and salts. Why: WordPress then stores them in the options, where old sites can have them too.
- The site has a host name of its own under `.test`, and the copy uses the same one. Why: links and images then work without a change of the domain.
- The script fills the site with `wp` commands, with PHP files that `wp eval-file` runs, and with HTTP requests for the parts that only a form writes, such as the email change and the login session. It reads the values from the planted list (D-10).
- Order: the blocked words are set after the comments, because WordPress can move a matching comment to the trash (R-003).
- WordPress makes some secrets itself: password hashes, session and reset tokens, keys, and salts. After the fill, the script reads them through WordPress and writes them to one file per build. These files are part of the planted list.
- The script also writes `names.txt`: all tables, columns, option names, meta keys, comment types, and post types of the finished site, sorted, one per line, with changing parts such as hashes replaced by `*`. The file is committed, so git shows a new name after an update (D-14). The builder compares the first list with R-003. A place with personal data that the list does not cover is added to the list. Why: the research did not read every file of core.
- Exports: mysqldump, mariadb-dump, and `wp db export` run in their containers. phpMyAdmin and Adminer are called with the HTTP requests of R-002, with every default field of their export form. The first build compares one phpMyAdmin export by hand with an export from a browser.
- Each export is compressed with gzip without a date, and should stay under 1 MB. The images of the site are a few small made-up files.
- Made-up addresses use reserved ranges: `.test` and `example.net` names, IP addresses for documentation, and phone numbers for fiction. No planted email uses `example.com`, because the tool writes its replacements there (I-001 D-07). Made-up service keys do not have the exact form of a real key. Why: GitHub can refuse a push that holds one.

### The lists

- `planted.json`: each entry has a name (for example `user.zoe.email`), the value, the product it belongs to (`wordpress`), its kind (unique or common), its places (table, column, and row), and for an open value the milestone that will remove it (D-02). In this milestone every value is open: M-003 for the users table, M-004 for the other rules, M-005 for known values in other places, and M-008 for the fallback sweep.
- `harmless.json`: each entry has a name, the value, and its place.

### The check program: `cmd/sitecheck`

- It takes the folder of a site, one unchanged export, and one changed export. In this milestone both are the same file. It imports no package of the tool (`architecture.md`).
- First count: it reads the changed export as a stream, and searches each unique value in all its written forms (AC-04). It makes these forms from the value, and does not decode the dump. Why: a decoder with a defect would hide a value.
- Before that, it does the same search on the unchanged export. A planted value that is missing there stops the run (AC-11). Why: this is the protection against a false zero.
- It imports both exports into two databases of one server of the same kind and version. It then compares the table structures, reads the common words and the harmless values at their places, and looks for duplicate users.
- It starts WordPress only on the changed export, in a Docker network without a way out. The requests run inside that network, because such a network has no port on the host. First it tries to reach an outside address, and stops when that works (AC-10).
- Checks inside WordPress (serialized and JSON values, blocks, writing) are PHP files that WP-CLI runs. They print JSON, and `sitecheck` reads it.
- The copy sets `DISABLE_WP_CRON`, and writes PHP errors to a log file and not into the pages. Why: a printed warning causes more warnings (the run in R-003). Only the warnings with the text of the missing network from R-003 are left out.
- Each check ends as passed, failed, or not measured. Not measured is never shown as zero. Exit codes: 0 for two zero counts, 1 for a count above zero, 2 for a wrong call or something not measured.
- It gives its containers a name of its own for each run and removes them at the end, also after an error.
- `make sites` runs it for the eight exports. If the check on GitHub comes near 20 minutes, the exports run in parallel jobs.

### Contract: files, names, and output

The tests, the build script, and `sitecheck` all follow this part. The build added it before the tests.

Files in `testsites/core/`:

- `compose.yaml`, `build.sh`, `planted.json`, `harmless.json`, `names.txt`, `secrets-<build>.json`, `exports/<build>-<tool>.sql.gz`, and `uploads/` (the image files, with the folders that WordPress makes). `<build>` is `mysql`, `mariadb`, or `latin1`.
- The exports: `mysql-mysqldump`, `mysql-phpmyadmin`, `mysql-adminer`, `mariadb-mariadb-dump`, `mariadb-wp-cli`, `mariadb-phpmyadmin`, `mariadb-adminer`, `latin1-phpmyadmin`.
- `compose.yaml` pins each image to an exact version. The network of the copy has the line `internal: true`, and no other network has it.
- `build.sh` works in its own folder, wherever that folder is. It writes the new files to a temporary place, and replaces the old ones only when all three builds are complete.
- The table prefix is `wp_`. The lists name a table without the prefix.

A planted list (`planted.json` and each `secrets-<build>.json`):

    {"values": [{"name": "user.zoe.email", "value": "...", "product": "wordpress",
      "kind": "unique", "open": "M-003",
      "places": [{"table": "users", "column": "user_email", "where": {"ID": "2"}}]}]}

- `kind` is `unique` or `common`. `open` is left out when the value has no mark. `where` selects the row by columns that the tool does not change.
- A common word stays when the cell at one of its places holds it as a whole word, in any letter case. A deleted row or an empty cell does not hold it.

`harmless.json`: `{"values": [{"name": "...", "value": "...", "place": {"table": "...", "column": "...", "where": {...}}}]}`. The cell must hold the value, byte for byte.

Names of the planted values, by item of the spec. Each prefix has at least one entry:

- Users: `user.<person>.<field>`. The persons are `admin`, `zoe` (login `editor`), `rose` (login `info`), `rose2`, `mail` (login is an email), `japan`, and `reset`. Each has `email`, `first_name`, `last_name`, `nickname`, `description`, and `url`. Also `user.admin.new_email`, `user.admin.location`, `user.zoe.login`, `user.rose.login`, `user.mail.login`, `user.mail.nicename`, `user.reset.display_name`, and `user.admin.location.ip_hash` (D-18).
- Comments: `comment.approved.`, `comment.waiting.`, `comment.spam.`, and `comment.trash.`, each with `name`, `email`, `url`, `agent`, and `ip`; `comment.note.`, `comment.reaction.`, `comment.pingback.`; the surnames `comment.<approved|waiting|spam>.surname` and `comment.approved.surname_plain`.
- Posts: `post.text.`, `post.revision.`, `post.password`, `post.draft.`, `post.private.`, `post.footnote.`, `post.old_slug.`, `post.social_link.`.
- Custom fields: `field.plain`, `field.serialized`, `field.double`, `field.json`. Their meta keys are `contact_plain`, `contact_serialized`, `contact_double`, and `contact_json`.
- Media: `media.title`, `media.caption`, `media.alt`, `media.credit`, `media.copyright`, `media.keywords`, `media.file_name`.
- Terms, menus, links: `term.name`, `term.description`, `menu.email`, `menu.phone`, `link.`.
- Requests: `request.export`, `request.erase`.
- Settings: `setting.admin_email`, `setting.new_admin_email`, `setting.mail_login`, `setting.mail_password`, `setting.blocked_email`, `setting.blocked_ip`, `setting.text_widget.`, `setting.block_widget.`, `setting.rss_token`, `setting.cron_email`, `setting.cron_hash`, `setting.ftp.`.
- Secrets in `planted.json`: `secret.ai.anthropic`, `secret.ai.google`, `secret.ai.openai`, `secret.akismet`.
- Secrets in `secrets-<build>.json`: `secret.pass.<person>`, `secret.session`, `secret.app_password`, `secret.email_change.user` and `.site`, `secret.reset_key`, `secret.recovery_key.token` and `.hash`, `secret.request_key.export` and `.erase`, and `secret.keys.` with the eight keys and salts.

The program:

- Call: `sitecheck [-only planted] -build <build> <site folder> <unchanged export> <changed export>`. An export is plain or gzip. `-only planted` makes only the first count, for unique values and without Docker.
- Output on stdout: the file name of the changed export, then these four lines, then one line per detail:

      planted values found in the unchanged export: 150 of 150
      planted values that stay: 0
      open values that stay: 150
      failed checks: 0

- A number that is not known is `not measured`, in place of the number. When a check did not run, `failed checks:` is the number of failed checks followed by `, not measured: <number>`, or only `not measured` when no check failed.
- One check can have failures and also a part that is not measured. Then it counts in both numbers.
- Details: `stays: <name> (<table>.<column>)`, `open: <name> (<table>.<column>), until <milestone>`, `open mark can be removed: <name>`, `failed: <check>: <reason>`, and `not measured: <check or count>: <reason>`. Errors about the call or a file go to stderr. No line holds a planted value. The common words are a part of a count: `not measured: <count>: common words: <reason>`.
- The names of the checks: `import`, `structure`, `duplicate users`, `start`, `pages`, `links and images`, `login`, `admin pages`, `rest api`, `writing`, `readable values`, `blocks`, `php log`, `harmless values`.
- Exit code 2 when something is not measured or the call is wrong, also when another check failed; else 1 when a count is above zero; else 0. With `-only planted`, `failed checks:` is `not measured`, and the exit code follows only the first count.
- When the unchanged export lacks a planted value, the other three numbers are `not measured`. An export without any data, such as an empty file, is an error with exit code 2, for the changed export too. Why: an empty file holds no planted value, so it would give a false zero.
- A unique value also counts inside a longer word. Why: a false alarm is visible, a leak is not.
- A changed role is a failed `harmless values`, so `harmless.json` holds the role of each person.

`make sites` runs `scripts/sites.sh`, which calls `sitecheck` for each file in `exports/` and goes on after a red one. `make sites SITE=<folder>` uses another site folder. The script ends with a non-zero exit code when one export is not at exit code 0, or when the folder holds no export.

### Checks and GitHub

- `dependabot.yml` gets an entry for the Docker images of `testsites/core/`. The GitHub docs name the ecosystem `docker-compose`, but do not say if it finds a file with the name `compose.yaml`: the build checks this, and uses `docker-compose.yml` when needed.
- A proposed update changes only the version. The exports still come from the old one until a person rebuilds the site. The pull request can be red until then, for example when WordPress asks for a database update.
- The steps for a WordPress update are in the README of `testsites/`, written for an agent, which does the compare (D-14): compare the two version tags of `WordPress/wordpress-develop`, look in the changes for the table definitions (`schema.php`) and for calls that write options, metadata, comments, and posts, rebuild the site, read the changes in `names.txt`, and add a planted value and a rule for each new place with personal data.
- Tests that need Docker have the Go build tag `sites`. `make sites-test` runs them. `make vet` and `make lint` include the tag, so this code is also checked.
- `ci.yml` gets a sixth check, `test sites`, which runs `make sites` and `make sites-test`. It follows the same rule for Markdown changes as the other checks. The manual action in `roadmap.md` that names five required checks changes to six.

## Tasks

- T-01: Add `testsites/core/` with the services, the WP-CLI image, `wp-config.php`, and a script that installs an empty WordPress on each of the three builds.
- T-02: Add both lists, and fill the site with users, sessions, settings, secrets, and comments.
- T-03: Fill the site with posts, blocks, custom fields, media, terms, menus, links, and privacy requests.
- T-04: Record the secrets that WordPress makes, write the list of names, and close the gaps that this shows.
- T-05: Make the eight exports, add `make sites-build`, and commit the exports and the image files.
- T-06: Add `cmd/sitecheck` with the first count on a dump file: written forms, open marks, the search in the unchanged export, the output, and the exit codes.
- T-07: Add the import and the checks on the database: structure, duplicate users, common words, and harmless values.
- T-08: Add the WordPress copy without a network, and its checks: pages, links and images, login, admin pages, REST API, writing, serialized and JSON values, blocks, and the PHP log.
- T-09: Add `make sites` and `make sites-test`, the build tag in vet and lint, the GitHub check `test sites`, and the Dependabot entry for the Docker images.
- T-10: Describe the commands, their needs (Docker), and the lists in the README, how to add a planted value, and the steps for a WordPress update.

## Test design

Levels: "file" is `go test` on the built program without Docker, in `make check`. "Docker" is `go test` with the tag `sites`, in `make sites-test`. Small made-up dumps for the file level are in `cmd/sitecheck/testdata/`.

- AC-01: checked by a run of `make sites-build` on the owner's Mac, because it takes minutes and replaces committed files. Cases: a run from empty volumes ends with exit code 0; a second run works too; after it, `make sites` still passes, and `names.txt` has no change, because the version is the same. No Go test runs the build; a Docker test checks that the script stops with an error and keeps the old exports when a step fails.
- AC-02: file. Cases: the eight expected files exist and are valid gzip; the first lines name the tool and the server version. Edge: the latin1 export has tables with the latin1 character set.
- AC-03: file. Cases: each unique value is found in each export; each item of the spec list has an entry. Docker: each common word is found at its place. Risk: a false zero (6).
- AC-04: file. Cases: one dump per written form: SQL escapes (`O\'Connor`), JSON (`\u00eb`, `\/`), HTML (`&#039;`), URL (`%C3%AB`), latin1 (`MÃ¼ller`), and other letter case. Edges: a form with two layers, such as JSON inside SQL; a value across the border of two read blocks; a very long line; plain and gzip input. Negative: a longer word that only contains a common part is no match for another value. Risk: a leak (6), a false zero (6).
- AC-05: Docker. Cases: the login `info` at its place counts; the place is changed and a page title still holds `info`: no count; the row is deleted: no count. Risk: a false result in both directions (6).
- AC-06: file. Cases: only open values stay: exit code 0, and the output names the milestone; one unmarked value also stays: exit code 1. Edge: an open value that is gone is printed as "mark can be removed".
- AC-07: Docker. Cases: the summary of each export has the four numbers; one bad export among good ones gives a non-zero exit code. The output holds no planted value (D-12).
- AC-08: Docker, one case per export. Risk: a check that fails on good data hides real failures.
- AC-09: Docker, one case per defect of the AC, each made from an unchanged export by one text change. Each case expects the name of exactly the check that must fail. Risk: the output does not import or a value breaks (6), harmless data changes (6), a false zero (6).
- AC-10: Docker. Cases: the normal copy cannot reach an outside address; a copy on a network with a way out stops the run with exit code 2 before any check.
- AC-11: file: an unchanged export without one planted value; a missing or damaged file; no `docker` command. Docker: WordPress does not start. Each expects exit code 2, the reason, and no zero for the missing count. Risk: a false zero (6).
- AC-12: read from GitHub on the pull request of the initiative: the check `test sites` ran, passed, and shows its time. The rule for Markdown changes is the one that M-001 tested.
