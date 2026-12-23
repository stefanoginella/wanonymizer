# Recipes

This page gives the commands for six common cases, in order, from the
export of the real site to a copy that is safe to open:

- [A local developer copy](#a-local-developer-copy)
- [A run on the server](#a-run-on-the-server), so that the raw dump
  never leaves it
- [A multisite network](#a-multisite-network)
- [A shop](#a-shop)
- [A site with a custom plugin](#a-site-with-a-custom-plugin)
- [A run with `--strict`](#a-run-with---strict)

The first case holds every step in full. Each other case lists all its
steps in order too, and says which steps are those of the first case.

## What you need

- WP-CLI (the `wp` command) on the server and on your machine.
- wanonymizer on the machine where the run happens (see
  [Install](install.md)).
- On your machine, a local web server with PHP, and an empty database
  for the copy. The import replaces each table that the dump holds, so
  use a database that holds nothing you need.

Replace each part in `<...>` with your own value. `<site-folder>` is the
WordPress folder of the real site, the folder of its `wp-config.php`.
When a tool runs your local site in a container, such as DDEV, run the
`wp` commands of the copy in that container.

The raw dump holds the personal data of the real site. In each case it
is written to a folder that only you can read, outside the web root, and
deleted as soon as the report is checked.

## A local developer copy

You copy the raw dump to your machine, and run the tool there.

1. On the server, in `<site-folder>`, export the database. The last two
   commands print the version and the table prefix, for step 5:

   ```sh
   mkdir -p ~/wanonymizer && chmod 700 ~/wanonymizer
   wp db export ~/wanonymizer/dump.sql
   wp core version
   wp db prefix
   ```

2. On your machine, fetch the dump, then delete it on the server:

   ```sh
   mkdir -p ~/wanonymizer && chmod 700 ~/wanonymizer
   cd ~/wanonymizer
   scp <user>@<server>:wanonymizer/dump.sql .
   ssh <user>@<server> rm wanonymizer/dump.sql
   ```

3. On your machine, in the same folder, run the tool. The report goes to
   `report.txt`:

   ```sh
   wanonymizer anonymize dump.sql -o out.sql 2> report.txt && echo "The run is complete."
   ```

   Go on only when the command prints `The run is complete.` Without
   this line, the run failed, and `report.txt` holds the error (see
   [What a run stops on](input.md#what-a-run-stops-on)). A failed run
   leaves the `out.sql` of an earlier run as it was: do not use that
   file, as it lacks what you changed since.

4. Read `report.txt` (see
   [What to check in the report](#what-to-check-in-the-report)). Then
   delete the raw dump, in the same folder:

   ```sh
   rm dump.sql
   ```

5. On your machine, make a blank site: WordPress of the same version,
   and a `wp-config.php` with the same table prefix. Run these commands
   in the empty folder that your local web server serves. The second one
   asks for the password of the database. Do not run the installer of
   WordPress, as the import brings the tables. When the database is not
   on `localhost`, add `--dbhost=<host>`:

   ```sh
   wp core download --version=<version>
   wp config create --dbname=<database> --dbuser=<user> --prompt=dbpass --dbprefix=<prefix>
   ```

6. In the folder of the copy, turn off email, scheduled tasks, and
   outside requests: do steps 1 and 2 of
   [A restored copy](restored-copy.md#turn-off-email-scheduled-tasks-and-payments).
   They add two lines to `wp-config.php` and one file to
   `wp-content/mu-plugins/`. Do this before the next step, as later
   commands load WordPress.

7. In the folder of the copy, import the output, fetch the plugins and
   the themes, and list the active plugins:

   ```sh
   wp db import ~/wanonymizer/out.sql
   scp -r <user>@<server>:<site-folder>/wp-content/plugins wp-content/
   scp -r <user>@<server>:<site-folder>/wp-content/themes wp-content/
   wp plugin list --status=active,active-network --fields=name,title,status --skip-plugins --skip-themes
   ```

   Turn off each plugin of the list that takes payments, or that sends
   email through a service of its own:

   ```sh
   wp plugin deactivate <plugin> --skip-plugins --skip-themes
   ```

   The `scp` commands leave out must-use plugins and drop-ins, which
   these flags do not stop. Before you copy one, read step 3 of
   [A restored copy](restored-copy.md#turn-off-email-scheduled-tasks-and-payments).
   When you add plugin files later, list and turn off the plugins again
   before you open a page.

8. In the folder of the copy, change the domain. Write each URL with
   `https://` or `http://` and without a `/` at the end. The second
   command counts the places that still hold the old domain:

   ```sh
   wp search-replace <old-url> <new-url> --all-tables-with-prefix --skip-plugins --skip-themes
   wp db search <old-domain> --all-tables-with-prefix --stats --skip-plugins --skip-themes
   ```

   A place that is left is often a setting that holds the domain without
   `https://` (see [The site domain](restored-copy.md#the-site-domain)).

   Choose a new domain that does not contain the old one. With
   `example.com.test` for `example.com`, the second command also counts
   each place that is already correct, and a second run of the first
   command makes `example.com.test.test` of it.
   [When the new domain contains the old one](#when-the-new-domain-contains-the-old-one)
   has a command that counts only the places that are left.

9. In the folder of the copy, find an administrator, and set a password:

   ```sh
   wp user list --role=administrator --fields=ID,user_login,user_email
   wp user update <ID> --user_pass=<new>
   ```

10. Open `<new-url>/wp-login.php`, and log in with that login and the
    new password. The output and the report are confidential: delete them
    when you no longer need them:

    ```sh
    rm ~/wanonymizer/out.sql ~/wanonymizer/report.txt
    ```

The tool does not read the files of the site. The folder
`wp-content/uploads` can hold personal data, such as the uploads of a
form, so copy only the files of it that the copy needs.

### What to check in the report

These lines tell what the run did, and what it left for you to check.
[The report](report.md) explains each line.

| Line | What to check |
|---|---|
| `users table wp_users: 2 rows` | The count is the number of users of the site. With `users tables: none`, the dump holds no users table: it is not the whole site. |
| `swept table wp_acme_leads: 2 rows; ...` | This table has no rules. Only the counted values changed: names, addresses, and messages can still be there. |
| `keys without a rule, rows kept and swept:` | The same, for the settings and the meta data of plugins, by name. When a table has more than 50 such keys, the text report leaves some out. Add `--report report.json` to the run to get them all. |
| `swept: acme_note` under a table | The same, for a column that a plugin added to a table with rules. |
| `unreadable values emptied in ...` | The run emptied these values, as it could not read them. The copy lacks them. |
| `not checked by this run:` | What no run checks, such as a name inside a text. |

When a swept table, column, or key can hold personal data, look at its
values in `out.sql`. If they must change, add rules before you go on:
see [A site with a custom plugin](#a-site-with-a-custom-plugin).

### When the new domain contains the old one

`wp db search <old-domain>` then also finds the new domain. To count only
the places that are left, search for the old domain without the part that
the new one adds. Write a `\` before each dot. The first command is for
`example.com.test`, and the second one for `local.example.com`, both in
place of `example.com`:

```sh
wp db search 'example\.com(?!\.test)' --regex --all-tables-with-prefix --stats --skip-plugins --skip-themes
wp db search '(?<!local\.)example\.com' --regex --all-tables-with-prefix --stats --skip-plugins --skip-themes
```

## A run on the server

The raw dump never leaves the server: you run the tool there, and copy
only the output. Install wanonymizer on the server first.

1. On the server, in `<site-folder>`, export the database, and run the
   tool:

   ```sh
   mkdir -p ~/wanonymizer && chmod 700 ~/wanonymizer
   wp db export ~/wanonymizer/dump.sql
   wanonymizer anonymize ~/wanonymizer/dump.sql -o ~/wanonymizer/out.sql 2> ~/wanonymizer/report.txt && echo "The run is complete."
   wp core version
   wp db prefix
   ```

   Go on only when the output holds the line `The run is complete.` (see
   step 3 of [A local developer copy](#a-local-developer-copy)).

2. On the server, read the report, with the checks of
   [What to check in the report](#what-to-check-in-the-report):

   ```sh
   less ~/wanonymizer/report.txt
   ```

3. On the server, delete the raw dump, also when the run failed and you
   do not run it again:

   ```sh
   rm ~/wanonymizer/dump.sql
   ```

4. On your machine, fetch the output and the report, then delete them on
   the server:

   ```sh
   mkdir -p ~/wanonymizer && chmod 700 ~/wanonymizer
   cd ~/wanonymizer
   scp <user>@<server>:wanonymizer/out.sql <user>@<server>:wanonymizer/report.txt .
   ssh <user>@<server> rm wanonymizer/out.sql wanonymizer/report.txt
   ```

5. On your machine, do steps 5 to 10 of
   [A local developer copy](#a-local-developer-copy).

## A multisite network

The recipe copies the whole network. `wp db export` writes the tables of
every site, and the run without `--prefix` applies the rules to all of
them.

1. Do steps 1 to 4 of [A local developer copy](#a-local-developer-copy),
   or steps 1 to 4 of [A run on the server](#a-run-on-the-server). In the
   report, check also that the tables of each site are there, such as
   `wp_2_posts` and `wp_2_options` for the site with the ID 2, and that
   `wp_blogs` has one row per site.

2. On your machine, make a blank site with step 5 of
   [A local developer copy](#a-local-developer-copy). Then add the
   constants of the network to its `wp-config.php`, above the line that
   says "That's all, stop editing!". Copy their values from the
   `wp-config.php` of the real site. `DOMAIN_CURRENT_SITE` stays the live
   domain until step 6:

   ```php
   define( 'MULTISITE', true );
   define( 'SUBDOMAIN_INSTALL', true );
   define( 'DOMAIN_CURRENT_SITE', '<old-domain>' );
   define( 'PATH_CURRENT_SITE', '/' );
   define( 'SITE_ID_CURRENT_SITE', 1 );
   define( 'BLOG_ID_CURRENT_SITE', 1 );
   ```

   `SUBDOMAIN_INSTALL` is `false` for a network whose sites are folders,
   such as `example.com/shop/`. The local web server needs the rewrite
   rules of a network, and each subdomain must lead to the copy.

3. In the folder of the copy, do step 6 of
   [A local developer copy](#a-local-developer-copy).

4. In the folder of the copy, import the output, fetch the plugins and
   the themes, and list the active plugins of every site:

   ```sh
   wp db import ~/wanonymizer/out.sql
   scp -r <user>@<server>:<site-folder>/wp-content/plugins wp-content/
   scp -r <user>@<server>:<site-folder>/wp-content/themes wp-content/
   wp site list --field=url --skip-plugins --skip-themes | xargs -t -I % wp plugin list --status=active,active-network --fields=name,title,status --skip-plugins --skip-themes --url=%
   ```

   Turn off each plugin of the lists that takes payments, or that sends
   email through a service of its own. Use the first command for the
   status `active-network`, and the second one for the status `active`.
   Then list the plugins again, until no such plugin is left:

   ```sh
   wp plugin deactivate <plugin> --network --skip-plugins --skip-themes
   wp plugin deactivate <plugin> --url=<site-url> --skip-plugins --skip-themes
   ```

   The `scp` commands leave out must-use plugins and drop-ins, which
   these flags do not stop. One of them is `wp-content/sunrise.php`,
   which some networks use for sites with a domain of their own. Before
   you copy one, read step 3 of
   [A restored copy](restored-copy.md#turn-off-email-scheduled-tasks-and-payments).
   When you add plugin files later, list and turn off the plugins again
   before you open a page.

5. In the folder of the copy, change the domain. Write the domains here
   without `https://`, as the tables `wp_blogs` and `wp_site` hold them
   without it:

   ```sh
   wp search-replace <old-domain> <new-domain> --all-tables-with-prefix --skip-plugins --skip-themes
   ```

   This changes the domain of the network and of each site on a
   subdomain or in a folder of it. It does not change `https://` or
   `http://` (see step 7). It also changes a longer name that holds
   `<old-domain>`, such as `my-example.com` for `example.com`: add
   `--dry-run` to see the counts first.

   When `<new-domain>` contains `<old-domain>`, such as
   `example.com.test` for `example.com`, run this command only once: a
   second run changes each place again, to `example.com.test.test`, and
   WordPress no longer finds the network. A new domain that does not
   contain the old one, such as `example.test`, avoids this.

   To start again, import `out.sql` again, and set the live domain, as
   WP-CLI finds the network only with the domain that the tables hold:

   ```sh
   wp db import ~/wanonymizer/out.sql
   wp config set DOMAIN_CURRENT_SITE <old-domain>
   ```

   The import also brings back the live site's list of active plugins, so
   each plugin that you turned off in step 4 is active again. List and
   turn off the plugins again with the commands of step 4, and only then
   go on with this step. The plugin files are still there, so you do not
   need the `scp` commands again.

6. In the folder of the copy, set the new domain in `wp-config.php`.
   Until then, a `wp` command that loads WordPress does not find the
   network:

   ```sh
   wp config set DOMAIN_CURRENT_SITE <new-domain>
   ```

   A site of the network can have a domain of its own. Run the command
   of step 5 again for each of these domains, with that domain as
   `<old-domain>` and its local domain as `<new-domain>`.

7. Do this step only when the live network uses `https://` and your local
   web server does not. In the folder of the copy, change `https://` to
   `http://` in the addresses of the network:

   ```sh
   wp site list --field=domain | sort -u | xargs -t -I % wp search-replace https://% http://% --all-tables-with-prefix
   ```

   This runs `wp search-replace` once for each domain of the network, and
   prints each command. A network with subdomains needs one per site, as
   `https://example.test` is not a part of `https://shop.example.test`.
   In a network with folders, the sites share one domain, so one command
   changes them all, and a site with a domain of its own gets another.
   Links to other websites keep their `https://`.

8. In the folder of the copy, check that each site has its new address,
   and count the places that still hold the old domain:

   ```sh
   wp site list --fields=blog_id,url
   wp db search <old-domain> --all-tables-with-prefix --stats
   ```

   When the new domain contains the old one, this also counts the places
   that are correct. Use the command of
   [When the new domain contains the old one](#when-the-new-domain-contains-the-old-one)
   instead.

9. In the folder of the copy, list the new logins of the network
   administrators, find the ID of one, and set its password:

   ```sh
   wp super-admin list
   wp user get <login> --field=ID
   wp user update <ID> --user_pass=<new>
   ```

10. Do step 10 of [A local developer copy](#a-local-developer-copy). The
    network admin is at `<new-url>/wp-admin/network/`.

## A shop

A shop holds the most personal data, so this recipe runs the tool on the
server. [WooCommerce](woocommerce.md) tells what the run changes in a
shop.

1. Do steps 1 and 2 of [A run on the server](#a-run-on-the-server). In
   the report, check also these lines:

   - `ruled table wp_wc_orders: ... rows`: the count is the number of
     the shop's orders, refunds included. A shop that keeps its orders
     as posts has them in `wp_posts`.
   - `addresses whose postcode or city a tax or shipping rule kept: 8`:
     these addresses keep their real postcode or city (see
     [Addresses](woocommerce.md#addresses)).
   - `Order dates, totals, and transaction IDs were kept`, and the line
     on the IDs of the payment gateway: with the shop's bank or gateway
     account, they lead to the payer (see
     [The risk that stays in a shop](woocommerce.md#the-risk-that-stays-in-a-shop)).
   - `swept table` and `keys without a rule`: the data of each extension
     without a pack, such as another payment plugin (see
     [What has no rules yet](sweep.md#what-has-no-rules-yet)).

2. Do steps 3 and 4 of [A run on the server](#a-run-on-the-server).

3. On your machine, do steps 5 and 6 of
   [A local developer copy](#a-local-developer-copy). Step 6 matters
   most here: it also stops Action Scheduler, which runs the tasks of
   WooCommerce, such as renewals.

4. In the folder of the copy, do step 7 of
   [A local developer copy](#a-local-developer-copy), with what it says
   on plugins that send email, must-use plugins, and drop-ins. Turn off
   every payment plugin of the list, not only the one that the shop uses
   most. For Stripe and PayPal Payments:

   ```sh
   wp plugin deactivate woocommerce-gateway-stripe woocommerce-paypal-payments --skip-plugins --skip-themes
   ```

   The run emptied the keys of these two plugins too. The keys of
   another payment plugin can still be in its settings.

5. Do steps 8 to 10 of
   [A local developer copy](#a-local-developer-copy). Then open an order
   in wp-admin: its street is `1 Example Street`, and its email is at
   `example.com`.

## A site with a custom plugin

A plugin, a theme, or a table without rules gets only the sweep, so
names and texts in it stay. Add its rules in a project config, before
you import the output.

1. Do steps 1 to 3 of [A local developer copy](#a-local-developer-copy).
   Keep the raw dump, as you run the tool again.

2. In `report.txt`, find the plugin's names in the lines `swept table`,
   `swept:`, and `keys without a rule`.

3. On your machine, write the rules in `~/wanonymizer/wanonymizer.yaml`,
   as [Write rules for a plugin](plugin-guide.md#rules-for-one-site)
   tells step by step.

4. On your machine, in `~/wanonymizer`, run the tool again with the
   config:

   ```sh
   wanonymizer anonymize dump.sql -o out.sql --config wanonymizer.yaml 2> report.txt && echo "The run is complete."
   ```

   Without the line `The run is complete.`, the run failed, and `out.sql`
   is still that of an earlier run, without your last rules. Correct the
   error that `report.txt` holds, and run the command again.

   In the report, check that the plugin's tables are now in lines that
   start with `ruled table`, that its keys are no longer among the keys
   without a rule, and that no line starts with
   `unreadable values emptied` for them. Then look at the plugin's rows
   in `out.sql`.

5. Do steps 4 to 10 of
   [A local developer copy](#a-local-developer-copy).

To run the tool on the server instead, copy the config to
`~/wanonymizer/` there, and add `--config ~/wanonymizer/wanonymizer.yaml`
to the command of [A run on the server](#a-run-on-the-server).

## A run with `--strict`

With `--strict`, the run removes the data that no rule names, instead of
sweeping it. Use it when the copy does not need the data of the plugins
without rules.

1. Do steps 1 and 2 of [A local developer copy](#a-local-developer-copy).

2. On your machine, in `~/wanonymizer`, run the tool:

   ```sh
   wanonymizer anonymize dump.sql -o out.sql --strict 2> report.txt && echo "The run is complete."
   ```

   Without the line `The run is complete.`, the run failed, and
   `report.txt` holds the error. An `out.sql` that is there is then from
   an earlier run: do not use it. For an error on a key column, see
   [When the run stops on a key column](#when-the-run-stops-on-a-key-column).

3. In `report.txt`, check what the copy lacks:

   - `table without a rule wp_acme_leads: 2 rows removed`: the table is
     there, but empty;
   - `keys without a rule, rows removed:`: the settings and the meta data
     of plugins, by name. Such a plugin has no settings in the copy;
   - `emptied column acme_note (--strict): 3 values`: a column that a
     plugin added to a table with rules.

   In a shop, the list also holds product data that has no rule, such as
   `_price` and `_stock`: the products of the copy then have no price.

4. To keep some of this data, name it in a project config with the rule
   `keep`: the sweep still reads it. For example, to keep the prices and
   the stock status of the products:

   ```yaml wanonymizer.yaml
   format: 1
   tables:
     - suffix: postmeta
       keys:
         rules:
           _price: keep
           _regular_price: keep
           _stock_status: keep
   ```

   Then run the tool again, with the config:

   ```sh
   wanonymizer anonymize dump.sql -o out.sql --strict --config wanonymizer.yaml 2> report.txt && echo "The run is complete."
   ```

   Check again for the line `The run is complete.`: without it, an
   `out.sql` that is there is from an earlier run, without these rules.

   For a whole table, use `action: sweep` (see
   [Whole-table choices](packs.md#whole-table-choices-action)).

5. Do steps 4 to 10 of
   [A local developer copy](#a-local-developer-copy).

The names and texts in the values that a rule keeps, such as post
content, stay with `--strict` too.

### When the run stops on a key column

A `UNIQUE` or `PRIMARY KEY` column needs a different value in each row,
so the run cannot empty it. It writes a filler per row instead, and stops
when the column cannot hold one, such as a date column that a plugin
added to the users table. The run then writes no output, and leaves the
`out.sql` of an earlier run as it was. `report.txt` holds an error such
as this one:

```text
wanonymizer: dump.sql:651: INSERT: with --strict, a value of a PRIMARY KEY or UNIQUE column that no rule names needs a filler of its own, and the column has no room for one: table wp_users: column acme_slot: its type datetime is not a string type
```

The error names the table and the column. Look at what the column holds.
When its values can stay in the copy, give it the rule `keep` in
`wanonymizer.yaml`, and run the tool again with `--config`, as in step 4:

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: users
    columns:
      acme_slot: keep
```

`keep` leaves the values in the output. When they must not stay in the
copy, remove the column after the import, in the folder of the copy, and
do not give the output to anyone:

```sh
wp db query "ALTER TABLE wp_users DROP COLUMN acme_slot"
```

[The sweep](sweep.md) lists the other columns that stop such a run.

## How we tried these recipes

We ran each case from start to end on 2026-12-23, on test sites with
made-up data: WordPress 7.2, WP-CLI 3.0.1, PHP 8.4, and MariaDB 11.8.
The shop had WooCommerce 11.4.1, Stripe Gateway 11.3.0, and PayPal
Payments 4.2.3. The network ran once with subdomains and once with
folders. The server and the copy were folders in one container, so we
copied the files between them without `scp` and `ssh`. After the last
step, page loads, a request to `wp-cron.php`, and a login sent no email
and no request to the real site.
