package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-47 (AC-01; risk: an original in a report, P×I 6): a Gravity
// Forms notification's toEmail canary, from a FILE and on stdin, is in
// none of the output, stderr, and the --report JSON.
func TestGravityFormsNotificationToEmailLeavesNoCanary(t *testing.T) {
	const n = `{\"5a1\":{\"id\":\"5a1\",\"to\":\"{admin_email}\",\"toType\":\"email\",` +
		`\"toEmail\":\"rcnry.gftoemail@mail.test, {admin_email}\",\"toField\":\"3\",\"subject\":\"Kcnry\"}}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[]}',NULL,'{}','` + n + `')`},
	})
	for _, in := range []string{testutil.FileInput, testutil.StdinInput} {
		r, rep := wooRun(t, dump, testutil.Realistic, in, "gf toEmail canary "+in)
		mustExit(t, r, 0)
		for _, out := range []struct {
			what string
			b    []byte
		}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
			assertNoCanary(t, in+": "+out.what, out.b, ruledCanary, removedCanary, sweptCanary)
		}
	}
}
