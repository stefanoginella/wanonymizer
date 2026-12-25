package main

import (
	"fmt"
	"testing"
)

// Q-019.AC-04: the mime-type of an image size stays under a size name with
// a hint word of each kind in both keys that hold the sizes of an image,
// the attachment data and the sizes before an edit, also in the postmeta
// table of another prefix with --prefix. Every other string of a size
// still gets the replacement of the hint, and so does a mime-type in a
// value of the same form in the next row, under another key or none.
func TestAnonymizeKeepsTheMimeTypeOfImageSizesInEveryPostmetaTable(t *testing.T) {
	const mime, note = "image/x-kcnry-10", "Scnry 5550100"
	var sizes []phpElem
	for _, h := range hintNames {
		sizes = append(sizes, phpElem{h[1], phpArr([]phpElem{{"mime-type", phpStr(mime)}, {"acme_note", phpStr(note)}})})
	}
	backup := phpArr(sizes)
	data := phpArr([]phpElem{{"width", "i:1200;"}, {"sizes", backup}})
	rows := []string{
		"(1,7,'_wp_attachment_metadata'," + sqlStr(data) + ")", "(2,7,'acme_data'," + sqlStr(data) + ")",
		"(3,7,'_wp_attachment_backup_sizes'," + sqlStr(backup) + ")", "(4,7,NULL," + sqlStr(backup) + ")",
	}
	tables := []string{"wp_postmeta", "wp_2_postmeta"}
	in := stopHeader
	for _, table := range tables {
		in += metaDDL(table, "meta_id", "post_id") + insert(table, rows...)
	}
	for _, args := range [][]string{nil, {"--prefix", "wp_2_"}} {
		t.Run(describe(args), func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, args...)
			for _, table := range tables {
				byID := keyValues(t, r.stdout, table, 0, 3)
				for _, c := range []struct {
					what, id, at string
					kept         bool
				}{
					{"_wp_attachment_metadata", "1", "sizes/", true}, {"acme_data", "2", "sizes/", false},
					{"_wp_attachment_backup_sizes", "3", "", true}, {"the row with no key", "4", "", false},
				} {
					vals := plainLeaves(t, c.what, byID[c.id])
					for _, h := range hintNames {
						got, ok := vals[c.at+h[1]+"/mime-type"]
						if !ok {
							t.Fatalf("%s, %s: no mime-type under %s", table, c.what, h[1])
						}
						if c.kept && got != mime {
							t.Errorf("%s, %s: the mime-type under a %s hint = %q, want %q as it is", table, c.what, h[0], got, mime)
						}
						if why := hintedWrong(h[0], mime, got); !c.kept && why != "" {
							t.Errorf("%s, %s: the mime-type under a %s hint = %q, %s, want the hint's replacement", table, c.what, h[0], got, why)
						}
						other := vals[c.at+h[1]+"/acme_note"]
						if why := hintedWrong(h[0], note, other); why != "" {
							t.Errorf("%s, %s: another string under a %s hint = %q, %s, want the hint's replacement", table, c.what, h[0], other, why)
						}
					}
				}
			}
		})
	}
}

// Q-019.AC-04: the first form of the cron option had no digests, so the
// arguments of an event sit where the digest does today. An argument named
// schedule there still gets the replacement of the hint.
func TestAnonymizeReplacesAnArgumentNamedScheduleOfACronEventWithNoDigest(t *testing.T) {
	const arg = "Scnry 5550100"
	var hooks []phpElem
	for _, h := range hintNames {
		hooks = append(hooks, phpElem{h[1], phpArr([]phpElem{{"schedule", phpStr("daily")}, {"args", phpArr([]phpElem{{"schedule", phpStr(arg)}})}})})
	}
	cron := fmt.Sprintf("a:1:{i:1764547200;%s}", phpArr(hooks))
	r, _, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options", "(1,'cron',"+sqlStr(cron)+",'on')"))
	vals := plainLeaves(t, "cron", keyValues(t, r.stdout, "wp_options", 1, 2)["cron"])
	for _, h := range hintNames {
		got, ok := vals["1764547200/"+h[1]+"/args/schedule"]
		if why := hintedWrong(h[0], arg, got); !ok || why != "" {
			t.Errorf("the argument under a %s hint = %q, %s, want the hint's replacement", h[0], got, why)
		}
	}
}
