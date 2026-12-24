package main

import (
	"strings"
	"testing"
)

// Q-018 F-29 (Q-018.AC-02): a public IP address before a number with a
// pixel size does not stop the run, in a plugin table and in
// _wp_attached_file, and the address is replaced.
func TestAnonymizeReplacesAnIPAddressBeforeAPixelSize(t *testing.T) {
	const ip = "93.123.45.67"
	for name, in := range map[string]string{
		"plugin table": stopHeader + ddl("wp_acme_slides", []string{"`id` int NOT NULL", "`image` varchar(200) NOT NULL"}) +
			insert("wp_acme_slides", "(1,'"+ip+" 02-1024x1024.jpg')"),
		"attached file": stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") +
			insert("wp_postmeta", "(1,7,'_wp_attached_file','2026/01/"+ip+"_02-1024x1024.jpg')"),
	} {
		t.Run(name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in)
			if strings.Contains(string(r.stdout), ip) || !strings.Contains(string(r.stdout), "02-1024x1024.jpg") {
				t.Errorf("want only the IP address replaced:\n%s", r.stdout)
			}
		})
	}
}
