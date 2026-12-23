package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-03: Contact Form 7 reads a no-break space of a choice as a plain
// space (parse_atts), so the stored value of the choice has a plain space.
// The value is a choice of its tag and is kept, whatever the charset that
// the dump declares.
func TestAContactForm7ChoiceWithANoBreakSpaceIsKept(t *testing.T) {
	for _, c := range []struct{ charset, space string }{{"utf8mb4", "\u00a0"}, {"latin1", "\xa0"}} {
		t.Run(c.charset, func(t *testing.T) {
			dump := q008Latin1Dump(t, [][2]string{
				{"wp_postmeta", "(1,300,'_form'," + sqlStr("[select your-stop \"Kcnry"+c.space+"mon\" \"Bar\"]") + ")," +
					"(2,400,'_field_your-stop','Kcnry mon'),(3,401,'_field_your-stop','Bar')"},
				{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound") + "," +
					formPostRow("401", "flamingo_inbound")},
			})
			dump = bytes.Replace(dump, []byte("SET NAMES latin1"), []byte("SET NAMES "+c.charset), 1)
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 no-break space "+c.charset)
			mustExit(t, r, 0)
			meta := wooMeta(t, r.stdout, "wp_postmeta")
			checkQ008Value(t, "select, plain choice", meta["401"]["_field_your-stop"], "Bar", true)
			checkQ008Value(t, "select, no-break space", meta["400"]["_field_your-stop"], "Kcnry mon", true)
		})
	}
}
