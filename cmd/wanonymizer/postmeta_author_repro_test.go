package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-17: a legacy WooCommerce order (shop_order post 500,
// post_author 1, the admin) of customer 23. M-005 D-05: a billing first
// name equal to the order customer's account first name gets that
// customer's new first name; any other name a name of its own.
func TestReproF17LegacyOrderNamesFollowTheCustomerNotThePostAuthor(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	add := func(table string, rows ...string) {
		b.WriteString("\n" + createTableOf(t, golden, table))
		b.WriteString("INSERT INTO `" + table + "` VALUES " + strings.Join(rows, ",") + ";\n")
	}
	const d = "'2026-12-01 10:00:00'"
	post := func(id, author string) string {
		return "(" + id + "," + author + "," + d + "," + d + ",'','Order','','wc-processing','closed','closed','wc_order_x','order','',''," + d + "," + d + ",'',0,'',0,'shop_order','',0)"
	}
	add("wp_posts", post("500", "1"), post("501", "1"), post("502", "1"))
	add("wp_postmeta",
		"(1,500,'_customer_user','23')", "(2,500,'_billing_first_name','Rcnry-Sam')",
		"(3,501,'_customer_user','0')", "(4,501,'_billing_first_name','Rcnry-Admin')",
		"(5,502,'_customer_user','24')", "(6,502,'_billing_first_name','Rcnry-Admin')")
	add("wp_usermeta", "(1,1,'first_name','Rcnry-Admin'),(2,1,'last_name','Rcnry-Boss'),(3,23,'first_name','Rcnry-Sam'),(4,23,'last_name','Rcnry-Lee'),(5,24,'first_name','Rcnry-Admin'),(6,24,'last_name','Rcnry-Kim')")
	add("wp_users", "(1,'rcnry_admin','$P$Brcnry','rcnry-admin','rcnry.admin@mail.test','','2020-01-02 03:04:05','',0,'Rcnry Admin Display'),"+
		"(23,'rcnry_sam','$P$Brcnry','rcnry-sam','rcnry.sam@mail.test','','2026-10-15 08:00:00','',0,'Rcnry Sam Display'),"+
		"(24,'rcnry_kim','$P$Brcnry','rcnry-kim','rcnry.kim@mail.test','','2026-10-15 08:00:00','',0,'Rcnry Kim Display')")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "f17")
	mustExit(t, r, 0)
	um := wooMeta(t, r.stdout, "wp_usermeta")
	pm := wooMeta(t, r.stdout, "wp_postmeta")
	adminFirst, custFirst := um["1"]["first_name"], um["23"]["first_name"]
	t.Logf("admin new first %q, customer new first %q, order 500 billing %q, guest order 501 billing %q",
		adminFirst, custFirst, pm["500"]["_billing_first_name"], pm["501"]["_billing_first_name"])
	if got := pm["500"]["_billing_first_name"]; got != custFirst {
		t.Errorf("order 500 of customer 23: billing first name %q, want the customer's new first name %q (admin's is %q)", got, custFirst, adminFirst)
	}
	if got := pm["501"]["_billing_first_name"]; got == adminFirst {
		t.Errorf("guest order 501: billing first name %q is the post author's (admin's) new first name, want a name of its own", got)
	}
	if got, want := pm["502"]["_billing_first_name"], um["24"]["first_name"]; got != want {
		t.Errorf("order 502 of customer 24 (first name equal to the admin's): billing first name %q, want the customer's new first name %q (admin's is %q)", got, want, adminFirst)
	}
}
