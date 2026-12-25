# A restored copy

This page tells what to know when you import the output into a site: how
to turn off email, scheduled tasks, and payments before the copy starts,
how to move the copy to another domain, and how to log in.

## Turn off email, scheduled tasks, and payments

The output holds the site's scheduled tasks, its list of active plugins,
and the settings of the plugins that the tool has no rules for. So a
copy that starts can run a task that is due, send email, or call a
payment service with a key that is still in its settings.

Do the three steps below in this order, before you open a page of the
copy. Do steps 1 and 2 before the first `wp` command that loads
WordPress, such as those of step 3 or `wp user list`. The output keeps
the live domain (see [The site domain](#the-site-domain)): without the
lines of steps 1 and 2, a `wp` command or a page load can send a request
to the live site. `wp db import` does not load WordPress, so you can run
it before or after steps 1 and 2. Until step 3 is done, add
`--skip-plugins --skip-themes` to each `wp` command that loads
WordPress: a command without these flags runs the code of the active
plugins and of the theme.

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
   plugin. If the file sets `WP_ACCESSIBLE_HOSTS`, as a file from the
   real site can, remove that line: WordPress lets requests to the hosts
   in it through.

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

3. Import the output, and copy the files of the plugins and the theme
   that the copy needs. A payment plugin that the copy does not need can
   stay out. Two kinds of files of the real site run without being
   activated. Leave out those that the copy does not need, and check what
   the others do before you copy them:

   - must-use plugins: each PHP file directly in `wp-content/mu-plugins/`
     (keep your `local-copy.php` there);
   - drop-ins, directly in `wp-content/`: `object-cache.php`, `db.php`,
     `advanced-cache.php`, `fatal-error-handler.php`, and on a network
     `sunrise.php`.

   They can run on each page, and all but `advanced-cache.php` also in
   each `wp` command. The commands below do not list them or turn them
   off, and `--skip-plugins --skip-themes` does not stop them. One can
   call a payment service, or connect to the real site's cache or
   database server. To turn one off, move its file out of its folder.

   Then list the active plugins, and turn off each payment plugin. The
   same command turns off a plugin that sends email through a service of
   its own. The two flags keep the code of these plugins and of the theme
   from running in the command.

   ```sh
   wp plugin list --status=active,active-network --fields=name,title,status --skip-plugins --skip-themes
   wp plugin deactivate <plugin> --skip-plugins --skip-themes
   ```

   WP-CLI lists and turns off only the plugins whose files are there. A
   plugin whose files come later is still active, and runs at the next
   page load. So when you add plugin files later, do this step again
   before you open a page.

On a network, first set `DOMAIN_CURRENT_SITE` in `wp-config.php` to the
live domain, which the imported tables hold: with another domain, WP-CLI
does not find the network. Set it again when you change the domain. Then
use these commands in step 3. The first one lists the active plugins of
every site:

```sh
wp site list --field=url --skip-plugins --skip-themes | xargs -t -I % wp plugin list --status=active,active-network --fields=name,title,status --skip-plugins --skip-themes --url=%
wp plugin deactivate <plugin> --network --skip-plugins --skip-themes
wp plugin deactivate <plugin> --url=<site-url> --skip-plugins --skip-themes
```

The second one is for a plugin with the status `active-network`, which
is active on the whole network. The third one is for a plugin with the
status `active`, on the site that lists it. A plugin can be active in
both ways, and the list then shows only `active-network`. So run the
list again, until it shows no payment plugin and no plugin that sends
email through a service of its own.

To turn a part on again, remove its lines, or run
`wp plugin activate <plugin>`, on a network with the same `--network` or
`--url=<site-url>`. The tasks that are due then run at the next page
load.

These lines do not stop everything. In this list, a plugin is also a
must-use plugin, a drop-in, or the theme:

- Email: a plugin that replaces the `wp_mail()` function of WordPress, or
  that calls PHP's `mail()` or an email service itself, can still send.
- Scheduled tasks: a task that you start yourself still runs, such as
  with `wp cron event run <hook>` or `wp action-scheduler run`. So does a
  plugin's own way to run tasks that uses neither WP-Cron nor Action
  Scheduler.
- Payments and other requests: `WP_HTTP_BLOCK_EXTERNAL` blocks only the
  requests that go through WordPress. A plugin that stays active can
  still send others, such as with PHP's cURL functions, and its
  JavaScript can send them from the browser. The constant also lets
  requests through to the hosts in `WP_ACCESSIBLE_HOSTS`, and to the
  host in `siteurl`, which is the live site until you change the domain.

We tried these lines on 2026-12-23 on a test site with WordPress 7.2,
WooCommerce 11.4.1 with Action Scheduler 4.2.0, WP-CLI 3.0.1, and PHP
8.4. The payment plugins were WooCommerce Stripe Gateway 11.3.0 and
WooCommerce PayPal Payments 4.2.3. We then ran the three steps in order
on a blank site and on a blank network, with the same versions of
WordPress, WP-CLI, and PHP, with small test plugins in place of the
payment plugins, and with a test theme, must-use plugin, and drop-ins.

## The site domain

The site's domain stays everywhere: in `siteurl` and `home`, in each
`guid`, in the links inside content and settings, and in the domains of
a network (blogs, site, signups, `source_domain`). A domain usually
names the business, not a person; if it names a person, that stays in
the copy. The sweep keeps the domain in links too, but it replaces each
email address at the site's domain, such as a staff mailbox, and a site
address written as a public IP address, such as `http://8.8.8.8/`. It
also empties the [secrets in links](sweep.md#secrets-in-links), so a link
that needs its token no longer works in the copy.
To run the copy on a local address, change the domain after
the import with WP-CLI, which also fixes serialized values. First
[turn off email, scheduled tasks, and payments](#turn-off-email-scheduled-tasks-and-payments),
as this command loads WordPress:

```sh
wp search-replace <old-url> <new-url> --all-tables-with-prefix
```

Without `--all-tables-with-prefix`, WP-CLI leaves out the tables that
WordPress does not know, such as those of most plugins.

Run the command only once when the new domain contains the old one: with
`example.com.test` for `example.com`, a second run makes
`example.com.test.test`. This is true for a network too.

On a network, write the two domains without `https://`:

```sh
wp search-replace <old-domain> <new-domain> --all-tables-with-prefix
wp config set DOMAIN_CURRENT_SITE <new-domain>
```

The tables `wp_blogs` and `wp_site` hold the domain without `https://`,
and a site on a subdomain has another URL than the main site. A command
with full URLs leaves both on the live domain, also with `--network`, and
the copy does not open. The first command changes the domain
everywhere: in the two tables, in `siteurl` and `home` of every site, in
content, and in the tables of plugins. After it, a `wp` command that
loads WordPress does not find the network until the second command has
run. For a site of the network with a domain of its own, run the first
command again with that domain. The first command does not change
`https://` to `http://`: [Recipes](recipes.md#a-multisite-network) has
the command for a local web server without HTTPS, and all the steps for
a network.

We tried these commands on 2026-12-23 with WordPress 7.2 and WP-CLI
3.0.1, on a single site, on a network with subdomains, and on a network
with folders.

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
