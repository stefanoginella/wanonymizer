# Write rules for a plugin

This page tells step by step how to add rules for a plugin, a theme, or
a custom table that wanonymizer has no rules for, in the project config
of one site.

One made-up plugin, Acme Repairs, goes through every step. It takes
repair requests from the customers of a shop. The reference of each key
and each rule is [Packs and the project config](packs.md).

## Where a plugin keeps data

A plugin or a theme keeps its data in three kinds of places. Look for
each of them:

| Place | In the example |
|---|---|
| a table of its own | `wp_acme_repairs`, one row per repair |
| keys in a core table: options, or the meta of users, posts, comments, and terms | `acme_home` and `acme_pickup_code` in `wp_usermeta` |
| fields inside one value, PHP-serialized or JSON | the option `acme_repairs_settings`, and the column `details` |

A plugin can also add a column to a core table. A theme often keeps its
settings in the option `theme_mods_<theme>`.

## Rules for one site

You need wanonymizer and a dump of the site. To try the steps with the
example, save this made-up dump as `dump.sql`:

```sql
SET NAMES utf8mb4;
CREATE TABLE `wp_acme_repairs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `customer` varchar(100) NOT NULL,
  `email` varchar(100) NOT NULL,
  `phone` varchar(40) NOT NULL,
  `device` varchar(100) NOT NULL,
  `problem` text NOT NULL,
  `details` text NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
);
INSERT INTO `wp_acme_repairs` VALUES
(1,'Ada Example','ada@acme-shop.it','(201) 555-0123','Laptop','Broken screen. Ada is at home after 6.','{"pickup":{"who":"Ada Example","where":"12 Sample Road"},"parts":[{"sku":"LCD-15","note":"Ask Ada first"}]}','2026-12-01 10:00:00');
CREATE TABLE `wp_options` (
  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `option_name` varchar(191) NOT NULL,
  `option_value` longtext NOT NULL,
  `autoload` varchar(20) NOT NULL,
  PRIMARY KEY (`option_id`)
);
INSERT INTO `wp_options` VALUES
(1,'blogname','Acme Shop','yes'),
(2,'acme_repairs_settings','a:3:{s:4:"shop";s:12:"Acme Repairs";s:6:"notify";a:2:{s:7:"contact";s:10:"Bea Sample";s:5:"email";s:16:"bea@acme-shop.it";}s:8:"sms_code";s:12:"made-up-4711";}','yes');
CREATE TABLE `wp_usermeta` (
  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`umeta_id`)
);
INSERT INTO `wp_usermeta` VALUES
(1,7,'acme_home','12 Sample Road'),
(2,7,'acme_pickup_code','made-up-0815');
```

### Step 1: find the names in the report

Run the tool without a config:

```sh
wanonymizer anonymize dump.sql -o out.sql 2> report.txt
```

The report names the data without rules. These are its lines for the
example, without the lines in between:

```text
  keys without a rule, rows kept and swept:
    acme_repairs_settings: 1 row; values changed: 1 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
  keys without a rule, rows kept and swept:
    acme_home: 1 row; values changed: 0 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
    acme_pickup_code: 1 row; values changed: 0 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
swept table wp_acme_repairs: 1 row; values changed: 1 email, 1 phone, 0 IP, 0 token, 0 known user, 0 name hint
```

- `swept table` names a table without rules.
- `keys without a rule` names the keys, under the line of their table.
  The text report shows at most 50 keys per table. Add
  `--report report.json` to get them all.
- `swept: <column>` under a table with rules names a column that a
  plugin added to it.

The report does not name everything. It does not list the fields inside
a value. It does not list the option `theme_mods_<theme>` or the widgets
either: the core rules keep them, and the sweep reads them. For a theme,
look at that option in the output yourself.

### Step 2: see what is left

The sweep changed only the email and the phone number. Look at a row in
the output:

```sh
grep -A 1 'INSERT INTO `wp_acme_repairs`' out.sql
```

```text
INSERT INTO `wp_acme_repairs` VALUES
(1,'Ada Example','kaitlin.clark.ulw4@example.com','(422) 463-8385','Laptop','Broken screen. Ada is at home after 6.','{"pickup":{"who":"Ada Example","where":"12 Sample Road"},"parts":[{"sku":"LCD-15","note":"Ask Ada first"}]}','2026-12-01 10:00:00');
```

The name, the street, and the texts are still there. So they need rules.
In a real dump, such a line can hold a whole table: add `| head -c 2000`
to see its start.

### Step 3: learn what each value holds

The `CREATE TABLE` in the dump gives the columns:

```sh
grep -A 11 'CREATE TABLE `wp_acme_repairs`' dump.sql
```

The code of the plugin tells what each column, key, and field holds, also
when your dump has no such value yet. Search it for the places that write
data, here in the WordPress folder:

```sh
grep -rnE 'CREATE TABLE|wpdb->(insert|replace|update)|(add|update)_[a-z_]*(option|meta)|set_theme_mod' wp-content/plugins/acme-repairs
```

For the example, this finds:

```text
wp-content/plugins/acme-repairs/acme-repairs.php:5:	dbDelta( "CREATE TABLE {$wpdb->prefix}acme_repairs ( ... )" );
wp-content/plugins/acme-repairs/acme-repairs.php:9:	$wpdb->insert( $wpdb->prefix . 'acme_repairs', array(
wp-content/plugins/acme-repairs/acme-repairs.php:13:	update_user_meta( $user_id, 'acme_home', sanitize_text_field( $_POST['where'] ) );
wp-content/plugins/acme-repairs/acme-repairs.php:14:	update_user_meta( $user_id, 'acme_pickup_code', wp_generate_password( 8 ) );
wp-content/plugins/acme-repairs/acme-repairs.php:17:	update_option( 'acme_repairs_settings', $settings );
```

Read the code around each line. For a theme, search its folder in
`wp-content/themes/`.

### Step 4: write the rules

Make a file `wanonymizer.yaml`. Name every column of the plugin's table,
also those that stay (`keep`), so that you decide on each one:

```yaml wanonymizer.yaml
# The rules for the plugin Acme Repairs 1.0.0, read from its code.
format: 1
tables:
  # One row per repair request.
  - suffix: acme_repairs
    match: [id, customer, problem, details]
    columns:
      id: keep
      # The customer's full name, email, and phone, as typed in the form.
      customer: name
      email: email
      phone: phone
      # A choice of the form, such as Laptop: no personal data.
      device: keep
      # Free text by the customer.
      problem: filler
      # JSON: who hands over the device and where, and the parts.
      details:
        json:
          pickup.who: name
          pickup.where: street
          parts.*.sku: keep
          parts.*.note: filler
      created_at: keep
  # The settings page: a PHP-serialized array.
  - suffix: options
    keys:
      rules:
        acme_repairs_settings:
          serialized:
            shop: keep
            notify.contact: name
            notify.email: email
            # The secret of the SMS service.
            sms_code: empty
  # Per user: the address, and the code that hands out a device.
  - suffix: usermeta
    keys:
      rules:
        acme_home: street
        acme_pickup_code: remove
```

- `suffix` is the name of the table without its prefix. `match` lists a
  few columns that only this table has together, so that the rules do not
  apply to another table with the same ending.
- A core table, such as options, takes no `match`: your keys join the
  built-in rules.
- `json:` and `serialized:` give a rule to each field. A dot goes one
  level down, and `*` stands for each element of a list.

To choose a rule, ask what the value is:

| The value | Rule |
|---|---|
| a name, an email, a phone number, a street, an IP address | `name`, `email`, `phone`, `street`, `ip` |
| a text that a person typed | `filler` |
| a password, a key, or another secret | `empty` |
| a row that the copy does not need, such as a token | `remove`, for a key only |
| the URL or the name of an uploaded file | `file-url` |
| an ID, a date, a status, a price | `keep` |

[The rules](packs.md#the-rules) has all of them. For a log or a cache,
one choice for the whole table can be enough: see
[Whole-table choices](packs.md#whole-table-choices-action).

Commit `wanonymizer.yaml` with your project. Words that name a client or
a person belong in the local file `wanonymizer.local.yaml`, which you
keep out of git (see [The project config](usage.md#the-project-config)).

### Step 5: test the rules with made-up data

Test on a small dump of made-up values first: there you know every value,
so you see at once what stays. Copy the `CREATE TABLE` statements of the
tables from your real dump, and write one row or two of your own under
each. Fill every column, key, and field. The example dump is already such
a file. PHP writes a serialized value for you:

```sh
php -r 'echo serialize(["shop" => "Acme Repairs", "notify" => ["contact" => "Bea Sample"]]);'
```

Then run the tool on it with the config:

```sh
wanonymizer anonymize dump.sql -o out.sql --config wanonymizer.yaml 2> report.txt
```

A mistake in the config stops the run with one line in `report.txt`, such
as this one for a rule that does not exist:

```text
wanonymizer: wanonymizer.yaml:10: table 1: acme_repairs: column customer: unknown rule "fullname"
```

### Step 6: check the output and the report

First search the output for every made-up value that must be gone:

```sh
grep -nE 'Ada Example|Bea Sample|acme-shop|555-0123|Sample Road|made-up' out.sql
```

It prints nothing. Then look at the rows, which now read, with other new
values in each run:

```text
INSERT INTO `wp_acme_repairs` VALUES
(1,'Paul King','tina.hudson.fnwz@example.com','(823) 823-0184','Laptop','Officia nulla occaecat irure. Ea offic','{\"pickup\":{\"who\":\"Paul King\",\"where\":\"1 Example Street\"},\"parts\":[{\"sku\":\"LCD-15\",\"note\":\"Labore adipis\"}]}','2026-12-01 10:00:00');
```

```text
(2,'acme_repairs_settings','a:3:{s:4:\"shop\";s:12:\"Acme Repairs\";s:6:\"notify\";a:2:{s:7:\"contact\";s:14:\"Reginald Clark\";s:5:\"email\";s:33:\"danielle.mahoney.zhyn@example.com\";}s:8:\"sms_code\";s:0:\"\";}','yes');
```

```text
(1,7,'acme_home','1 Example Street');
```

The row of `acme_pickup_code` is gone. The report now has these lines,
without the lines in between:

```text
config file read: wanonymizer.yaml
ruled table wp_acme_repairs: 1 row
  replaced: customer, email, phone, problem, details
  emptied: none
  kept: id, device, created_at
  swept: none
table of keys wp_options: 2 rows: 1 kept, 1 rewritten, 0 removed by a rule, 0 swept without a rule, 0 removed without a rule
table of keys wp_usermeta: 2 rows: 0 kept, 1 rewritten, 1 removed by a rule, 0 swept without a rule, 0 removed without a rule
```

Check these points:

| In the report | What it means |
|---|---|
| the table is still a `swept table` | The rules do not fit it: a column of `match` is not in the table, or the suffix is wrong. |
| a column after `swept:` | It has no rule yet. |
| the key is still under `keys without a rule` | The key name in the config differs from the one in the dump. |
| `unreadable values emptied in wp_acme_repairs, column details` | A rule names a field that holds another shape than the rule expects, such as a list, or the value is broken. The whole value is emptied. |

The report has no line for a field without a rule, or for a path with a
typing mistake: the field stays, also with `--strict`. So read each
serialized and JSON value in the output yourself.

### Step 7: run it on the real dump

Run the same command on the dump of the site. Check the report again, and
look at some rows of each table: real data can hold a field or a key that
your made-up rows do not. [Recipes](recipes.md#a-site-with-a-custom-plugin)
has the steps from here to a copy that is safe to open.

After an update of the plugin, do step 1 again with your config: a new
table, column, or key shows there.
