package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007 Scope (F-45; risk: a pack misses a key, P×I 9): a
// wcs_health_check_runs table of Subscriptions matches its pack table:
// the report names it a ruled table, not a table without a rule, its
// stats are kept byte for byte, and its free-text error message is kept
// and swept, so an email in it is replaced.
func TestSubscriptionsHealthCheckRunsMatchTheirPackTable(t *testing.T) {
	const stats = `{"checked":12,"flagged":1}`
	in := []byte("SET NAMES utf8mb4;\n" +
		"CREATE TABLE `wp_wcs_health_check_runs` (\n" +
		"  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `type` varchar(64) NOT NULL,\n" +
		"  `started_at` datetime NOT NULL,\n" +
		"  `completed_at` datetime DEFAULT NULL,\n" +
		"  `status` varchar(20) NOT NULL,\n" +
		"  `triggered_by` varchar(20) NOT NULL,\n" +
		"  `stats_json` longtext,\n" +
		"  `error_message` text,\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n" +
		"INSERT INTO `wp_wcs_health_check_runs` VALUES (1,'renewals','2026-12-02 10:00:00','2026-12-02 10:01:00'," +
		"'complete','cron'," + sqlStr(stats) + ",'Run stopped, notice sent to scnry.runs@scnry-mail.it');\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "health check runs")
	mustExit(t, r, 0)
	rep := decodeReport(t, raw)
	const table = "wp_wcs_health_check_runs"
	if !slices.ContainsFunc(rep.RuledTables, func(u jsonUsersTable) bool { return u.Name == table }) {
		t.Errorf("the report names no ruled table %s: %+v", table, rep.RuledTables)
	}
	if slices.ContainsFunc(rep.TablesWithoutRule, func(u jsonTableWithoutRule) bool { return u.Name == table }) ||
		slices.ContainsFunc(rep.SweptTables, func(u jsonSweptTable) bool { return u.Name == table }) {
		t.Errorf("the report names %s a table without a rule", table)
	}
	row := wooRowByID(t, r.stdout, table, "1")
	if row[6] != stats {
		t.Errorf("stats_json: %q, want %q kept", row[6], stats)
	}
	if strings.Contains(row[7], "scnry") || !strings.HasPrefix(row[7], "Run stopped, notice sent to ") {
		t.Errorf("error_message: %q, want its email replaced and the rest kept", row[7])
	}
}
