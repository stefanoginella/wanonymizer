---
id: M-002
---

## Summary

Built: the core test site in `testsites/core/` (three builds, eight exports, 166 planted and 59 harmless values), the check program `cmd/sitecheck`, the commands `make sites`, `make sites-build`, and `make sites-test`, the GitHub check `test sites`, and the guide `testsites/README.md` with the steps for a WordPress update. No blocker is open.

For the next sessions:

- Every planted value has an open mark now. A milestone that removes a value also removes its mark: in `planted.json`, and for a secret that WordPress makes in `record/secrets.php`.
- `scripts/sites.sh` calls `sitecheck` with the same file as the unchanged and the changed export. M-003 puts the run of the tool between the two.
- The facts for each later milestone are in `## Learnings`.
- One check of the plan is a manual action in `roadmap.md`: compare one phpMyAdmin export with an export from a browser.

## Checklist

- [x] T-01: add `testsites/core/` with the services, and install an empty WordPress on each of the three builds
- [x] T-02: add both lists, and fill the site with users, sessions, settings, secrets, and comments
- [x] T-03: fill the site with posts, blocks, custom fields, media, terms, menus, links, and privacy requests
- [x] T-04: record the secrets that WordPress makes, write the list of names, and close the gaps
- [x] T-05: make the eight exports, add `make sites-build`, and commit the exports and the image files
- [x] T-06: add `cmd/sitecheck` with the first count on a dump file
- [x] T-07: add the import and the checks on the database
- [x] T-08: add the WordPress copy without a network, and its checks
- [x] T-09: add `make sites` and `make sites-test`, the build tag, the GitHub check, and the Dependabot entry
- [x] T-10: describe the commands, the lists, and the steps for a WordPress update
- [x] review (1 fix round; skipped: UI/a11y: no UI; agent instructions: no prompt, skill, or agent file changed, and the documentation lens read the update steps)
- [x] verify real checks at 816f734 (the `checker`): `make check`, `make workflows`, `make snapshot`, `make sites` (59 s; 8 of 8 exports: 166 of 166 found, 0 stay, 166 open, 0 failed checks), and `make sites-test` (155 s; 59 tests): pass
- [x] verify AC-01: `make sites-build` two times in a row in a temporary worktree, 33 s each: exit code 0, no change in `names.txt` and the images, and `make sites` passes on the new exports: pass
- [x] verify AC-02 to AC-11: the tests that name each AC, and the output of `make sites` holds no planted value: pass
- [x] verify AC-12: pull request 1, run 52919408544 at 816f734: `test sites` ran as its own check and passed in 8 minutes 15 seconds; the five other checks are green
- [x] verify the AC-test commit d35863a: 26 failing, 0 passing, for the recorded reasons; its files did not change after it
- [x] verify Definition of Done: pass; no rule and no release in this unit
- [x] verify `specstral check M-002`: 0 errors

## AC tests

- d35863a: go test -tags sites ./cmd/sitecheck → 26 failing: `cmd/sitecheck`, `testsites/core/`, `make sites`, and the GitHub check do not exist yet

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | security | cmd/sitecheck/wordpress/values.php:107 | sensitive-data-exposure: a problem line prints the primary key of a row, and a plugin table of a real export can have a text key, such as an email (D-12, M-009) | fixed in 816f734 (red: the output holds the text key) |
| F-02 | High | high | no | spec/intent, correctness | testsites/core/harmless.json:11 | ac-not-met: a changed role definition in the option `wp_user_roles` is not reported, so users lose their rights in a copy with zero failed checks (AC-09) | fixed in 816f734 (red: failed checks: 0 for a renamed role) |
| F-03 | High | high | no | spec/intent, correctness | testsites/core/harmless.json:166 | ac-not-met: a wrong path of `logo@2x.png` in the media data (`_wp_attached_file`, `_wp_attachment_metadata` of image 12) is not reported (AC-09) | fixed in 816f734 (red: failed checks: 0 for the logo) |
| F-04 | Medium | high | no | correctness | cmd/sitecheck/docker.go:178 | wrong-result: the server silently cuts a value that is too long for its column, and a text with an incomplete UTF-8 character; no check reports it | fixed in 816f734 (red: failed checks: 0 on both servers) |
| F-05 | Medium | high | no | spec/intent | cmd/sitecheck/wordpress/read.php:167 | ac-not-met: a changed host in the links and images of the site is skipped, not failed | fixed in 816f734 (red: failed checks: 0) |
| F-06 | Medium | high | no | spec/intent | testsites/core/harmless.json:51 | ac-not-met: the theme name in the table `terms` (taxonomy `wp_theme`, term 6) can change without a failed check; the copy then loses its header and its font | fixed in 816f734 (red: failed checks: 0 for name and slug) |
| F-07 | Medium | high | no | spec/intent | cmd/sitecheck/summary.go:40 | ac-not-met: without Docker, a run on the core site prints `planted values that stay: 0`, while the number of values found is `not measured` (AC-11) | fixed in 816f734 (red: found "not measured", stay "0") |
| F-08 | Medium | high | no | data/API contract | cmd/sitecheck/wordpress/values.php:97 | contract-undocumented: a table without a primary key is a failed check, not "not measured", so a good export with one such plugin table is always red, even when the table is empty | fixed in 816f734 (red: failed "readable values" for empty tables) |
| F-09 | Medium | high | no | data/API contract, documentation quality | testsites/core/record/secrets.php:29 | contract-undocumented: the open marks of the recorded secrets are fixed in `record/secrets.php`, and no document says so; a mark that is removed only in the JSON files comes back at the next build, and a password hash that stays is green again | fixed in 816f734 |
| F-10 | Low | high | no | data/API contract | cmd/sitecheck/main.go:119 | contract-undocumented: for a unique value, `stays:` and `open:` name the first place of the list, also when that place is clean and the value stays somewhere else | fixed in 816f734 |
| F-11 | Low | high | no | data/API contract | cmd/sitecheck/wordpress/read.php:74 | contract-undocumented: a site needs a published post with an approved comment and a published page, and no document says so; without them five checks are not measured, with only an exit status as the reason | fixed in 816f734 |
| F-12 | Low | high | no | documentation quality | testsites/README.md:455 | doc-missing: after a change of the IDs, the tests also need a change, and the step does not say so | fixed in 816f734 |
| F-13 | Medium | medium | no | documentation quality | testsites/README.md:396 | doc-unclear: the step for a new field inside a stored value names no WordPress file, no search, and no command, and names only `planted.json` | fixed in 816f734 |
| F-14 | Low | medium | no | documentation quality | testsites/README.md:401 | doc-unclear: the update steps do not say on which branch to work, or what to do with several Dependabot pull requests, whose rebuilt exports conflict | fixed in 816f734 |
| F-15 | Medium | high | no | test quality | cmd/sitecheck/database.go:167 | missing-ac-test: no test has two users with the same `user_nicename` | fixed in 816f734 (test only; red on a weakened version) |
| F-16 | Medium | high | no | test quality | cmd/sitecheck/wordpress/read.php:197 | missing-ac-test: no test has a REST API that answers with status 200 but lacks a post | fixed in 816f734 (test only; red on a weakened version) |
| F-17 | Medium | high | no | test quality | cmd/sitecheck/wordpress/read.php:139 | missing-ac-test: no test has a wrong address in `srcset`, so the image sizes of WordPress are not protected | fixed in 816f734 (test only; red on a weakened version) |
| F-18 | Medium | high | no | test quality | cmd/sitecheck/wordpress/read.php:95 | missing-ac-test: no failing test covers the feed, the result of the search, the title of the home page, and the rule "shows a PHP error" | fixed in 816f734 (test only; red on a weakened version) |
| F-19 | Medium | high | no | test quality | cmd/sitecheck/wordpress/admin.php:56 | missing-ac-test: five of the seven admin pages (users, profile, posts, comments, media) can leave the check without a red test, also the rule "leads to another page" | fixed in 816f734 (test only; red on a weakened version) |
| F-20 | Medium | high | no | test quality | cmd/sitecheck/sites_test.go:412 | missing-ac-test: the test of the failed build ends at the first docker command, so no test shows that a build that fails late keeps the old files | fixed in 816f734 (test only; red on a weakened version) |
| F-21 | Medium | high | no | test quality | cmd/sitecheck/sites_test.go:388 | missing-ac-test: no test has a WordPress that runs and does not start; the test only takes the image away | fixed in 816f734 (test only; red on a weakened version) |
| F-22 | Medium | high | no | test quality | cmd/sitecheck/lists.go:97 | missing-ac-test: no test has a mistake in `harmless.json` or an empty list; both would be a false zero if the guard is lost | fixed in 816f734 (test only; red on a weakened version) |
| F-23 | Medium | high | no | test quality | cmd/sitecheck/main_test.go:224 | missing-ac-test: no failing link in the tests has a name of a person in its address, and the search for hidden values finds no URL escapes, so a leak of an address in the output stays green | fixed in 816f734 (test only; red on a weakened version) |
| F-24 | Medium | medium | no | test quality | cmd/sitecheck/wordpress.go:89 | missing-ac-test: no test shows that the checks are not measured when the test request to the internet cannot run | fixed in 816f734 (test only; red on a weakened version) |
| F-25 | Medium | high | no | performance | cmd/sitecheck/wordpress/values.php:102 | unbounded-read: `readable values` loads each table completely into PHP; 25 MB of text in one table end in a fatal error, the check is not measured, and `php log` fails falsely | fixed in 816f734 (red: 1 failed, 6 not measured at 40 MB) |
| F-26 | Medium | high | no | performance | cmd/sitecheck/wordpress/read.php:37 | unbounded-read: `blocks` loads the texts of all posts and revisions into PHP; 40 MB end five checks, and `php log` fails falsely | fixed in 816f734 (red: 1 failed, 6 not measured at 40 MB) |
| F-27 | Low | medium | no | performance | cmd/sitecheck/search.go:239 | quadratic: with more than about 1,000 unique values, the search drops and learns its states again and again, and falls from hundreds of MB/s to a few | listed (note for M-009 in the learnings) |
| F-28 | Medium | medium | no | performance, documentation quality | cmd/sitecheck/wordpress.go:102 | io-in-loop: each run asks Docker Hub for the base image of WP-CLI when it is not in the local image store, as on GitHub (about 39 requests per check); one refused request makes the check red | fixed in 816f734 (red: no download of the base image before the first start) |
| F-29 | Medium | medium | no | security | cmd/sitecheck/wordpress.go:87 | insecure-default: the test for a way out runs only in the container `wordpress`; a way out of only the WP-CLI container, which also loads WordPress on the export, is not noticed | rejected: both containers have only one network, and it is closed (`testsites/core/compose.yaml:65` "networks: [copy]", `:92` "internal: true"); no site, tool, or export changes that |
| F-30 | Medium | high | no | security | cmd/sitecheck/wordpress/values.php:102 | injection: a table name from the export goes into the SQL text without backticks; a table such as `wp_form-data` gives an SQL error, `readable values` is not measured, and `php log` fails falsely | fixed in 816f734 (red: "readable values" not measured, "php log" failed) |
| F-31 | Low | high | no | data/API contract, documentation quality | cmd/sitecheck/main.go:63 | contract-undocumented: exit code 2 also means that the containers could not be removed, and an unreadable list or export gives no report; no document says so | fixed in 816f734 |
| F-32 | Low | high | no | data/API contract, spec/intent | cmd/sitecheck/main.go:143 | contract-undocumented: `not measured: common words:` names no count and no check of the contract | fixed in 816f734 |
| F-33 | Low | medium | no | data/API contract | cmd/sitecheck/checks.go:121 | contract-undocumented: a comment says that `harmless.json` can be empty, but a full run then ends with exit code 2 | fixed in 816f734 (the comment and the README; an AC test needs an empty list to be allowed) |
| F-34 | Low | high | no | simplicity | scripts/sites.sh:44 | unneeded-code: `make sites` downloads the images of phpMyAdmin and Adminer, which `sitecheck` never starts | fixed in 816f734 |
| F-35 | Low | medium | no | simplicity | cmd/sitecheck/lists.go:140 | duplicate-logic: the table prefix is written out, although a constant holds it | fixed in 816f734 |
| F-36 | Low | high | no | security | cmd/sitecheck/docker.go:178 | injection: a line `\! <command>` in an export runs a shell command in the database container | fixed in 816f734 (red: a line `\! kill` stopped the client) |
| F-37 | Low | high | no | security | cmd/sitecheck/main.go:157 | sensitive-data-exposure: after SIGKILL the containers keep running with both exports, and no document says how to find them | fixed in 816f734 |
| F-38 | Low | high | no | documentation quality | testsites/README.md:102 | doc-wrong: after a red run, the last line is the error of `make` | fixed in 816f734 |
| F-39 | Low | high | no | documentation quality | testsites/README.md:384 | doc-wrong: the search misses calls such as `wp_set_object_terms(` and `wp_set_password(` | fixed in 816f734 |
| F-40 | Low | high | no | documentation quality | testsites/README.md:38 | doc-missing: `make sites-test` and `make sites-build` need the internet at each run | fixed in 816f734 |
| F-41 | Low | high | no | documentation quality | cmd/sitecheck/main.go:30 | doc-wrong: the usage text leaves out that `-only planted` ends with 0 although the checks are not measured | fixed in 816f734 |
| F-42 | Low | high | no | documentation quality | testsites/README.md:302 | doc-wrong: the lists also name terms and a link by ID | fixed in 816f734 |
| F-43 | Low | high | no | documentation quality | testsites/README.md:460 | doc-missing: the list of what a new version can break leaves out other texts of WordPress and all of the export tools | fixed in 816f734 |
| F-44 | Low | high | no | documentation quality | testsites/README.md:442 | doc-missing: the list of files to commit leaves out `cmd/sitecheck/` | fixed in 816f734 |
| F-45 | Low | high | no | documentation quality | testsites/README.md:316 | doc-missing: a change of `wp-config.php`, `web-export.php`, or `form.php` also needs a new build | fixed in 816f734 |
| F-46 | Low | medium | no | documentation quality | testsites/README.md:67 | doc-unclear: two examples give the same value once with and once without an open mark | fixed in 816f734 |
| F-47 | Low | medium | no | documentation quality | testsites/README.md:31 | doc-unclear: paths start in three different folders | fixed in 816f734 |
| F-48 | Low | medium | no | documentation quality | .github/dependabot.yml:2 | doc-wrong: `govulncheck` and the Go version also change by hand | fixed in 816f734 |
| F-49 | Low | medium | no | spec/intent | cmd/sitecheck/database.go:222 | constitution-break: the output holds user IDs, post IDs, and PHP file names; for real exports, the constitution allows only counts, table names, and column names (a decision for M-009) | listed |
| F-50 | Low | high | no | correctness | cmd/sitecheck/wordpress/read.php:37 | edge-path: broken block settings in the option `widget_block` are not found, because `blocks` reads only posts, as the spec says; M-008 changes a value there | listed |
| F-51 | Low | low | no | correctness | testsites/core/planted.json:719 | edge-path: a replacement from the same documentation ranges can match a planted IP address; M-004 chooses the ranges | listed |
| F-52 | Low | medium | no | security | cmd/sitecheck/testdata/marks/planted.json:19 | sensitive-data-exposure: the made-up phone number of the small test data is not from a range for fiction (in AC tests) | listed |
| F-53 | Low | low | no | security | cmd/sitecheck/wordpress/way-out.php:20 | insecure-default: an outside answer to a name lookup alone does not count as a way out | listed (+36 more Low) |
| F-54 | Low | medium | no | spec/intent, security, data/API contract | testsites/core/secrets-mariadb.json:359 | missing-ac-test: no test needs all recorded secrets, so the two request keys or a half of a pair can leave the lists unnoticed | fixed in 816f734 (test only; red on a weakened version) |
| F-55 | Low | medium | no | documentation quality | testsites/README.md:183 | doc-unclear: the file name part `wp-cli` for `wp db export`, the tools of each build, the escapes of JSON itself, a version in `written_forms_test.go`, and two comments of `search_test.go` | fixed in 816f734 |
| F-56 | Medium | high | no | correctness | testsites/core/planted.json:1389 | edge-path: the exports hold plain MD5 hashes of a planted email and a planted IP address, and no list names them, so a copy that keeps the hashes gets a false zero | fixed in 816f734 (red: 144 values stay with and without the hash) |
| F-57 | Medium | high | no | test quality | testsites/core/fill/users.php:20 | missing-ac-test: `users.display_name`, `links.link_name`, and `links.link_description` hold no value of their own, so a rule of M-003 or M-004 that misses them stays green | fixed in 816f734 (red: no own value in three columns) |
| F-58 | Medium | medium | no | test quality | testsites/core/fill/comments.php:34 | missing-ac-test: the surname of a commenter is no value of its own, so a name that is replaced only in part counts as gone | fixed in 816f734 (red: 24 of 32 cases) |
| F-59 | Medium | medium | no | test quality | testsites/core/fill/comments.php:47 | missing-ac-test: nothing checks that the comments are waiting, spam, and in the trash | fixed in 816f734 (test only; red on a weakened version) |
| F-60 | Low | medium | no | test quality | testsites/core/fill/posts.php:163 | missing-ac-test: the harmless words in the addresses of the posts 17 and 19 are in no list | fixed in 816f734 (red: failed checks: 0 for both addresses) |
| F-61 | Low | high | no | test quality | testsites/core/names.txt:1 | missing-ac-test: no test compares `names.txt` with the exports | fixed in 816f734 (test only; red on a weakened version) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | `sitecheck -only planted` makes only the first count, without Docker, and says that the second one is not measured | The tests of the first count run in `make check`, without Docker | Test the first count only with Docker |
| D-16 | `sitecheck` starts the servers and the copy from the `compose.yaml` of the site folder | The versions are in one file, so an update of an image reaches the build and the check together | Image versions in the Go code |
| D-17 | A person updates the WP-CLI image by hand, as a step of the update guide; Dependabot proposes the other five images (replaces M-002.D-14 for this one image) | Dependabot cannot compare the tag `cli-3.0.1-php8.3`. The user chose it | The tag `cli-3.0.1`: Dependabot can compare it, but its PHP version can change |
| D-18 | A plain hash of a planted email or IP address is a planted value too (F-56) | One guess confirms an email, and a search of 4 seconds found the IP address | A known limit in the docs; the hash of a feed address stays out, because it gives no personal data |

## Not added

- A check that a unique value is really at each of its places in the list: a wrong place gives only a wrong place in the output.
- One line for all checks that are not measured for the same reason: only easier to read.

## Learnings

- M-003: the exports hold no binary cell (`0x...`) and no NUL byte, so only the old fixtures test these. `mysqldump` puts all rows of a table on one line; phpMyAdmin writes keys as `ALTER TABLE` at the end and no `DROP TABLE`. The tool must keep the last comment line of a dump, because `sitecheck` finds a cut dump by it. A value that the server cuts is a failed `import`.
- M-003 to M-008: `readable values` fails when a serialized or JSON value becomes an empty text, so a rule deletes the row or writes an empty list. When the address of a post changes, the links to it in other texts must change too. Replacements must not come from the address ranges of the planted IP addresses (F-51).
- M-004: these places can hold personal data or secrets, but are not in the site: options `moderation_keys`, `recovery_mode_auth_key`, `recovery_mode_auth_salt`, `secret_key`, `delete_blog_hash`; postmeta `_source_url`; usermeta `aim`, `yim`, `icq`, `msn`, `wporg_favorites`. The names of cached options hold a hash of an IP address: delete these rows. The key of a scheduled task is a hash of its arguments: make it again from the new ones.
- M-005: planted values also hold names in the form of addresses and file names, without accents (`media.file_name`, `post.old_slug.name`, `post.private.slug`, `term.slug`, `comment.approved.surname_plain`). The known values must also search this form. M-008: `blocks` does not look at the option `widget_block` (F-50).
- M-009: a part of a `sitecheck` run stops after 5 minutes, too short for 3.5 GB. From about 1,400 unique values on, the search falls to about 3 MB per second (F-27). An unchanged export whose values the server already changes makes `import` red. The output holds IDs of rows and file names of PHP code, and the constitution allows only counts, table names, and column names (F-49).
