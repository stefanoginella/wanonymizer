package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-27 (M-005 D-42): a tax rate INSERT whose column list leaves out
// tax_rate_id (auto increment) cannot link its rate to its locations, so
// the run stops with an error that names the table and the column, and
// no value, from a FILE; with the ID given, the US postcode
// 12345, which only a DE rate's location names, is drawn again.
func TestRateIDLeftOutOfTheInsertStopsTheRun(t *testing.T) {
	dump := func(insert string) string {
		return usermetaRows("wp_", "(1,1,'billing_postcode','12345'),(2,1,'billing_country','US')") +
			"CREATE TABLE `wp_woocommerce_tax_rates` (`tax_rate_id` bigint NOT NULL AUTO_INCREMENT, `tax_rate_country` varchar(2), `tax_rate_state` varchar(200), PRIMARY KEY (`tax_rate_id`));\n" +
			insert + rateLocationRows("wp_", "(1,'12345',1,'postcode')")
	}
	out, _, _ := shopRun(t, dump("INSERT INTO `wp_woocommerce_tax_rates` (tax_rate_id, tax_rate_country, tax_rate_state) VALUES (1,'DE','');\n"))
	if strings.Contains(out, "(1,1,'billing_postcode','12345')") {
		t.Errorf("control: the US postcode 12345 was kept by the DE rate's location:\n%s", out)
	}
	p, err := packs.Load([]byte(rulesPack))
	if err != nil {
		t.Fatal(err)
	}
	in := dump("INSERT INTO `wp_woocommerce_tax_rates` (tax_rate_country, tax_rate_state) VALUES ('DE','');\n")
	var stdout, stderr bytes.Buffer
	err = runDump(t, anonymize.Options{Version: "test", Pack: p}, in, &stdout, &stderr, testutil.SeededReader("shop rules"))
	if err == nil {
		t.Fatal("the run did not stop on the INSERT without tax_rate_id")
	}
	msg := err.Error()
	if !strings.Contains(msg, "table wp_woocommerce_tax_rates: column tax_rate_id") || strings.Contains(msg, "DE") {
		t.Errorf("error %q, want one that names the table and the column, and no value", msg)
	}
}
