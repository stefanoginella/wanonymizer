package main

import (
	"fmt"
	"testing"
)

// hookHints are the hook names of cronEvents that hold a hint word, with
// its kind.
var hookHints = [][2]string{
	{"email", "acme_send_email"}, {"secret", "acme_refresh_token"}, {"phone", "acme_sync_phone"}, {"IP", "acme_ip_cleanup"},
	{"last name", "acme_sort_last_name"}, {"address part", "acme_check_address"},
}

// The strings of each event of cronEvents: a schedule of the site's own,
// with a digit, so that a hint of any kind would change it, and its
// arguments, the second under the name of a schedule.
const (
	ownSchedule = "acme_every_10_minutes"
	eventArg    = "Scnry 5550100"
	planArg     = "Scnry 5550101"
)

// cronEvents is a cron option as WordPress stores it: by timestamp, hook,
// and the digest of the arguments, an event with its schedule, its args,
// and its interval; a single event (schedule false); and the version.
func cronEvents() string {
	const digest = "40cd750bba9870f18aada2478b24840a"
	var hooks []phpElem
	for _, h := range append([][2]string{{"", "acme_cleanup"}}, hookHints...) {
		args := "a:2:{i:0;" + phpStr(eventArg) + phpStr("schedule") + phpStr(planArg) + "}"
		event := phpArr([]phpElem{{"schedule", phpStr(ownSchedule)}, {"args", args}, {"interval", "i:600;"}})
		hooks = append(hooks, phpElem{h[1], phpArr([]phpElem{{digest, event}})})
	}
	single := phpArr([]phpElem{{"acme_email_once", phpArr([]phpElem{{digest, phpArr([]phpElem{{"schedule", "b:0;"}, {"args", "a:0:{}"}})}})}})
	return "a:3:{i:1764547200;" + phpArr(hooks) + "i:1764547260;" + single + phpStr("version") + "i:2;}"
}

// checkEvents checks the events of cronEvents after the run in v: the
// schedule of each as it is when kept, else with the replacement of its
// hook's hint, and the arguments with that replacement, and every string
// of the hook with no hint word as it is.
func checkEvents(t *testing.T, what, v string, kept bool) {
	t.Helper()
	const digest = "/40cd750bba9870f18aada2478b24840a/"
	vals := plainLeaves(t, what, v)
	if n := 3 * (len(hookHints) + 1); len(vals) != n {
		t.Fatalf("%s holds %d strings, want %d: %q", what, len(vals), n, v)
	}
	at := "1764547200/acme_cleanup" + digest
	for path, want := range map[string]string{"schedule": ownSchedule, "args/0": eventArg, "args/schedule": planArg} {
		if got := vals[at+path]; got != want {
			t.Errorf("%s, acme_cleanup, %s = %q, want %q as it is: no hint", what, path, got, want)
		}
	}
	for _, h := range hookHints {
		at := "1764547200/" + h[1] + digest
		if got := vals[at+"schedule"]; kept && got != ownSchedule {
			t.Errorf("%s, %s (%s hint): the schedule is %q, want %q as it is", what, h[1], h[0], got, ownSchedule)
		} else if why := hintedWrong(h[0], ownSchedule, got); !kept && why != "" {
			t.Errorf("%s, %s (%s hint): the schedule is %q, %s, want the hint's replacement", what, h[1], h[0], got, why)
		}
		for path, orig := range map[string]string{"args/0": eventArg, "args/schedule": planArg} {
			if why := hintedWrong(h[0], orig, vals[at+path]); why != "" {
				t.Errorf("%s, %s (%s hint), %s = %q: %q is %s, want the hint's replacement", what, h[1], h[0], path, orig, vals[at+path], why)
			}
		}
	}
}

// Q-019.AC-04: in the cron option, the schedule of each event stays as it
// is under a hook whose name holds a hint word, of each kind, also a
// schedule of the site's own, and also in the cron option of another
// prefix with --prefix; the arguments of the event keep getting the
// replacement of the hint, one named schedule included. The same value
// under another option, and a field schedule elsewhere under a hint, are
// replaced as before.
func TestAnonymizeKeepsTheScheduleOfACronEventWhoseHookHoldsAHintWord(t *testing.T) {
	cron := cronEvents()
	plan := phpArr([]phpElem{{"contact_email", phpArr([]phpElem{{"schedule", phpStr("Scnry plan")}})}})
	rows := []string{
		"(1,'cron'," + sqlStr(cron) + ",'on')", "(2,'acme_cron_copy'," + sqlStr(cron) + ",'off')", "(3,'acme_plan'," + sqlStr(plan) + ",'off')",
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options", rows...) +
		optionsDDL("wp_2_options") + insert("wp_2_options", rows...)
	for _, args := range [][]string{nil, {"--prefix", "wp_2_"}} {
		t.Run(describe(args), func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, args...)
			for _, table := range []string{"wp_options", "wp_2_options"} {
				opts := keyValues(t, r.stdout, table, 1, 2)
				checkEvents(t, table+" cron", opts["cron"], true)
				checkEvents(t, table+" acme_cron_copy", opts["acme_cron_copy"], false)
				got := plainLeaves(t, "acme_plan", opts["acme_plan"])["contact_email/schedule"]
				if why := hintedWrong("email", "Scnry plan", got); why != "" {
					t.Errorf("%s acme_plan, a schedule under contact_email = %q, %s, want the hint's replacement", table, got, why)
				}
			}
		})
	}
}

// Q-019.AC-04: in the attachment data, the mime-type of each image size
// stays as it is when the name of the size holds a hint word, of each
// kind. A field mime-type elsewhere under a hint is replaced as before:
// in the attachment data outside of its sizes, and in another key.
func TestAnonymizeKeepsTheMimeTypeOfAnImageSizeWhoseNameHoldsAHintWord(t *testing.T) {
	const mime, other = "image/x-kcnry-10", "Scnry 5550100"
	sizeHints := [][2]string{
		{"", "thumbnail"}, {"email", "acme_email_header"}, {"secret", "acme_token_badge"}, {"phone", "phone-wide"}, {"IP", "acme_ip_map"},
		{"last name", "acme_last_name_card"}, {"address part", "store-address"},
	}
	var sizes []phpElem
	for i, h := range sizeHints {
		sizes = append(sizes, phpElem{h[1], phpArr([]phpElem{
			{"file", phpStr(fmt.Sprintf("kcnry-%d.jpg", i))}, {"width", "i:600;"}, {"height", "i:200;"}, {"mime-type", phpStr(mime)}, {"filesize", "i:1234;"},
		})})
	}
	data := phpArr([]phpElem{
		{"width", "i:1200;"}, {"height", "i:800;"}, {"file", phpStr("2026/11/kcnry.jpg")},
		{"sizes", phpArr(sizes)},
		{"acme_email_copy", phpArr([]phpElem{{"mime-type", phpStr(other)}})},
	})
	media := phpArr([]phpElem{{"sizes", phpArr([]phpElem{{"acme_email_header", phpArr([]phpElem{{"mime-type", phpStr(other)}})}})}})
	in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") +
		insert("wp_postmeta", "(1,7,'_wp_attachment_metadata',"+sqlStr(data)+")", "(2,7,'acme_media',"+sqlStr(media)+")")
	r, _, _ := anonymizeDump(t, in)
	meta := keyValues(t, r.stdout, "wp_postmeta", 2, 3)
	vals := plainLeaves(t, "_wp_attachment_metadata", meta["_wp_attachment_metadata"])
	for _, h := range sizeHints {
		if got := vals["sizes/"+h[1]+"/mime-type"]; got != mime {
			t.Errorf("the mime-type of the size %s (%s hint) = %q, want %q as it is", h[1], h[0], got, mime)
		}
	}
	for what, got := range map[string]string{
		"_wp_attachment_metadata, outside of the sizes": vals["acme_email_copy/mime-type"],
		"acme_media": plainLeaves(t, "acme_media", meta["acme_media"])["sizes/acme_email_header/mime-type"],
	} {
		if why := hintedWrong("email", other, got); why != "" {
			t.Errorf("%s: a mime-type under an email hint = %q, %s, want the hint's replacement", what, got, why)
		}
	}
}
