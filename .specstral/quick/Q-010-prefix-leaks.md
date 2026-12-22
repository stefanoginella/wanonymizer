---
id: Q-010
title: secrets of another prefix
type: feature
rigor: strict
status: building
spec_hash: 1bea66d784b280c748d34763f9869510edc52e84359b278562124613e8e27ad6
ac_test_commits:
  - ac27e1e57c1502b69de60203b68fb8fef8e7a8b2 1bea66d784b2
---

## Spec

A run with `--prefix wp_2_` leaves secrets in the options and sitemeta tables of every other prefix, such as `wp_options` and `wp_sitemeta`. Q-004 removes only the rows of the WordPress secrets there. Two gaps stay, both seen on v0.3.3 with a made-up dump. First, the secrets that the built-in packs name (`rg_gforms_key`, `_fluentform_encryption_key`) and those whose key name holds a secret hint (`acme_api_key`, `acme_password`) stay readable, because the sweep reads the column name `option_value` and not the row's key; a run without `--prefix` empties them (B-065). Second, a config that takes the options table whole (`suffix: wp_options` with `action: keep`, or `suffix: options` with `action: sweep`) also turns off the removal of Q-004, so `auth_key` stays in `wp_options`; `docs/packs.md` says that with `--prefix` such a choice fits only PREFIX plus the suffix (B-066). The fix makes a `--prefix` run take out of these tables the secrets that a run without `--prefix` takes out. The rules that replace a value stay limited to PREFIX. The report still lists these tables as tables without a rule, with their removed rows, and counts each value that a rule empties there as a name hint, so its format does not change. With `--strict`, these tables still lose every row. The other tables of another prefix stay as they are today.

### Acceptance criteria

- AC-01: In an options or sitemeta table of another prefix, the output holds no row whose key a built-in rule removes, an empty value or field where a built-in rule empties it, and every other row, its value swept with its key's name when no built-in rule names the key, when a `--prefix` run reads a multisite dump (supersedes Q-004.AC-02).
- AC-02: In an options or sitemeta table of another prefix, the output holds no row whose key a config rule removes, and an empty value or field where a config rule empties it, when the config of a `--prefix` run has such key rules for options or sitemeta.
- AC-03: In an options or sitemeta table of another prefix, every row and value that AC-01 removes or empties is still removed or emptied, when the config of a `--prefix` run takes the options or sitemeta table whole, or gives such a key another rule.

## Route

quick

## Checklist

- [x] AC-01: built-in remove and empty rules, and the sweep by key name, in another prefix's options and sitemeta
- [x] AC-02: config remove and empty rules there too
- [x] AC-03: no config choice or rule turns a built-in one off there
- [ ] review
- [ ] verify

## AC tests

- ac27e1e: go test -count=1 -run 'OtherPrefix|Q004|TestAnonymizePrefix' ./cmd/wanonymizer → 8 failing: removed keys' rows and emptied values of another prefix stay in the output, and a config choice or rule keeps `auth_key` there

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | In the options and sitemeta tables of another prefix, the built-in rules that remove or empty apply, and each other value is swept with its key's name. The rules that replace a value do not apply. | The user's choice (2026-12-22): it takes out the same secrets as a run without `--prefix`, tokens in cached transients included. | Only the rules that empty (a token in a transient, or `delete_blog_hash`, can stay); every rule (`site_admins` gets new logins while `wp_users` of another prefix keeps the old ones, so the super admins lose their rights). |
| D-02 | A config's key rules that remove or empty apply there too, and nothing in a config turns a built-in removal or emptied value off there. | The user's choice (2026-12-22): a secret that only the config names must not stay, and `docs/packs.md` already says that a config takes no key out of the WordPress secrets. | A config changes only the tables of PREFIX (a secret that only the config names stays readable). |
| D-03 | The template `wp-multisite-7.1.prefix-wp2.want.sql` loses four `wp_sitemeta` rows whose keys a built-in rule removes (`network_admin_hash`, two `_site_transient_*` rows, `auto_core_update_notified`), in the AC-test commit. M-004.AC-01, which its test also names, stays in force. | M-004.AC-01 still holds for plugin tables and plugin keys, and only its `--prefix` case for options and sitemeta changes, as in Q-004. | Supersede M-004.AC-01 (its other tests would lose their AC). |
| D-04 | A config's `empty-list` rule, on a value or on a field, counts as a rule that empties (D-02): it becomes `[]` there too. | It takes the whole value out, as `empty` does, and no built-in options or sitemeta key uses it. | Count only `empty` and `empty-all` (a value that the config empties would stay readable). |
| D-05 | When the built-in rule and the config rule of one key empty fields in different forms (`serialized:` and `json:`), the value is emptied whole there. | No value reads in both forms, and a rule that cannot read a value already empties it whole, so nothing that either rule empties stays. | Apply only the built-in rule (a field that the config empties could stay). |
