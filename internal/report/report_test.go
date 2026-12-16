package report_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/report"
)

// M-004.AC-07 (supersedes M-002.AC-03): a table or column name with a control character, C0,
// DEL, or C1 (such as U+009B, which starts a terminal escape), is
// written to the text report with '?' in its place, so a name of the
// dump cannot move the cursor or end a line.
func TestTheTextReportReplacesControlCharactersInNames(t *testing.T) {
	r := report.New("test", "realistic")
	r.TableWithoutRule("wp_a\nb\x7fc\u0085d\u009b2Je f")
	var b strings.Builder
	if err := r.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "table without a rule wp_a?b?c?d?2Je f: 0 rows removed\n") {
		t.Errorf("the text report does not replace the control characters:\n%q", b.String())
	}
}
