package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// stripeProbeRow is a scheduled action of a Stripe hook whose args hold
// the originals of its probes; long: the args are over 191 characters,
// so they sit in extended_args, else in args.
type stripeProbeRow struct {
	hook   string
	probes []stripeProbe
	long   bool
}

// runStripeProbeRows runs the actions of rows, the only rows of the
// extensions fixture's wp_actionscheduler_actions table, and fails for
// each probe whose string is not of its kind, and for a ruled or swept
// canary left in the output. It returns the run's --report JSON.
func runStripeProbeRows(t *testing.T, seed string, rows []stripeProbeRow) []byte {
	t.Helper()
	ext := readTestdata(t, extFixture+".sql")
	var sql strings.Builder
	sql.WriteString("SET NAMES utf8mb4;\n" + createTableOf(t, ext, "wp_actionscheduler_actions") +
		"INSERT INTO `wp_actionscheduler_actions` VALUES ")
	for i, row := range rows {
		a := extAction{i + 1, row.hook, probesJSON(t, row.probes)}
		if row.long != (len(a.args) > 191) {
			t.Fatalf("row %d: args of %d characters, want over 191: %v", i+1, len(a.args), row.long)
		}
		if i > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(a.row())
	}
	sql.WriteString(";\n")
	r, raw := wooRun(t, []byte(sql.String()), testutil.Realistic, testutil.FileInput, seed)
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary, sweptCanary)
	for i, row := range rows {
		got := jsonStrings(t, extArgs(t, r.stdout, strconv.Itoa(i+1)))
		for _, p := range row.probes {
			if _, ok := got[p.path]; !ok {
				t.Errorf("%s action %d: no string at %s", row.hook, i+1, p.path)
				continue
			}
			if why := probeError(got[p.path], p); why != "" {
				t.Errorf("%s action %d, %s: %q %s", row.hook, i+1, p.path, got[p.path], why)
			}
		}
	}
	return raw
}

// M-007 F-55 under record D-21 (D-01, M-007.AC-03, record D-16; risk: a
// pack misses a key, P×I 9): a payment method or a source that Stripe
// expanded into an object, as a payment intent's
// last_payment_error.payment_method or a charge's source, holds the
// customer's ID (cus_) as its customer. The recursive empty-all of D-16
// empties the object whole, its id and that customer ID included, in
// both Stripe hooks, in args and in extended_args (D-21). The customer
// at its own place, the payment intent's customer, keeps its ID: a
// customer object keeps it, its name and email are replaced by their
// rules, and a string that no rule names is swept.
func TestStripeArgsEmptyTheCustomerIDOfAPaymentMethodOrSourceObject(t *testing.T) {
	const (
		webhook  = "wc_stripe_deferred_webhook"
		metadata = "wc_stripe_process_payment_intent_metadata"
		o        = "notification/data/object/"
	)
	// methods returns the expanded payment method and source of a hook's
	// args, each with a customer ID inside, n set apart for each row.
	methods := func(hook, n string) (pm, src []stripeProbe) {
		pmAt, srcAt := o+"last_payment_error/payment_method/", o+"charges/data/0/source/"
		if hook == metadata {
			pmAt, srcAt = "request/payment_method/", "request/source/"
		}
		return []stripeProbe{
			{pmAt + "id", "pm_rcnryCusPm" + n, probeEmptied},
			{pmAt + "customer", "cus_rcnryCusPm" + n, probeEmptied},
		}, []stripeProbe{
			{srcAt + "id", "src_rcnryCusSrc" + n, probeEmptied},
			{srcAt + "customer", "cus_rcnryCusSrc" + n, probeEmptied},
		}
	}
	base := map[string][]stripeProbe{
		webhook: {
			{"type", "payment_intent.payment_failed", probeKept},
			{"notification/id", "evt_kcnryCus01", probeKept},
			{"notification/type", "payment_intent.payment_failed", probeKept},
			{o + "id", "pi_kcnryCus01", probeKept},
			{o + "object", "payment_intent", probeKept},
			// A customer object: its own rules, and the sweep.
			{o + "customer/id", "cus_kcnryCusObj01", probeKept},
			{o + "customer/name", "Rcnry-Obj Rcnry-Customer", probeName},
			{o + "customer/email", "rcnry.objcustomer@mail.test", probeEmail},
			{o + "customer/description", "scnry.objdesc@scnry-mail.it", probeEmail},
		},
		metadata: {
			{"payment_intent_id", "pi_kcnryCusMeta01", probeKept},
			{"request/description", "Order 1001 at the example shop, paid by card", probeKept},
		},
	}
	var rows []stripeProbeRow
	for _, hook := range []string{webhook, metadata} {
		pm, src := methods(hook, "1")
		rows = append(rows, stripeProbeRow{hook, append(append(append([]stripeProbe(nil), base[hook]...), pm...), src...), true})
		pm, _ = methods(hook, "2")
		_, src = methods(hook, "3")
		rows = append(rows, stripeProbeRow{hook, pm, false}, stripeProbeRow{hook, src, false})
	}
	runStripeProbeRows(t, "stripe method customer", rows)
}
