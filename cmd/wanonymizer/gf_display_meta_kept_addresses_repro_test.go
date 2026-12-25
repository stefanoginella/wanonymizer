package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-01 (Q-022 F-05): in a notification's name, subject, message,
// and rule values, the copy in display_meta holds what the notifications
// column holds for the same text, also when an address in it is at a
// reserved domain (M-004 D-10) or on the never list of the config. An address
// that is neither is replaced in both places, by the same address.
func TestTheDisplayMetaCopyKeepsTheAddressesThatTheNotificationsColumnKeeps(t *testing.T) {
	const text = "Write kcnry.info@example.com, kcnry.desk@kcnry-forms.test, kcnry.never@kcnry-mail.it, or rcnry.real@rcnry-mail.it"
	notifications := fmt.Sprintf(`{"5a1":{"name":%[1]q,"subject":%[1]q,"message":%[1]q,"routing":[{"fieldId":"3","value":%[1]q}],`+
		`"conditionalLogic":{"rules":[{"fieldId":"3","value":%[1]q}]}}}`, text)
	dump := formsDumpOf(t, [][2]string{{"wp_gf_form_meta", "(1," +
		sqlStr(`{"title":"Kcnry","fields":[],"notifications":`+notifications+`}`) + ",NULL,'{}'," + sqlStr(notifications) + ")"}})
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nnever: [kcnry.never@kcnry-mail.it]\n"))
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta kept addresses "+mode.name,
				append([]string{"--config", cfg}, mode.extra...)...)
			mustExit(t, r, 0)
			assertNoCopiedValue(t, r, raw)
			row := wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")
			column, form := jsonStrings(t, row[4]), jsonStrings(t, row[1])
			for _, at := range []string{"5a1/name", "5a1/subject", "5a1/message", "5a1/routing/0/value", "5a1/conditionalLogic/rules/0/value"} {
				if !strings.HasPrefix(column[at], "Write kcnry.info@example.com, kcnry.desk@kcnry-forms.test, kcnry.never@kcnry-mail.it, or ") {
					t.Errorf("notifications %s: %q, want the reserved and the never-list addresses kept", at, column[at])
				}
				if got := form["notifications/"+at]; got != column[at] {
					t.Errorf("display_meta %s: %q, want the column's %q", at, got, column[at])
				}
			}
		})
	}
}
