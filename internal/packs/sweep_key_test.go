package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// sweepPack is a pack whose column rules the fields of a JSON value,
// with the sweep key given as sweep.
func sweepPack(sweep string) string {
	return `format: 1
tables:
  - suffix: kcnry_forms
    match: [id, data]
    columns:
      id: keep
      data:
        json:
          settings.*.email: email-list
          "*_conn.key": empty` + sweep + "\n"
}

// M-008 D-30: a json: or serialized: rule can leave the strings that no
// field names unswept (sweep: false), and its paths can hold a * or a
// key-name pattern in a middle part; a sweep that is no true or false
// fails the load, naming the key.
func TestTheSweepKeyLeavesAValueUnswept(t *testing.T) {
	for _, c := range []struct {
		sweep   string
		unswept bool
	}{{"", false}, {"\n        sweep: true", false}, {"\n        sweep: false", true}} {
		p, err := packs.Load([]byte(sweepPack(c.sweep)))
		if err != nil {
			t.Fatalf("sweep %q: %v", c.sweep, err)
		}
		tbl, _ := p.Match("wp_kcnry_forms", "", []string{"id", "data"})
		if tbl == nil {
			t.Fatalf("sweep %q: no table", c.sweep)
		}
		if kr, ok := tbl.Column("data"); !ok || kr.Unswept != c.unswept {
			t.Errorf("sweep %q: Unswept %v, want %v", c.sweep, kr.Unswept, c.unswept)
		}
	}
	for _, bad := range []string{"no", `"false"`, "1", "[false]"} {
		_, err := packs.Load([]byte(sweepPack("\n        sweep: " + bad)))
		if err == nil || !strings.Contains(err.Error(), "sweep: true or false") {
			t.Errorf("sweep: %s: %v, want an error on the sweep key", bad, err)
		}
	}
}

// M-008 D-30: a project config that rules a field of a value whose pack
// rule leaves it unswept keeps sweep: false, unless it gives its own.
func TestAConfigFieldKeepsThePacksSweepKey(t *testing.T) {
	base := []byte(sweepPack("\n        sweep: false"))
	for cfgSweep, want := range map[string]bool{"": true, "\n        sweep: true": false} {
		cfg := "format: 1\ntables:\n  - suffix: kcnry_forms\n    columns:\n      data:\n        json:\n          settings.*.name: name" + cfgSweep + "\n"
		p, _, err := packs.LoadWithConfig([]byte(cfg), base)
		if err != nil {
			t.Fatalf("config sweep %q: %v", cfgSweep, err)
		}
		tbl, _ := p.Match("wp_kcnry_forms", "", []string{"id", "data"})
		if kr, ok := tbl.Column("data"); !ok || kr.Unswept != want || len(kr.Fields) != 3 {
			t.Errorf("config sweep %q: Unswept %v with %d fields, want %v with 3", cfgSweep, kr.Unswept, len(kr.Fields), want)
		}
	}
}
