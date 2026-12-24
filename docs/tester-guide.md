# Test the tool on a real site

This page tells step by step how to try wanonymizer on the dump of a
real site: run it, search the output for personal data that stayed, check
that the copy works, and report what you find with made-up values only.

You work with the personal data of real people. These rules hold for
every step:

- Use only the dump of a site whose data you are allowed to use.
- The dump, the output, the report, and the result of each search are
  private. Never paste a part of them, or a screenshot of the copy, into
  an issue, a chat, or an LLM service.
- What you report holds only values that you made up.
  [Step 7](#step-7-show-the-problem-in-a-small-made-up-dump) tells how.

The output lines on this page come from a small made-up dump. It has one
user, Ada Example, and a table `wp_acme_leads` of a made-up plugin.

## What you need

- The newest version of wanonymizer (see [Install](install.md)).
  `wanonymizer --version` prints yours, and the
  [releases page](https://github.com/stefanoginella/wanonymizer/releases)
  shows the newest one.
- A terminal on macOS or Linux. The commands use only `grep`, `sort`,
  `awk`, and other tools that both systems have.
- For step 6, what [Recipes](recipes.md#what-you-need) lists for a copy
  of the site.

## Step 1: get the dump

Do steps 1 and 2 of
[A local developer copy](recipes.md#a-local-developer-copy). You then
have the dump as `~/wanonymizer/dump.sql`, in a folder that only you can
read. All the commands below run in this folder:

```sh
cd ~/wanonymizer
```

If your dump is a `.gz` file, unpack it first with
`gunzip dump.sql.gz`: the tool reads such a file, but the searches of
step 4 do not.

When the raw dump must not leave the server, do only step 1 of that
recipe, and do steps 2 to 4 of this page on the server, in the same
folder. Then copy only `out.sql` and `report.txt` to your machine.

## Step 2: run the tool

```sh
wanonymizer anonymize dump.sql -o out.sql --style synthetic 2> report.txt && echo "The run is complete."
```

Go on only when the command prints `The run is complete.` Without this
line, the run failed, and `report.txt` holds the error. An error is a
result too: see [When the run fails](#when-the-run-fails).

`--style synthetic` makes the replacements easy to see: a name becomes
`User cqgc`, and an email `user-cqgc@example.com`. The default style
takes real first and last names from public lists, so a new name can be
equal to a name that you search for in step 4.

## Step 3: read the report

Open `report.txt`. It tells where personal data can still be:

- `swept table`: the table has no rules. Only the counted values changed.
- `keys without a rule, rows kept and swept:`: the same, for the settings
  and the meta data of plugins.
- `not checked by this run:`: the kinds of data that no run finds, such
  as a name inside a text.

This is such a line for the made-up dump:

```text
swept table wp_acme_leads: 2 rows; values changed: 1 email, 1 phone, 0 IP, 0 token, 0 known user, 0 name hint
```

Write down the names of the tables and keys that can hold personal data:
look at them first in step 4.
[What to check in the report](recipes.md#what-to-check-in-the-report)
explains more lines.

## Step 4: search the output for personal data

Do this step in one terminal window, and close the window after it. The
first line makes the tools read the dump byte by byte, whatever its
charset. The second command writes each row of the output on its own
line, with the name of its table in front:

```sh
export LC_ALL=C
awk '
  /^INSERT/ { split($0, part, "`"); table = part[2] }
  /^(INSERT|\()/ { gsub(/\),\(/, ")\n" table ": ("); $0 = table ": " $0 }
  { print }
' out.sql > rows.txt
```

### Search for values that you know

Make a file `values.txt` with a text editor, not with a command: a
command with a real name stays in the history of your shell. Write one
value per line, and leave no empty line, as an empty line finds every
row. Good values are:

- the names, emails, and phone numbers of a few users, customers, and
  people who sent a form;
- their streets, and an IP address;
- a password or an API key from the settings of a plugin.

The dump can write a quote or a letter with an accent in another way. For
such a name, write only a part without it, such as `Brien` for `O'Brien`.

The first command counts each value that is still there, and the second
one shows the start of each row that holds one. A short value, such as
`Ada`, is also found inside longer words:

```sh
grep -a -o -i -F -f values.txt rows.txt | sort | uniq -c
grep -a -i -F -f values.txt rows.txt | cut -c 1-300
```

For the made-up dump, with five values in `values.txt`, they print:

```text
   1 2015550147
   1 Ada Example
   1 Bea Sample
```

```text
wp_acme_leads: INSERT INTO `wp_acme_leads` VALUES (1,'Bea Sample','user-w2gg@example.com','Ada Example asks for a call at (404) 936-7137.','2026-12-01 10:00:00')
wp_acme_leads: (2,'Cy Sample','2015550147','My number at work is 555-0188.','2026-12-02 10:00:00');
```

The email and the number `(201) 555-0123` are gone. Two names and a
number stayed.

The second command shows only the first 300 characters of a row. This
command finds the values that stand further in a row, such as in a long
post. For each one, it prints the start of the row, then ` ... `, then
the value with the 100 characters before and after it:

```sh
awk '
  NR == FNR { if ($0 != "") value[++count] = tolower($0); next }
  {
    row = tolower($0)
    for (i = 1; i <= count; i++) {
      from = 302 - length(value[i])
      while (at = index(substr(row, from), value[i])) {
        from += at
        print substr($0, 1, 150) " ... " substr($0, from - 101, 200 + length(value[i]))
      }
    }
  }
' values.txt rows.txt
```

### Search for emails and phone numbers that you do not know

This command lists the emails that are no replacement. It leaves out the
domains that the tool keeps on purpose, such as `example.com`, and image
names such as `logo@2x.png`:

```sh
grep -a -o -i -E '[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}' rows.txt | grep -v -i -E '[@.](example\.(com|net|org)|test|example|invalid|localhost|png|jpe?g|gif|webp|avif|svg)$' | sort | uniq -c
```

A new phone number looks like a real one. So these commands list the
numbers that are in the dump and in the output too:

```sh
for file in dump out; do
  grep -a -o -E '([0-9]{1,3}[.]){3}[0-9]{1,3}|\+[0-9]{8,15}|[+(]?[0-9]{1,4}[)]?([ ./-]+[(]?[0-9]{2,8}[)]?){1,6}' $file.sql | grep -E '([^0-9]*[0-9]){7}' | sort -u > $file-numbers.txt
done
comm -12 dump-numbers.txt out-numbers.txt | grep -v -E '^([(]?[0-9]{4}-[0-9]{2}-[0-9]{2}|([0-9]{1,3}[.]){3}[0-9]{1,3}$)'
```

For the made-up dump, the first search prints nothing, and the second one
prints this number:

```text
555-0188
```

The commands leave out IP addresses and most dates, but the list can
still hold versions and other numbers that are no phone number. It can
also hold amounts, map coordinates, and the date in the slug of an order,
which stay on purpose. It does not hold a number in digits only, such as
`2015550147`: search for such a number with `values.txt`. For a dump of
some hundred MB, these commands can take a minute or more.

To see where a value of these lists stands, add it to `values.txt`, and
run the commands of
[Search for values that you know](#search-for-values-that-you-know)
again.

### Find the column or the key

A bug report names the place of the value. Each row starts with its
table. The columns are in the order of the `CREATE TABLE`, which this
command prints:

```sh
LC_ALL=C awk '/^CREATE TABLE.*`wp_acme_leads`/ { show = 1 } show { print } show && /;[[:space:]]*$/ { exit }' out.sql
```

So `2015550147` is in the third column, `contact`. In a table such as
`wp_options` or `wp_postmeta`, the row also holds the key, such as
`acme_settings`, before the value.

Look also at some rows of each table that you wrote down in step 3:

```sh
grep -a '^wp_acme_leads: ' rows.txt | head -n 20 | cut -c 1-300
```

For a table with long rows, write a larger number than `300`.

## Step 5: compare with what is known to stay

Many values stay on purpose, or because no pattern finds them. Do not
report these, unless the list of bugs below the table names them:

| What stayed | Where it is described |
|---|---|
| a name, a street, or another text without a pattern; a phone number in digits only or without its area code; a value in base64 or hex | [What the sweep does not find](sweep.md#what-the-sweep-does-not-find) |
| a decimal number such as `120.491803`, also a phone number with one point such as `612.345678`; the date and time in the slug of an order, such as `order-apr-01-2018-0844-pm` | [What the sweep finds](sweep.md#what-the-sweep-finds) |
| a pixel size or a density mark in an image file name, such as `made_up_02-1024x1024.jpg` or `logo@2x-min.png` | [Image file names](sweep.md#image-file-names) |
| data of a plugin or a theme without rules | [What has no rules yet](sweep.md#what-has-no-rules-yet) |
| the site domain | [The site domain](restored-copy.md#the-site-domain) |
| dates and user IDs | [The dates that stay](core.md#the-dates-that-stay) |
| order totals, transaction IDs, and some postcodes and cities of a shop | [The risk that stays in a shop](woocommerce.md#the-risk-that-stays-in-a-shop), and [with the extensions](woocommerce.md#the-risk-that-stays-with-the-extensions) |
| the choices and dates of a form entry, and the texts of the form itself | [The risk that stays with the form plugins](forms.md#the-risk-that-stays-with-the-form-plugins) |

The names and the numbers that stayed in the made-up dump are of the
first kind.

These are bugs, so report them:

- a value in a column or a key that the pages of
  [WordPress core](core.md), [WooCommerce](woocommerce.md), or the
  [form plugins](forms.md) list as replaced, emptied, or removed;
- an email, a phone number, an IP address, or a key in a form that
  [What the sweep finds](sweep.md#what-the-sweep-finds) describes;
- a value without a rule that is, as a whole, the login, the email, the
  display name, or the URL of a user;
- a value in a column, a key, or a field without a rule whose name tells
  what it holds, such as `first_name`, `phone`, or `street`. There, a
  name, a street, and a phone number in digits only must change too.
  [Name hints](sweep.md#name-hints) lists these names and the exceptions.

For a public plugin without rules, you can suggest a pack: see
[A built-in pack for everyone](plugin-guide.md#a-built-in-pack-for-everyone).

## Step 6: check that the copy works

**Do not open a page of the copy yet.** A copy that starts can send email
to real people, call a payment service, or send a request to the live
site. [A restored copy](restored-copy.md#turn-off-email-scheduled-tasks-and-payments)
tells how to turn this off, and each recipe has it in its steps.

Make the copy with the recipe for your site. You already ran the tool, so
start after that part, and leave out each step that deletes a file:

- one site: steps 5 to 9 of
  [A local developer copy](recipes.md#a-local-developer-copy);
- a network: steps 2 to 9 of
  [A multisite network](recipes.md#a-multisite-network);
- a shop: steps 3 to 5 of [A shop](recipes.md#a-shop).

Then log in to wp-admin, and check these points:

- The import ended without an error.
- The list of users has as many users as the line `users table` of the
  report. On a network, look at the Users screen of the network admin:
  the one of a site lists only the users of that site.
- The home page, some posts, and some pages show the same content as the
  real site.
- The screens of each plugin open, and its settings are there.
- In a shop, the products, the orders, and the customers are there. For a
  form plugin, the forms and their entries are there.

These differences are expected, so do not report them:

- No old password works, and a post with a password opens with another
  one (see [Before you start the copy](../README.md#before-you-start-the-copy)).
- A plugin asks for its key or its connection again, as the run empties
  or removes secrets.
- Email, scheduled tasks, payments, and requests to other sites do not
  work, as you turned them off.
- Images and other files are missing when you did not copy them: they are
  not in the dump.
- An image is missing when its file name held a phone number or an email
  address: the run changes the name in the dump, but not the file (see
  [Image file names](sweep.md#image-file-names)).

## Step 7: show the problem in a small made-up dump

A bug report needs a short input that shows the problem. Write it from
zero, so that no real value is in it:

1. Make a new file `small.sql`. Copy the `CREATE TABLE` of the table into
   it, from the command of
   [Find the column or the key](#find-the-column-or-the-key). When the
   name of a table, a column, or a key names a client or a person, change
   it. The tool does not change a table definition: delete each `COMMENT`
   of a column or the table, and make up every other text in quotes that
   can be real, such as a `DEFAULT` value.
2. Write one `INSERT` with one row. Make up every value, also those that
   are not part of the problem. Do not copy a real row to change it: one
   value is easy to miss.
3. Give the made-up value the same form as the real one: the same
   spaces and signs in a phone number, or the same fields in a serialized
   or JSON value.
   [Test the rules with made-up data](plugin-guide.md#step-5-test-the-rules-with-made-up-data)
   shows how PHP writes a serialized value for you.

For an email that stayed, do not use `example.com` or a domain that ends
in `.test`: the tool keeps these on purpose. Invent another domain, such
as `acme-shop.it`.

This is `small.sql` for the number in the column `contact`:

```sql
CREATE TABLE `wp_acme_leads` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `customer` varchar(100) NOT NULL,
  `contact` varchar(100) NOT NULL,
  `message` text NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
);
INSERT INTO `wp_acme_leads` VALUES (1,'Dee Invented','2015550199','A made-up message.','2026-12-03 10:00:00');
```

Run the tool on it, and check that the made-up value stays too:

```sh
wanonymizer anonymize small.sql -o small-out.sql 2> small-report.txt && echo "The run is complete."
LC_ALL=C grep -a -n '2015550199' small-out.sql
```

```text
The run is complete.
9:INSERT INTO `wp_acme_leads` VALUES (1,'Dee Invented','2015550199','A made-up message.','2026-12-03 10:00:00');
```

When the made-up value changes, the small dump does not show the problem
yet. Compare its form with the real one: the grouping of a number, the
type of the column, the name of the key, or the fields around the value.
A rule can also need another table of the dump, such as the users or the
definition of a form: add it, with made-up values.

### When the run fails

First look for the statement in
[What a run stops on](input.md#what-a-run-stops-on): a run stops on some
statements on purpose. The error gives the line of the dump, such as 651
in `dump.sql:651`. This command shows the start of that line:

```sh
LC_ALL=C awk 'NR == 651 { print substr($0, 1, 300); exit }' dump.sql
```

The line can hold real data. Write a statement of the same form with
made-up values in `small.sql`, and check that the run stops on it with
the same error. Make up also the names, the comments, and the texts in
quotes of a statement without rows, such as a table definition or a
trigger.

## Step 8: report what you found

| What you found | Where to report it |
|---|---|
| a value that should change stayed; the output does not import or lost data; the run failed | the [Bug report form](https://github.com/stefanoginella/wanonymizer/issues/new?template=bug_report.yml) |
| a plugin that should have rules, or another idea | the [Idea form](https://github.com/stefanoginella/wanonymizer/issues/new?template=idea.yml) |
| a question, or a test that found no problem | [Discussions](https://github.com/stefanoginella/wanonymizer/discussions) |
| a security problem, such as a real value in the report or in an error, or a replacement that can be reversed | in private: see [the security policy](../SECURITY.md#what-to-report-in-private) |

Issues and Discussions are public. In the bug form:

- **What happened**: name the table and the column, or the key. Say what
  you expected.
- **A short input that shows it**: the content of `small.sql`.
- **Command**: the command that you ran on `small.sql`.
- **Where the dump comes from**: the tool that made the dump, and the
  plugin with its version. Do not name the site.
- **Output**: only lines from the run on `small.sql`, never from
  `out.sql`, `report.txt`, or a search.

For the made-up dump, the text under "What happened" could be: "In the
table `wp_acme_leads`, the phone number in the column `contact` stays. I
expected another number." This one is only an example: a number in digits
only is known to stay in a column with such a name.

Before you send the form, read each field once more, and check that every
value in it is made up, also in the table definitions and the other
statements without rows.

## Step 9: delete the files

Delete the raw dump, the output, the report, and the files of the
searches:

```sh
rm -f dump.sql out.sql report.txt values.txt rows.txt dump-numbers.txt out-numbers.txt
rm -f small.sql small-out.sql small-report.txt
```

If you ran the tool on the server, delete the files there too. When you
no longer need the copy, delete its folder and its database: it still
holds the values that stayed.
