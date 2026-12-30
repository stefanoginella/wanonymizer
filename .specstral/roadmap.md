# Roadmap

## Next

- WooCommerce: a shop test site and a WooCommerce pack, with orders in both storage forms, then its common extensions one at a time.
- Form plugins: a test site with forms, then one pack per plugin. The plugins of the real exports set the order.
- More plugin packs: a test site with many common free plugins, then one pack at a time, such as mail logs and security plugins.

## Later

- Reversible pseudonymization: a mode that can turn the replacements back. It needs a decision to change the "Irreversible" rule of `constitution.md`.
- Other files: logs of WordPress, WooCommerce, servers, and hosts, then Markdown, text, and CSV files, with the same list of known values.

## Manual actions

- I-001: Create a GitHub token that can write to `stefanoginella/homebrew-tap`, and save it as the secret `HOMEBREW_TAP_TOKEN` of the GitHub environment `release`, not of the whole repository, before the first release. The build of M-001 creates that environment.
- I-001: At the confirmation question of `/specstral:release I-001`, change the version from 0.1.0 to 0.9.0 (I-001 D-04). Specstral proposes 0.1.0 because the repository has no tag.
- I-001: Approve the waiting release job on GitHub only after the GitHub release with the changelog notes exists. In the other order, the release of Specstral stops after the tag and cannot resume.
- I-001: After I-001 is merged, make the five checks required on `main`: `make check (Linux)`, `test (macOS)`, `govulncheck`, `workflow files`, and `release dry run` (M-001 D-01).
