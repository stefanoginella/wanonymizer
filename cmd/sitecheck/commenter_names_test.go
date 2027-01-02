package main

import (
	"regexp"
	"strings"
	"testing"
)

// A name that is replaced only in part is still in the export. For a user,
// the first and the last name are two values, so one of them is counted.
//
// M-002.AC-03, F-58
func TestSurnameOfACommenterIsCountedWhenOnlyTheFirstNameIsReplaced(t *testing.T) {
	for _, c := range []struct{ person, first, surname string }{
		{"user.admin", `annelore`, "birkenfeldt"},
		{"comment.approved", `halvard`, "brekkest"},
		{"comment.waiting", `siobh(á|Ã¡|a)n`, "bhriain"},
		{"comment.spam", `cornelius`, "pfefferkorn"},
	} {
		for _, export := range exports {
			t.Run(c.person+"/"+export, func(t *testing.T) {
				t.Parallel()
				text := regexp.MustCompile(`(?i)`+c.first).ReplaceAllString(readExport(t, export), "Orvendil")
				if !strings.Contains(strings.ToLower(text), c.surname) {
					t.Fatal("the changed export does not hold the surname")
				}
				values := map[string]string{}
				for _, v := range readPlanted(t, coreSite, buildOf(export)) {
					values[v.Name] = strings.ToLower(v.Value)
				}

				r := sitecheck(t, "-only", "planted", "-build", buildOf(export), coreSite,
					exportPath(coreSite, export), writeFile(t, "changed.sql", text))

				for _, line := range parseReport(t, "changed.sql", r).detailsOf("stays", "open") {
					_, name, _ := strings.Cut(line, ": ")
					name, _, _ = strings.Cut(name, " ")
					if strings.Contains(values[name], c.surname) {
						return
					}
				}
				t.Errorf("the surname of %s stays in the export, and no counted value holds it", c.person)
			})
		}
	}
}
