---
id: R-019
title: runs of the recipes, the domain change of a network, and the steps for a new pack
date: 2026-12-23
---

## Summary

The build of Q-014 ran each command of `docs/recipes.md` and each step of `docs/plugin-guide.md` on 2026-12-23, on throwaway sites with made-up data. The two pages give what worked.

- Each of the six recipes worked from the export to a login. After the last step, a copy sent no email and no request to the live host.
- To move a network to another domain, `wp search-replace <old-domain> <new-domain> --all-tables-with-prefix`, with both domains without `https://`, then `wp config set DOMAIN_CURRENT_SITE <new-domain>`. Full URLs with `--network` leave `wp_blogs`, `wp_site`, and the tables of plugins on the live domain. This answers the part of B-103 on the page; the line of the run report on the domain is still wrong for a network.
- On a single site, `wp search-replace` without `--all-tables-with-prefix` leaves out the tables of most plugins.
- In a shop, `--strict` removes `_price` and `_stock`, as no rule names them, so the products of the copy have no price.
- Each new built-in pack makes two tests of `cmd/wanonymizer/base_file_runs_test.go` fail (B-106).

This file adds to [R-016](R-016-restored-copy-off-switches.md), [R-017](R-017-restored-copy-off-switches-runs.md), and [R-018](R-018-restored-copy-network-and-must-use-runs.md): it runs the `wp search-replace --network` that R-018 lists as not run. It replaces no finding of them.

## Setup

- WordPress 7.2, WP-CLI 3.0.1 (the release phar, its SHA-512 compared), PHP 8.4.28, MariaDB 11.8 (DDEV image 1.25.6), nginx of DDEV with one folder per host name.
- WooCommerce 11.4.1, WooCommerce Stripe Gateway 11.3.0, WooCommerce PayPal Payments 4.2.3, from wordpress.org. HPOS on.
- Two made-up plugins. Acme Repairs: a table of its own, an option, a user meta key, an hourly event that sends an email, and a `wp_remote_post()` to the live host on each `init`. Acme Pay: a direct cURL request to the live host on each `init`.
- One DDEV project, `q014-lab`, type `php`, settings management off, so each site had a plain `wp-config.php` with no `WP_HOME` or `WP_SITEURL`. Each site had a folder, a host name, and a database of its own. The live host resolved to the same container, so its access log showed every request that a copy sent to it. Mailpit showed the emails.
- The binary was built from the branch (commit a6d7430): the Linux one ran in the container ("on the server"), the macOS one on the host ("on your machine").

## Cases

Each copy: blank WordPress files and `wp-config.php` with no installer run, steps 1 and 2 of `docs/restored-copy.md` (the PHP file cut from the page itself), import, plugin and theme files, plugin list, deactivation, domain, password, then a page load, `wp-cron.php`, a login, and wp-admin.

1. Local developer copy: export in the container, dump copied to the host, run on the host. 12 replacements of the domain, 0 matches of the old domain left. Login 302, wp-admin 200. 0 requests to the live host, 0 emails.
2. Run on the server: export, run, report, `rm` in the container. The same end result.
3. Multisite: a subdomain network and a folder network, two sites each, both plugins active on the whole network. See the next section. After the steps: both sites 200, `wp-cron.php` of the second site 200, login 302, network admin 200, 0 requests to the live host, 0 emails. A rule removed 8 rows of `wp_sitemeta`.
4. Shop: run on the server. 2 orders (a customer and a guest), a tax rate with an exact postcode. The report: `addresses whose postcode or city a tax or shipping rule kept: 8`, and the lines on order dates and gateway IDs. After the steps, the Stripe settings had empty keys, the order screens opened with `1 Example Street`, and a due scheduled action stayed pending. 0 requests, 0 emails. 2 matches of the old domain left: `apple_pay_verified_domain` in the Stripe settings (no scheme) and a `file://` path in `wp_wc_product_download_directories`.
5. Custom plugin: a first run, a config for Acme Repairs, a second run with `--config`, then the steps. The plugin's table went from `swept table` to `ruled table`, its two keys left the keys without a rule, and no made-up value was in the output.
6. `--strict`: a `datetime` column `acme_slot` with a `UNIQUE` key in `wp_users` stopped the run, exit 1, no output file. With `acme_slot: keep` in a config, the run and the import worked. The copy lacked the plugin's option, its user meta, and its rows. `ALTER TABLE wp_users DROP COLUMN acme_slot` after the import worked.
   In the shop, `--strict` removed 18 product and order meta keys without a rule, `_price`, `_regular_price`, `_stock`, and `_stock_status` among them: the product had no price in the copy. With `keep` rules for `_price`, `_regular_price`, and `_stock_status`, it had its price again.

## Domain of a network

Each command ran on a fresh import, with `--skip-plugins --skip-themes`. "Left" counts the old domain in a dump of the copy.

| Command | Subdomain network | Folder network |
|---|---|---|
| `wp search-replace https://<old> https://<new> --network` (the old page) | 11 changes, 19 left: `wp_blogs`, `wp_site`, the whole second site, the plugin tables | 19 changes, 10 left: `wp_blogs`, `wp_site`, the plugin tables, a setting without a scheme. The copy gives 500 |
| `wp search-replace <old> <new> --network` | 25 changes, 2 left: the plugin tables | not run |
| `wp search-replace <old> <new> --all-tables-with-prefix` | 27 changes, 0 left | 27 changes, 0 matches |
| the same with `--network` added | the same 27 changes, 0 left | not run |

- The second site of the subdomain network had `http://` in `siteurl` and `https://` in its content. The command with bare domains changes both.
- After the command, `wp site list` stops: "Site '<old>/' not found. Verify DOMAIN_CURRENT_SITE matches an existing site". `wp config set DOMAIN_CURRENT_SITE <new>` works at that point.
- A site with a domain of its own (mapped in the dump): a second `wp search-replace` with that domain, after the constant, works.
- `https` to `http` on the copy: one command per site address, as `https://<new>` does not match `https://team.<new>`. Works. Not in the page.
- A blank network needs no installer: the constants in `wp-config.php` and the import are enough.
- WP-CLI's help says: tables without a primary key are skipped, primary key values are not changed, and the JSON form with `\/` is replaced too.

## Old docs that did not work as they said

- `docs/restored-copy.md`, "On a network, add `--network`": see the table. Corrected.
- `docs/restored-copy.md`, `wp search-replace <old-url> <new-url>` on a single site: leaves the tables of plugins that are not registered in `$wpdb`. Corrected with `--all-tables-with-prefix`.
- `docs/packs.md`, "The always list", and the domain line of the program's report give the same command without `--all-tables-with-prefix`. Not changed (the report line is B-103).

## Steps for a new pack

A made-up pack for Acme Repairs, in temporary worktrees at a6d7430.

- Without the line in `packs/packs.go`: `pack acme-repairs.yaml: not in the load order of the built-in packs`, exit 1.
- With the pack, its line, and the test: the new test passes. It fails for each of the 12 rules set to `keep`, and for `email`, `phone`, and `notify.email` deleted.
- `go test -short ./...`: two tests fail, `TestAFileRunWritesTheOutputsOfTheRecordedBase` and `TestAGzipFileOrAnOutputFileWritesTheOutputsOfTheRecordedBase` (`base_file_runs_test.go`): the line that names every pack differs from `testdata/m011-base.tar.gz`, in `stderr.txt` and `report.json` only. So the CI of a pull request with a new pack is red until these tests allow a new pack name.
- `make fmt vet lint tidy build deps`: passes. `make test-race`: only the same two tests fail (`cmd/wanonymizer` took 510 s). `make test-memory` was not run with the new pack.

## Not run

- `scp` and `ssh` to a real server: the files were copied with `docker cp` and `cp`.
- The paid extensions (Subscriptions, Memberships, Bookings) and any other gateway.
- A copy on a machine whose web server is Apache, and a network with a port in its domain.
- The pull request itself, and the issue form on GitHub.
