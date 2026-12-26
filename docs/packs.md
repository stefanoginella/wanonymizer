# Packs and the project config

wanonymizer knows which columns and keys hold personal data from its
rule packs: YAML files with one rule per column, key, or field. The
built-in packs are [`packs/core.yaml`](../packs/core.yaml), for
WordPress core, [`packs/woocommerce.yaml`](../packs/woocommerce.yaml),
for WooCommerce, and five packs for WooCommerce extensions:
Subscriptions, Stripe, PayPal Payments, Memberships, and Bookings (see
[The built-in packs](#the-built-in-packs)). A site that runs plugins of its own, or has custom
tables and columns, adds its rules in a project config, without waiting
for a new release of the tool. The project config uses the same format
as the packs, so this page is for both: for a team that writes the
config of its site, and for anyone who writes a pack.

The project config is two files:

- the config file, which you commit with your project: the rules of
  your plugins' tables, columns, and keys, a few changes to the
  built-in rules, and a whole-table choice to keep, sweep, or empty a
  table;
- the local file, which you never commit: the always list, the words to
  replace wherever they stand, such as a client's brand, and the never
  list, the values that the sweep must leave alone, such as the shop's
  own support address. These lists can hold personal data.

Contents:

- [Quick start](#quick-start)
- [The two files](#the-two-files)
- [How a dump table gets its rules](#how-a-dump-table-gets-its-rules)
- [The pack format](#the-pack-format)
- [The rules](#the-rules)
- [Values inside serialized and JSON data](#values-inside-serialized-and-json-data)
- [Tables of keys](#tables-of-keys)
- [Rows that a column picks: when](#rows-that-a-column-picks-when)
- [Users, orders, and addresses](#users-orders-and-addresses)
- [A shop's location rules: locations](#a-shops-location-rules-locations)
- [Whole-table choices: action](#whole-table-choices-action)
- [Changing a built-in rule](#changing-a-built-in-rule)
- [Taking a built-in table whole](#taking-a-built-in-table-whole)
- [The local file: always and never](#the-local-file-always-and-never)
- [What the report shows](#what-the-report-shows)
- [Load errors](#load-errors)
- [Writing a pack](#writing-a-pack)
- [The built-in packs](#the-built-in-packs)

## Quick start

To write the rules of a plugin step by step, from finding its data to
checking the result, follow
[Write rules for a plugin](plugin-guide.md#rules-for-one-site). This page
is the reference.

Put a `wanonymizer.yaml` in your project, and run the tool with
`--config`:

```sh
wanonymizer anonymize dump.sql -o out.sql --config wanonymizer.yaml
```

The dump is a FILE, plain or gzip-compressed, which the run reads
twice: the tool does not read stdin, and refuses `-` as FILE, a pipe,
and any path under `/dev` (see [The dump file](input.md#the-dump-file)).

Without `--config`, a run reads no config, also when a
`wanonymizer.yaml` sits in the working folder.

An example config file, for a site with a leads plugin of its own:

```yaml wanonymizer.yaml
# Commit this file. Its local file, wanonymizer.local.yaml, can hold
# personal data: keep it out of git with this line in .gitignore:
#   *.local.yaml
format: 1
tables:
  # The plugin's own table: one rule per column.
  - suffix: acme_leads
    match: [id, email]
    columns:
      id: keep
      full_name: name
      email: email
      phone: phone
      ip_address: ip
      message: filler
      created_at: keep
  # A column that the plugin adds to the core users table.
  - suffix: users
    columns:
      acme_mobile: phone
  # A plugin option, with rules for the fields of its serialized value.
  - suffix: options
    keys:
      rules:
        acme_settings:
          serialized:
            notify.email: email
            notify.phone: phone
  # Whole-table choices: a log whose rows nobody needs, and a cache
  # known to hold no personal data.
  - suffix: acme_logs
    action: empty
  - suffix: acme_cache
    action: keep
```

And its local file, beside it:

```yaml wanonymizer.local.yaml
# Never commit this file: it can hold personal data.
format: 1
always:
  - Zentrino
  - Velmora Studio
never:
  - help@acme-shop.it
  - "+1 202-555-0199"
```

Add this line to your `.gitignore`, so that the local file stays out of
git:

```text
*.local.yaml
```

The local file can hold names, brands, and addresses of real people and
clients, so it must not end up in the repository, where everyone with
access, and the history, keeps it. The tool does not check this for
you: it reads no git state. The line depends on the name of your config
file, as the local file's name comes from it (see
[The two files](#the-two-files)):

| Config file | Line in `.gitignore` |
|---|---|
| `wanonymizer.yaml`, `.wanonymizer.yaml`, or any other `*.yaml` | `*.local.yaml` |
| `site.yml` or any other `*.yml` | `*.local.yml` |
| `wanonymizer`, or `.wanonymizer`, with no extension | the local file's exact name: `wanonymizer.local` or `.wanonymizer.local` |

The report of each run names the local file that it read (see
[What the report shows](#what-the-report-shows)): check that it is a
file that git ignores.

## The two files

`--config FILE` names the config file. The local file is the file of
the same name with `.local` before the extension, in the same folder:

| `--config` | Local file |
|---|---|
| `wanonymizer.yaml` | `wanonymizer.local.yaml` |
| `config/site.yml` | `config/site.local.yml` |
| `wanonymizer` | `wanonymizer.local` |

The run reads the local file when it exists; without it, the run has no
always and no never list. The config file must exist: a missing one is
a load error.

The config file is a pack document: `format: 1` and `tables:`, with the
keys of [The pack format](#the-pack-format). A config file that names no
table is valid (`format: 1` alone). The run loads it after the built-in
packs: a config table whose suffix is the suffix of a built-in table,
such as `users` or `options`, adds its rules to that table, unless it
gives an `action`; any other config table is a table of its own. Where
the config rules a column, a key, or a field otherwise than a built-in
pack, the config's rule wins, and the report names the built-in rule
that it replaced (see
[Changing a built-in rule](#changing-a-built-in-rule)). A config table
with an `action` on a built-in suffix, or with a suffix that ends in a
built-in suffix, such as `wp_users`, takes the built-in table whole, and
the report names the table taken (see
[Taking a built-in table whole](#taking-a-built-in-table-whole)).

The local file holds three keys: `format`, `always`, and `never`. See
[The local file: always and never](#the-local-file-always-and-never).

Both files load before the run writes anything. A file that fails to
load stops the run with exit 1 and no output (see
[Load errors](#load-errors)). An `-o` or `--report` path that names the
config file or its local file, also when the local file does not exist
yet, is a usage error, exit 2.

## How a dump table gets its rules

A pack names its tables by suffix, the end of the table's name without
its prefix: `users`, `postmeta`, `acme_leads`. A table of the dump is a
pack table when:

- its name ends in the suffix (with `--prefix PREFIX`, its name is
  exactly PREFIX plus the suffix), compared without ASCII case; and
- its columns hold every `match` column of the pack table, read from its
  `CREATE TABLE`, or else from the column list of its `INSERT`.

When several pack or config tables fit, the one with the longest suffix
wins. With a config table `acme_postmeta`, the dump table
`wp_acme_postmeta` takes the config's rules, and `wp_postmeta` keeps the
core rules, in the same run. A table whose columns do not hold the match
columns of the longer suffix takes the shorter one that it fits. No two
built-in suffixes end in each other, so no built-in table changes its
rules this way. A config suffix that ends in a built-in suffix, such as
`acme_postmeta` or `wp_users`, takes the dump tables that it fits from
the built-in table, whole: none of the built-in table's rules applies
to them. The report names the built-in table as taken by the config's
suffix, whatever the dump holds (see
[Taking a built-in table whole](#taking-a-built-in-table-whole)). With
`--prefix`, a full-name suffix such as `wp_users` fits no table, since
only PREFIX plus the suffix fits. The key rules of a full-name suffix
such as `wp_options` can still remove or empty values in the options and
sitemeta tables of another prefix, as described next.

A dump table that no pack table fits has no rule: its rows are kept and
swept, or removed with `--strict`. One exception: with `--prefix`, an
options or sitemeta table of another prefix, such as `wp_options` with
`--prefix wp_2_`, also follows the key rules that take a value out:
those of the built-in packs, and those of each config table that fits
the dump table. A config table fits when all of these are true:

- its suffix is `options` or `sitemeta`, or a longer suffix that takes
  the built-in table, such as `wp_options` or `2_options`;
- the name of the dump table ends in its suffix;
- the dump table holds its `match` columns; and
- its `key` and `value` columns are those of the built-in table.

A rule `remove` removes the row, the rules `empty` and `empty-all` empty
the value or the field, and `empty-list` makes it `[]`. No other rule
applies there: a value or a field that such a rule names is only swept.
The sweep reads the name of a key that no built-in rule names, and no
name for a key that one names. The report still lists the table as a
table without a rule.

Where several of these rules name one key, a built-in rule and the rules
of one or more config tables, the strongest one applies: `remove`, then
`empty`, then `empty-list`, then the rules of fields. The rules that
empty a field apply together. Where two of them name the same field,
`empty` wins over `empty-list`. When two rules each empty a field, and
one reads the value as `serialized` and the other as `json`, the value
is emptied whole.

A config turns no built-in rule off in such a table: not with a key rule
such as `auth_key: keep`, and not with a whole-table choice on
`options`, `sitemeta`, or a longer suffix such as `wp_options`. The key
rules that stand beside such a choice (`action: sweep`) apply there too.

There is one case where a config does turn the built-in rules off: PREFIX
plus the suffix of the config table is the exact name of the dump table.
For example, with `--prefix wp_`, the config table `suffix: 2_options`
fits `wp_2_options`. Such a config table rules the dump table in full,
and no built-in rule applies, so `action: keep` there keeps its secrets.

A dump table whose name ends in a suffix but whose columns the dump
does not give (an `INSERT` without a
column list, and no `CREATE TABLE` before it) stops the run, since the
tool cannot tell whether the rules apply. A table with an `action` and
no `match` or column rules (a config `action` on a built-in suffix
keeps the built-in `match`) needs no columns: without `--prefix`, its
name alone makes a dump table its table, so it does not stop the run.
With `--prefix`, a dump table whose name ends in its suffix but is not
PREFIX plus the suffix, and whose columns the dump does not give, still
stops the run, as for any other suffix.

In a table that a pack rules, a column that the pack does not name is
kept and swept with its name, or emptied with `--strict`, except in a
`PRIMARY KEY` or `UNIQUE` key: there each value gets a filler of its
own, and the run stops when the column is not of a string type, a key
holds a prefix of it, or it is too short for a free filler (see
[The sweep](sweep.md)). A value that a rule keeps is still swept, but for
the few that the start of that page lists.

## The pack format

A pack or a config file is one YAML document with two keys:

- `format`: `1`, the only format that this version reads.
- `tables`: a list of tables. A pack names one table at least; a config
  file may name none.

Each table holds:

| Key | What it is |
|---|---|
| `suffix` | the end of the table's name, such as `acme_leads`; required |
| `match` | the columns that a dump table must hold to be this table; each needs a column rule, but the `value` column of `keys`, the columns that `locations` or `forms` names, and those of a table with an `action`; required but with an `action` |
| `columns` | a map from a column to its rule (see [The rules](#the-rules)), or to the rules of the fields of its value (`serialized:` or `json:`) |
| `keys` | the rules of a table of keys and values, such as postmeta (see [Tables of keys](#tables-of-keys)) |
| `when` | rules for the rows where a column holds a value (see [Rows that a column picks](#rows-that-a-column-picks-when)) |
| `user` | the column of the row's user ID (see [Users, orders, and addresses](#users-orders-and-addresses)) |
| `order` | the column of the row's order ID |
| `customer` | beside `order`, the column of the user ID of the order's customer |
| `address` | the addresses of a row: `country` or `country-state`, `state`, `city`, and `postcode` |
| `locations` | the role of a table of a shop's tax and shipping rules: `role`, `id`, `country`, `state`, `code`, and `type` (see [A shop's location rules](#a-shops-location-rules-locations)) |
| `forms` | where a form plugin keeps its form definitions and entry values, and the rule of each field type (see [Form plugins](#form-plugins-forms)) |
| `action` | a whole-table choice: `keep`, `sweep`, or `empty` (see [Whole-table choices](#whole-table-choices-action)) |

Table, column, and key names compare without ASCII case, as MySQL
compares column names. A key that the format does not know, a key named
twice, and a column named twice in any case fail the load, so a typo
never leaves a column without its rule. A table that names no column
rules fails too, unless it has `locations`, `forms`, or an `action`.

## The rules

Every rule but `remove` leaves an empty or NULL value as it is.

| Rule | The value becomes |
|---|---|
| `keep` | itself; it is still swept, but in a form definition, and for a plain amount in a field where the visitor enters a price (see [Form plugins](#form-plugins-forms)) |
| `empty` | `''` |
| `login` | a new unique login, the same for the same original in the run |
| `slug` | the slug of the new login |
| `email` | a new unique address at `example.com`, the same for the same original, compared without case |
| `url` | an address under `https://example.com` |
| `display-name` | the new display name that the new login is built from |
| `password` | one fixed value that matches no password |
| `first-name` | the first word of the new display name of the row's user, or of the order's customer, where the value is that person's original account name; else a name of its own |
| `last-name` | what follows the first word of that display name, on the same terms |
| `nickname` | the new login of the row's user; the table needs `user` |
| `name` | a name in the run's style and language: the row's user's when the table names `user`; inside a serialized or JSON value, the new display name of the user whom the value's `login` or `email` field names, where the value is that user's original first and last name joined by a space; any other full name of two or more words, the `first-name` replacement of its first word and the `last-name` replacement of the rest, joined by a space, so that one person's full name and its parts stay one name (M-008 D-14) |
| `sender-name` | a form notification's sender name: a value whose only text is merge tags kept; each run of text beside a tag a name as `name` gives it, the tag's bytes kept in place. A merge tag is a `{…}` with no line break of the grammar of Gravity Forms, Fluent Forms, Ninja Forms, or WPForms, as each plugin's own pattern reads it: a word (`{site_name}`), words joined by dots (`{inputs.email}`), Fluent Forms' `date.` and a PHP date format, its letters each alone between separators or with an `S` suffix (`{date.m/d/Y}`, `{date.jS F Y}`), a word, a colon, and a value with no space (`{wp:site_title}`), a Gravity Forms date tag with its options and a PHP date format (`{date_created:format:d M Y}`), a Gravity Forms field tag: any label with no `@`, a colon, a field or input ID, and maybe a colon and a comma-separated list of Gravity Forms' own modifiers (`{Name (First):1.3}`, `{Phone: Mobile:3}`, `{Email:2:value}`), or attributes (`{field_id="3"}`, `{query_var key="ref"}`); a name in brackets or braces that fits none of them (`[Ann Lee]`, `{Ann Lee}`) gets a name, and so does any text in braces with an `@`, such as a Gravity Forms field tag whose label holds one (`{Email @ work:2}`), which then breaks. For a column, a key, or a field, not a form field's type |
| `ip` | an IPv4 address of `240.0.0.0/4` or an IPv6 one of `2001:db8::/32`, the same for the same original |
| `filler` | ASCII filler words of the original's length in bytes |
| `post-password` | `wanonymizer-post` |
| `empty-list` | `[]` |
| `phone` | the replacement that the sweep's phone detector gives the same number |
| `street` | `1 Example Street` |
| `company` | `Example Company` |
| `city` | kept when a tax rate of the shop names it, else a fixed city such as `Example City`; needs its address |
| `postcode` | kept when a tax or shipping rule names it, else drawn again in its shape, so that it still matches the same rules; needs its address |
| `email-or-id` | a value of only digits (a user ID) kept, not swept, else as `email` |
| `filler-or-id` | a value of only digits (an ID) kept, not swept, else as `filler`. In a field of a serialized or JSON value, a number written in digits only, such as `6`, is an ID too and stays; any other number there, such as `-6`, `6.5`, or `6e2`, makes the value unreadable (see [Values inside serialized and JSON data](#values-inside-serialized-and-json-data)) |
| `id-email` | a `<digits>:` start kept, the rest as `email` |
| `email-list` | each address of a list separated by commas as `email`, the commas and spaces kept; a part that is a form plugin's merge tag (`{admin_email}`, `[your-email]`) or a field ID of only digits is no address and stays as it is |
| `emails-in-text` | each email address inside a text as `email`, also one at a reserved domain such as `example.com` or `.test` that the sweep keeps; every other byte kept, as with `keep`, and still swept: merge tags, names, line ends, the brackets of `Name <address>`, and header words such as `Reply-To:` stay, and a phone number or IP address there gets the sweep's replacement |
| `name-or-email` | a value with an `@` as `email`, any other as `name`, also as a form entry's name: a form payment's title, which holds the payer's name or email |
| `name-and-email` | each email address inside a text as `email`, as `emails-in-text` does, and each name as `name`: a line with no address, or the text before an address in `<>` (from the line's start or the previous address), its spaces, double quotes, brackets, and commas kept. A name that is the account name of the user whose original email its address is (for a line, the text's one address) takes that user's new name, so one person stays one person; else it takes what `name` gives it. A blank line, and the text around an address that no name comes before, are kept, as with `keep`, and still swept: Flamingo's sender `Name <address>` and a contact's `address` and `Name` lines |
| `email-slug` | for a column only: the slug that WordPress makes of the `email` replacement of another column of its row, its `@` written as `-` (lower case, each `.` a `-`, no character but `a-z`, `0-9`, `_`, and `-`, no doubled or end `-`), cut to the column's length: a Flamingo contact's `post_name`, made from its `post_title`. The other column is the one column that the same `columns` map (the table's or the `when` block's) rules `email`; no or two such columns fail the load. A row with no value there gets an empty slug |
| `hash` | a trailing run of 32 or more hex digits drawn again in hex of its length and case, unique in the run; any other value kept, as `keep` |
| `file-url` | a file's URL, path, or name with a new file name of the run, the same for the same original name: its scheme, host, and folders kept, its extension kept only when it is a known file type (such as `.pdf` or `.jpg`; any other part after the last dot dropped with the name), and a query or fragment dropped; a URL with no file name (a folder, ending in `/`) keeps the rest as it is (M-008 D-04, D-15) |
| `remove` | for a key only: the row leaves the output, whatever its value |
| `empty-all` | for a field of a serialized or JSON value only, on a fixed or a recursive path: every string under the field emptied, whatever its shape; its keys, numbers, and structure kept |
| `{value: "<text>"}` | the text, written as a map: the literal rule, for a column, a key, or a field of a serialized or JSON value |

The literal rule writes the same text for every value that it takes,
such as a fixed URL that a plugin compares with the site's:
`lock: {value: "https://example.invalid"}`. The text is a YAML string
of UTF-8, not empty; quote it, since a number, a boolean, a null, a
list, or a map fails the load. `value` is the one key of its map, and
`value` alone, as a rule name, fails the load too. An empty or NULL
value stays as it is, as with every other rule. Inside a serialized
value the run writes the string's `s:` length again, and inside a JSON
value it writes the text with JSON escapes. Under a connection
charset other than UTF-8, the text takes the form that the server
reads there, as a realistic name does: under latin1 its cp1252 form,
each character that cp1252 lacks in its ASCII form (inside a JSON
value, the UTF-8 text with `\u` escapes, as PHP writes JSON), and
under any other charset, or none declared, its ASCII form; under
latin1 an `s:` length counts the UTF-8 bytes of the cp1252 form, as a
WordPress that reads latin1 tables over a UTF-8 connection writes it.
The text is never cut or
emptied: a text that its column cannot hold, alone or inside a
serialized or JSON value that it takes past the column's length,
stops the run. Like every value, it passes
the [always list](#the-always-list) last. Two packs that give one
column, key, or field different texts fail the load; a config's text
replaces a built-in one (see [Changing a built-in rule](#changing-a-built-in-rule)).

The page [WordPress core](core.md) tells more about each replacement:
see [Realistic names](core.md#realistic-names) and
[What a run changes in the other core tables](core.md#what-a-run-changes-in-the-other-core-tables).
A rule outside this list fails the load.

## Values inside serialized and JSON data

A column or a key whose value is a PHP-serialized array or object, or a
JSON one, takes the rules of its fields instead of one rule:

- `serialized`: a map from a field path inside the PHP-serialized value
  to a rule. The run changes only those fields and writes each changed
  string's `s:` length again.
- `json`: the same map for a JSON value. A field written with `\u`
  escapes is read decoded.

A path joins the keys of each level with `.`; `*` as a whole part
stands for each element of a level (`items.*.note`). A part compares
with its key byte for byte, with case; an array element is named by
its index, or by `*`. A `*` last part names the elements of a list
only: an element there with a string key or a property name holds
data in its key, so the value cannot be read. A `*` in a middle part
names each element of its level, an array's or an object's, whatever
its key (`settings.notifications.*.email`, where the notifications
are keyed by their IDs). A part can also be a key-name pattern, a
name with `*` in it (`*_license`, `*_conn.key`): it names each string
key or property of its level whose name fits, `*` standing for any
run of characters, never an index; give a last part `empty-all` when
a key that fits may hold an array, which `empty` reads as a value
that cannot be read. A `json` path can also be recursive:
`**.<property>` names the string of every property of that name at any
depth, in arrays too, the property not digits only; a value of
another shape there is read on, not emptied. A recursive path is never
an address field. Two paths of one value that can name the same field
fail the load, also `**.email` beside a path that holds `email` as a
part, or beside an `empty-all` path.

A recursive path ruled `empty-all`, in a `json` or a `serialized`
value, takes each value of its property wherever it sits: a string is
emptied, and an array or object there has every string in it emptied,
its keys, numbers, and structure kept. A string inside it that another
recursive path names takes that path's rule instead, so `**.name: name`
beside `**.source: empty-all` still replaces a name inside a source
object, and every other string of that object, an ID included, is
emptied. In a `serialized` value, a recursive path takes `empty-all`
only, and it also reads a string that holds a serialized value.

Beside `serialized` or `json`:

- `address` lists the addresses of the value by field path, as a table's
  (see [Users, orders, and addresses](#users-orders-and-addresses)); the
  paths of one address differ only in their last part.
- `else: hash` gives the `hash` rule to a value that is no serialized or
  JSON text and is a hash whole, 32 or more hex digits. `hash` is the
  only rule that `else` takes.
- `sweep: false` keeps the fields that no rule names byte for byte,
  not swept, as a definition is kept (a WPForms form's JSON beside its
  notification rules); `sweep: true`, the default, sweeps them. Any
  other value fails the load. A config that rules fields of the value
  keeps the pack's `sweep`, unless it gives its own; two packs that
  give one value different `sweep` values fail the load.

A value that the run cannot read whole, or whose ruled field holds
another shape than the rule expects, is emptied, and the report counts
it. A number is such a shape: a rule expects a string, so a number in a
ruled field makes the whole value unreadable, with every rule but
`empty-all`. There are two exceptions: a number written in digits only
stays under `filler-or-id`, and every number stays under four rules in
the two `display_meta` columns below. On a recursive path, a number is
read on, as said above. The fields that no rule names are swept with their names, unless
`sweep: false` keeps them, and a field ruled `keep` is swept too. In
the value column of a definitions block, only email addresses are swept,
and only in some of its fields (see [Form plugins](#form-plugins-forms)).

A PHP-serialized value under `json` cannot be read, nor a JSON value
under `serialized`. One column is an exception, in two tables:
`display_meta` of `gf_form_meta` and of `gf_form_revisions`. Old
versions of Gravity Forms wrote it as PHP-serialized data, so its
`json` rules, those of the built-in pack and of a config, read both
forms, with the same paths. This holds also for a config table of a
longer suffix that takes one of these tables, such as `wp_gf_form_meta`.
Under latin1, the lengths of the strings in the serialized form can count
the bytes of the dump or the UTF-8 bytes, and the run keeps their count.
In these two columns, a number stays in a field ruled `email-list`,
`emails-in-text`, `sender-name`, or `keep`, as it holds nothing that
these rules replace: it does not make the form definition unreadable.
Under every other rule, also one of a config, a number makes the value
unreadable, as in every other column. So does a number where a path goes
on to a deeper level.

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_orders
    match: [id, details]
    columns:
      id: keep
      details:
        serialized:
          contact.name: name
          contact.email: email
          items.*.note: filler
          uploads: empty-all
          billing.country: keep
          billing.city: city
          billing.postcode: postcode
        address:
          - country: billing.country
            city: billing.city
            postcode: billing.postcode
      payload:
        json:
          "**.email": email
          "**.card": empty-all
          customer.phone: phone
          shop.url: {value: "https://example.invalid"}
        else: hash
```

## Tables of keys

A table of keys holds one key and its value per row, as postmeta,
usermeta, and options do. Its `keys` block holds:

- `key`: the key column. Its column rule is `keep`, and it is a match
  column.
- `value`: the value column. It has no column rule, as the keys rule it,
  and it is a match column.
- `rules`: a map from a key name to the rule of the value in a row with
  that key: a rule, `remove` (the row leaves the output), or
  `serialized:` or `json:` with their fields.
- `customer`: in a table with `order`, the key whose value is the user
  ID of the order's customer, named exactly and ruled `keep`.
- `address`: the addresses of a key set, with key names, each named
  exactly.

A key name matches exactly, or as a pattern: `*` stands for any run of
characters, and a leading `{prefix}` for the table's own prefix
(`{prefix}capabilities` is `wp_2_capabilities` in `wp_2_usermeta`). An
exact name wins over a pattern, and a pattern with more characters other
than `*` and `{prefix}` wins over one with fewer. Two patterns of the
same length that can match one name fail the load, so no rule depends on
the order of the map. Key names compare in ASCII without case. A row
whose key has no rule is kept and its value swept with the key's name,
or removed with `--strict`. The key rules of a project config come
before those of the built-in packs: see
[Changing a built-in rule](#changing-a-built-in-rule).

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_leadmeta
    match: [meta_id, lead_id, meta_key, meta_value]
    columns:
      meta_id: keep
      lead_id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        email: email
        phone: phone
        consent: keep
        _token_*: remove
        "{prefix}acme_seen": keep
        billing_country: keep
        billing_postcode: postcode
      address:
        - country: billing_country
          postcode: billing_postcode
```

## Rows that a column picks: when

A `when` block gives some columns other rules in the rows where a column
holds a value. Each block holds:

- `column` and `value`: the column to test and the value it must hold;
  or `match`, a map of several columns to the values that a row must
  all hold;
- `columns`: the rules of the block, each a rule, or `serialized:` or
  `json:` with their fields. Each column that a block rules has a rule
  of the table too, which applies in the other rows.

Every column that a block tests is a match column. Values compare in
ASCII without case. One row can meet several blocks, so two blocks that
one row can meet (no column that both test must hold two values there)
and that rule a column differently fail the load.

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_entries
    match: [id, form, field, content]
    columns:
      id: keep
      form: keep
      field: keep
      content: keep
    when:
      - column: field
        value: email
        columns:
          content: email
      - match:
          form: contact
          field: message
        columns:
          content: filler
```

## Users, orders, and addresses

- `user`: the column that holds the row's user ID, a match column. In a
  users table, it is the ID column. `nickname` needs it; `name`,
  `first-name`, and `last-name` take the new names of that user where
  the value is the user's original account name. These names match
  their users, as the first pass reads the users tables (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)).
- `order`: the column that holds the row's order ID, a match column.
  `first-name` and `last-name` take the new names of the order's
  customer where the value is the customer's original account name.
  With neither `user` nor `order`, they give a name of their own.
- Inside a serialized or JSON value, a field ruled `login`, else one
  ruled `email`, that holds a user's original login or email, a user of
  the users table of the value's site, gives that user's new names to
  the value's name fields, as the first pass reads the users (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)):
  `first-name` and `last-name` where the value is the user's original account name, and
  `name` where it is that name's first and last name joined by a space,
  such as the payer's name beside the payer's email in a Stripe event.
- `customer`: beside `order`, the match column that holds the user ID of
  the order's customer, ruled `keep`.
- `address`: a list of the addresses of a row. Each names its fields:
  `country` (a country code, such as `GB`) or `country-state` (one value
  of country and state, such as `US:CA`), and `state`, `city`, and
  `postcode`. The country and state are ruled `keep`, the city `city`,
  and the postcode `postcode`, so that a city or a postcode is redrawn
  in its own country and still matches the shop's tax and shipping
  rules. Each address names a city or a postcode, its country is a match
  column, a field is in one address at most, and a column ruled `city`
  or `postcode` outside an address fails the load. No `when` block rules
  a field of an address.

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_profiles
    match: [user_id, nickname]
    user: user_id
    columns:
      user_id: keep
      nickname: nickname
      bio: filler
  - suffix: acme_bookings
    match: [id, order_id, customer_id, country]
    order: order_id
    customer: customer_id
    columns:
      id: keep
      order_id: keep
      customer_id: keep
      first_name: first-name
      last_name: last-name
      street: street
      country: keep
      state: keep
      city: city
      postcode: postcode
    address:
      - country: country
        state: state
        city: city
        postcode: postcode
```

## A shop's location rules: locations

`locations` marks a table whose rows hold a shop's tax or shipping
location rules, as WooCommerce's `woocommerce_tax_rates`,
`woocommerce_tax_rate_locations`, and
`woocommerce_shipping_zone_locations` do. The run reads its rows as the
rules that a city or a postcode keeps matching, and keeps them byte for
byte, not swept, also with `--strict`. The block holds:

- `role`: `tax-rate`, `tax-rate-location`, or `zone-location`;
- for `tax-rate`: `id`, `country`, and `state`, the columns of the
  rate's ID, country, and state;
- for `tax-rate-location` and `zone-location`: `id`, `code`, and `type`,
  the columns of the rate's or zone's ID, the location code, and its
  type.

Each column that the block names is a match column, and needs no rule.
Any other column rule is `keep`, and the table has no `keys`, `when`,
`address`, `user`, `order`, `customer`, or `forms`. An `INSERT` that
leaves out a column that the block names stops the run.

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_zone_locations
    match: [zone_id, location_code, location_type]
    locations:
      role: zone-location
      id: zone_id
      code: location_code
      type: location_type
    columns:
      label: keep
```

## Form plugins: forms

`forms` is a list of blocks that tell the run where a form plugin keeps
its form definitions and its entry values. An entry value sits under a
field ID or a field name that the site's admin chose (`1.3`,
`_field_7`, `names.first_name`), so no rule of a column or a key name
reaches it: the plugin's form definition gives each field its type, a
block maps each type to a rule, and each entry value takes the rule of
its field's type. Each block holds:

- `role`: `definitions`, the rows or keys that hold the plugin's form
  definitions, or `entries`, those that hold its entry values.
- `reader`: the reader of the plugin's storage, written in the tool:
  `gravity-forms`, `ninja-forms`, `fluent-forms`, `contact-form-7`
  (Contact Form 7's form tags and Flamingo's messages), or `wpforms`.
  `wpforms` reads no definitions: each field of a WPForms entry carries
  its type.
- the columns that the reader reads, each a match column:
  - `form`: the form ID;
  - `entry`: the entry ID; the rows of one entry, those with one value
    there, are read together, for one address and one submitter;
  - `user`: the user ID of the entry's submitter: `first-name`,
    `last-name`, and `name` take that user's new names where the value
    is the user's original account name;
  - `payment`: the payment ID: beside `entry` in a block that reads no
    value, it links each payment to its entry; in a block that reads
    values, in place of `entry`, a row's entry is its payment's; and
    the names of the row's values, columns, and key follow that entry's
    submitter;
  - `field`: the field ID, in a table with a row per field;
  - `input`: beside `field`, the input of the field (a part of a
    multi-input field, such as a first name);
  - `value`: the definition or the entry value.
- `keys`: in a table of keys, in place of `value`: the names of the keys
  whose values the block reads, as the names of key rules (exact, `*`,
  or a leading `{prefix}`, in ASCII without case); the block reads the
  value column of the table's `keys`. A definitions block names its
  keys exactly, or reads every key of the table with `keys: ["*"]`, each
  row kept byte for byte, not swept (Ninja Forms' field settings).
- `types`: in an entries block, a map from each field type to a rule,
  or, for a multi-input type, to a map from each input to a rule.
- `post_types`: a list of WordPress post types, in ASCII without case:
  the block reads only the rows or keys of the posts of those types,
  such as Flamingo's `flamingo_inbound` messages among all of
  `postmeta`. Its post ID is its `entry` column, or a definitions
  block's `form` column, and the run reads each post's type from the
  `post_type` column of the site's posts table (the table of suffix
  `posts`), in its first pass. A key or row of a post of another type
  is no entry value or definition: it keeps its own rule, if any, else
  it is swept. A post whose type the run does not know (in a FILE whose
  posts table lacks the post's row, or with a `USE` between the
  tables) fails closed in an entries block that reads keys: its keys
  are read as the plugin's entry values, typed by the definitions where
  a block's reader types them, else filler, counted, so another
  plugin's `_field_` key of such a post is filled too. A definitions
  block does not read such a post. The run knows the type of every
  post of the FILE's posts tables, from its first pass. It keeps the
  ID of each post it reads, as runs of
  consecutive IDs, so memory grows with the gaps between the IDs, not
  with the posts. A block that reads a column (`value`) takes no
  `post_types`.

What each reader reads, and what it calls a field's type and input:

| Reader | Definitions | Entries | Type and input |
|---|---|---|---|
| `gravity-forms` | `display_meta` of `gf_form_meta`, by `form` | the keys of `gf_entry_meta`, by `form` and `entry`: a key `N` or `N.k` is field N, input k, and a key of 128 hex digits is a file's `{path, url, file_name}` row, of the type `fileupload`, whose key, the SHA-512 of its URL, becomes the SHA-512 of its new URL; the `submission` JSON of `gf_draft_submissions` (an input ID under `submitted_values` or `partial_entry`, or under `submitted_values` a field ID whose object holds its inputs); and the submitter of each `gf_entry` | the field's `type`; the input is the part of the input ID after the dot (`3` of `1.3`); a non-empty value of a choice field that is no choice of its field (neither the `value` nor the `text` of a choice in the field's `choices`, both sides with the spaces at their ends trimmed, and each also with its HTML entities such as `&amp;` decoded, as Gravity Forms compares them), such as a typed Other answer of a `radio` field, has the input `other` in place of the one of its input ID, where the type's map names `other` (see below). The choice fields are `radio`, `select`, `multiselect`, and `checkbox`, and a `product`, `option`, `shipping`, or `quantity` field whose `inputType` is `select`, `radio`, or `checkbox`, or that has a list of choices and no `inputType`; such a field with another `inputType` is none, and one of these with no choices in the form has no choice, so each of its values is none. A `product` field whose `inputType` is `price`, where the visitor enters the price, has no choices, but a non-empty value of it that is no plain amount has the input `other` too, where the type's map names `other`; a plain amount has the input of its input ID. Where the rule of that input is `keep`, the amount is not swept when the type's map also names `other`, and it is swept when the map does not. A plain amount is one number of at most 8 digits before the decimal mark and at most 2 decimals, with or without thousands marks, alone or with one currency symbol or code of Gravity Forms' own list or one Unicode currency sign, its spaces and HTML entities read as those of a choice (see [What a run changes with the form plugins](forms.md)). In a `name` field, the prefix (the input `2`) is compared in the same way with the choices of the field's own list of prefixes, which its `inputs` hold: a prefix that is none of them, and each prefix of a field without such a list, has the input `other`, where the type's map names `other`; and so has each suffix (the input `8`), which is always typed text. The other inputs of a `name` field, and a name with no input, never have the input `other`. In a `product`, `option`, or `shipping` field, not in the others, a choice with a price after it, `value\|10.5`, is a choice too: the price is a plain number, with no currency symbol and no thousands separator, and is not compared with the choice's. A `multiselect` value whose choices are joined by commas is a choice when all of it is made of choices, else all of it has the input `other`; in a JSON list that holds strings only, each string is decided alone. In a dump whose charset is neither UTF-8 nor latin1, a value with a non-ASCII character that is not written as JSON is no choice. The choices come only from the form's current `display_meta`, not from `gf_form_revisions`, so in an older entry the stored value of a choice that was later renamed or removed has the input `other` too, and so has each value of a list that a plugin fills at page load, as no dump holds that list |
| `ninja-forms` | a row of `nf3_fields` (`field` its ID, `value` its type), and a repeater's `fields` setting in `nf3_field_meta` (`field` the repeater's ID; the pack reads every key of `nf3_field_meta`, so each setting is kept byte for byte) | the postmeta keys `_field_<digits>` of a submission (`nf_sub` post) | the type of `nf3_fields`, of a repeater's child in its repeater's setting; no input |
| `fluent-forms` | `form_fields` of `fluentform_forms`, by `form` | the `response` JSON of `fluentform_submissions` and of the drafts, and the rows of `fluentform_entry_details` (`field`, `input`), by `form` | the field's `element`; the input is the sub-field name (`first_name`, `address_line_1`) |
| `contact-form-7` | the form tags of the `_form` key of each contact form (`wpcf7_contact_form` post) in postmeta, one table of tag names per site | Flamingo's postmeta keys `_field_<name>` of a message (`flamingo_inbound` post), and the values by name of its `_fields` key, which an older Flamingo kept | the tag's type without its `*` (`text`, `email`, `tel`); the input is the value of its `autocomplete:` option (`name` in `[text* your-name autocomplete:name]`); a non-empty value of a `checkbox`, `radio`, or `select` tag that is no choice of its tag has the input `other`, where the type's map names `other` (see below). The choices are the quoted values of every tag of that name on the site, also beside a `data:` option, each the part after its first `\|` or the whole value, with the spaces at its ends trimmed, its HTML entities as the tag writes them, and its backslashes with or without the removal that WordPress makes when it saves a message. In a serialized list of strings, as Flamingo stores the value, each string is decided alone. So the choice with the typed text of a `free_text` tag has the input `other`, and so do the stored value of a choice that was later renamed or removed, and each value of a `data:` list that a plugin fills at page load, as no dump holds that list. Two tags of one name with two types or two `autocomplete:` options give the name no known type, but a value that is a choice of one of them has that tag's type and input when each of them is a `checkbox`, `radio`, or `select` tag |
| `wpforms` | none | the `fields` JSON of `wpforms_entries` and of the payment meta, whose field objects carry their `type`; and the rows of `wpforms_entry_fields` (`field`), by `form`, typed by the entries of their form | the field object's `type`; the input is the property that holds the value (`value`, `first`, `last`, `address1`, `file`), a nested one by its path joined by `.`, `*` for each element (`value_raw.*.file`) |

A type's rule is a rule of [The rules](#the-rules), but `remove`,
`empty-all`, `email-slug`, `sender-name`, and the literal rule, or a part of an address: `country`
or `state`, kept, or `city` or `postcode`. `nickname` there gives a
nickname of its own, never the submitter's new login. The parts of one field's
inputs (Gravity Forms, Fluent Forms, WPForms), or of one entry's fields
(Ninja Forms), make one address: its country and state are kept, its
city becomes a fixed city, and its postcode is drawn again valid for
its country, or, with no country, each digit drawn again and the
letters kept. Give its street lines `street`. In an input map, `*`
rules each input that the map does not name, and a value with no input.
Type and input names compare in ASCII without case.

To rule a value that is no choice of its choice field, a visitor's
price in a Gravity Forms `product` field that is no plain amount, or the
suffix and the typed prefix of a Gravity Forms `name` field, name the
input `other` in the map of the field's type, as the built-in packs do:
`checkbox: {"other": filler, "*": keep}`. With `filler`, such a value
becomes filler whole, also when it reads as JSON or serialized data: its
numbers and property names would stay otherwise. `filler-or-id` does the
same, but keeps a value of only digits. With `empty`, it is
emptied whole. Only a list of strings (a Gravity Forms multiselect's JSON
list, or a serialized Contact Form 7 list) is ruled string by string. A
Contact Form 7 value with the input `other` that is serialized and cannot
be read is emptied, and the report counts it as unreadable. A value that
is a choice takes its rule whole too, so a choice that is itself a JSON
text stays as it is under `keep`, and is swept.

A type with one rule for every input, such as `checkbox: keep`, or with a
map that does not name `other`, such as `checkbox: {"2": empty, "*":
keep}`, does not tell a choice from another value: a value that is no
choice then takes the rule of its own input, and `*` alone does not rule
it as `other`. So a `types` map that you copied from an older version of
a pack can keep text that a visitor typed. Check two things in such a map:

- The choice types. In a map copied from version 0.3.2 or older, they are a
  plain `keep`, which keeps every value of these fields; only the type
  `radio` of Gravity Forms already names `other` in 0.3.2. Add `other` to
  each choice type that is a plain `keep`: `select`, `multiselect`,
  `checkbox`, `radio`, `product`, `option`, `shipping`, and `quantity` of
  Gravity Forms, and `select`, `checkbox`, and `radio` of Contact Form 7.
- The type `name` of Gravity Forms. In a map copied from version 0.7.0 or
  older, it keeps the inputs `2` and `8`, so every typed prefix and suffix
  stays, whatever the choice types are. Add `other` to `name`.

A value of a type that the block does not map, of an input that its
type's map does not name and has no `*` for, of a field that its form's
definition lacks (a deleted field), or of a form that has no definition
in the dump becomes filler, and the report counts it. The run reads
the definitions first, in its first pass, also those that a dump
writes after their entries. Inside a
serialized or JSON entry value, each string takes the rule of its
field's type, and the value keeps its structure, but a value of a choice
field that takes its rule whole (above); a WPForms `fields`
value that its reader rejects (a cut JSON, a serialized array), or
reads but the run cannot rewrite (a lone `\ud800` escape), is emptied,
also without `--strict`, and the report counts it as unreadable. A string that the
reader gives no field (a key of the plugin's own) takes the rule that
the column gives the fields of its value (`serialized:` or `json:`),
if any, else it is swept; a key of `keys` that the reader takes as no
entry value (Ninja Forms' reader takes `_field_<digits>` only) has its
key rule, if any, else no rule. A Flamingo message's `_field_<name>`
whose name no contact form's tag has (a deleted tag) is of no known
type: filler, counted. The same holds for a `_field_` key of a post whose type the run
does not know (see `post_types`).

The rows or keys of a definitions block are kept byte for byte, not
swept, also with `--strict`. Two parts can change:

- the fields that `json:` rules of its `value` column name, as the Gravity
  Forms pack names the copies of the notifications in `display_meta`;
- the email addresses in the rest of each top-level property that such a
  rule names. A rule names the property that the first part of its path
  fits: `fields.*.defaultValue` names `fields`; a first part that is a
  pattern, such as `field*`, names each property that fits it, and a first
  part `*` names every property.
  Each address there gets the replacement of the sweep, under any key and
  in a property name too, and an address at a reserved domain or on the
  never list stays. Nothing else there is swept: no phone number, IP
  address, or token, and no name hint applies.

So a config rule for one field also changes its surroundings: with
`fields.*.defaultValue: filler`, the default values become filler, and
the email addresses in the rest of `fields`, such as in a label or a
description, are replaced too. A recursive path (`**.defaultValue`) names
no top-level property, so it changes only the fields that it names, and
with `sweep: false` beside `json:` only the ruled fields change.

Every other byte of the definition stays, also with `sweep: true`: a
field ruled `keep`, and the rest of a text ruled `emails-in-text`, are
not swept there. A definition that these rules cannot read is emptied,
and the report counts it. The report lists the column under its swept
columns with the definitions in which such an address was replaced, if
any. The run types the entries by the original definition.
An entries block that reads no value (no
`value` or `keys`) names `entry` and `user`, or `entry` and `payment`.
With `user`, it gives the submitter of each entry to the blocks of its
reader whose `entry` holds the entry's ID, as `gf_entry` does for
`gf_entry_meta`. With `payment`, it gives the entry of each payment to
the blocks of its reader whose `payment` holds the payment's ID, as
`wpforms_payments` does for `wpforms_payment_meta`; the run reads it
first, in its first pass. Its own row's names follow its
entry's submitter too, such as a payment's title. In a table of keys
whose entries block names `entry`, a key set with no submitter (a
Flamingo contact, whose post has no author) takes the user whose
original email the set's key ruled `email` holds: the names of its
keys after that key (Flamingo writes a contact's `_email` before its
`_name` and `_props`) follow that user where they are the account name.
With no such key, or before it, its names are names of their own.

Each column that a block names needs no column rule; a rule of one is
`keep`, but an entries block's `value`, whose rule, if any, is
`serialized:` or `json:`, for the strings that the reader gives no
field, and a definitions block's `value`, whose rule is `keep` or
`json:`. No `when` block or address names such a column, and a key of a
definitions block has no key rule but `keep`: with `keys: ["*"]`, no
key rule of the table is other than `keep`. The load fails on a block
without `role` or `reader`, or with an unknown one, or with a reader
without its role (`wpforms` with `definitions`); on `value` beside
`keys`, `keys` outside a table of keys, or a `value` that is a column of
the table's `keys`; on an entries block with neither `value` nor `keys`
nor `entry` with `user` or `payment`; on a column named in two places,
`input` without `field`, a `gravity-forms` or `fluent-forms` block that
reads values without `form`, a `ninja-forms` definition without
`field`, a `wpforms` block with `field` but no `form`, `payment` beside
`entry` in a block that reads values, and `entry`, `user`, or `payment`
on a definitions block; on `post_types` with an empty or repeated type,
on a block that reads a column, or without its post column (`entry`, or
`form` on a definitions block); on `types` on a block that maps none, or none
on an entries block that reads values; on a type or input mapped to a rule
outside the list, or a type `*`; on two blocks that read one value (one
column, keys that can match one key, or two submitter blocks of one
reader), but two entries blocks of different readers on keys, whose
readers tell their keys apart (Ninja Forms' `_field_<digits>` and
Flamingo's `_field_<name>` in one postmeta); and on a `forms` block
beside `action: keep` or `empty`, or `locations`. An error names the
block by its number in its table's list, a config's block by its
number in the config's table (`config forms 2`), and quotes no text of
a literal rule.

The blocks of the Gravity Forms pack (`packs/gravity-forms.yaml`), with
its other columns, keys, and types left out:

```yaml
  - suffix: gf_form_meta
    match: [form_id, display_meta, notifications]
    columns:
      form_id: keep
      display_meta:
        json:
          notifications.*.to: email-list
          notifications.*.fromName: sender-name
          confirmations.*.message: emails-in-text
    forms:
      - role: definitions
        reader: gravity-forms
        form: form_id
        value: display_meta
  - suffix: gf_entry
    match: [id, form_id, created_by]
    columns:
      id: keep
      form_id: keep
    forms:
      - {role: entries, reader: gravity-forms, entry: id, user: created_by}
  - suffix: gf_entry_meta
    match: [id, form_id, entry_id, meta_key, meta_value]
    columns:
      id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        userregistration_password: empty
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          # filler for a suffix, and for a prefix that is no choice
          name: {"2": keep, "3": first-name, "4": first-name, "6": last-name, "8": filler, "other": filler, "*": name}
          email: email
          phone: phone
          address: {"1": street, "2": street, "3": city, "4": state, "5": postcode, "6": country}
          textarea: filler
          fileupload: file-url
          # filler for a value that is no choice of its field
          checkbox: {"other": filler, "*": keep}
```

A config can read a form plugin's storage under a suffix of its own,
such as a plugin that archives Gravity Forms' entry meta in a table of
its own:

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_gf_entry_archive
    match: [id, form_id, entry_id, meta_key, meta_value]
    columns:
      id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        userregistration_password: empty
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          name: {"3": first-name, "6": last-name, "*": name}
          email: email
          textarea: filler
```

Its entries take their types from the definitions that the Gravity
Forms pack reads in `gf_form_meta` of the same site.

And the blocks of the Contact Form 7 pack, which read the keys of the
contact forms' and Flamingo's posts only:

```yaml
  - suffix: postmeta
    forms:
      - role: definitions
        reader: contact-form-7
        form: post_id
        keys: ["_form"]
        post_types: [wpcf7_contact_form]
      - role: entries
        reader: contact-form-7
        entry: post_id
        keys: ["_field_*", "_fields"]
        post_types: [flamingo_inbound, flamingo_contact]
        types:
          email: email
          textarea: filler
  - suffix: posts
    forms:
      - role: entries
        reader: contact-form-7
        entry: ID
        user: post_author
        post_types: [flamingo_inbound, flamingo_contact]
```

## Whole-table choices: action

`action` decides what happens to all the rows of a table:

- `keep`: the rows come out byte for byte, not swept, also with
  `--strict`. Only the always list still applies (see
  [The local file](#the-local-file-always-and-never)). Use it for a big
  log or cache table that you know holds no personal data: it saves the
  time of the sweep.
- `sweep`: the rows are kept, the table's column and key rules apply,
  and every other value is swept, also with `--strict`, which would
  otherwise remove or empty it.
- `empty`: the table keeps its `CREATE TABLE` and its other statements
  but has no rows, also without `--strict`.

A table with an `action` may name no `match` columns, so a suffix and an
action are enough to cover a plugin's table; its match columns, if any,
need no rule. A `keep` or `empty` table has no column, `keys`, `when`,
`address`, `locations`, or `forms` rules, and no `user`, `order`, or
`customer`, as no rule applies to its rows. A `sweep` table has no `locations`. The
built-in packs set no action. A config `action` on a built-in suffix,
such as `posts`, takes the built-in table whole: see
[Taking a built-in table whole](#taking-a-built-in-table-whole).

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: acme_logs
    action: empty
  - suffix: acme_cache
    action: keep
  - suffix: acme_submissions
    action: sweep
    columns:
      email: email
      message: filler
```

## Changing a built-in rule

A config table with the suffix of a built-in table and no `action` adds
to that table:
its columns, keys, `when` blocks, and addresses join the built-in ones.
It names no `match`, as the built-in table keeps its match columns, and
it cannot change the table's `key` or `value` column. Where the config
rules something otherwise than the built-in pack, the config's rule
replaces the built-in one:

- a column, a key, or a field of a serialized or JSON value (field by
  field: the value's other field rules stay);
- a key that a config key rule matches: the config's key rules come
  before the built-in ones, so a key that a config rule names, exactly
  or by a pattern, takes the config's rule, whatever built-in rule also
  matches it, exact or pattern. A config `recovery_mode_auth_key: keep`
  takes that key from core's `recovery_mode_auth_*`, and a config
  `secure_auth_*: keep` takes `secure_auth_key` from core's exact rule;
  among the config's own rules, an exact name wins over a pattern, and
  a longer pattern over a shorter one;
- a `when` block's column, and, in the rows that a config `when` block
  meets, the table's rule of each column that the block rules;
- the `user`, `order`, or `customer` column, and the `customer` key;
- a `forms` block: the config's block replaces each built-in block that
  reads one value with it, but a built-in entries block of another
  reader on keys, which stays beside it; a config entries block on keys
  that can match a built-in definitions block's keys replaces that
  block too, of any reader, so the definitions that it read no longer
  type their entries (a config `keys: ["_f*"]` of `ninja-forms` takes
  Contact Form 7's `_form`, and Flamingo's values become filler of no
  known type); and a config key rule that can match a key of a built-in
  forms block takes that key from the block, its rule in place of the
  block's;
- an address: the config's address replaces each built-in address that
  shares one of its fields, and a field whose rule the config changes
  leaves its address. An address left without its country, or without
  a city and a postcode, goes. A field of an address that went, or that
  a config address replaced, whose rule is still `city` or `postcode`,
  which works only inside an address, then takes the rule `empty`, and
  is listed as replaced: a config `country: empty` on WooCommerce's
  `wc_customer_lookup` lists `column country`, `column city`, and
  `column postcode`;
- `locations`.

With `--prefix`, a replaced built-in key rule that removes or empties
still applies in the options and sitemeta tables of another prefix (see
[How a dump table gets its rules](#how-a-dump-table-gets-its-rules)).

A config table with an `action` on a built-in suffix adds nothing to
the built-in table: it takes it whole (see
[Taking a built-in table whole](#taking-a-built-in-table-whole)).

The report names each built-in rule that the config replaced, by the
table's suffix and what it ruled. With `--prefix`, a key rule that this
list names, and that removes or empties, still applies in the options and
sitemeta tables of another prefix (see
[How a dump table gets its rules](#how-a-dump-table-gets-its-rules)).

- `column <column>` and `key <key>`, such as `column comment_agent`;
- `key <built-in key> for <config key>`, for a built-in key rule that a
  config key rule of another name takes the place of where both match,
  such as `key recovery_mode_auth_* for recovery_mode_auth_key`;
- `field <column or key>.<path>`, such as
  `field _wp_attachment_metadata.image_meta.credit`;
- `when <tested columns>: column <column>`, such as
  `when hook: column args`, for a column of a built-in `when` block, or
  for the table's rule of a column in the rows that a config `when`
  block meets; and `when <tested columns>: field <column>.<path>` for
  each field of the table's rule of a serialized or JSON value that the
  block's own field rules do not give the same, as the block's rule
  replaces the column's whole rule in those rows;
- `user column <column>`, `order column <column>`,
  `customer column <column>`, and `customer key <key>`, each with the
  built-in name;
- `address <fields>` for a table's address, `keys address <fields>` for
  one of a keys block, and `field <column or key> address <fields>` for
  one inside a value, the fields joined by `, `;
- `forms <reader> <role>`, such as `forms gravity-forms entries`, for
  a block that a config block replaced, and
  `forms <reader> <role> for key <config key>`, such as
  `forms ninja-forms entries for key _field_7`, for a block whose keys
  a config key rule can take;
- `locations`.

The lines come sorted by the table's suffix, then by what each rule
ruled, as text in byte order: so by its kind, such as `address`,
`column`, `customer column`, `field`, `forms`, `key`, `keys address`,
`locations`, `order column`, `table` (a built-in table taken whole),
`user column`, and `when`, then by its
name. The order of the config file does not change it.

A config rule equal to the built-in one replaces nothing and is not
listed. Two built-in packs that rule one thing
differently still fail the load: only the config wins. Two built-in
packs that both give a column or key field rules of the same form
(`serialized:` or `json:`) join them instead (see
[Writing a pack](#writing-a-pack)).

For example, to keep the browser of each commenter, which core empties,
and to remove the site's tagline, which core keeps:

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: comments
    columns:
      comment_agent: keep
  - suffix: options
    keys:
      rules:
        blogdescription: remove
```

The report then holds:

```text
built-in rule replaced by the config: comments column comment_agent
built-in rule replaced by the config: options key blogdescription
```

A value that a config rule keeps is still swept, but for the few that
[The sweep](sweep.md#the-sweep) lists.

## Taking a built-in table whole

A config table takes a built-in table whole, instead of adding to its
rules, when:

- it gives an `action` on a built-in suffix, such as `- suffix: users`
  with `action: keep`, or `- suffix: actionscheduler_logs` with
  `action: empty` for WooCommerce's big log table; or
- its suffix ends in a built-in suffix, such as `wp_users` or
  `acme_postmeta`: it takes the dump tables that its suffix fits, by the
  longest suffix (see
  [How a dump table gets its rules](#how-a-dump-table-gets-its-rules)),
  and a dump table that it does not fit, such as `wp_2_users`, keeps
  the built-in rules.

None of the built-in table's rules applies to the dump tables that the
config table takes: only the config table's own `action`, `match`, and
rules do. A config table with an `action` on a built-in suffix and no
`match` of its own keeps the built-in table's match columns, so it
takes only the dump tables that the built-in table took: `keep` on
`users` takes `wp_users`, not a plugin's `wp_acme_users` without core's
users columns, and, like the built-in table, needs the dump to give the
columns of its tables. A `match` of the config table replaces them, and
the built-in table keeps the dump tables that this `match` does not
fit: `keep` on `users` with `match: [acme_flag]` takes a users table
with an `acme_flag` column, while a `wp_users` without one keeps core's
rules. A config table whose suffix ends in a built-in suffix has only
its own `match`, which it needs when it has rules (see
[Whole-table choices](#whole-table-choices-action)); a `keep` or
`empty` table still holds no rules of its own. With a config table
`wp_users` whose `match` and rules name only a plugin's phone column,
the dump table `wp_users` gets that phone rule and none of core's
`users` rules: its other columns, the logins and emails included, are
swept as the columns that no rule names (with `--strict`, emptied, or
in a `PRIMARY KEY` or `UNIQUE` key given a filler per value or stopping
the run, as [How a dump table gets its rules](#how-a-dump-table-gets-its-rules)
says).

**Taking `users` takes its protection.** Core's `users` rules replace
each login, email, and display name and set every `user_pass` to a
value that matches no password. A config table that takes `users`
drops them. `keep` writes the logins, emails, and password hashes as
they are, so the old passwords work in the copy. `sweep`, or a suffix
such as `wp_users` whose rules leave those columns unnamed, leaves them
to the sweep: it replaces the emails that it finds and the logins and
display names as values of known users, and it empties each
`user_pass` by its name hint `pass` (see
[Name hints](sweep.md#name-hints)) instead of writing core's fixed
value. The users of a taken table stay known users: the first pass
still reads their logins, emails, display names, and URLs by core's
rules, so the sweep replaces them in every other swept table too (see
[The first pass and the names](core.md#the-first-pass-and-the-names)).

The report names each built-in table taken, by its suffix, with the
config suffix that takes it, among the built-in rules replaced. The
line names what the config takes, whatever the dump holds: it comes
from the config's suffixes, also when no dump table is taken, such as
a full-name suffix like `wp_users` under `--prefix`, which fits no
table. With `--prefix`, the line does not cover the options and sitemeta
tables of another prefix: the built-in rules that remove or empty still
apply there. They do not apply in a dump table whose name is exactly
PREFIX plus the config suffix, such as `wp_2_options` for
`suffix: 2_options` with `--prefix wp_` (see
[How a dump table gets its rules](#how-a-dump-table-gets-its-rules)).
For example:

```yaml wanonymizer.yaml
format: 1
tables:
  - suffix: users
    action: keep
```

```text
built-in rule replaced by the config: users table, taken by users
```

A taken table gets only that line, never a line per built-in rule.

## The local file: always and never

The local file holds:

- `format`: `1`, required, as in a pack: a missing `format`, or another
  value, fails the load;
- `always`: a list of words and phrases to replace wherever they stand;
- `never`: a list of values that the sweep must leave as they are.

Both lists are optional, and each entry is a string. An empty entry, an
`always` entry with neither a letter nor a digit (such as `--` or
`+ / +`, which no filler could change), an entry in both lists
(compared in ASCII without case), a key named twice, and any other key
fail the load.

```yaml wanonymizer.local.yaml
# Never commit this file: it can hold personal data.
format: 1
always:
  - Zentrino
  - Velmora Studio
  - Café Lunora
never:
  - help@acme-shop.it
  - help desk
  - 93.184.216.34
```

### The always list

Each entry of `always` is replaced wherever it stands as a whole word or
phrase, in any ASCII case: `Zentrino`, `ZENTRINO`, and `zentrino` all
match. A letter outside ASCII, such as `é`, matches only as written. An
occurrence is a whole word when the character before it and the one
after it are not an ASCII letter, digit, or `_`, or a letter outside
ASCII. So
`Zentrino-Shop` and `zentrino.example` hold the entry, while
`Zentrinos`, `zentrino_id`, and `MyZentrino` do not. In a statement that
the server reads in latin1, an entry is matched both in its latin1
(cp1252) bytes, such as `Caf\xe9 Lunora`, and in its UTF-8 bytes, as
old sites store UTF-8 text in latin1 tables; an entry with a character
that latin1 does not hold, such as `ł`, matches its UTF-8 bytes there.
A byte that is a letter of latin1, such as `\xe9` for `é`, is a letter
too. A serialized value in such a statement is read in its latin1
bytes, and the strings of a JSON value in UTF-8, as PHP's
`json_decode()` reads them. In text that holds JSON escapes,
such as the block attributes of a post's content, an escape next to an
occurrence counts as the character that it writes: `\n`, `\"`, and
`\u003e` part words, and `\u00e9` joins them.

Each occurrence becomes the entry's filler, which keeps the entry's
shape: an ASCII letter for each ASCII letter, an ASCII digit for each
ASCII digit, a letter outside ASCII of the same length in UTF-8 for
each letter outside ASCII (one of latin1 where latin1 holds the entry's
letter), and every other character, such as a space, a `-`, or a `.`,
as it is. A letter that starts the entry or follows white space is in
upper case, and every other letter in lower case, also one after a
`-`, an apostrophe, or a digit. So `Zentrino` becomes a filler such as
`Qhwlrtak`, `Café Lunora` one such as `Vozü Dakhmr`, and an order
number `40817-22` one such as `93150-67`. One entry gets one filler
text throughout a run, in any case of its occurrence, so the links
between rows stay; another run draws another filler. In a statement
that the server reads in latin1, the filler is written in the form of
each occurrence: in latin1 bytes where the entry is in latin1 bytes,
in UTF-8 bytes where it is in UTF-8. As the filler has the entry's
length in bytes, in UTF-8 and in latin1, and in characters, it fits
every column the original fits, and a serialized value keeps its `s:`
lengths. A filler never holds an entry as a whole word: one that would
is drawn again, and where every draw would, as when the list holds
each one-letter word, the entry becomes a mask of its shape instead,
`*` for each ASCII letter and digit, `·` for each letter of two bytes,
and a sign of the same length for a longer one, which holds no entry. The report counts only the occurrences
that changed.

The list applies last, after the rules and the sweep, to every string
literal that the output holds: the string values of the rows, the
strings inside serialized and JSON values (an entry written with `\u`
escapes in JSON included), the tables with `action: keep`, the location
rules, and the values that a rule keeps, such as post content,
`siteurl`, `home`, and `guid`; and the strings of the other statements,
such as the `COMMENT` and `DEFAULT` strings of a `CREATE TABLE` and the
strings of its partition rule. A value that the never list kept is still
checked. Hex and bit literals, such as
a blob that the dump writes as `0x...`, are not read: they keep their
bytes. Table and column names and the dump's comments, such as its
`-- Host:` line, are not read either.

**An entry that is in the site's domain changes the domain.** With
`Zentrino` in the list, `https://zentrino.example` becomes
`https://Qhwlrtak.example` in `siteurl`, `home`, each `guid`, and every
link, so the copy runs under a domain that does not exist. Leave the
domain's words out of the list if you need the domain, or change the
domain after the import with WP-CLI, which stays the way to move a
site:

```sh
wp search-replace <old-url> <new-url> --all-tables-with-prefix
```

[The site domain](restored-copy.md#the-site-domain) tells what to turn
off before this command, and has the commands for a network.

A run whose list changed `siteurl` or `home` says so in its report, in
place of the line that the domain was kept: read the new address with
`wp option get siteurl` after the import, and use it as `<old-url>`.

### The never list

The sweep replaces the emails, phone numbers, public IP addresses,
tokens, and values of known users that it finds in the values that no
rule changes, and the values under a hinted field name (see
[The sweep](sweep.md)). An entry of `never` stops that,
and only that: where what the sweep would replace equals an entry, in
ASCII without case, it stays as it is. In a statement that the server
reads in latin1, an entry is compared in its latin1 (cp1252) bytes too. Use it for values that are not
personal and that the copy needs, such as the shop's support address or
its public phone number.

- An email, a phone number, an IP address, or a token found inside a
  value stays when the text that the sweep found equals an entry; the
  others beside it are still replaced. Write a phone number as the dump
  writes it, such as `+1 202-555-0199`.
- A value under a hinted field name, or a value equal to a known user's
  login, email, display name, or URL, stays when the whole value equals
  an entry.
- A rule still replaces the same value: `help@acme-shop.it` in
  `wp_users.user_email`, which a rule replaces, gets a new address.

### What the lists never do

No entry is ever taken from the local file into the report, the JSON
report, stderr, or an error message: the report gives only counts of
the lists. A dump can still hold a word of a list in its own names, and
those names are printed as follows. A load error
of the local file names the file and the line, and never an entry: a
key that the format does not know is not named either, as a mistyped
line can hold a word of a list, while one of its own keys, `format`,
`always`, or `never`, is named when it is twice in the file. The names
that the report prints, of a table, a key, or a column of the dump, and
of a built-in rule that the config replaced, hold no entry of the
always or the never list: each occurrence of an entry in them, in any
ASCII case and whole word or not, such as `Zentrino` in
`zentrino_banner`, shows as a mask of its length, `********_banner`.
The mask is never the entry's filler, which the output's values hold,
so a reader of both cannot map the filler back to its entry. The
report masks more than the output: the output keeps `zentrino_banner`
as it is, as the always list replaces whole words only, and it does
not read table and column names. An error that stops a run and names
a table or a column of the dump masks each entry of either list in
that name the same way.
The output itself holds the values that the never list kept, by design.

## What the report shows

A run with the config and the local file of the
[Quick start](#quick-start) adds these lines at the top of the text
report, the counts as the dump holds them:

```text
config file read: wanonymizer.yaml
config file read: wanonymizer.local.yaml
occurrences of the always list replaced: 4
values kept by the never list: 2
```

and a line per dump table with a whole-table choice, after the tables:

```text
table wp_acme_cache, whole-table choice keep: its rows kept as they are, not swept
table wp_acme_logs, whole-table choice empty: 12 rows removed, its CREATE TABLE kept
```

A table with `sweep` gets the line
`table wp_acme_submissions, whole-table choice sweep: its rows kept, ruled where a rule names them, and swept, also with --strict`.
That config replaces no built-in rule; the config of
[Changing a built-in rule](#changing-a-built-in-rule) adds a line per
replaced rule after the config files:

```text
built-in rule replaced by the config: comments column comment_agent
built-in rule replaced by the config: options key blogdescription
```

The config files are named as given to `--config`, and the local file
by its derived path, only when it was read. The always count is the
occurrences replaced. The never count is what the never list kept from
the sweep: each email, phone number, IP address, or token found inside
a value, and each hinted or known user's value whole, as one.

The JSON report of `--report FILE` gets these keys, only in a run with
`--config`:

- `config_files`: the files read, as in the text report;
- `table_actions`: each dump table with a whole-table choice, with
  `name` and `action`;
- `config_overrides`: each built-in rule that the config replaced, and
  each built-in table that it took whole, with `suffix` and `what`, such
  as `{"suffix": "comments", "what": "column comment_agent"}` and
  `{"suffix": "users", "what": "table, taken by wp_users"}`;
- `always_replaced` and `never_kept`: the two counts.

The tables of the config show in the rest of the report as other
tables do, with their columns, rows, and sweep counts:

- a table with rules, `sweep` or not, as a ruled table or a table of
  keys, with its columns by class; a column that a config `when` block
  rules is listed by the weakest of its rules, so a column that the
  block keeps in some rows is listed as kept, never as replaced;
- a table with `keep` as a ruled table whose every column is kept, with
  no swept column;
- a table with `sweep` and no rule that applies to it as a table without
  a rule, with its swept line, also with `--strict`;
- a table with `empty` only in its whole-table choice line, which counts
  the rows removed.

The first line under `not checked by this run:`, and the first of the
JSON report's `not_checked`, names the packs whose tables have rules:
the built-in packs, core first, then the extension packs and the form
packs, WooCommerce last, and, in a run with `--config`, the project
config after them:

```text
Only the tables of the core, Subscriptions, Stripe, PayPal Payments, Memberships, Bookings, Gravity Forms, WPForms, Contact Form 7, Fluent Forms, Ninja Forms, and WooCommerce packs and of the project config have rules: every other table, the tables of other plugins and themes included, is a table without a rule.
```

A run that met an entry value of a `forms` block, of a built-in pack
or of the config, adds a count before `not checked by this run:`, here
with no definition in the dump of one form:

```text
form entry values filled with no known field type: 2; their field was deleted from its form, its form has no definition in the dump, or the form pack does not map its type.
```

The JSON report gets it as `form_values_without_type`.

A run that met a row that a pack of a WooCommerce extension rules (a
row of a table that such a pack declares, of a key that it names and
the core and WooCommerce packs do not, or that meets a `when` block
whose tests no earlier pack writes) adds a line on what those
packs keep, in both reports:

```text
Payment gateway customer, intent, charge, order, and refund IDs and subscription, membership, and booking dates were kept: with the shop's gateway account, an ID opens the payer's record, and the dates can match a bank statement or a calendar.
```

Neither report holds a value of the dump or an entry of the lists.

## Load errors

A file that fails to load stops the run before it writes anything, with
exit 1 and one line on stderr:

```text
wanonymizer: <file>:<line>: <reason>
wanonymizer: <file>: <reason>
```

The second form is for an error without a line, such as a missing file.
`<file>` is the path as given to `--config`, or the derived local file.
The config file fails to load on YAML that does not parse, a key that
the format does not know, a rule outside the list, a `format` other
than `1`, a suffix named twice, a `match` on a built-in suffix without
an `action`, or any
other check of this page. The local file fails on YAML that does not
parse, a key other than `format`, `always`, and `never`, one of those
keys named twice, a missing or wrong `format`, an entry that is not a
string or is empty, an `always` entry with neither a letter nor a
digit, and an entry in both lists; its errors never quote a word of
the file.

## Writing a pack

[A built-in pack for everyone](plugin-guide.md#a-built-in-pack-for-everyone)
tells step by step how to turn a config into a pack and open a pull
request. This section tells how the packs load together.

A pack is the same YAML as a config file: `format: 1`, and at least one
table. The built-in packs live in [`packs/`](../packs/), embedded in the
binary, and load in a fixed order that the code lists: `core.yaml`
first, then `woocommerce.yaml`, then the packs of the WooCommerce
extensions, then the packs of the form plugins (see
[The built-in packs](#the-built-in-packs)). A pack
file in `packs/` that the list does not name fails every load. A table
of a later pack with the suffix of an earlier
pack's table names no `match` and adds its rules to that table, as the
WooCommerce pack does with the core tables, and the extension packs
with the core and WooCommerce tables. Unlike the config, a pack
never replaces another pack's rule: a column, key, field, `when`
column, `user`, `order`, or `customer` column, customer key, key or
value column, address field, `locations`, or `action` that two packs
rule differently, or two `forms` blocks of two packs that read one
value, fails the load, so no rule wins by the order of the packs. A
`forms` block that two packs both give loads once.

Two packs can rule fields of one value: where both give a column or a
key field rules of the same form, both `serialized:` or both `json:`,
the later pack's fields join the earlier pack's, as the PayPal Payments
pack adds the PayPal order's fields to the session value whose
customer fields the WooCommerce pack rules. A field that both name
keeps its rule when the two give it the same rule; the load fails
where they give it different rules, where a path of one and a path of
the other can name the same field (as two paths of one pack fail, see
[Values inside serialized and JSON data](#values-inside-serialized-and-json-data)),
where a field is in two different addresses of the two, and where
their `else` differs. The addresses of both stay, an address that both
give the same once. A rule of one form against the other form, or
against a single rule, still fails.

Give each rule a comment that says why, as the built-in packs do.

Try a pack as a project config first: it takes the same keys, and
`--config` loads it after the built-in packs.

The format is `format: 1` until the first release. After it, a key that
is added, removed, or changes meaning raises the format.

## The built-in packs

The built-in packs load in this order; the report names them by the
name in the first column (see [What the report shows](#what-the-report-shows)):

| Pack | File | Written for | Read from |
|---|---|---|---|
| core | [`core.yaml`](../packs/core.yaml) | WordPress 7.1, single site and multisite | its public code |
| WooCommerce | [`woocommerce.yaml`](../packs/woocommerce.yaml) | WooCommerce 11.3.1 and its Action Scheduler 4.1.0 | its public code |
| Subscriptions | [`woocommerce-subscriptions.yaml`](../packs/woocommerce-subscriptions.yaml) | WooCommerce Subscriptions 9.5.0 | the GPL mirror `pronamic/woocommerce-subscriptions`, tag v9.5.0 |
| Stripe | [`woocommerce-stripe.yaml`](../packs/woocommerce-stripe.yaml) | WooCommerce Stripe Payment Gateway 11.3.0 | its public code, tag 11.3.0 |
| PayPal Payments | [`woocommerce-paypal-payments.yaml`](../packs/woocommerce-paypal-payments.yaml) | WooCommerce PayPal Payments 4.2.3, with the data of the retired PayPal Express Checkout | its public code, tag 4.2.3, and the last public code of PayPal Express Checkout (2023) |
| Memberships | [`woocommerce-memberships.yaml`](../packs/woocommerce-memberships.yaml) | WooCommerce Memberships 1.30.4 | closed source: the 1.26.11 code of a GPL mirror (2025) and WooCommerce's data-structure document of Memberships |
| Bookings | [`woocommerce-bookings.yaml`](../packs/woocommerce-bookings.yaml) | WooCommerce Bookings 3.19.0 | closed source: the 2.2.0 code of a GPL mirror (2024), the changelog up to 3.19.0, and Automattic's public list of the 3.x booking meta keys |
| Gravity Forms | [`gravity-forms.yaml`](../packs/gravity-forms.yaml) | Gravity Forms 3.2.3.1, with its Stripe, PayPal Checkout, Mailchimp, Signature, reCAPTCHA, and Web API add-ons | the GPL mirror `pronamic/gravityforms`, tag 3.2.3.1, and the add-ons' code in GPL mirrors of 2024 |
| WPForms | [`wpforms.yaml`](../packs/wpforms.yaml) | WPForms Lite 2.0.5.3 and WPForms Pro | the wordpress.org zip of Lite 2.0.5.3, and a third-party copy of Pro 2.0.3 |
| Contact Form 7 | [`contact-form-7.yaml`](../packs/contact-form-7.yaml) | Contact Form 7 6.2.6 and Flamingo 2.7.0 | their released zips |
| Fluent Forms | [`fluent-forms.yaml`](../packs/fluent-forms.yaml) | Fluent Forms 7.0.1 and Fluent Forms Pro | the wordpress.org zip of 7.0.1, and a copy of Pro 6.2.4 |
| Ninja Forms | [`ninja-forms.yaml`](../packs/ninja-forms.yaml) | Ninja Forms 3.16.3, without its paid add-ons | the wordpress.org zip of 3.16.3 |

The pages [WordPress core](core.md) and [WooCommerce](woocommerce.md)
tell what the core and WooCommerce packs change. In short, for the five
extension packs (each value and the risk that stays in
[What a run changes with the WooCommerce extensions](woocommerce.md#what-a-run-changes-with-the-woocommerce-extensions)):

- Subscriptions: a subscription (`shop_subscription`, in HPOS and as a
  legacy post) gets the order rules of the WooCommerce pack. It
  replaces a gift recipient's email, the recipients of its admin
  emails, and the CC and BCC of each of its emails; empties the
  external trigger token, the PayPal API usernames and profile IDs it
  keeps in options, PayPal Standard subscription
  profile IDs, and a deleted gift recipient's data; writes the fixed
  `https://example_[wc_subscriptions_siteurl]_.invalid` into its
  staging lock (the literal rule), so that every copy is a duplicate
  site whose renewals are manual; and keeps the schedule dates, the
  statuses, the links between subscriptions and orders, its failed
  scheduled actions and early renewal locks (also with `--strict`),
  and its tables, swept.
- Stripe: it empties the payment method IDs (`pm_`, `src_`, `card_`),
  the API keys, webhook secrets, and OAuth refresh tokens, and a saved
  method's fingerprint, birth date, and cashtag; replaces a saved
  method's email, and the payer's names, emails, phones, and street
  lines in the Stripe events and requests of Action Scheduler args,
  with an event's city and postcode by the address rules where its
  country sits beside them, else emptied; in those args, empties a
  payment method or source that Stripe expanded into an object with
  `empty-all` on a recursive path, its ID and the customer and charge
  IDs inside it included, as these IDs stay at their own places, a
  legacy card's ID (`card_`) in an event's charge (`card.id`) or
  customer (`default_source` and `default_card`, and the `sources` and
  `cards` lists whole), and the receipt URLs, the hosted voucher and
  instructions URLs, a cashtag, a tax ID, and the last 4 digits of an
  IBAN; in an event, empties the `next_action` of the event's object:
  a Boleto's voucher PDF and the number that pays it
  (`boleto_display_details` `pdf` and `number`), the
  microdeposit verification page
  (`verify_with_microdeposits.hosted_verification_url`), the
  redirect URL with the intent's client secret
  (`redirect_to_url.url`), the 3-D Secure 2 source ID
  (`use_stripe_sdk.three_d_secure_2_source`), and the values that open
  or pay the payment without the shop's account: the 3-D Secure page
  (`use_stripe_sdk.stripe_js`), Alipay's redirect
  (`alipay_handle_redirect.url`), Cash App's authorization URL and QR
  code images (`cashapp_handle_redirect_or_display_qr_code`
  `mobile_auth_url`, `qr_code.image_url_png`, `qr_code.image_url_svg`),
  WeChat Pay's QR code (`wechat_pay_display_qr_code` `data`,
  `image_url_png`, `image_url_svg`, `image_data_url`), Alipay's app
  values (`alipay_handle_redirect` `native_url`, `native_data`), Swish's
  authorization URL
  (`swish_handle_redirect_or_display_qr_code.mobile_auth_url`), the QR
  code data and images of Swish, PayNow, PromptPay, and Pix, only the
  QR code images of UPI (`qr_code.image_url_png` and `image_url_svg`),
  WeChat Pay's app values
  (`wechat_pay_redirect_to_ios_app.native_url` and each value of
  `wechat_pay_redirect_to_android_app`), the Konbini, Multibanco, and
  OXXO voucher numbers (`konbini_display_details.stores.*`
  `confirmation_number` and `payment_code`,
  `multibanco_display_details.reference`,
  `oxxo_display_details.number`), and a bank transfer's reference
  (`display_bank_transfer_instructions.reference`), the code that
  matches the transfer to the payment; in an event, also empties a bank
  transfer's `financial_addresses` whole with `empty-all` on a recursive
  path, as Stripe gives each customer a bank account of their own to
  send the money to, but a street line in it gets the fixed street;
  empties the `reference` of an
  order's `_stripe_multibanco` and the `client_secret` of the
  session's `wc_stripe_checkout_session`; removes its
  caches and transients and the plain-text `account_password` of older
  versions; and keeps the customer, intent, charge, checkout session,
  mandate, and refund IDs, and its webhook and OAuth state
  (`wc_stripe_wh_*`, `wc_stripe_oauth_*`, `wc_stripe_test_oauth_*`)
  and a payment method's settings
  (`woocommerce_stripe_<method>_settings`, named exactly for each of
  the 19 methods that Stripe 11.3.0 deletes when it is uninstalled),
  also with `--strict`; another plugin's option of the same shape has
  no rule. A city or postcode at a place of an event
  that no rule names is left to the sweep, and so is the ID of an event
  whose own object is a payment method or a source.
- PayPal Payments: it replaces the payer's, contact, and billing
  emails and phones, the merchant emails (also the `_production` and
  `_sandbox` ones of the 2.x `woocommerce-ppcp-settings`), a saved
  account's email, and in the session's `ppcp` value the payer, the
  shipping of each purchase unit (`purchase_units.*.shipping`: its
  name, email, phone, and address, read in each unit on its own), and
  the checkout form's billing and shipping fields, its
  `account_username` with the new login that the same string gets in
  the run (the users row's new login where it is that user's
  `user_login`; WordPress stores `sanitize_user()` of the typed name,
  so a name that it changed gets a different new login), its
  `order_comments` with filler, and the card holder's name
  (`ppcp-credit-card-gateway-card-name`) with a name;
  empties the card digits, nonces, setup tokens, the PayPal
  subscription ID, Express Checkout's billing agreement IDs, the client
  IDs and secrets (also the `_production` and `_sandbox` ones of the
  2.x settings), the OAuth details, the reCAPTCHA secrets, and
  Express Checkout's API credentials, and in the session the checkout
  form's `account_password` and nonces, the card, bank, and driver's
  license fields that another payment form posts (the key-name patterns
  `*-card-number`, `*-expiry`, `*-exp-month`, `*-exp-year`,
  `*-card-cvc`, `*-csc`, `*-account-number`, `*-routing-number`,
  `*-drivers-license-number`, `*-drivers-license-state`,
  `*-check-number`: the card number, expiry, and security code of
  WooCommerce's card form and of a SkyVerge framework gateway's form,
  the account and routing numbers of an eCheck form, and the driver's
  license number, its state, and the check number of a SkyVerge
  framework gateway's eCheck form; a card, bank, or license field under
  any other name is only swept), and
  each string of the payment source's `properties` (`empty-all`);
  removes the token, bearer,
  return-URL, and cart transients; writes the fixed date 1970-01-01
  into the payer's birth date in the session, a PHP `DateTime` whose
  time zone stays; and keeps the PayPal order, refund, tracking, and
  customer IDs. The payee of the session's PayPal order, the
  session's other PayPal keys, and the checkout form's fields that no
  rule names (a site's or another plugin's own field,
  `_wp_http_referer`) are kept and left to the sweep.
- Memberships: it empties the renewal login token; keeps a membership
  note by WooCommerce and its usernames, swept, and gives a staff note
  the core comment rules; and keeps the profile field values, swept.
  The profile field keys in user meta have no rule: their values are
  swept with the name hints of their slugs, so a `date_of_birth`, a
  `home_address`, or a `full_name` field is emptied or replaced, they
  are listed as keys without a rule, and `--strict` removes them. A
  membership's dates and links sit in meta keys that other plugins
  write too (`_start_date`, `_order_id`, …): they have no rule, so they
  are kept and swept and listed as keys without a rule, and `--strict`
  removes them.
- Bookings: it turns an availability rule's title into filler; empties
  the Google Calendar client ID, secret, and calendar ID; removes the
  refresh token, the stored encryption key and salt, and the token
  transients; replaces the booking emails' recipients; and keeps the
  bookings with their dates, time zone, and links.

Memberships and Bookings were written from older public code: a key
of a later version that the sources do not name is kept and swept, and
the report lists it as a key without a rule. Files outside the dump,
such as the Memberships uploads and CSV exports, are not covered.

The five form packs give each entry value the rule of its field's type
with `forms` blocks (see [Form plugins: forms](#form-plugins-forms)):
names, emails, and phones by their kinds, a logged-in submitter's name
equal to the account name the user's new name, and the suffix of a
Gravity Forms name, and its prefix when it is no choice of its field,
filler; an address with its
country and state kept, `1 Example Street`, `Example City`, and a
postcode drawn again valid for its country; free text, and a value of
no known type, filler; a file's URL or name `file-url`; choices,
numbers, and dates kept and swept, except a price that the visitor enters
in a Gravity Forms field, which is kept and not swept when it is a plain
amount and becomes filler when it is not, and a value of a Gravity Forms
choice field or of a Contact Form 7 `checkbox`, `radio`, or `select` tag
that is no choice of its field, which becomes filler (whole, but in a
list of strings, where only the strings that are no choice do), and each
value of a Gravity Forms `multi_choice` or `image_choice` field, whose
types the pack does not map, which becomes filler; passwords, card
fields, and captcha responses emptied. Each value and the risk that stays are in
[What a run changes with the form plugins](forms.md).
In short:

- Gravity Forms: it reads `display_meta` of `gf_form_meta` and rules
  `gf_entry_meta` by input ID, the drafts' `submission` JSON, and the
  per-file rows, each keyed by the SHA-512 of its new URL; draws the
  drafts' resume token again (`hash`); empties the plain-text
  registration password, the feeds' status messages, the REST API
  secrets, the license key, the site secret, and the add-ons' secrets
  (an encrypted settings value whole); removes the rows that copy an
  entry's values (`gform_product_info_*` and `payment_element_order`);
  turns the names, descriptions, and option texts of the items and
  discounts in `submission_data`, its coupon codes (`filler-or-id`), and
  the names and descriptions of the items in `order_data` into filler;
  replaces the notifications' literal addresses (`email-list`, merge
  tags kept), the sender's name, and the addresses inside a confirmation message (`emails-in-text`),
  and the same in the copies of both inside `display_meta`, with each
  other email address in these copies; turns a
  staff note into filler; and keeps every other byte of the definitions,
  and the payment tables and gateway IDs.
- WPForms: it rules a Pro entry's `fields` JSON by each field's own
  `type`, and `wpforms_entry_fields` by the type of the same field of
  its entry; links each payment to its entry with `payment`, so the
  payment meta and the title (`name-or-email`) follow the entry's
  submitter; empties the logs' message and the queued tasks' data, the
  card fields, the protected files' hashes, and the license, crypto
  key, captcha, payment, provider, and Lite Connect secrets; replaces
  the form posts' notification addresses and sender name
  (`settings.notifications.*`), and the literal addresses in a
  notification's subject and message and a confirmation's message
  (`emails-in-text`), the legacy notification keys of a form before
  1.4.3, and the PayPal Standard receiver address, and empties each key
  of WPForms' own redaction list at any depth (`**.password`,
  `**.form_locker_password`, `**.secret`, and the like), keeping every
  other byte of a form's JSON unswept (`sweep: false`); and keeps the
  gateway IDs.
- Contact Form 7: it reads the form tags of `_form` and rules
  Flamingo's `_field_<name>` keys by the tag of that name; replaces the
  mails' recipients and the addresses of their sender and headers;
  gives Flamingo's sender `Name <address>` and a contact's lines
  `name-and-email`, and a contact's slug `email-slug`; turns a
  message's subject and content into filler and empties its slug and
  `_akismet`; and empties the `wpcf7` option's secrets.
- Fluent Forms: it reads `form_fields` of `fluentform_forms` and rules
  the submissions' and drafts' `response` JSON and the entry detail
  rows by each field's `element`; empties the drafts' hash, the entry
  hash, the logs' description, the scheduled feeds' data and note, the
  card digits, the feeds' webhook URLs, and the captcha, gateway,
  integration, encryption, and license secrets; replaces the
  notification and approval addresses and the payers' data of the
  payment tables; and keeps the gateway IDs.
- Ninja Forms: it reads `nf3_fields` and a repeater's `fields` setting
  and rules the `_field_<id>` keys of a submission, a repeater's cells
  by its children's types; replaces the email actions' addresses and
  sender name in `nf3_action_meta`, `nf3_chunks`, and `nf3_upgrades`;
  empties a signature, a submission held for a payment
  (`_wp_session_<id>`), the captcha secrets, every add-on's license
  (`"*_license": empty-all`), and the PayPal signing secret; and keeps
  the PayPal IDs and every field setting of `nf3_field_meta` byte for
  byte (`keys: ["*"]`).
