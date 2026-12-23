---
id: R-020
title: runs of the corrected recipes, a network without HTTPS, and a new domain that contains the old one
date: 2026-12-23
---

## Summary

The review of Q-014 found commands of `docs/recipes.md` and `docs/plugin-guide.md` that were wrong or missing in some cases. Fix round 1 ran the corrected commands on 2026-12-23. This file adds to [R-019](R-019-recipe-and-pack-guide-runs.md) and replaces no finding of it.

- A failed later run leaves the `out.sql` of the earlier run unchanged. So a missing `out.sql` shows only that a first run failed; `&& echo "The run is complete."` after the command is right for each run.
- For a network on `https://` and a local web server without it, one `wp search-replace https://<domain> http://<domain> --all-tables-with-prefix` per domain of the network changes every address, also in JSON.
- When the new domain contains the old one, `wp db search <old-domain>` counts each correct place too, and a second replace changes the places again: WP-CLI then no longer finds the network. A search with `--regex` counts only the places that are left.
- `mkdir -p -m 700` does not change the mode of a folder that exists already; `chmod 700` after it does.

## Setup

Made-up data only. The binary was built from the branch at 02c35ac (the
fix changes no Go code). WordPress 7.2, WP-CLI 3.0.1 (release phar, its
SHA-512 compared), PHP 8.4, MariaDB 11.8, DDEV 1.25.6, one throwaway
project `q014-fix1`, deleted afterwards. The sites had no plugins.

## F-02: the line `The run is complete.`

Each of the 8 `wanonymizer anonymize` commands of the two pages, cut from
the pages, ran in zsh with a temporary home, 4 times. The failure was an
`UPDATE` statement in the dump.

| Run | Exit | Prints the line | Output file |
|---|---|---|---|
| first, fails | 1 | no | none |
| first, works | 0 | yes | new |
| later, fails | 1 | no | the earlier one, unchanged |
| later, works | 0 | yes | new |

All 8 commands gave this same result. A config with an unknown rule, over
an earlier output, also gave exit 1, no line, and the earlier output
unchanged.

## F-03: the example of the guide with its new names

The 6 `wanonymizer` and `grep` commands of steps 1 to 7 of the first part,
cut from the page, ran in order in a folder with `example.sql` (the
made-up dump of the page) and a `dump.sql` with other names in it.

- Step 1 and step 5 printed `The run is complete.`; steps 2 and 3 printed
  the rows that the page shows, with other replacement values.
- With `customer: fullname`, step 5 failed with the error that the page
  shows.
- Step 6: the `grep` for the made-up values printed nothing. The report
  had the `ruled table` and `table of keys` lines of the page.
- Step 7 ran on `dump.sql` and wrote `out.sql` and `report.txt`.
- The checksums of `dump.sql` and `example.sql` were the same at the end.
- Not run: the `php -r` line and the search of the plugin's code, which
  did not change.

## F-04: `https://` to `http://` on a network

Two source networks at `https://acme.test`, one with subdomains and one
with folders, each with a main site, a site `team`, and a third site with
the domain `mapped-shop.test`. An option and a plugin table held
`https://` links, also in JSON with `\/`. Export, run of the tool, import,
steps 5 and 6 of the recipe, then this command, cut from the page:

    wp site list --field=domain | sort -u | xargs -t -I % wp search-replace https://% http://% --all-tables-with-prefix

| | Subdomains (`sub.test`) | Folders (`dir.test`) |
|---|---|---|
| Step 5, the domain | 26 replacements | 26 replacements |
| Step 6, the mapped domain | 3 | 3 |
| Commands that `xargs` ran | 3: `sub.test`, `team.sub.test`, `third.sub.test` | 2: `dir.test`, `third.dir.test` |
| Their replacements | 11, 3, 3 | 19, 2 |
| `wp site list` after it | 3 addresses with `http://` | 3 addresses with `http://` |
| Old domain left | 0 | 0 |
| Login with the new password, network admin | 302, 200 | 302, 200 |

An earlier run of the same steps, with `--format=count` added, also
searched for `https://` with the new domain: 0 matches on both networks,
the JSON links included. Each of the three sites answered 200 over HTTP.
The third site was mapped by a change of `wp_blogs`, `siteurl`, and
`home`, with no `sunrise.php`.

## F-06: a new domain that contains the old one

On the folder network, `acme.test` as the old domain.

| New domain | Replaced | `wp db search acme.test` | Search of the page | After one place was put back |
|---|---|---|---|---|
| `acme.test.local` | 26 | 27 matches, all correct places | `acme\.test(?!\.local)`: 0 | 1, that place |
| `local.acme.test` | 26 | 27 matches, all correct places | `(?<!local\.)acme\.test`: 0 | 1, that place |

A second run of `wp search-replace` changed the places again:
`acme.test.local.local` and `local.local.acme.test` in `wp_blogs`. After
it, `wp site list` stopped with "Site 'acme.test.local/' not found.
Verify DOMAIN_CURRENT_SITE matches an existing site". A new import and
`DOMAIN_CURRENT_SITE` set to the live domain gave a clean start.

The page was not opened in this state: the test web server had no host
for that name. The single-site command with full URLs was not run twice.

## F-08: the mode of a folder that exists

With umask 022 and a folder made before with mode 755:

| Command | macOS | Linux (the container) |
|---|---|---|
| `mkdir -p -m 700 <folder>` | 755 | 755 |
| `mkdir -p <folder> && chmod 700 <folder>` | 700 | 700 |
| the same, folder not there before | 700 | 700 |
