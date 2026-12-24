package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-03: the slug of an order, a refund, or a subscription with
// its date and time stays and counts as nothing, also with a suffix that
// WordPress adds and inside a URL. A slug that holds a phone number in
// their place is replaced.
func TestSweepKeepsAnOrderSlugWithItsDateAndTime(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "order slugs")
	for _, v := range []string{
		"order-apr-01-2018-0844-pm", "order-may-01-2018-0844-am", "order-jun-02-2020-0230-pm",
		"order-sep-07-2019-0903-am", "order-dec-31-2025-1159-pm",
		"refund-apr-01-2018-0844-pm", "subscription-apr-01-2018-0844-pm",
		"order-apr-01-2018-0844-pm-2", "order-apr-01-2018-0844-pm-12", "order-apr-01-2018-0844-pm__trashed",
		"https://kcnry-site.test/shop_order/order-apr-01-2018-0844-pm/",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
	const v = "order-201-555-0123"
	got, c := s.Value(v, "", 0)
	if why := samePhoneShape(got, v); why != "" || c != (sweep.Counts{Phone: 1}) {
		t.Errorf("Value(%q) = %q (%s), %+v; want a phone replacement", v, got, why, c)
	}
}
