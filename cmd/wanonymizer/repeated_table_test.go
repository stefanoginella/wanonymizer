package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// Adminer 6.3.4 writes no USE and no DROP TABLE when a person exports several
// databases with "Database" set to empty and "Tables" set to CREATE. Two
// tables of two databases then have the same name in the dump.
//
// M-003.AC-01, M-003.AC-07 (F-07)
func TestSecondTableWithTheSameNameAndOtherColumnsStopsTheRun(t *testing.T) {
	const columns = " (`id`, `email`, `name`, `role`, `city`, `phone`, `locale`, `created_at`, `updated_at`, `active`) "
	const appUsers = "CREATE TABLE `users` (\n" +
		"  `id` int(11) DEFAULT NULL,\n" +
		"  `email` varchar(100) DEFAULT NULL,\n" +
		"  `name` varchar(100) DEFAULT NULL,\n" +
		"  `role` varchar(20) DEFAULT NULL,\n" +
		"  `city` varchar(50) DEFAULT NULL,\n" +
		"  `phone` varchar(30) DEFAULT NULL,\n" +
		"  `locale` varchar(5) DEFAULT NULL,\n" +
		"  `created_at` datetime DEFAULT NULL,\n" +
		"  `updated_at` datetime DEFAULT NULL,\n" +
		"  `active` int(11) DEFAULT NULL\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	const appRow = "INSERT INTO `users`" + columns + "VALUES\n" +
		"(1,\t'svatava@povidlo.test',\t'Svatava',\t'admin',\t'Kocourkov',\t'000',\t'cs',\t" +
		"'2020-01-01 00:00:00',\t'2020-01-01 00:00:00',\t1);\n"
	wordpress := createUsers("users") + insertUsers("users", vlasta)

	tests := []struct{ name, first, second string }{
		{"Adminer export of two databases", appUsers + appRow, wordpress},
		{"first table in a comment that the servers skip", "/*!99999 " + strings.TrimSuffix(appUsers, ";\n") + " */;\n", wordpress},
		{"users table first", wordpress, appUsers + appRow},
		{"other order of the columns", strings.NewReplacer("user_login", "display_name", "display_name", "user_login").Replace(createUsers("users")), wordpress},
		{"other length of a column", strings.Replace(createUsers("users"), "varchar(60)", "varchar(250)", 1), wordpress},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			start := "-- Adminer 6.3.4 MariaDB 11.8.10-MariaDB-ubu2404 dump\n\nSET NAMES utf8mb4;\n\n" + tt.first +
				createUsers("backup_users") + insertUsers("backup_users", ottokar)

			checkStops(t, start+tt.second, fmt.Sprintf("line %d: unknown statement", strings.Count(start, "\n")+1))
		})
	}
}

// Two WordPress sites have the same users table. The rows of both are
// replaced.
//
// M-003.AC-01 (F-07)
func TestSecondTableWithTheSameNameAndColumnsIsCopied(t *testing.T) {
	dump := createUsers("wp_users") + insertUsers("wp_users", vlasta) +
		createUsers("wp_users") + insertUsers("wp_users", ottokar)

	copied, printed := anonymize(t, dump)

	if want := "changed: wp_users (2 rows)\n" + endWarning; printed != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", printed, want)
	}
	for _, u := range []user{vlasta, ottokar} {
		if strings.Contains(copied, u.email) || strings.Contains(copied, u.name) {
			t.Errorf("the output holds a value of %s", u.name)
		}
	}
}
