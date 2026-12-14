---
id: M-007
---

## Checklist

- [ ] T-01: the literal rule of D-07 in `packs/`, `internal/anonymize`, and `internal/rewrite` paths; `architecture.md` and `docs/packs.md` name it
- [ ] T-02: load order of the extension packs after `woocommerce.yaml`, and the report lines (packs with rules, kept IDs and dates)
- [ ] T-03: the Subscriptions pack
- [ ] T-04: the Stripe pack
- [ ] T-05: the PayPal Payments pack with the retired Express Checkout keys
- [ ] T-06: the Memberships and Bookings packs
- [ ] T-07: the README, `docs/packs.md`, and `testing.md`
- [ ] review
- [ ] verify

## AC tests

- 4386e0a: go test -run 'TestExtensions|TestTheReportsNameEveryPack|TestAnonymizeWritesTheBytesOfTheBaseTree|TestAnonymizeReportsEachCoreTable' ./cmd/wanonymizer/ → 14 failing: no extension packs, no literal rule, no new report lines (canaries stay, caches and secrets kept, the staging lock keeps its URL, the packs line names only core and WooCommerce); AC-07 is the uat checklist `cmd/wanonymizer/testdata/uat/M-007.AC-07-import-check.md`

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-08 | The packs line lists the built-in packs by a display name that `packs/` keeps per embedded file (no new pack YAML key), core first, then the extension packs, WooCommerce last: "core, Subscriptions, Stripe, PayPal Payments, Memberships, Bookings, and WooCommerce packs" | The M-006.AC-01 test, which no supersede covers, reads "WooCommerce packs and of the project config have rules"; this order keeps it true with no AC change | Load order (WooCommerce second): needs a gate-3 change of an M-006 AC test. A `name:` key in the pack YAML: a pack format change the spec did not ask for |
