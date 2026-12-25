package main

import (
	"fmt"
	"testing"
)

// Q-019 F-12 (AC-04, D-15): only a name of 32 hex digits marks an event.
func TestAnonymizeReplacesAScheduleUnderANameThatIsNoDigest(t *testing.T) {
	const arg = "Scnry 5550100"
	var hooks []phpElem
	for _, h := range hintNames {
		hooks = append(hooks, phpElem{h[1], phpArr([]phpElem{{"schedule", phpStr("daily")}, {"payload", phpArr([]phpElem{{"schedule", phpStr(arg)}})}})})
	}
	cron := fmt.Sprintf("a:1:{i:1764547200;%s}", phpArr(hooks))
	r, _, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options", "(1,'cron',"+sqlStr(cron)+",'on')"))
	vals := plainLeaves(t, "cron", keyValues(t, r.stdout, "wp_options", 1, 2)["cron"])
	for _, h := range hintNames {
		got, ok := vals["1764547200/"+h[1]+"/payload/schedule"]
		if why := hintedWrong(h[0], arg, got); !ok || why != "" {
			t.Errorf("the schedule under payload with a %s hint = %q, %s, want the hint's replacement", h[0], got, why)
		}
	}
}

// Q-019 F-12 (AC-04, D-15): a setting stays only in a serialized value.
func TestAnonymizeReplacesTheScheduleOfACronOptionInJSON(t *testing.T) {
	const arg, digest = "Scnry 5550100", "40cd750bba9870f18aada2478b24840a"
	var hooks tree
	for _, h := range hintNames {
		hooks = append(hooks, treeField{h[1], tree{{digest, tree{{"schedule", arg}}}}})
	}
	cron := jsonTree(t, tree{{"1764547200", hooks}})
	r, _, _ := anonymizeDump(t, stopHeader+optionsDDL("wp_options")+insert("wp_options", "(1,'cron',"+sqlStr(cron)+",'on')"))
	vals := jsonStrings(t, keyValues(t, r.stdout, "wp_options", 1, 2)["cron"])
	for _, h := range hintNames {
		got, ok := vals["1764547200/"+h[1]+"/"+digest+"/schedule"]
		if why := hintedWrong(h[0], arg, got); !ok || why != "" {
			t.Errorf("the schedule in JSON under a %s hint = %q, %s, want the hint's replacement", h[0], got, why)
		}
	}
}

// Q-019 F-12 (AC-04, D-15): a setting stays only in a serialized value.
func TestAnonymizeReplacesTheMimeTypeOfAnImageSizeInJSON(t *testing.T) {
	const arg = "image/x-scnry-10"
	var sizes tree
	for _, h := range hintNames {
		sizes = append(sizes, treeField{h[1], tree{{"mime-type", arg}}})
	}
	data := jsonTree(t, sizes)
	r, _, _ := anonymizeDump(t, stopHeader+metaDDL("wp_postmeta", "meta_id", "post_id")+insert("wp_postmeta", "(1,7,'_wp_attachment_backup_sizes',"+sqlStr(data)+")"))
	vals := jsonStrings(t, keyValues(t, r.stdout, "wp_postmeta", 2, 3)["_wp_attachment_backup_sizes"])
	for _, h := range hintNames {
		got, ok := vals[h[1]+"/mime-type"]
		if why := hintedWrong(h[0], arg, got); !ok || why != "" {
			t.Errorf("the mime-type in JSON under a %s hint = %q, %s, want the hint's replacement", h[0], got, why)
		}
	}
}

// Q-019 F-35 (AC-04): in a table without a rule, the schedule of an event
// stays only in the column option_value of a row whose option_name is cron,
// the columns of WordPress: not in another column of that row, and not in a
// row whose key cron is in another column.
func TestAnonymizeKeepsACronScheduleOnlyInTheColumnsOfWordPress(t *testing.T) {
	const arg, digest = "Scnry 5550100", "40cd750bba9870f18aada2478b24840a"
	var hooks []phpElem
	for _, h := range hintNames {
		hooks = append(hooks, phpElem{h[1], phpArr([]phpElem{{digest, phpArr([]phpElem{{"schedule", phpStr(arg)}})}})})
	}
	cron := sqlStr("a:1:{i:1764547200;" + phpArr(hooks) + "}")
	table := func(name, key, value string) string {
		return ddl(name, []string{"`id` int NOT NULL", "`" + key + "` varchar(191)", "`" + value + "` longtext", "`acme_copy` longtext"}) +
			insert(name, "(1,'cron',"+cron+","+cron+")")
	}
	r, _, _ := anonymizeDump(t, stopHeader+table("wp_acme_a", "option_name", "option_value")+
		table("wp_acme_b", "meta_key", "meta_value")+table("wp_acme_c", "name", "value")+table("wp_acme_d", "option_name", "acme_value"))
	for _, c := range []struct {
		table  string
		column int
		kept   bool
	}{
		{"wp_acme_a", 2, true}, {"wp_acme_a", 3, false},
		{"wp_acme_b", 2, false}, {"wp_acme_c", 2, false}, {"wp_acme_d", 2, false},
	} {
		vals := plainLeaves(t, c.table, rowCells(t, r.stdout, c.table)[0][c.column].val)
		for _, h := range hintNames {
			got, ok := vals["1764547200/"+h[1]+"/"+digest+"/schedule"]
			if c.kept && got != arg {
				t.Errorf("%s, value %d: the schedule under a %s hint = %q, want it as it is", c.table, c.column+1, h[0], got)
			}
			if why := hintedWrong(h[0], arg, got); !c.kept && (!ok || why != "") {
				t.Errorf("%s, value %d: the schedule under a %s hint = %q, %s, want the hint's replacement", c.table, c.column+1, h[0], got, why)
			}
		}
	}
}
