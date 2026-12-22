package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01: Flamingo saves a message's values with update_post_meta,
// which removes backslashes (wp_unslash), while Contact Form 7 slashes
// the _form text before it saves it, so _form keeps them. The choice
// "A\B" of a tag is stored as AB in a message, and it stays a choice.
func TestAContactForm7ChoiceWithABackslashIsKept(t *testing.T) {
	const form = `[select your-path "Kcnry A\B" "C:\Kcnry" "Kcnry plain"] [radio your-disk "Kcnry A\B" "Kcnry plain"]`
	cases := []q008CF7Case{
		{"your-path", true, []string{"Kcnry plain"}, []bool{true}}, // control
		{"your-path", true, []string{"Kcnry AB"}, []bool{true}},
		{"your-path", true, []string{"C:Kcnry"}, []bool{true}},
		{"your-disk", false, []string{"Kcnry AB"}, []bool{true}},
		{"your-path", true, []string{"Rcnry-old answer"}, []bool{false}}, // control
	}
	meta := []string{"(1,300,'_form'," + sqlStr(form) + ")"}
	posts := []string{formPostRow("300", "wpcf7_contact_form")}
	for i, c := range cases {
		post := strconv.Itoa(400 + i)
		meta = append(meta, "("+strconv.Itoa(i+2)+","+post+",'_field_"+c.tag+"',"+sqlStr(c.stored())+")")
		posts = append(posts, formPostRow(post, "flamingo_inbound"))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_postmeta", strings.Join(meta, ",")},
		{"wp_posts", strings.Join(posts, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 backslash "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := wooMeta(t, r.stdout, "wp_postmeta")
			for i, c := range cases {
				v := got[strconv.Itoa(400+i)]["_field_"+c.tag]
				if c.plain {
					checkQ008Value(t, "_field_"+c.tag, v, c.values[0], c.kept[0])
				} else {
					checkQ008PHPList(t, "_field_"+c.tag, v, c.values, c.kept)
				}
			}
		})
	}
}
