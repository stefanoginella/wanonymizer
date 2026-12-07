package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	// coresLargeStatementMin is the least size of the large INSERT of
	// coresDump: larger than a batch of the parallel sweep (M-009 plan,
	// T-06), which the implementation keeps under it.
	coresLargeStatementMin = 2 << 20
	coresUsers             = 40   // the users of the users table
	coresEntryRows         = 1600 // the rows of the large INSERT
	coresNotes             = 300  // the INSERTs of one row each
	// coresEmail is one email at a domain that the sweep replaces, in
	// many rows of the large INSERT and of the small ones.
	coresEmail = "jane.cores@scnry-mail.it"
)

func coresLogin(u int) string { return fmt.Sprintf("cores_login_%d", u) }
func coresMail(u int) string  { return fmt.Sprintf("cores.user.%d@scnry-shop.it", u) }

// coresDump returns the input of M-009.AC-02 and the size of its large
// INSERT: a plugin table with whole values of known users before the
// users table; a large INSERT (wp_acme_entries) of a table whose phone
// column is UNIQUE and holds 90 two-digit values, whose replacements
// collide and are drawn again (M-004 D-29), and a number with + in every
// other row, and whose entry text holds the same email in many rows,
// phone numbers, and whole values of known users; the users table; then
// many INSERTs of one row each, each smaller than a batch, with phone
// numbers, the same email, and whole values of known users.
func coresDump() ([]byte, int) {
	var b bytes.Buffer
	b.WriteString(stopHeader)
	b.WriteString("CREATE TABLE `wp_acme_audit` (\n  `id` bigint unsigned NOT NULL,\n  `note` text NOT NULL,\n" +
		"  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	b.WriteString("INSERT INTO `wp_acme_audit` VALUES ")
	for u := 1; u <= coresUsers; u++ {
		if u > 1 {
			b.WriteByte(',')
		}
		v := coresLogin(u)
		if u%2 == 0 {
			v = strings.ToUpper(coresMail(u))
		}
		fmt.Fprintf(&b, "(%d,'%s')", u, v)
	}
	b.WriteString(";\n")

	b.WriteString("CREATE TABLE `wp_acme_entries` (\n  `id` bigint unsigned NOT NULL,\n" +
		"  `phone` varchar(32) NOT NULL,\n  `entry` text NOT NULL,\n  PRIMARY KEY (`id`),\n" +
		"  UNIQUE KEY `phone` (`phone`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	start := b.Len()
	b.WriteString("INSERT INTO `wp_acme_entries` VALUES ")
	pad := strings.Repeat(" Kcnry entry words", 110)
	short := 0
	for i := 1; i <= coresEntryRows; i++ {
		if i > 1 {
			b.WriteByte(',')
		}
		phone := fmt.Sprintf("+39 312 %03d %04d", i/10000%1000, i%10000)
		if i%12 == 0 && short < 90 {
			phone = fmt.Sprintf("%02d", 10+short)
			short++
		}
		var entry string
		switch i % 50 {
		case 0:
			entry = coresMail(i/50%coresUsers + 1)
		case 25:
			entry = coresLogin(i/50%coresUsers + 1)
		default:
			entry = fmt.Sprintf("Kcnry entry %d:", i)
			if i%3 == 0 {
				entry += " write to " + coresEmail
			}
			if i%5 == 0 {
				entry += fmt.Sprintf(" or call (201) 555-01%02d", i%100)
			}
			if i%7 == 0 {
				entry += fmt.Sprintf(" or +44 20 7946 0%03d", i%1000)
			}
			entry += pad
		}
		fmt.Fprintf(&b, "(%d,'%s','%s')", i, phone, entry)
	}
	b.WriteString(";\n")
	large := b.Len() - start

	b.WriteString(stopUsersTable)
	b.WriteString("INSERT INTO `wp_users` VALUES ")
	for u := 1; u <= coresUsers; u++ {
		if u > 1 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "(%d,'%s','$P$Bcores.pass.%d','cores-nice-%d','%s','https://cores-%d.test',"+
			"'2020-01-01 00:00:00','',0,'Cores User %d')", u, coresLogin(u), u, u, coresMail(u), u, u)
	}
	b.WriteString(";\n")

	b.WriteString("CREATE TABLE `wp_acme_notes` (\n  `id` bigint unsigned NOT NULL,\n  `note` text NOT NULL,\n" +
		"  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	for i := 1; i <= coresNotes; i++ {
		note := fmt.Sprintf("note %d: call +44 20 7946 0%03d or mail %s", i, i%1000, coresEmail)
		if i%10 == 0 {
			note = coresLogin(i/10%coresUsers + 1)
		}
		fmt.Fprintf(&b, "INSERT INTO `wp_acme_notes` VALUES (%d,'%s');\n", i, note)
	}
	b.WriteString("-- Dump completed\n")
	return b.Bytes(), large
}

// coresRun is what one run of coresDump wrote.
type coresRun struct {
	dump, stderr, report []byte
}

// M-009.AC-02 (D-01; risk: the output changes with the number of cores,
// P×I 6): the dump of coresDump, as a FILE and on stdin, gives the same
// output dump, text report, and --report JSON, byte for byte, with
// GOMAXPROCS at 1, 2, and 16 or more, under one seeded run key; the
// input holds phone numbers in swept values, one email in many rows, a
// UNIQUE column whose phone replacements collide, values of known users
// before and after the users table, an INSERT larger than a batch, and
// many INSERTs smaller than one.
func TestAnonymizeWritesTheSameBytesWithAnyNumberOfCores(t *testing.T) {
	in, large := coresDump()
	t.Logf("the large INSERT has %d bytes (%.1f MiB)", large, float64(large)/(1<<20))
	if large < coresLargeStatementMin {
		t.Fatalf("the large INSERT has %d bytes, want at least %d", large, coresLargeStatementMin)
	}
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			runs := map[int]coresRun{}
			eachCoreCount(t, []int{1, 2, manyCores()}, func(t *testing.T, cores int) {
				dir := t.TempDir()
				reportFile := filepath.Join(dir, "report.json")
				args := []string{"anonymize", "--report", reportFile}
				var stdin []byte
				if input == testutil.FileInput {
					args = append(args, writeFile(t, dir, "dump.sql", in))
				} else {
					stdin = in
				}
				r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("m009 cores"))
				mustExit(t, r, 0)
				runs[cores] = coresRun{dump: r.stdout, stderr: r.stderr, report: readFile(t, reportFile)}
			})
			one, ok := runs[1]
			if !ok {
				t.Fatal("the run on 1 core did not finish")
			}
			checkCoresInputIsSwept(t, decodeReport(t, one.report), input)
			for _, cores := range []int{2, manyCores()} {
				r, ok := runs[cores]
				if !ok {
					t.Errorf("the run on %d cores did not finish", cores)
					continue
				}
				what := fmt.Sprintf("%s on %d cores against 1 core", input, cores)
				assertSameBytes(t, what+": the dump", one.dump, r.dump)
				assertSameBytes(t, what+": the text report", one.stderr, r.stderr)
				assertSameBytes(t, what+": the --report JSON", one.report, r.report)
			}
		})
	}
}

// checkCoresInputIsSwept fails the test when the run on 1 core did not
// replace what M-009.AC-02 names in the swept tables: the phone numbers,
// the email, and the values of known users after the users table, and
// from a FILE also those before it.
func checkCoresInputIsSwept(t *testing.T, rep jsonReport, input string) {
	t.Helper()
	of := func(name string) jsonCounts {
		i := slices.IndexFunc(rep.SweptTables, func(s jsonSweptTable) bool { return s.Name == name })
		if i < 0 {
			t.Fatalf("swept_tables = %+v, want %s", rep.SweptTables, name)
		}
		return rep.SweptTables[i].ValuesChanged
	}
	entries, notes, audit := of("wp_acme_entries"), of("wp_acme_notes"), of("wp_acme_audit")
	if entries.Phone == 0 || entries.Email == 0 || entries.KnownUser == 0 && input == testutil.FileInput {
		t.Errorf("wp_acme_entries changed %+v; want phones, the email, and, from a FILE, known users", entries)
	}
	if notes.Phone == 0 || notes.Email == 0 || notes.KnownUser == 0 {
		t.Errorf("wp_acme_notes changed %+v; want phones, the email, and known users", notes)
	}
	if input == testutil.FileInput && audit.KnownUser != coresUsers {
		t.Errorf("wp_acme_audit changed %+v; want %d known users from a FILE", audit, coresUsers)
	}
}
