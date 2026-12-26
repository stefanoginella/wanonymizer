# The report

This page tells what the report of a run lists, on stderr and as the
JSON of `--report FILE`, and what it never shows.

## The text report

At the end of a successful run, the text report goes to stderr. A
failed run prints only its error. The report lists:

- with `--config`, first, the config files read, the built-in rules
  and tables that the config replaced, and the occurrences of the always list
  replaced and the values that the never list kept, and, after the
  tables, a line per table with a whole-table choice (see
  [Packs and the project config](packs.md#what-the-report-shows));
- each users table, with its row count and its replaced, emptied, kept,
  and swept columns (the columns that no rule names; with `--strict`,
  they are listed as emptied);
- each ruled table, a table of a pack or of the project config whose
  rows have no key, such as posts, comments, or a plugin's table that
  the config rules, the same way; a column is listed by every rule that
  can change it, so `post_title` and `post_content`, which privacy
  requests replace and empty, are listed as replaced and emptied (a
  column that a `when` block of the config rules is listed by the
  weakest of its rules instead); a table with the whole-table choice
  `keep` is listed as a ruled table whose every column is kept;
- under a users table, a ruled table, or a table of keys, a line per
  swept column, the columns that no rule names and those whose rule
  keeps their values, with the rows swept (those whose value is a
  string that is not empty, as the sweep reads strings only) and the
  values that each detector changed; a column of form definitions is
  listed only with the rows in which the run replaced an email address
  that no field's rule names (see
  [Form plugins: forms](packs.md#form-plugins-forms)); with
  `--strict`, a line per column whose values it emptied, with the
  values emptied;
- each table of keys, such as usermeta or options, with its rows: kept,
  rewritten (the key's rule replaced or emptied the value, also when it
  was empty or NULL), removed by a rule, swept without a rule, and
  removed without a rule (with `--strict`); its columns that no rule
  names, swept or, with `--strict`, emptied; the values that each
  detector changed in the whole table; in an entry table of a form
  pack or of the project config, the key rules that removed rows (see
  [The names of keys](#the-names-of-keys)), each with its rows; and the
  keys without a rule (see below), each with its rows and, without
  `--strict`, the values that each detector changed in them;
- each table without a rule, with the rows removed (without
  `--strict`, none, but for the rows that a built-in rule or a config
  rule removes, with `--prefix`, from an options or sitemeta table of
  another prefix), and, without `--strict`, the rows swept and the
  values that each detector changed (a value that such a rule changes in
  such a table of another prefix counts as a name hint); a table whose
  whole-table choice is `sweep` and that no rule names is listed the
  same way, with its rows swept also with `--strict`;
- the values emptied because they could not be read, by table and key
  or column (see
  [Values inside PHP-serialized data](core.md#values-inside-php-serialized-data)
  and [Serialized and JSON values](sweep.md#serialized-and-json-values));
- in a run that met a WooCommerce address with a postcode or a city,
  the addresses whose postcode or city a tax or shipping rule kept,
  each stored copy of an address counted once (an order's address in
  HPOS and in its legacy post meta counts twice) (see
  [What a run changes in a WooCommerce shop](woocommerce.md#what-a-run-changes-in-a-woocommerce-shop));
- in a run that met an entry value of a form pack, the entry values
  filled with no known field type (a field deleted from its form, a form with no
  definition in the dump, or a type that the pack does not map); each
  value counts once, and each string inside a serialized or JSON entry
  value once (see
  [What a run changes with the form plugins](forms.md));
- the lines on what the run did not check: first, the packs whose
  tables have rules, by name, core first and WooCommerce last ("Only
  the tables of the core, Subscriptions, Stripe, PayPal Payments,
  Memberships, Bookings, Gravity Forms, WPForms, Contact Form 7, Fluent
  Forms, Ninja Forms, and WooCommerce packs have rules: every other
  table, the tables of other plugins and themes included, is a table
  without a rule."), with "and of the project config" after them in a
  run with `--config`; among the others, what the sweep
  does not find; with `--strict`, what it removed and emptied without a
  sweep; that the domain was kept, with the `wp search-replace`
  command, or, when the always list of the project config changed
  `siteurl` or `home`, that the domain changed; in a run that met a
  shop's orders, that order dates, totals,
  and transaction IDs were kept and can match a payment record; in a
  run that met a row that a pack of a WooCommerce extension rules, that
  gateway customer, intent, charge, order, and refund IDs and
  subscription, membership, and booking dates were kept (see
  [What a run changes with the WooCommerce extensions](woocommerce.md#what-a-run-changes-with-the-woocommerce-extensions));
  and, last, how to set a password with `wp user update`.

The detectors are email, phone, IP, token, known user, and name hint.
A value counts once per detector that changed it, however many times
that detector changed it. A value that a name hint changed counts under
each detector that finds something in it, and as a name hint only when
none does.

### An example

For example:

```text
wanonymizer <version> report, realistic style
users table wp_users: 3 rows
  replaced: user_login, user_pass, user_nicename, user_email, user_url, display_name
  emptied: user_activation_key
  kept: ID, user_registered, user_status
  swept: acme_note
  swept column acme_note: 3 rows; values changed: 0 email, 1 phone, 0 IP, 0 token, 0 known user, 0 name hint
ruled table wp_posts: 21 rows
  replaced: post_title, post_password
  emptied: post_content
  kept: ID, post_author, post_date, ...
  swept: none
  swept column post_date: 21 rows; values changed: 0 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
  swept column post_content: 18 rows; values changed: 1 email, 1 phone, 1 IP, 0 token, 0 known user, 0 name hint
  swept column post_title: 19 rows; values changed: 1 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
  ...
table of keys wp_options: 165 rows: 132 kept, 5 rewritten, 23 removed by a rule, 5 swept without a rule, 0 removed without a rule
  whole table: values changed: 2 email, 1 phone, 0 IP, 0 token, 0 known user, 3 name hint
  keys without a rule, rows kept and swept:
    acme_form_entries: 4 rows; values changed: 1 email, 1 phone, 0 IP, 0 token, 0 known user, 2 name hint
    acme_smtp_settings: 1 row; values changed: 1 email, 0 phone, 0 IP, 0 token, 0 known user, 1 name hint
table without a rule wp_acme_leads: 0 rows removed
swept table wp_acme_leads: 2 rows; values changed: 4 email, 3 phone, 2 IP, 0 token, 0 known user, 8 name hint
unreadable values emptied in wp_acme_leads, column fields: 1 value
unreadable values emptied in wp_postmeta, key _wp_attachment_metadata: 3 values
addresses whose postcode or city a tax or shipping rule kept: 2
not checked by this run:
  - ...
```

A run that met an entry value of a form pack prints a line such as
this one before `not checked by this run:`, with no reason when the
count is 0:

```text
form entry values filled with no known field type: 4; their field was deleted from its form, its form has no definition in the dump, or the form pack does not map its type.
```

A table that holds only form entries, today Gravity Forms'
`gf_entry_meta`, also gets a line per key rule that removed its rows,
after its `whole table:` line:

```text
  keys removed by a rule:
    gform_product_info_*: 3 rows removed
    payment_element_order: 1 row removed
```

With `--strict`, the same run reports
`emptied column acme_note (--strict): 3 values` under `wp_users`,
`5 removed without a rule` in `wp_options`, with its keys under
`keys without a rule, rows removed:`, and
`table without a rule wp_acme_leads: 2 rows removed`, with no swept
table.

## The names of keys

A key name is data from the dump too, and a plugin can build one from
an email or an ID. So the report names a key without a rule only when
the name is made of ASCII letters, digits, `_`, `-`, and `.`, and shows
each run of 6 or more hex digits (`0`-`9`, `a`-`f`, `A`-`F`) as `*`, so that
such names group: `_transient_feed_9f86d081884c` shows as
`_transient_feed_*`. A run of digits and the `.` or `-` between them
shows as `*` too when it holds 6 or more digits in total, so that an
IP address or a phone number in a name does not show:
`llar_blocked_203.0.113.45` shows as `llar_blocked_*`, and
`callback_555-867-5309` as `callback_*`, while `ver_12.345` stays as
it is. Each IPv4 address of 4 groups of digits split by `.` shows as
`*` whatever its digit count: `llar_blocked_10.0.0.1` shows as
`llar_blocked_*`. A run of 8 or more letters and digits between `_`,
`-`, or `.` shows as `*` when it holds a digit, or when it is not
camelCase, that is, when one of its capitals does not start a word of
one capital and 2 or more lowercase letters. So a gateway ID does not
show: `_stripe_cus_NffrFeUfNVHib` shows as `_stripe_cus_*`, and
`_stripe_pi_3MtwBwLkdIwHu7ix` as `_stripe_pi_*`. A camelCase or
lowercase run stays: `acme_lastLoginDate` and `acme_WooCommerce_notice`
show as they are, and `acme_getHTTPResponse` shows as `acme_*`. A
short ID of a gateway can still look like a camelCase word, and then
shows. A name with any other character, such as an `@`,
is only counted, among the other keys. The text report names the 50
keys with the most rows in each table, and says how many more there
are; the JSON report names them all. An unreadable value under a key
that the report does not name is counted under
`(a key that the report does not name)`.

The report names a key whose rows a rule removed only in an entry table
of a form pack or of the project config: a table of keys of which a
`forms` block with `role: entries` reads every key (`keys: ["*"]`), with
no `post_types`
(see [Form plugins: forms](packs.md#form-plugins-forms)). Of the
built-in packs, only Gravity Forms has such a table, `gf_entry_meta`.
The name is that of the rule, such as `gform_product_info_*`, and one
name counts the rows of every key that the rule removed. So a config
rule that names one key exactly, with no `*`, shows that key, but for a
word of the always or never list, which shows as `*`. The rule with the most rows comes first, and rules with the
same number of rows are in the order of their names. For every other
table of keys, such as options or postmeta, the report gives only the
number of rows that the rules removed.

## The JSON report

With `--report FILE`, the JSON report holds the facts of the text
report but four, under the keys below. It has no key for whether the
run had `--strict` (the run's `not_checked` lines show it; rows removed
from a table without a rule do not, since with `--prefix` an options or
sitemeta table of another prefix loses the rows that a built-in rule or
a config rule removes also without `--strict`), none for how many values `--strict` emptied in each column
(a column that it emptied is listed under `emptied`, and those of a
table of keys in a `not_checked` line), none for the rows of a
table of keys swept without a rule in all (`keys_without_rule` and
`other_keys_without_rule` give them per key), and none for the rows
that the whole-table choice `empty` removed (`table_actions` names the
table and its choice). The keys:

- `format` (1), `version`, `style`;
- `users_tables` and `ruled_tables`, each with `name`, `rows`,
  `replaced`, `emptied`, `kept`, and `swept`;
- `key_tables`, each with `name`, `rows`, `rows_kept`,
  `rows_rewritten`, `rows_removed_by_rule`,
  `rows_removed_without_rule`, `keys_removed_by_rule` (each key rule
  that removed rows, with `name` and `rows`, only in an entry table of a
  form pack or of the project config that lost rows to a rule), `keys_without_rule` (each with `name`,
  `rows`, and `values_changed`), `other_keys_without_rule` (with
  `keys`, `rows`, and `values_changed`), and `values_changed`, for the
  whole table;
- `unreadable_values`, each with `table`, `key`, `column`, and
  `values`, where `key` is empty for a column and `column` for a key;
  a column that the dump does not name, as in an `INSERT` without a
  column list and no `CREATE TABLE` before it, is named by its place
  in the row, such as `(value 2)`;
- `tables_without_rule`, each with `name` and `rows_removed`, which,
  with `--prefix`, also without `--strict`, counts the rows that a
  built-in rule or a config rule removed from an options or sitemeta
  table of another prefix;
- `swept_tables`, each with `name`, `rows`, and `values_changed`
  (with `--strict`, only the tables whose whole-table choice is
  `sweep`; a run with one also keeps the `not_checked` line on the hex
  and bit literals that the sweep does not read); with `--prefix`, the
  `name_hint` of an options or sitemeta table of another prefix also
  counts the values that a built-in rule or a config rule changed there;
- `swept_columns`, each with `table`, `column`, `rows`, and
  `values_changed`: the columns that no rule names and those whose rule
  keeps their values;
- `not_checked`: the lines on what the run did not check;
- `addresses_kept_by_rule`: the address count of the text report,
  only in a run that met a WooCommerce address with a postcode or a
  city;
- `form_values_without_type`: the form count of the text report, only
  in a run that met an entry value of a form pack;
- `config_files`, `table_actions` (each with `name` and `action`),
  `config_overrides` (each with `suffix` and `what`), `always_replaced`,
  and `never_kept`: the facts of the project config, only in a run with
  `--config`.

Each `values_changed` holds the values changed per detector: `email`,
`phone`, `ip`, `token`, `known_user`, and `name_hint`. With
`--strict`, a column whose values it emptied is listed under
`emptied`. A key added to the JSON report does not change its
`format`.

## What neither report holds

Neither report holds a value from the dump: only table names, column
names, the key names above, the paths of the config files, the names of
the key rules that removed rows of an entry table and of the rules that
the config replaced, and counts. Neither takes
a word of the always or never list from the local file, but a name of
the dump can hold one. In a table, key, or column name, and in the
name of a rule, each occurrence of an entry of the always or
the never list, in any ASCII case and whole word or not, shows as a
mask of its length: `zentrino_banner` shows as `********_banner`. The
mask is never the entry's filler, which the output's values hold, so a
reader of both cannot map the filler back to its entry. An error that
stops a run and names a table or a column of the dump masks each entry
of either list in that name the same way.
