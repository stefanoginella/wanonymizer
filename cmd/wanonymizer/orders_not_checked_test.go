package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005 D-01, D-41: a run that met a shop's orders, in HPOS or as
// legacy posts only, says in its text and JSON reports that order dates,
// totals, and transaction IDs stay and can match a payment record; a
// run with no order says nothing of them.
func TestTheReportSaysOrderDatesAndTotalsStayOnlyWithOrders(t *testing.T) {
	shop := readTestdata(t, wooFixture+".sql")
	for _, c := range []struct {
		name string
		dump []byte
		want bool
	}{
		{"HPOS and legacy orders", shop, true},
		{"legacy orders only", withoutInserts(t, shop, "wp_wc_orders"), true},
		{"no order", readTestdata(t, "wp-single-7.1.sql"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, c.dump, testutil.Realistic, testutil.FileInput, "orders line")
			mustExit(t, r, 0)
			isLine := func(l string) bool {
				l = strings.ToLower(l)
				return strings.Contains(l, "order dates") && strings.Contains(l, "totals") &&
					strings.Contains(l, "transaction ids")
			}
			if got := len(reportLines(r.stderr, "order dates", "totals", "transaction IDs")) == 1; got != c.want {
				t.Errorf("the text report holds the line on order dates and totals: %v, want %v\n%s", got, c.want, r.stderr)
			}
			if got := slices.ContainsFunc(decodeReport(t, raw).NotChecked, isLine); got != c.want {
				t.Errorf("not_checked holds the line on order dates and totals: %v, want %v", got, c.want)
			}
		})
	}
}
