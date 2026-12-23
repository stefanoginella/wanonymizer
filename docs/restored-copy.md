# A restored copy

This page tells what to know when you import the output into a site: how
to turn off email, scheduled tasks, and payments before the copy starts,
how to move the copy to another domain, and how to log in.

## Turn off email, scheduled tasks, and payments

The output holds the site's scheduled tasks, its list of active plugins,
and the settings of the plugins that the tool has no rules for. So a
copy that starts can run a task that is due, send email, or call a
payment service with a key that is still in its settings.

Do the three steps below before you open a page of the copy, and before
the first `wp` command that loads WordPress, such as `wp search-replace`
or `wp user list`. `wp db import` does not load WordPress, so you can run
it before or after steps 1 and 2. The order matters because the output
keeps the live domain (see [The site domain](#the-site-domain)): without
these lines, a `wp` command or a page load can send a request to the
live site.

1. In the copy's `wp-config.php`, add two lines above the line that says
   "That's all, stop editing!". If the file already sets one of the two
   constants, change that line instead.

   ```php
   define( 'DISABLE_WP_CRON', true );
   define( 'WP_HTTP_BLOCK_EXTERNAL', true );
   ```

   The first line stops the start of scheduled tasks on a page load. The
   second one blocks the requests that WordPress and its plugins send to
   other hosts through WordPress, also those that install or update a
   plugin.

2. Make the file `wp-content/mu-plugins/local-copy.php`, and the folder
   `mu-plugins` if it is not there. WordPress loads each PHP file of this
   folder by itself.

   ```php
   <?php
   // Turns off email and scheduled tasks on this copy of the site.
   add_filter( 'pre_wp_mail', '__return_false', PHP_INT_MAX );
   add_filter( 'pre_get_ready_cron_jobs', '__return_empty_array', PHP_INT_MAX );
   add_action( 'init', function () {
   	if ( class_exists( 'ActionScheduler' ) ) {
   		remove_action( 'action_scheduler_run_queue', array( ActionScheduler::runner(), 'run' ) );
   	}
   } );
   ```

   The first filter stops the email that WordPress sends. The second one
   stops WP-Cron, also when something requests `wp-cron.php`. The last
   part stops Action Scheduler, which runs the tasks of WooCommerce and
   other plugins, also without WP-Cron.

3. After the import, list the active plugins, and turn off each payment
   plugin. The same command turns off a plugin that sends email through
   a service of its own. `--skip-plugins` keeps the code of the plugins
   from running.

   ```sh
   wp plugin list --status=active --fields=name,title --skip-plugins
   wp plugin deactivate <plugin> --skip-plugins
   ```

   On a network, add `--network` for a plugin that is active on the whole
   network.

To turn a part on again, remove its lines, or run
`wp plugin activate <plugin>`. The tasks that are due then run at the
next page load.

These lines do not stop everything:

- Email: a plugin that replaces the `wp_mail()` function of WordPress, or
  that calls PHP's `mail()` or an email service itself, can still send.
- Scheduled tasks: a task that you start yourself still runs, such as
  with `wp cron event run <hook>` or `wp action-scheduler run`. So does a
  plugin's own way to run tasks that uses neither WP-Cron nor Action
  Scheduler.
- Payments and other requests: a plugin that stays active can still send
  requests with PHP's cURL functions, and its JavaScript can send them
  from the browser. `WP_HTTP_BLOCK_EXTERNAL` also lets requests to the
  host in `siteurl` through, which is the live site until you change the
  domain.

We tried these steps on 2026-12-23 on a test site with WordPress 7.2,
WooCommerce 11.4.1 with Action Scheduler 4.2.0, WP-CLI 3.0.1, and PHP
8.4. The payment plugins were WooCommerce Stripe Gateway 11.3.0 and
WooCommerce PayPal Payments 4.2.3.

## The site domain

The site's domain stays everywhere: in `siteurl` and `home`, in each
`guid`, in the links inside content and settings, and in the domains of
a network (blogs, site, signups, `source_domain`). A domain usually
names the business, not a person; if it names a person, that stays in
the copy. The sweep keeps the domain in links too, but it replaces each
email address at the site's domain, such as a staff mailbox, and a site
address written as a public IP address, such as `http://8.8.8.8/`.
To run the copy on a local address, change the domain after
the import with WP-CLI, which also fixes serialized values. First
[turn off email, scheduled tasks, and payments](#turn-off-email-scheduled-tasks-and-payments),
as this command loads WordPress:

```sh
wp search-replace <old-url> <new-url>
```

On a network, add `--network`.

An entry of the always list of a project config that is a word of the
domain, such as a brand, is replaced in the domain too, so the copy
gets a domain that does not exist (see
[The project config](usage.md#the-project-config)). `wp search-replace` stays
the way to move the copy to another domain.

## Logging in after an import

No password of the dump works in the output: every `user_pass` of a
users table that the rules cover holds one fixed value that matches no
password, and with `--prefix`, the sweep empties the `user_pass` of a
users table of another prefix, which matches no password either. This
holds while the built-in users rules apply. A project config that
takes the users table whole drops them: with `action: keep`, its logins,
emails, and password hashes stay as they are, so the old passwords
work in the copy, and with `action: sweep`, or a suffix such as
`wp_users`, the sweep reads them in place of the rules (see
[docs/packs.md](packs.md#taking-a-built-in-table-whole)).
After the import, find a user's ID and its new login, then set a
password for it with WP-CLI. Both commands load WordPress, and the
second one sends an email to the user's new address, so first
[turn off email, scheduled tasks, and payments](#turn-off-email-scheduled-tasks-and-payments):

```sh
wp user list --fields=ID,user_login,user_email,roles
wp user update <ID> --user_pass=<new>
```

Then log in to wp-admin with that user's new login or email and the new
password. With the built-in users rules, neither the output nor the
report holds a working login password.
