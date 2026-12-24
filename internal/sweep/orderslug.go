package sweep

import (
	"strings"
	"time"
)

const (
	// orderDate is the date and time in the slug that WordPress makes of
	// the title of an order, Order &ndash; Apr 01, 2018 @ 08:44 PM (Q-018
	// AC-03). WooCommerce writes the month in English on every site.
	orderDate = "Jan-02-2006-0304-pm"
	// orderDigits is the part of orderDate that the phone matcher can read
	// as a number.
	orderDigits = "02-2006-0304"
	// orderYearMin and orderYearMax are the years that count: WooCommerce
	// exists since 2011.
	orderYearMin, orderYearMax = 2011, 2099
)

// inOrderSlug reports whether sp, a phone number of the matcher, is the
// date and time in the slug of an order, a refund, or a subscription in
// value, such as 01-2018-0844 in order-apr-01-2018-0844-pm. The word
// before the month can be in any language, so it is not read. Anything but
// a real date and time in that exact form is no such slug.
//
// It reads more of value than the key of a window holds, so it runs on
// what the phone cache gives and never on what goes into it.
func inOrderSlug(value string, sp span) bool {
	start := sp.start - strings.Index(orderDate, orderDigits)
	end := start + len(orderDate)
	if sp.end-sp.start != len(orderDigits) || end > len(value) || alnumAt(value, end) ||
		start < 2 || value[start-1] != '-' || !alnumAt(value, start-2) {
		return false
	}
	date := value[start:end]
	t, err := time.Parse(orderDate, date)
	// Parse also takes capital letters and the hour 00, which no slug has.
	return err == nil && strings.ToLower(t.Format(orderDate)) == date &&
		t.Year() >= orderYearMin && t.Year() <= orderYearMax
}
