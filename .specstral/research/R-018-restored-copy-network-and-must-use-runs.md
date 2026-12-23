---
id: R-018
title: restored copy runs on a network, without plugin files, and with must-use plugins
date: 2026-12-23
---

## Summary

The review of Q-013 found cases that [R-017](R-017-restored-copy-off-switches-runs.md) does not hold: a multisite network, a blank site without the plugin files, and code that WP-CLI's `--skip-plugins` does not stop. Its verifiers and fix rounds ran them on 2026-12-23 on throwaway sites: WordPress 7.2, WP-CLI 3.0.1, PHP 8.4 (the case without plugin files first on PHP 8.3), MariaDB 11.8, small test plugins, and a listener in place of the outside services. This file adds to R-016 and R-017, and replaces no finding of them. `docs/restored-copy.md` gives the result.

- On a network, `wp plugin list --status=active` leaves out the plugins that are active on the whole network (status `active-network`) and those of the other sites.
- `wp plugin list` and `wp plugin deactivate` see only plugins whose files are there. A plugin whose files come later is still active in the option `active_plugins`.
- Must-use plugins, drop-ins, and the theme run in a `wp` command with `--skip-plugins`. `--skip-themes` stops the theme; only moving the file out of its folder stops the other two.

## Findings

### A network

- `--status=active,active-network` lists both kinds for the current site, and also works on a single site. `--network` changes nothing in the list.
- Every site: `wp site list --field=url` into `xargs`, with `--url=%` for each. On a single site, `wp site list` stops with "This is not a multisite installation".
- `wp plugin deactivate` needs `--network` for a plugin of the whole network, else it fails. For a plugin of another site it needs `--url`, else it says "already deactivated" and changes nothing there.
- A plugin can be active both ways. The list then shows only `active-network`, and the plugin stays active on the site after the `--network` command.
- On a blank network with a domain of its own, WP-CLI does not find the imported network until `DOMAIN_CURRENT_SITE` in `wp-config.php` is the live domain, which the imported tables hold.

### A blank site without the plugin files

- `wp plugin list` shows no row, and `wp plugin deactivate` ends with "No plugins deactivated", exit 1. `active_plugins` keeps the entry.
- When the files are copied in afterwards, the plugin runs at the next page load. `WP_HTTP_BLOCK_EXTERNAL` blocks its request through WordPress, but its cURL request goes out. With the files first and the deactivation next, it does not run.
- When an administrator opens the Plugins screen, WordPress removes each entry whose files are missing (`validate_active_plugins()`), not only the payment plugins.

### Code that `--skip-plugins` does not stop

| File | In the list command | On a page load | After it is moved out |
|---|---|---|---|
| a PHP file directly in `wp-content/mu-plugins/` | runs, not shown | runs | does not run |
| `object-cache.php`, `db.php`, `fatal-error-handler.php` in `wp-content/` | runs, not shown | runs | does not run |
| `advanced-cache.php` in `wp-content/`, with `WP_CACHE` | does not run, not shown | runs | does not run |
| `sunrise.php` in `wp-content/`, on a network with `SUNRISE` | runs, not shown | runs | does not run |
| `functions.php` of the active theme | runs; not with `--skip-themes` | runs | not tried |

- `wp plugin deactivate` ends with "could not be found" for a must-use plugin and for each drop-in that was tried (not `sunrise.php`).
- `--status=must-use` and `--status=dropin` list them, but the command also runs their code.
- A plugin in a subfolder of `mu-plugins` runs only through a loader file directly in the folder.
- When `sunrise.php` is moved out and `SUNRISE` stays set, each `wp` command prints PHP warnings but works.

### The whole page in order

- Blank single site, after the three steps: 4 page loads (`wp-cron.php` too) and 2 `wp` commands gave 0 requests and 0 mails. With all lines removed: 6 requests and 1 mail.
- Blank network, after the three steps: 0 requests and 0 mails. A request to `/shop/wp-cron.php` of the second site gave 404 on PHP's built-in server, so WP-Cron by URL was tested on the single site only.

Not run: `wp search-replace --network` (B-103), a network with a separate domain per site, and archived sites.
