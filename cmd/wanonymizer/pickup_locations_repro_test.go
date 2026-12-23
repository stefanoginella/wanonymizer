package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005 F-12 repro: the store's local pickup locations
// (pickup_location_pickup_locations, WooCommerce 11.3.1
// ShippingController.php:266) hold a serialized list of addresses. D-14:
// the store's address options get the customer address rules, so the
// street line becomes the fixed street value and the postcode and city
// keep their address rules (not emptied), and the country stays.
func TestPickupLocationGetsTheStoreAddressRules(t *testing.T) {
	s := func(v string) string { return fmt.Sprintf(`s:%d:"%s";`, len(v), v) }
	addr := "a:5:{" + s("address_1") + s("7 Owner Home Row") + s("city") + s("Rcnry-Shopton") +
		s("state") + s("") + s("postcode") + s("CB2 1TN") + s("country") + s("GB") + "}"
	loc := "a:1:{i:0;a:4:{" + s("name") + s("Home Store") + s("address") + addr +
		s("details") + s("") + s("enabled") + s("yes") + "}}"
	sqlVal := strings.ReplaceAll(loc, `"`, `\"`)
	in := readTestdata(t, wooFixture+".sql")
	in = bytes.Replace(in, []byte("(1,'siteurl',"),
		[]byte("(999,'pickup_location_pickup_locations','"+sqlVal+"','on'),(1,'siteurl',"), 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "f12 pickup")
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	out := opts["pickup_location_pickup_locations"]
	t.Logf("pickup out: %q", out)
	v := mustPHP(t, "pickup locations", out)
	a, _ := v.vals[0].get("address")
	got := map[string]string{}
	for i, k := range a.keys {
		got[k.str] = a.vals[i].str
	}
	if got["address_1"] != exampleStreet {
		t.Errorf("pickup address_1 = %q, want the fixed street %q (D-14)", got["address_1"], exampleStreet)
	}
	// No rule of the fixture names CB2 1TN exactly or Rcnry-Shopton, so
	// the postcode is drawn again in its GB shape and the city takes a
	// fixed value (F-44).
	if why := testutil.PostcodeRedrawError("GB", "CB2 1TN", got["postcode"]); why != "" {
		t.Errorf("pickup postcode %q is not CB2 1TN drawn again (D-14): %s", got["postcode"], why)
	}
	if got["city"] == "" || got["city"] == "Rcnry-Shopton" {
		t.Errorf("pickup city = %q, want the city rule's value, not empty or kept (D-14)", got["city"])
	}
	if got["country"] != "GB" {
		t.Errorf("pickup country = %q, want GB kept (D-14)", got["country"])
	}
}
