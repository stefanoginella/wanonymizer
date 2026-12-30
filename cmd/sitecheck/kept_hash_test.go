package main

import (
	"crypto/md5" //nolint:gosec // WordPress makes these names with MD5
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// WordPress puts the MD5 of some values into names and keys. One guess
// confirms the email of a scheduled task, and a search of some seconds finds
// an IPv4 address. So a copy that holds only the hash still counts.
//
// M-002 F-56
func TestKeptHashOfAReplacedValueCounts(t *testing.T) {
	values := map[string]string{}
	for _, v := range readPlanted(t, coreSite, "mysql") {
		values[v.Name] = v.Value
	}
	email, address := values["setting.cron_email"], values["user.admin.location.ip"]

	for _, tt := range []struct{ name, value, hashed string }{
		{"key of a scheduled task", email, fmt.Sprintf(`a:1:{i:0;s:%d:"%s";}`, len(email), email)},
		{"name of the cached events", address, address},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hash := fmt.Sprintf("%x", md5.Sum([]byte(tt.hashed))) //nolint:gosec // as WordPress does
			for _, export := range exports {
				text := readExport(t, export)
				if !strings.Contains(text, tt.value) || !strings.Contains(text, hash) {
					t.Fatalf("%s does not hold the value and its hash", export)
				}
				kept := strings.ReplaceAll(text, tt.value, strings.Repeat("x", len(tt.value)))
				gone := strings.ReplaceAll(kept, hash, strings.Repeat("0", len(hash)))
				if with, without := valuesLeft(t, export, kept), valuesLeft(t, export, gone); with <= without {
					t.Errorf("%s: %d values stay with the hash, and %d without it, want more with it", export, with, without)
				}
			}
		})
	}
}

// valuesLeft returns how many unique values stay, with and without a mark.
func valuesLeft(t *testing.T, export, changed string) int {
	t.Helper()
	r := sitecheck(t, "-only", "planted", "-build", buildOf(export), coreSite,
		exportPath(coreSite, export), writeFile(t, "changed.sql", changed))
	got := parseReport(t, "changed.sql", r)
	sum := 0
	for _, number := range []string{got.stay, got.open} {
		n, err := strconv.Atoi(number)
		if err != nil {
			t.Fatalf("%s: %v\n%s%s", export, err, r.stdout, r.stderr)
		}
		sum += n
	}
	return sum
}
