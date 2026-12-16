package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// sweepRulesDump holds a plugin table with a column rule, a column that
// no rule names, and a plugin table of keys with a key that no rule
// names, each beside an email that the sweep replaces.
const sweepRulesDump = "INSERT INTO `wp_acme_jobs` (`id`,`email`,`note`) VALUES " +
	"(1,'rcnry.job@mail.test','Write to scnry.note@scnry-mail.it today');\n" +
	"INSERT INTO `wp_acme_meta` (`id`,`k`,`v`) VALUES " +
	"(1,'acme_mail','rcnry.meta@mail.test'),(2,'acme_other','Ping scnry.other@scnry-mail.it');\n"

// sweepRulesConfig rules both tables; ACTION is the whole-table choice
// line of each, or "".
const sweepRulesConfig = "format: 1\ntables:\n" +
	"  - suffix: acme_jobs\nACTION    match: [id, email]\n    columns:\n      id: keep\n      email: email\n" +
	"  - suffix: acme_meta\nACTION    match: [id, k, v]\n    columns:\n      id: keep\n      k: keep\n" +
	"    keys:\n      key: k\n      value: v\n      rules:\n        acme_mail: email\n"

// M-006.AC-03, D-01: under --strict, a config table with sweep and its
// own column and key rules applies them, and keeps and sweeps the rest:
// the column that no rule names, and the row of the key that no rule
// names; without sweep, --strict empties that column and removes that
// row. The report lists the tables by their rules, as without --strict.
func TestASweepTableWithRulesKeepsAndSweepsTheRestUnderStrict(t *testing.T) {
	for _, c := range []struct {
		name   string
		action string
		sweep  bool
	}{
		{"with sweep", "    action: sweep\n", true},
		{"without a choice", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(strings.ReplaceAll(sweepRulesConfig, "ACTION", c.action)))
			r, rep := wooRun(t, []byte(sweepRulesDump), testutil.Realistic, testutil.FileInput, "sweep rules", "--strict", "--config", cfg)
			mustExit(t, r, 0)
			assertNoCanary(t, "stdout", r.stdout, ruledCanary, sweptCanary)

			jobs := wooRows(t, r.stdout, "wp_acme_jobs")
			if len(jobs) != 1 || !reAnyEmail[testutil.Realistic].MatchString(jobs[0][1]) {
				t.Fatalf("wp_acme_jobs: want its one row with the email rule's replacement, got %q", jobs)
			}
			note, ok := strings.CutSuffix(strings.TrimPrefix(jobs[0][2], "Write to "), " today")
			swept := ok && strings.HasPrefix(jobs[0][2], "Write to ") && reAnyEmail[testutil.Realistic].MatchString(note)
			switch {
			case c.sweep && !swept:
				t.Errorf("wp_acme_jobs note %q: want it kept with its email swept", jobs[0][2])
			case !c.sweep && jobs[0][2] != "":
				t.Errorf("wp_acme_jobs note %q: want it emptied by --strict", jobs[0][2])
			}

			meta := keyValues(t, r.stdout, "wp_acme_meta", 1, 2)
			if !reAnyEmail[testutil.Realistic].MatchString(meta["acme_mail"]) {
				t.Errorf("wp_acme_meta acme_mail %q: want the email rule's replacement", meta["acme_mail"])
			}
			other, kept := meta["acme_other"]
			switch {
			case c.sweep && (!kept || !strings.HasPrefix(other, "Ping ") || !reAnyEmail[testutil.Realistic].MatchString(other[len("Ping "):])):
				t.Errorf("wp_acme_meta acme_other %q (kept %v): want the row kept with its email swept", other, kept)
			case !c.sweep && kept:
				t.Errorf("wp_acme_meta keeps acme_other, which --strict removes without sweep")
			}

			j := decodeReport(t, rep)
			ruled, ok := reportTable(j.RuledTables, func(u jsonUsersTable) string { return u.Name }, "wp_acme_jobs")
			if !ok || slices.Contains(ruled.Swept, "note") != c.sweep || slices.Contains(ruled.Emptied, "note") == c.sweep {
				t.Errorf("ruled table wp_acme_jobs: want note swept %v, emptied %v: %+v", c.sweep, !c.sweep, ruled)
			}
			kt, ok := reportTable(j.KeyTables, func(k jsonKeyTable) string { return k.Name }, "wp_acme_meta")
			removed := 1
			if c.sweep {
				removed = 0
			}
			if !ok || kt.Rows != 2 || kt.RowsRemovedWithoutRule != removed {
				t.Errorf("table of keys wp_acme_meta: want 2 rows, %d removed without a rule: %+v", removed, kt)
			}
		})
	}
}
