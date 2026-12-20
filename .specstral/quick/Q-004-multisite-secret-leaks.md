---
id: Q-004
title: multisite secret leaks
type: feature
rigor: strict
status: building
spec_hash: 9dff100180dbd1f8d381c7d2605d077a793651d0a0c198387c70d5a78a277032
ac_test_commits:
  - 5821e321d31bfcdfeae56b1096ee6f7be6eec4c8 9dff100180db
---

## Spec

On a multisite dump, two paths keep WordPress secrets in the output. A default run keeps the keys and salts that `wp_sitemeta` can hold as fallbacks (`nonce_key`, `logged_in_key`, the salts, `secret_key`): the options rules remove them, the sitemeta rules name none (B-046). With `--prefix`, the options table of another prefix keeps `auth_key` and `mailserver_pass`, against the README, which says the sweep empties them: the sweep sees only the column `option_value`, not the row's `option_name` (B-047). The fix removes the WordPress secrets from every options and sitemeta table, whatever the prefix, from one list that both tables share, so the two lists cannot drift apart: the 8 keys and salts, `secret_key`, `recovery_mode_auth_*`, `recovery_keys`, and `mailserver_pass`. The README says what a `--prefix` run removes from the options of another prefix. Source: .specstral/.local/review_external_tmp/wanonymizer-review.md

### Acceptance criteria

- AC-01: The output holds no sitemeta row of a WordPress secret, when a default run reads a multisite dump whose sitemeta holds the keys, salts, and `secret_key`.
- AC-02: The output holds no row of a WordPress secret in an options or sitemeta table of another prefix, and keeps that table's other rows as before, when a `--prefix` run reads a multisite dump.

## Route

quick

## Checklist

- [x] AC-01: no sitemeta row of a WordPress secret in a default run
- [x] AC-02: no secret row in another prefix's options or sitemeta with `--prefix`
- [ ] review
- [ ] verify

## AC tests

- 5821e32: go test -run 'TestQ004' ./cmd/wanonymizer/ → 2 failing: wp_sitemeta keeps every secret row in a default run (AC-01); wp_options, wp_3_options, and wp_sitemeta keep every secret row under `--prefix wp_2_` (AC-02)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | With `--prefix`, an options or sitemeta table of another prefix still loses the rows of the shared secret list; its other rows stay kept and swept. The README sentence that says `nonce_key` and `auth_salt` stay changes. | The user's choice: it closes the leak in full, since a salt is a secret whatever the prefix. | Empty by the sweep through the row's key name, as the README says (the salts still leak); stop the run unless `--strict` (existing `--prefix` users notice). |
| D-02 | The shared secret list is the `&secrets` YAML anchor of `packs/core.yaml`, merged into the options and sitemeta rules; `packs/secrets.go` reads it from the embedded core.yaml for the `--prefix` path, through the new Go methods `Pack.SecretKeyColumn` and `Pack.Secret` (no pack-format key, no config field). | One source of truth with no Go copy; the Go methods are internal to the binary, not a user interface. | A Go list beside the YAML, kept equal by a test; a new pack-format key that marks secret rules (a new public interface). |
