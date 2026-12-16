package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// f116ser writes a PHP-serialized array of string keys and values.
func f116ser(kv ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(kv)/2)
	for _, s := range kv {
		fmt.Fprintf(&b, "s:%d:\"%s\";", len(s), s)
	}
	b.WriteString("}")
	return b.String()
}

// F-116: the Fluent Forms 7.0.1 email summary option holds status,
// send_to_type, custom_recipients, and sending_day
// (GlobalSettingsHelper::storeEmailSummarySettings). Only the recipients
// are personal data; the three settings must stay.
func TestF116EmailSummaryKeepsItsSettings(t *testing.T) {
	q, bt := "\x27", "\x60"
	v := f116ser("status", "yes", "send_to_type", "admin_email",
		"custom_recipients", "rcnry.ffreport@mail.test", "sending_day", "Mon")
	in := stopHeader + optionsTable + "INSERT INTO " + bt + "wp_options" + bt + " VALUES (34," +
		q + "_fluentform_email_report_summary" + q + "," + q + v + q + "," + q + "on" + q + ");\n"
	r := runCLI(t, []string{"anonymize"}, strings.NewReader(in), testutil.SeededReader("f116"))
	mustExit(t, r, 0)
	out := strings.ReplaceAll(string(r.stdout), "\\\"", "\"")
	t.Logf("row: %s", out[strings.Index(out, "(34,"):])
	for _, kept := range []string{
		"s:6:\"status\";s:3:\"yes\";",
		"s:12:\"send_to_type\";s:11:\"admin_email\";",
		"s:11:\"sending_day\";s:3:\"Mon\";",
	} {
		if !strings.Contains(out, kept) {
			t.Errorf("setting changed: want %s in the output", kept)
		}
	}
	if strings.Contains(out, "rcnry.ffreport@mail.test") {
		t.Errorf("the recipient is still in the output")
	}
}
