---
id: R-017
title: restored copy off switches, tried on a test site
date: 2026-12-23
---

## Summary

[R-016](R-016-restored-copy-off-switches.md) took its lines from source code and ran none of them. The build of Q-013 ran them on 2026-12-23 on a throwaway DDEV site: WordPress 7.2, WooCommerce 11.4.1, Action Scheduler 4.2.0, WP-CLI 3.0.1, PHP 8.4.28, MariaDB 11.8, Stripe Gateway 11.3.0, PayPal Payments 4.2.3. The database was an output of the tool, made from a dump of the test site, and a local listener stood for the live site. Every line of R-016 that was run works as it says. `docs/restored-copy.md` gives the lines that worked.

This file replaces one finding of R-016: `## Summary`, "Order", which says that a `wp` command can start WP-Cron on the live site. The command does send a request to `wp-cron.php` of the `siteurl` host, but the request carries the lock value of the copy, and `wp-cron.php` runs no event for a lock value that is not its own. So the live site gets a request, but runs no task from it. The other findings of R-016 stay true.

Not run, so still from source only: the plugins Mailgun, FluentSMTP, and Postmark; `wp cron event run --all`; the 60-second limit of Action Scheduler; the filter `action_scheduler_allow_async_request_runner`; `wp config set`; whether a disabled gateway can still charge through a saved token.

## Findings

| Line | Without it | With it |
|---|---|---|
| `pre_wp_mail` filter | `wp_mail()` returns true, 1 mail in Mailpit | returns false, no new mail |
| `DISABLE_WP_CRON` alone | one page load runs the due event and the due scheduled action | a page load runs nothing; a request to `wp-cron.php` still runs both |
| `pre_get_ready_cron_jobs` filter | as above | a page load and `wp-cron.php` run nothing, also without the constant; `wp cron event run --due-now` runs 0 events |
| `remove_action` for Action Scheduler, WP-Cron off by the constant | one `admin-ajax.php` request by a visitor who is not logged in runs the due action | the action stays `pending` after `admin-ajax.php` and `/wp-admin/` requests; the same without the constant |
| `WP_HTTP_BLOCK_EXTERNAL` | `wp_remote_get()` to an outside host gives 200 | "User has blocked requests through HTTP"; the `siteurl` host still gives 200 |
| `wp plugin deactivate <plugin> --skip-plugins`, before any page load | Stripe and PayPal active | both inactive |
| `wp wc payment_gateway update cod --enabled=false --user=1` | enabled | disabled; 401 without `--user`; `wp wc` does not exist with `--skip-plugins` |
| `wp user update <ID> --user_pass=` under the mail filter | sends a "Password Changed" email to the user's new address | no email |

Order, with `siteurl` at the listener:

- With no lines, `wp option get`, `wp plugin deactivate --skip-plugins`, `wp user list`, `wp user update`, and `wp search-replace` each sent `POST /wp-cron.php` to the listener. `wp db import`, `wp db query`, and `wp config get` sent nothing.
- With the two constants, none of these commands sent anything, but an admin request still sent Action Scheduler's own request to the listener.
- With all lines, neither the commands nor page and admin requests sent anything.

Not stopped, seen in runs: a direct `mail()`, a plugin that replaces `wp_mail()`, direct cURL, `wp cron event run <hook>`, and `wp action-scheduler run`.

A plugin that is active on the whole network needs `--network` in `wp plugin deactivate`.

DDEV's own `wp-config.php` sets `WP_HOME` and `WP_SITEURL`, which hides the `siteurl` of the database: a test of the order needs a plain `wp-config.php`.
