package main_test

import (
	"strings"
	"testing"
)

// A plugin can also make the whole name from a personal value, or put the
// value first. Then no other character stands before the value.
//
// M-004.AC-07 (F-16)
func TestPersonalPartAtTheStartOfANameIsShownAsAStar(t *testing.T) {
	cases := []struct {
		names []string
		shown string
		count string
	}{
		// The whole name is a hash or a long number.
		{[]string{"9f86d081884c7d659a2feaa0c55ad015", "4205550142"}, "*", "2 rows"},
		{[]string{"57cf3e05d1f6931f4c16f910aeab601d_cache"}, "*_cache", "1 row"},
		{[]string{"20261231_order"}, "*_order", "1 row"},
		{[]string{"420.555.0142_call"}, "*_call", "1 row"},
		{[]string{"10.0.0.7_seen", "203.0.113.61_seen"}, "*_seen", "2 rows"},
		{[]string{"2001:db8:4a:9::17_visit"}, "*_visit", "1 row"},
	}
	var rows, options []rowOf
	var wantKeys, wantOptions strings.Builder
	for _, c := range cases {
		for _, name := range c.names {
			rows = append(rows, meta(name, "a made-up value"))
			options = append(options, option(name, "a made-up value"))
		}
		wantKeys.WriteString("not changed, no rule: usermeta key " + c.shown + " (" + c.count + ")\n")
		wantOptions.WriteString("not changed, no rule: option " + c.shown)
		if len(c.names) > 1 {
			wantOptions.WriteString(" (" + c.count + ")")
		}
		wantOptions.WriteString("\n")
	}
	dump := withUsers(createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", rows...),
		createCore("options", "wp_options"), insertCore("options", "wp_options", options...))

	_, printed, text := anonymizeWithReport(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"kept by its rules: wp_usermeta ("+number(len(rows), "row")+")\n"+
		"kept by its rules: wp_options ("+number(len(rows), "row")+")\n"+
		wantOptions.String()+wantKeys.String()+endWarning+
		"check: "+number(len(cases), "option")+", "+number(len(cases), "key")+"\n")
	checkText(t, textOf(t, readReport(t, text), dump), printed)
}
