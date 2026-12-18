package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Review repro (M-011 F-04; spec: no FILE run changes its output dump):
// a users row whose values between its display name and its URL take
// more than 64 MiB stops the run at that row, as it stops the first
// pass, which never read the later user: the output ends at the users
// INSERT, with no later table and no original value of the later user,
// whom the sweep would not know.
func TestReproUsersRowHeldUntilItsURLStopsTheRun(t *testing.T) {
	if testing.Short() {
		t.Skip("writes and reads a dump of more than 64 MiB")
	}
	path := writeHeldURLDump(t)
	r := runCLI(t, []string{"anonymize", path}, nil, testutil.SeededReader("repro users url held"))
	checkFailedRun(t, r, ";")
	if !bytes.Contains(r.stderr, []byte("take more than 64 MiB")) {
		t.Errorf("stderr %q, want the error of a users row held past 64 MiB", r.stderr)
	}
	insert := []byte("INSERT INTO `wp_users` VALUES ")
	at := bytes.Index(r.stdout, insert)
	if at < 0 {
		t.Fatalf("stdout has no users INSERT; its end:\n%q", r.stdout[max(0, len(r.stdout)-200):])
	}
	if rest := r.stdout[at+len(insert):]; len(rest) > 1024 {
		t.Errorf("stdout goes on for %d bytes after the users INSERT, want only the failure lines; its end:\n%q",
			len(rest), rest[max(0, len(rest)-200):])
	}
	if bytes.Contains(r.stdout, []byte("wp_options")) {
		t.Error("stdout holds the table after the users row that stopped the run")
	}
}

// The same class (M-011 F-04): a users table that a config empties
// (M-006 D-19) is still read by the first pass, which stops at the same
// held row; the run, which writes no row of it, must stop there too,
// not sweep the later table with the later user unknown.
func TestReproFirstPassStopStopsTheRunOfATakenUsersTable(t *testing.T) {
	if testing.Short() {
		t.Skip("writes and reads a dump of more than 64 MiB")
	}
	path := writeHeldURLDump(t)
	cfg := writeFile(t, t.TempDir(), "empty.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    action: empty\n"))
	r := runCLI(t, []string{"anonymize", "--config", cfg, path}, nil, testutil.SeededReader("repro users url held"))
	checkFailedRun(t, r, ";")
	if !bytes.Contains(r.stderr, []byte("take more than 64 MiB")) {
		t.Errorf("stderr %q, want the error of a users row held past 64 MiB", r.stderr)
	}
	if bytes.Contains(r.stdout, []byte("wp_options")) {
		t.Error("stdout holds the table after the users row that stopped the first pass")
	}
}

// writeHeldURLDump writes a dump whose first users row holds more than
// 64 MiB between its display name and its URL, then a later user, and a
// later table with that user's login and URL, and returns its path.
func writeHeldURLDump(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dump.sql")
	f, err := os.Create(path) //nolint:gosec // G304: the test's own temporary file
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	_, _ = w.WriteString(stopHeader +
		"CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
		"  `acme_note` longtext NOT NULL,\n" +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  PRIMARY KEY (`ID`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"INSERT INTO `wp_users` VALUES (1,'rcnry_big_login','$P$Brcnry.big.pass','rcnry-big-nice'," +
		"'rcnry.big@mail.test','Rcnry Big Display','")
	_, _ = w.Write(bytes.Repeat([]byte("note "), (capBytes+(1<<20))/5))
	_, _ = w.WriteString("','https://rcnry-big.test','2019-03-04 05:06:07','',0)," +
		"(2,'rcnry_later_login','$P$Brcnry.later.pass','rcnry-later-nice','rcnry.later@mail.test'," +
		"'Rcnry Later Display','','https://rcnry-later.test','2019-03-04 05:06:07','',0);\n" +
		"CREATE TABLE `wp_options` (\n" +
		"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
		"  `option_value` longtext NOT NULL,\n" +
		"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
		"  PRIMARY KEY (`option_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"INSERT INTO `wp_options` VALUES (1,'acme_owner_login','rcnry_later_login','yes')," +
		"(2,'acme_owner_url','https://rcnry-later.test','yes');\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
