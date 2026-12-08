package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// reCutLogin splits a realistic login (D-04), whole or cut, into its
// name part and its tag: its name part in lower-case ASCII, with a
// hyphen for each space of a name (M-010 D-06).
var reCutLogin = testutil.ReRealisticLogin

// reCutEmail splits a realistic email, whole or cut, into its name part
// and its tag.
var reCutEmail = regexp.MustCompile(`^([a-z][a-z-]*(?:\.[a-z-]+)?)\.([a-z2-7]{4,})@example\.com$`)

// usersTableDDL returns the CREATE TABLE of a users table whose
// user_login, user_nicename, and user_email declare the given lengths.
func usersTableDDL(table string, login, nicename, email int) string {
	return fmt.Sprintf("CREATE TABLE `%s` (\n"+
		"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n"+
		"  `user_login` varchar(%d) NOT NULL DEFAULT '',\n"+
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n"+
		"  `user_nicename` varchar(%d) NOT NULL DEFAULT '',\n"+
		"  `user_email` varchar(%d) NOT NULL DEFAULT '',\n"+
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n"+
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n"+
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n"+
		"  `user_status` int NOT NULL DEFAULT '0',\n"+
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n"+
		"  PRIMARY KEY (`ID`)\n"+
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n", table, login, nicename, email)
}

// splitCut returns the name part and the tag of a realistic login or
// email, and fails the test when v does not have that form.
func splitCut(t *testing.T, re *regexp.Regexp, what, v string) (name, tag string) {
	t.Helper()
	m := re.FindStringSubmatch(v)
	if m == nil {
		t.Fatalf("%s %q is not a realistic value with a tag", what, v)
	}
	return m[1], m[2]
}

// M-002.AC-02 (D-31): wp_users declares the WordPress lengths, and the
// later wpx_users declares 12, 12, and 24 characters, fewer than the
// wp_users replacements of the login and email that both tables hold.
// In wpx_users the login is a prefix of the earlier name part with the
// earlier tag, the slug is that login with "-" for ".", and the email
// keeps the earlier email's tag; every value fits its declared length.
func TestAnonymizeLaterShorterUsersTableCutsTheReplacementAndKeepsItsTag(t *testing.T) {
	const (
		login = "rcnry_cut_shared_login"
		email = "rcnry.cut.shared@mail.test"
	)
	row := func(table string, id int) string {
		return fmt.Sprintf("INSERT INTO `%s` VALUES (%d,'%s','$P$Brcnry.cut.pass','rcnry-cut-nice',"+
			"'%s','https://rcnry-cut.test','2019-03-04 05:06:07','',0,'Rcnry Cut Display');\n",
			table, id, login, email)
	}
	dump := []byte(stopHeader +
		usersTableDDL("wp_users", 60, 50, 100) + row("wp_users", 7201) +
		usersTableDDL("wpx_users", 12, 12, 24) + row("wpx_users", 7301))

	for _, seed := range []string{"cut tag 1", "cut tag 2", "cut tag 3", "cut tag 4", "cut tag 5"} {
		t.Run(seed, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize", writeFile(t, t.TempDir(), "dump.sql", dump)},
				nil, testutil.SeededReader(seed))
			mustExit(t, r, 0)
			assertNoCanary(t, "stdout", r.stdout, ruledCanary)
			early := usersRowStrings(t, r.stdout, "wp_users")
			later := usersRowStrings(t, r.stdout, "wpx_users")
			if len(early) != 1 || len(later) != 1 {
				t.Fatalf("wrote %d rows of wp_users and %d of wpx_users, want 1 and 1", len(early), len(later))
			}
			e, l := early[0], later[0]

			eName, eTag := splitCut(t, reCutLogin, "wp_users user_login", e[litLogin])
			_, eEmailTag := splitCut(t, reCutEmail, "wp_users user_email", e[litEmail])
			if len(e[litLogin]) <= 12 || len(e[litEmail]) <= 24 {
				t.Fatalf("seed %q gives wp_users the login %q and email %q, which fit wpx_users: no cut to check",
					seed, e[litLogin], e[litEmail])
			}

			lName, lTag := splitCut(t, reCutLogin, "wpx_users user_login", l[litLogin])
			if lTag != eTag {
				t.Errorf("wpx_users user_login %q has the tag %q, want the earlier tag %q of %q",
					l[litLogin], lTag, eTag, e[litLogin])
			}
			if lName == "" || !strings.HasPrefix(eName, lName) {
				t.Errorf("wpx_users user_login %q: name part %q is not a prefix of the earlier %q",
					l[litLogin], lName, eName)
			}
			if want := strings.ReplaceAll(l[litLogin], ".", "-"); l[litNicename] != want {
				t.Errorf("wpx_users user_nicename = %q, want %q (the login with - for .)", l[litNicename], want)
			}
			_, lEmailTag := splitCut(t, reCutEmail, "wpx_users user_email", l[litEmail])
			if lEmailTag != eEmailTag {
				t.Errorf("wpx_users user_email %q has the tag %q, want the earlier tag %q of %q",
					l[litEmail], lEmailTag, eEmailTag, e[litEmail])
			}

			for _, c := range []struct {
				what  string
				value string
				max   int
			}{
				{"wp_users user_login", e[litLogin], 60},
				{"wp_users user_nicename", e[litNicename], 50},
				{"wp_users user_email", e[litEmail], 100},
				{"wp_users user_url", e[litURL], 100},
				{"wp_users display_name", e[litDisplay], 250},
				{"wpx_users user_login", l[litLogin], 12},
				{"wpx_users user_nicename", l[litNicename], 12},
				{"wpx_users user_email", l[litEmail], 24},
				{"wpx_users user_url", l[litURL], 100},
				{"wpx_users display_name", l[litDisplay], 250},
			} {
				if c.value == "" || len(c.value) > c.max {
					t.Errorf("%s %q has %d characters, want 1 to %d", c.what, c.value, len(c.value), c.max)
				}
			}
		})
	}
}
