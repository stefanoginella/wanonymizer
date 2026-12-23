# A restored copy

This page tells what to know after you import the output into a site: how
to move the copy to another domain, and how to log in.

## The site domain

The site's domain stays everywhere: in `siteurl` and `home`, in each
`guid`, in the links inside content and settings, and in the domains of
a network (blogs, site, signups, `source_domain`). A domain usually
names the business, not a person; if it names a person, that stays in
the copy. The sweep keeps the domain in links too, but it replaces each
email address at the site's domain, such as a staff mailbox, and a site
address written as a public IP address, such as `http://8.8.8.8/`.
To run the copy on a local address, change the domain after
the import with WP-CLI, which also fixes serialized values:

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
password for it with WP-CLI:

```sh
wp user list --fields=ID,user_login,user_email,roles
wp user update <ID> --user_pass=<new>
```

Then log in to wp-admin with that user's new login or email and the new
password. With the built-in users rules, neither the output nor the
report holds a working login password.
