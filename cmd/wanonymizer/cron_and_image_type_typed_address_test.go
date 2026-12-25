package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-019.AC-04 (D-07; Q-019 F-10): the detectors still read the schedule of
// a cron event and the mime-type of an image size, which no name hint
// covers: an email address and a phone number in one are replaced, as
// everywhere in the run, and the text around them stays.
func TestAnonymizeReplacesAnAddressInACronScheduleOrAnImageMimeType(t *testing.T) {
	const (
		email, phone = "help@scnry-mail.it", "+39 312 345 6789"
		digest       = "40cd750bba9870f18aada2478b24840a"
		before, or   = "Kcnry help: ", " or "
	)
	typed := phpStr(before + email + or + phone)
	var hooks, sizes []phpElem
	for _, h := range hintNames {
		event := phpArr([]phpElem{{"schedule", typed}, {"args", "a:0:{}"}, {"interval", "i:600;"}})
		hooks = append(hooks, phpElem{h[1], phpArr([]phpElem{{digest, event}})})
		sizes = append(sizes, phpElem{h[1], phpArr([]phpElem{{"mime-type", typed}})})
	}
	cron := "a:1:{i:1764547200;" + phpArr(hooks) + "}"
	note := phpArr([]phpElem{{"acme_note", phpStr(email)}, {"acme_call", phpStr(phone)}})
	in := stopHeader +
		optionsDDL("wp_options") + insert("wp_options", "(1,'cron',"+sqlStr(cron)+",'on')", "(2,'acme_owner',"+sqlStr(note)+",'off')") +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attachment_metadata',"+sqlStr(phpArr([]phpElem{{"sizes", phpArr(sizes)}}))+")",
		"(2,7,'_wp_attachment_backup_sizes',"+sqlStr(phpArr(sizes))+")")
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	assertNoValue(t, "stdout", r.stdout, []string{phone})

	opts, meta := keyValues(t, r.stdout, "wp_options", 1, 2), keyValues(t, r.stdout, "wp_postmeta", 2, 3)
	owner := plainLeaves(t, "acme_owner", opts["acme_owner"])
	newEmail, newPhone := owner["acme_note"], owner["acme_call"]
	if !reHintEmail[testutil.Realistic].MatchString(newEmail) || samePhoneForm(newPhone, phone) != "" {
		t.Fatalf("the note's address and number became %q and %q, no replacements", newEmail, newPhone)
	}
	want := before + newEmail + or + newPhone
	for _, c := range []struct{ what, value, at, name string }{
		{"cron", opts["cron"], "1764547200/", "/" + digest + "/schedule"},
		{"_wp_attachment_metadata", meta["_wp_attachment_metadata"], "sizes/", "/mime-type"},
		{"_wp_attachment_backup_sizes", meta["_wp_attachment_backup_sizes"], "", "/mime-type"},
	} {
		vals := plainLeaves(t, c.what, c.value)
		for _, h := range hintNames {
			if got := vals[c.at+h[1]+c.name]; got != want {
				t.Errorf("%s, %s (%s hint) = %q, want %q", c.what, c.at+h[1]+c.name, h[0], got, want)
			}
		}
	}
}
