---
id: R-016
title: restored copy off switches
date: 2026-12-23
---

## Summary

Question: which exact lines stop a WordPress site that runs on a restored database from sending email, running scheduled tasks, and taking payments, and what do they not stop? Read on 2026-12-23 from the source of WordPress 7.2, WooCommerce 11.4.1 (it bundles Action Scheduler 4.2.0), and WP-CLI. **Nothing was run**: test each line on a throwaway site before a doc gives it.

- Email: the filter `pre_wp_mail` (since WordPress 5.7.0) stops core's `wp_mail()`. A plugin that replaces `wp_mail()` or calls an email service itself can still send.
- Scheduled tasks: `DISABLE_WP_CRON` stops only the start of WP-Cron on a page load. `pre_get_ready_cron_jobs` (since 5.1.0) also empties a call of `wp-cron.php`. Action Scheduler runs without WP-Cron, from admin requests, until its queue action is removed.
- Payments: `WP_HTTP_BLOCK_EXTERNAL` blocks the WordPress HTTP API, but not direct cURL, a gateway's own SDK, or JavaScript in the browser. `wp plugin deactivate` turns a payment plugin off before the first page load.
- Order: these lines must be in place before the first `wp` command that loads WordPress and before the first page load. The output keeps the live domain in `siteurl`, `WP_HTTP_BLOCK_EXTERNAL` lets requests to the `siteurl` host through, and a `wp` command can start WP-Cron on that host, so on the live site.

## Findings

### Candidate lines

In `wp-config.php`, above the line "That's all, stop editing":

```php
define( 'DISABLE_WP_CRON', true );
define( 'WP_HTTP_BLOCK_EXTERNAL', true );
```

In `wp-content/mu-plugins/local-copy.php`:

```php
<?php
add_filter( 'pre_wp_mail', '__return_false', PHP_INT_MAX );
add_filter( 'pre_get_ready_cron_jobs', '__return_empty_array' );
add_action( 'init', function () {
	if ( class_exists( 'ActionScheduler' ) ) {
		remove_action( 'action_scheduler_run_queue', array( ActionScheduler::runner(), 'run' ) );
	}
}, 10 );
```

### Email

- Any value but null from `pre_wp_mail` ends core's `wp_mail()`. With `false`, the caller sees a failed send; with `true`, a sent one.
- Not stopped: a plugin that replaces the pluggable `wp_mail()` and does not apply the filter (Mailgun 2.2.3 does not; FluentSMTP and Postmark 1.19.1 do); a direct call of PHPMailer, SMTP, `mail()`, or an email service's API; a plugin that sends from its own, earlier `pre_wp_mail` callback.
- Must-use plugins load before plugins and before `pluggable.php`.

### Scheduled tasks

- With `DISABLE_WP_CRON`, a server cron job that calls `wp-cron.php` and `wp cron event run` still run events. The version that added the constant was not checked.
- An empty array from `pre_get_ready_cron_jobs` also empties `wp-cron.php` and `wp cron event run --due-now`, but not `wp cron event run <hook>` or `--all`.
- Action Scheduler sends an async request at the end of admin and admin-ajax requests, at most once in 60 seconds. The filter `action_scheduler_allow_async_request_runner` stops only that way. The `remove_action` above, the code of WooCommerce's `action-scheduler-disable-default-runner`, stops both ways, as the async runner needs that action. `wp action-scheduler run` and a single action started by hand still run.

### Payments and outgoing requests

- `WP_HTTP_BLOCK_EXTERNAL` blocks requests through `WP_Http` to each host but `localhost`, the host of `siteurl`, and the hosts of `WP_ACCESSIBLE_HOSTS` (a comma list, with `*` as a wildcard).
- Not blocked: direct cURL and sockets, an SDK with a transport of its own, SMTP, JavaScript in the browser, and incoming requests.
- WooCommerce gateways, with the ID of a user who can manage WooCommerce (without it, the answer is a 401 error):

  ```sh
  wp user list --role=administrator --fields=ID
  wp wc payment_gateway list --user=<ID>
  wp wc payment_gateway update <gateway_id> --enabled=false --user=<ID>
  ```

- `wp plugin deactivate <plugin>` needs no web request, but it loads WordPress and the other plugins. With `--skip-plugins`, no plugin code is loaded, the command still changes the real list of active plugins, the plugin's own deactivation code does not run, and must-use plugins still load. `wp wc` commands cannot use `--skip-plugins`.
- Not checked: whether a disabled gateway can still charge, capture, or refund through saved tokens or order actions.

### Order

- `init` runs `wp_cron`, and WP-CLI loads WordPress for most commands, `wp search-replace` included, so a command can send a cron request to the host of `siteurl`. This comes from the code and was not run.
- `wp config set DISABLE_WP_CRON true --raw` writes a constant.

## Sources

Read on 2026-12-23.

- WordPress 7.2 (2026-12-08), `wordpress-develop`: `src/wp-includes/pluggable.php`, `cron.php`, `class-wp-http.php`, `default-filters.php`, `src/wp-cron.php`, `src/wp-settings.php`; https://developer.wordpress.org/reference/hooks/pre_wp_mail/ and https://developer.wordpress.org/apis/wp-config-php/
- Action Scheduler 4.2.0 (2026-09-16): `classes/ActionScheduler_QueueRunner.php`, `ActionScheduler_AsyncRequest_QueueRunner.php`; https://github.com/woocommerce/action-scheduler-disable-default-runner (last push 2019-10-15); https://actionscheduler.org/wp-cli/
- WooCommerce 11.4.1 (2026-12-17): `includes/cli/class-wc-cli-runner.php`, `class-wc-cli-rest-command.php`, `includes/rest-api/Controllers/Version2/class-wc-rest-payment-gateways-v2-controller.php`; https://developer.woocommerce.com/docs/wc-cli/wc-cli-commands/wc-payment-gateway/ and https://developer.woocommerce.com/docs/wc-cli/cli-faq/
- WP-CLI, main branch: `php/WP_CLI/Runner.php`, `cron-command` `src/Cron_Event_Command.php`; https://developer.wordpress.org/cli/commands/plugin/deactivate/ and https://developer.wordpress.org/cli/commands/config/set/
- https://plugins.svn.wordpress.org/ trunk: `mailgun`, `fluent-smtp`, `postmark-approved-wordpress-plugin`
