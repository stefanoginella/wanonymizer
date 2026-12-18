package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A users row whose display_name is empty keeps it empty, so the first
// and last names of that user's profile and the author of the user's
// comments have no display name to follow: they are drawn on their own,
// as for a user ID with no users row, never from a display name that is
// not in the output.
func TestEmptyDisplayNameLinksNoNames(t *testing.T) {
	usermeta := "CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `wp_usermeta` VALUES (1,7,'first_name','Jane'),(2,7,'last_name','Roe');\n"
	users := "INSERT INTO `wp_users` VALUES (7,'janer','$P$Bx','','jane@mail.test','','2019-03-04 05:06:07','',0,'');\n"
	dump := stopHeader + usermeta + stopUsersTable + users
	dir := t.TempDir()
	path := writeFile(t, dir, "in.sql", []byte(dump))
	file := runCLI(t, []string{"anonymize", "--report", filepath.Join(dir, "r.json"), path}, nil, testutil.SeededReader("empty display"))
	mustExit(t, file, 0)
	// The same profile with no users row, under the same seed: names drawn
	// on their own.
	noUser := runDump(t, []string{"anonymize"}, []byte(stopHeader+usermeta+stopUsersTable), testutil.SeededReader("empty display"))
	mustExit(t, noUser, 0)
	// A name may hold an apostrophe (O'Brien, M-010 D-06), which the
	// output escapes.
	meta := regexp.MustCompile(`\(1,7,'first_name','((?:[^'\\]|\\.)*)'\),\(2,7,'last_name','((?:[^'\\]|\\.)*)'\)`)
	f, s := meta.FindSubmatch(file.stdout), meta.FindSubmatch(noUser.stdout)
	if f == nil || s == nil {
		t.Fatalf("usermeta rows not found:\n%s", file.stdout)
	}
	if !bytes.Contains(file.stdout, []byte(",0,'');")) {
		t.Fatalf("precondition: the empty display_name is not kept empty:\n%s", file.stdout)
	}
	if !bytes.Equal(f[1], s[1]) || !bytes.Equal(f[2], s[2]) {
		t.Errorf("FILE run names %q %q, want the names drawn on their own %q %q", f[1], f[2], s[1], s[2])
	}
}
