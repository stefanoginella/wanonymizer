# Write rules for a plugin

This page tells step by step how to add rules for a plugin, a theme, or
a custom table that wanonymizer has no rules for. The first part is for
[one site](#rules-for-one-site), with a project config. The second part
tells how to turn such a config into
[a built-in pack](#a-built-in-pack-for-everyone) and open a pull request.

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

You need wanonymizer and a dump of the site. As written, the commands of
steps 1 to 6 read a made-up dump, `example.sql`, and write
`example-out.sql` and `example-report.txt`. The real dump has another
name, `dump.sql`, as in the [recipes](recipes.md), so that you do not
overwrite it or test on it by mistake. Step 7 runs the rules on it.

You can do steps 1 to 4 in one of two ways:

- With the example: save the made-up dump below as `example.sql`, and run
  the commands as they are.
- With your own site: in the commands of steps 1 to 3, write `dump.sql`
  for `example.sql`, `out.sql` for `example-out.sql`, and `report.txt`
  for `example-report.txt`, and the names of your plugin for those of
  Acme Repairs.

This is the made-up dump:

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

Run the tool without a config, here on the made-up dump:

```sh
wanonymizer anonymize example.sql -o example-out.sql 2> example-report.txt && echo "The run is complete."
```

Without the line `The run is complete.`, the run failed, and
`example-report.txt` holds the error.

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
the output, here that of the made-up dump:

```sh
grep -A 1 'INSERT INTO `wp_acme_repairs`' example-out.sql
```

```text
INSERT INTO `wp_acme_repairs` VALUES
(1,'Ada Example','kaitlin.clark.ulw4@example.com','(422) 463-8385','Laptop','Broken screen. Ada is at home after 6.','{"pickup":{"who":"Ada Example","where":"12 Sample Road"},"parts":[{"sku":"LCD-15","note":"Ask Ada first"}]}','2026-12-01 10:00:00');
```

The name, the street, and the texts are still there. So they need rules.
In a real dump, such a line can hold a whole table: add `| head -c 2000`
to see its start.

### Step 3: learn what each value holds

The `CREATE TABLE` in the dump gives the columns, here in the made-up
dump:

```sh
grep -A 11 'CREATE TABLE `wp_acme_repairs`' example.sql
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
so you see at once what stays. The made-up dump of the example is already
such a file. For your own plugin, make a new file `example.sql`, never in
the place of `dump.sql`. Copy the `CREATE TABLE` statements of the tables
from your real dump into it, and write one row or two of your own under
each. Fill every column, key, and field. PHP writes a serialized value
for you:

```sh
php -r 'echo serialize(["shop" => "Acme Repairs", "notify" => ["contact" => "Bea Sample"]]);'
```

Then run the tool on the made-up dump with the config:

```sh
wanonymizer anonymize example.sql -o example-out.sql --config wanonymizer.yaml 2> example-report.txt && echo "The run is complete."
```

Go on only when the command prints `The run is complete.` Without this
line, the run failed, and an `example-out.sql` that is there is from an
earlier run, without your last rules. A mistake in the config stops the
run with one line in `example-report.txt`, such as this one for a rule
that does not exist:

```text
wanonymizer: wanonymizer.yaml:10: table 1: acme_repairs: column customer: unknown rule "fullname"
```

### Step 6: check the output and the report

First search the output of the made-up dump for every made-up value that
must be gone:

```sh
grep -nE 'Ada Example|Bea Sample|acme-shop|555-0123|Sample Road|made-up' example-out.sql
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

Now run the tool on the real dump, `dump.sql`, with the same config:

```sh
wanonymizer anonymize dump.sql -o out.sql --config wanonymizer.yaml 2> report.txt && echo "The run is complete."
```

Without the line `The run is complete.`, the run failed, `report.txt`
holds the error, and an `out.sql` that is there is from an earlier run,
without these rules: do not use it.

Check `report.txt` as in step 6, and look at some rows of each table in
`out.sql`: real data can hold a field or a key that your made-up rows do
not. [Recipes](recipes.md#a-site-with-a-custom-plugin) has the steps from
here to a copy that is safe to open.

After an update of the plugin, do step 1 again with your config: a new
table, column, or key shows there.

## A built-in pack for everyone

A pack is a rule file that is built into the tool. It covers a plugin for
everyone, without a config. A pack for a public plugin or theme is
useful; the tables of one site stay in the config of that site.

### Before the work: open an issue

Open an issue with the
[Idea form](https://github.com/stefanoginella/wanonymizer/issues/new?template=idea.yml)
before you write the pack, and wait for the answer: a pack that does not
fit the project then costs you no work. Name the plugin, its version, and
the tables and keys where it keeps personal data. Do not put real data in
the issue, the pack, or the test, as all of them are public.

### What the pull request holds

A pull request for a new pack holds these four parts:

1. the pack, `packs/acme-repairs.yaml`;
2. its line in `internal/packs/packs.go`;
3. a Go test with made-up values,
   `cmd/wanonymizer/acme_repairs_test.go`;
4. its docs.

You need Go, `make`, and `curl` (see [Development](development.md)). Fork
the repository, clone your fork, and make a branch. The commands below
run in the folder of the clone.

### Step 1: add the pack

Copy your config to `packs/acme-repairs.yaml`: the format is the same.
Then:

- Start the file with a comment that names the plugin, the version that
  you read, and where you read it: its public code with the tag, its
  released zip, or its documentation. The first lines of
  [`packs/woocommerce-bookings.yaml`](../packs/woocommerce-bookings.yaml)
  are an example.
- Give each rule, or each group of rules, a comment that says what the
  value holds and why it has this rule.
- Cover each table, key, and field of the plugin, not only those of your
  site.
- Take out what belongs to your site only.

A pack cannot change a rule of another pack, as a config can: two packs
that rule one column or key differently stop every run (see
[Writing a pack](packs.md#writing-a-pack)).

### Step 2: add its line to the list

In [`internal/packs/packs.go`](../internal/packs/packs.go), add a line at
the end of the list `builtinPacks`:

```go
	{file: "acme-repairs.yaml", name: "Acme Repairs"},
```

`name` is the name that the report prints. A pack for an extension of
WooCommerce also gets `extension: true`, after the name, and stands after
the other extensions: the report then says that the IDs of payment
gateways and the dates were kept.

Without this line, every run stops with
`pack acme-repairs.yaml: not in the load order of the built-in packs`.

### Step 3: add a test

Add the file `cmd/wanonymizer/acme_repairs_test.go`. The test gives each
value that must go a made-up mark, here `rcnry` or the phone number
`555-0199`, and fails when a mark is in the output:

```go
package main

import (
	"strings"
	"testing"
)

// The Acme Repairs pack: a rule replaces, empties, or removes each value
// with a canary (rcnry, 555-0199), the sweep changes nothing, and the
// values that the rules keep stay.
func TestAcmeRepairsRulesReplaceEachPersonalValue(t *testing.T) {
	settings := phpArr([]phpElem{
		{"shop", phpStr("Acme Repairs")},
		{"notify", phpArr([]phpElem{
			{"contact", phpStr("Rcnry Contact")},
			{"email", phpStr("rcnry.notify@mail.test")},
		})},
		{"sms_code", phpStr("rcnry-code")},
	})
	in := "SET NAMES utf8mb4;\n" +
		"CREATE TABLE `wp_acme_repairs` (`id` bigint, `customer` varchar(100), `email` varchar(100)," +
		" `phone` varchar(40), `device` varchar(100), `problem` text, `details` text, `created_at` datetime);\n" +
		"INSERT INTO `wp_acme_repairs` VALUES (1,'Rcnry Customer','rcnry.customer@mail.test','555-0199','Laptop'," +
		"'rcnry problem','{\"pickup\":{\"who\":\"Rcnry Who\",\"where\":\"12 Rcnry Road\"}," +
		"\"parts\":[{\"sku\":\"LCD-15\",\"note\":\"rcnry note\"}]}','2026-12-01 10:00:00');\n" +
		"CREATE TABLE `wp_options` (`option_id` bigint, `option_name` varchar(191)," +
		" `option_value` longtext, `autoload` varchar(20));\n" +
		"INSERT INTO `wp_options` VALUES (1,'acme_repairs_settings'," + sqlStr(settings) + ",'yes');\n" +
		"CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint," +
		" `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `wp_usermeta` VALUES (1,7,'acme_home','12 Rcnry Road'),(2,7,'acme_pickup_code','rcnry-pickup');\n"

	r, report, raw := anonymizeDump(t, in)

	assertNoCanary(t, "the output", r.stdout, "rcnry", "555-0199")
	assertColumnsNotSwept(t, raw, "wp_acme_repairs")
	assertKeyTableNotSwept(t, raw, "wp_options")
	assertKeyTableNotSwept(t, raw, "wp_usermeta")
	if len(report.UnreadableValues) != 0 {
		t.Errorf("the run could not read, and so emptied: %+v", report.UnreadableValues)
	}
	for _, kept := range []string{"Laptop", "LCD-15", "2026-12-01 10:00:00", "Acme Repairs"} {
		if !strings.Contains(string(r.stdout), kept) {
			t.Errorf("the output does not hold %q, which a rule keeps", kept)
		}
	}
	if strings.Contains(string(r.stdout), "acme_pickup_code") {
		t.Error("the output holds the row of acme_pickup_code, which a rule removes")
	}
}
```

The functions that it calls, such as `anonymizeDump` and `phpArr`, are in
other test files of the same folder. `phpArr` and `phpStr` write a
serialized value with the right lengths. Use only the domain `mail.test`
or `example.com` for an email, and only `555` numbers for a phone.

Run the test:

```sh
go test -run TestAcmeRepairs ./cmd/wanonymizer/
```

A test is of use only when it fails without the rules. To see that,
change a rule in the pack to `keep`, for example `customer: keep`, and run
the test again. It must fail with a line such as this one:

```text
the output holds the canary "rcnry": "NSERT INTO `wp_acme_repairs` VALUES (1,'Rcnry Customer','doris.ayers.hxxh@exampl"
```

Change the rule back, and do the same for each other rule but `keep`.
Then delete a rule for a moment, such as `email: email`. The test must
fail here too: the sweep replaces the email by its column name, and the
test says that the value has no rule.

### Step 4: change the docs

A new pack changes these pages:

| File | What to change |
|---|---|
| `docs/packs.md` | Under [The built-in packs](packs.md#the-built-in-packs), a row in the table and an item in the list, on what the pack changes and what it keeps. Under [What the report shows](packs.md#what-the-report-shows), the line that starts with "Only the tables of the core", which names every pack. |
| `docs/packs.md`, for a pack that is neither for an extension of WooCommerce nor for a form plugin | The two places that list the kinds of packs in their order: the paragraph above that line, under [What the report shows](packs.md#what-the-report-shows), and the load order at the start of [Writing a pack](packs.md#writing-a-pack). |
| `docs/report.md` | The same line that names every pack, under [The text report](report.md#the-text-report). |
| `docs/sweep.md` | The first paragraphs, and [What has no rules yet](sweep.md#what-has-no-rules-yet), which name the plugins with rules. |
| `README.md` | The list under "What it changes". The page has at most 200 lines, so make room for a new line. |
| `docs/woocommerce.md` or `docs/forms.md` | For an extension of WooCommerce or a form plugin: what the run changes, and the risk that stays. |

Never write that the output is anonymous, or that it meets a law. Say
what the pack changes and what stays. The maintainer writes the changelog
at the release.

### Step 5: run the checks

```sh
go test -short ./...
```

With a new pack, two tests fail, and that is expected:
`TestAFileRunWritesTheOutputsOfTheRecordedBase` and
`TestAGzipFileOrAnOutputFileWritesTheOutputsOfTheRecordedBase`. They
compare the reports with recorded ones, and the line that names every
pack is now longer. Leave these tests and their recorded file as they
are, and say in the pull request that they fail. Their messages must name
only `stderr.txt` and `report.json`, and show only that line. A message
that names `dump.sql` means that your rules change the data of another
plugin: make `match` or the key names narrower.

Every other test must pass. Then install the tools of the checks, and run
the other checks:

```sh
make tools
make fmt vet lint tidy build deps
```

`make check` runs these checks and all the tests, but it stops at the two
tests above.

### Step 6: open the pull request

Commit with a message in the form of
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/),
such as `feat(packs): add the Acme Repairs pack`. Push the branch to your
fork, and open a pull request to the `main` branch. In its text:

- link the issue;
- name the plugin, the version, and where you read its code;
- say what the pack keeps, and why;
- name the two tests that fail.
