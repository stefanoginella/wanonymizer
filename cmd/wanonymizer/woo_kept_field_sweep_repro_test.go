package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-22 repro: a session's free-text billing_state, ruled keep inside the
// serialized customer, must still be swept, as the same value in user
// meta is (docs/woocommerce.md: "a value that a rule keeps is still
// swept").
func TestReproKeptSessionStateIsSwept(t *testing.T) {
	const state = "Kent jane.payer@qcanary-mail.it 07911 123456"
	const email = "jane.payer@qcanary-mail.it"
	in := readTestdata(t, wooFixture+".sql")
	oldField := []byte(`s:13:\"billing_state\";s:0:\"\";s:15:\"billing_country\";s:2:\"GB\";s:17:\"shipping_postcode\";s:0:\"\"`)
	if n := bytes.Count(in, oldField); n != 1 {
		t.Fatalf("session field found %d times", n)
	}
	newField := []byte(`s:13:\"billing_state\";s:` + strconv.Itoa(len(state)) + `:\"` + state + `\";s:15:\"billing_country\";s:2:\"GB\";s:17:\"shipping_postcode\";s:0:\"\"`)
	in = bytes.Replace(in, oldField, newField, 1)
	if bytes.Count(in, []byte(`s:970:`)) != 1 {
		t.Fatal("customer length not unique")
	}
	in = bytes.Replace(in, []byte(`s:970:`), []byte(`s:`+strconv.Itoa(970+len(state)+len(strconv.Itoa(len(state)))-1)+`:`), 1)
	oldMeta := []byte(`(3031,23,'billing_state','')`)
	if bytes.Count(in, oldMeta) != 1 {
		t.Fatal("usermeta row not unique")
	}
	in = bytes.Replace(in, oldMeta, []byte(`(3031,23,'billing_state','`+state+`')`), 1)

	r, _ := wooRun(t, in, "realistic", testutil.FileInput, "repro F-22")
	mustExit(t, r, 0)
	meta := wooMeta(t, r.stdout, "wp_usermeta")["23"]["billing_state"]
	sess := wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "2")[2]
	if strings.Contains(meta, email) {
		t.Errorf("usermeta billing_state kept the email")
	}
	if strings.Contains(sess, email) {
		t.Errorf("session customer.billing_state kept the email: not swept")
	}
	if strings.Contains(sess, "07911 123456") {
		t.Errorf("session customer.billing_state kept the phone: not swept")
	}
}
