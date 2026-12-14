---
id: M-007
---

## Checklist

- [x] T-01: the literal rule of D-07 in `packs/`, `internal/anonymize`, and `internal/rewrite` paths; `architecture.md` and `docs/packs.md` name it
- [x] T-02: load order of the extension packs after `woocommerce.yaml`, and the report lines (packs with rules, kept IDs and dates)
- [x] T-03: the Subscriptions pack
- [x] T-04: the Stripe pack
- [x] T-05: the PayPal Payments pack with the retired Express Checkout keys
- [x] T-06: the Memberships and Bookings packs
- [x] T-07: the README, `docs/packs.md`, and `testing.md`
- [ ] review
- [ ] verify

## AC tests

- 4386e0a: go test -run 'TestExtensions|TestTheReportsNameEveryPack|TestAnonymizeWritesTheBytesOfTheBaseTree|TestAnonymizeReportsEachCoreTable' ./cmd/wanonymizer/ → 14 failing: no extension packs, no literal rule, no new report lines (canaries stay, caches and secrets kept, the staging lock keeps its URL, the packs line names only core and WooCommerce); AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md`

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-08 | The packs line lists the built-in packs by a display name that `packs/` keeps per embedded file (no new pack YAML key), core first, then the extension packs, WooCommerce last: "core, Subscriptions, Stripe, PayPal Payments, Memberships, Bookings, and WooCommerce packs" | The M-006.AC-01 test, which no supersede covers, reads "WooCommerce packs and of the project config have rules"; this order keeps it true with no AC change | Load order (WooCommerce second): needs a gate-3 change of an M-006 AC test. A `name:` key in the pack YAML: a pack format change the spec did not ask for |
| D-09 | In the Stripe webhook args, city and postcode get the address rules at the fixed paths that hold their country beside them, and `empty` at a fixed path for every other address place of the Stripe object types that R-010 names; no recursive `**.city` or `**.postal_code` rule. The pack docs name the risk that stays: a city or postcode at a place that no fixed path names is kept and swept | The pack format refuses a fixed path that ends at a recursive path's property (M-005 report D-32, `packs/keys.go` `fieldsMeet`); fixed paths meet the spec's "else emptied" for every place R-010 names with no format change | A fixed path beside a recursive one, the fixed path first (the plan's recursive `empty`): a change of the public pack format, which the project config shares |
