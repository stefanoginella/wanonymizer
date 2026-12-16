package anonymize_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/packs"
)

// rulesPack rules a user's billing address and the three tables of a
// shop's location rules (M-005 D-22, D-26).
const rulesPack = `format: 1
tables:
  - suffix: usermeta
    match: [umeta_id, user_id, meta_key, meta_value]
    user: user_id
    columns: {umeta_id: keep, user_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      address: [{country: billing_country, postcode: billing_postcode}]
      rules: {billing_country: keep, billing_postcode: postcode}
  - suffix: woocommerce_tax_rates
    match: [tax_rate_id, tax_rate_country, tax_rate_state]
    locations: {role: tax-rate, id: tax_rate_id, country: tax_rate_country, state: tax_rate_state}
  - suffix: woocommerce_tax_rate_locations
    match: [tax_rate_id, location_code, location_type]
    locations: {role: tax-rate-location, id: tax_rate_id, code: location_code, type: location_type}
  - suffix: woocommerce_shipping_zone_locations
    match: [zone_id, location_code, location_type]
    locations: {role: zone-location, id: zone_id, code: location_code, type: location_type}
`

// The tables of rulesPack in a dump, each with its CREATE TABLE.
func usermetaRows(prefix, rows string) string {
	return "CREATE TABLE `" + prefix + "usermeta` (`umeta_id` bigint, `user_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `" + prefix + "usermeta` VALUES " + rows + ";\n"
}

func rateRows(prefix, rows string) string {
	return "CREATE TABLE `" + prefix + "woocommerce_tax_rates` (`tax_rate_id` bigint, `tax_rate_country` varchar(2), `tax_rate_state` varchar(200));\n" +
		"INSERT INTO `" + prefix + "woocommerce_tax_rates` VALUES " + rows + ";\n"
}

func rateLocationRows(prefix, rows string) string {
	return "CREATE TABLE `" + prefix + "woocommerce_tax_rate_locations` (`location_id` bigint, `location_code` varchar(200), `tax_rate_id` bigint, `location_type` varchar(40));\n" +
		"INSERT INTO `" + prefix + "woocommerce_tax_rate_locations` VALUES " + rows + ";\n"
}

func zoneLocationRows(prefix, rows string) string {
	return "CREATE TABLE `" + prefix + "woocommerce_shipping_zone_locations` (`location_id` bigint, `zone_id` bigint, `location_code` varchar(200), `location_type` varchar(40));\n" +
		"INSERT INTO `" + prefix + "woocommerce_shipping_zone_locations` VALUES " + rows + ";\n"
}

// shopRun runs dump with rulesPack, on stdin or from a FILE, and returns
// its output, its text report, and its JSON report.
func shopRun(t *testing.T, dump string, file bool) (out, text string, rep map[string]any) {
	t.Helper()
	return packRun(t, rulesPack, dump, file)
}

// packRun runs dump with the pack, as shopRun does.
func packRun(t *testing.T, pack, dump string, file bool) (out, text string, rep map[string]any) {
	t.Helper()
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	opts := anonymize.Options{Version: "test", Pack: p, Report: filepath.Join(dir, "report.json")}
	var stdin *strings.Reader
	if file {
		opts.Input = filepath.Join(dir, "shop.sql")
		if err := os.WriteFile(opts.Input, []byte(dump), 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		stdin = strings.NewReader(dump)
	}
	var stdout, stderr bytes.Buffer
	if err := anonymize.Run(opts, stdin, &stdout, &stderr, testutil.SeededReader("shop rules")); err != nil {
		t.Fatalf("run: %v", err)
	}
	data, err := os.ReadFile(opts.Report)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), rep
}

// M-005.AC-07 (D-02), edge: on stdin, an address read after the tables
// of the shop's location rules uses them, so a postcode that a rate
// names exactly stays and is counted as kept by a rule, while the
// address read before them is drawn as if the shop had no rule and is
// counted as replaced before the rules, with the advice to give a FILE.
func TestOnStdinAnAddressAfterTheRuleTablesKeepsItsRule(t *testing.T) {
	dump := usermetaRows("wp_", "(1,1,'billing_postcode','SW1A 1AA'),(2,1,'billing_country','GB')") +
		rateRows("wp_", "(1,'GB','')") + rateLocationRows("wp_", "(1,'SW1A1AA',1,'postcode')") +
		zoneLocationRows("wp_", "(1,1,'GB','country')") +
		"INSERT INTO `wp_usermeta` VALUES (3,2,'billing_postcode','SW1A 1AA'),(4,2,'billing_country','GB');\n"
	out, text, rep := shopRun(t, dump, false)
	if strings.Contains(out, "(1,1,'billing_postcode','SW1A 1AA')") {
		t.Errorf("the postcode read before the rules was kept:\n%s", out)
	}
	if !strings.Contains(out, "(3,2,'billing_postcode','SW1A 1AA')") {
		t.Errorf("the postcode read after the rules, which a rate names, was not kept:\n%s", out)
	}
	if rep["addresses_kept_by_rule"] != 1.0 || rep["addresses_replaced_before_rules"] != 1.0 {
		t.Errorf("addresses_kept_by_rule %v and addresses_replaced_before_rules %v, want 1 and 1",
			rep["addresses_kept_by_rule"], rep["addresses_replaced_before_rules"])
	}
	if !strings.Contains(text, "addresses replaced before the tax and shipping rules were read: 1;") ||
		!strings.Contains(text, "Give the dump as a FILE") {
		t.Errorf("the text report does not count the address before the rules and advise a FILE:\n%s", text)
	}
}

// M-005.AC-04 (D-12; risk: tax or shipping rules stop matching), edge: two
// sites' tax rates with the same IDs stay apart, so a GB postcode that a
// rate of one site names exactly keeps it, also when the other site's
// rate of the same ID is in the US.
func TestTheRatesOfTwoSitesWithOneIDStayApart(t *testing.T) {
	dump := usermetaRows("wp_", "(1,1,'billing_postcode','SW1A 1AA'),(2,1,'billing_country','GB')") +
		rateRows("wp_", "(1,'GB','')") + rateLocationRows("wp_", "(1,'SW1A1AA',1,'postcode')") +
		rateRows("wq_", "(1,'US','')") + rateLocationRows("wq_", "(1,'90210',1,'postcode')")
	out, _, rep := shopRun(t, dump, true)
	if !strings.Contains(out, "(1,1,'billing_postcode','SW1A 1AA')") {
		t.Errorf("the postcode that a rate of its site names was not kept:\n%s", out)
	}
	if rep["addresses_kept_by_rule"] != 1.0 {
		t.Errorf("addresses_kept_by_rule %v, want 1", rep["addresses_kept_by_rule"])
	}
}
