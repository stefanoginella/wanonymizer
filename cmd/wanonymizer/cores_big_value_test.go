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
	// bigValueBytes is the least size of each large value of
	// bigValueDump: the batch bound of the read-ahead (batchBytes of
	// internal/anonymize), from which a token is held outside the batches.
	bigValueBytes = 256 << 10
	// bigValueRows is the rows of the INSERT of bigValueDump, of about
	// 2 KB each, so that it spans several batches before and after its
	// large values.
	bigValueRows = 1000
	// bigValuePhone is a phone number in each large value only.
	bigValuePhone = "(201) 555-0199"
)

// bigValueDump returns an input whose swept INSERT spans several batches
// of the read-ahead with two string values of bigValueBytes or more in
// its middle, in two rows one after the other, each holding phone
// numbers, the email coresEmail, and the email of a user; the users
// table comes first, so that the rows also hold whole values of known
// users, from a FILE and on stdin.
func bigValueDump() []byte {
	var b bytes.Buffer
	b.WriteString(stopHeader)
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

	b.WriteString("CREATE TABLE `wp_acme_entries` (\n  `id` bigint unsigned NOT NULL,\n" +
		"  `entry` mediumtext NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	b.WriteString("INSERT INTO `wp_acme_entries` VALUES ")
	pad := strings.Repeat(" Kcnry entry words", 110)
	for i := 1; i <= bigValueRows; i++ {
		if i > 1 {
			b.WriteByte(',')
		}
		var entry string
		switch {
		case i == bigValueRows/2 || i == bigValueRows/2+1:
			entry = bigValue(i)
		case i%50 == 25:
			entry = coresLogin(i/50%coresUsers + 1)
		default:
			entry = fmt.Sprintf("Kcnry entry %d:", i)
			if i%3 == 0 {
				entry += " write to " + coresEmail
			}
			if i%5 == 0 {
				entry += fmt.Sprintf(" or call +44 20 7946 0%03d", i%1000)
			}
			entry += pad
		}
		fmt.Fprintf(&b, "(%d,'%s')", i, entry)
	}
	b.WriteString(";\n-- Dump completed\n")
	return b.Bytes()
}

// bigValue returns a value of bigValueBytes or more for row i: words,
// with a phone number and an email every 2 KB or so.
func bigValue(i int) string {
	var b strings.Builder
	words := strings.Repeat(" Kcnry long text words", 90)
	for n := 0; b.Len() < bigValueBytes; n++ {
		fmt.Fprintf(&b, "Part %d of row %d: call %s or +39 312 %03d %04d, mail %s or %s.",
			n, i, bigValuePhone, n%1000, i, coresEmail, coresMail(n%coresUsers+1))
		b.WriteString(words)
	}
	return b.String()
}

// M-009.AC-02 (D-01; risk: the output changes with the number of cores,
// P×I 6): an INSERT that spans several batches of the read-ahead with
// two values of 256 KiB or more in its middle, which the read-ahead
// holds outside its batches, gives the same output dump, text report,
// and --report JSON, byte for byte, as a FILE and on stdin, with
// GOMAXPROCS at 1, 2, and 16 or more, under one seeded run key; and the
// phone numbers and emails of the large values are swept.
func TestAnonymizeWritesTheSameBytesWithAnyNumberOfCoresAroundALargeValue(t *testing.T) {
	in := bigValueDump()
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
				r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("m009 cores big value"))
				mustExit(t, r, 0)
				runs[cores] = coresRun{dump: r.stdout, stderr: r.stderr, report: readFile(t, reportFile)}
			})
			one, ok := runs[1]
			if !ok {
				t.Fatal("the run on 1 core did not finish")
			}
			if bytes.Contains(one.dump, []byte(bigValuePhone)) || bytes.Contains(one.dump, []byte(coresEmail)) {
				t.Errorf("the output on 1 core holds %s or %s of the large values", bigValuePhone, coresEmail)
			}
			rep := decodeReport(t, one.report)
			i := slices.IndexFunc(rep.SweptTables, func(s jsonSweptTable) bool { return s.Name == "wp_acme_entries" })
			if i < 0 || rep.SweptTables[i].Rows != bigValueRows {
				t.Fatalf("swept_tables = %+v, want wp_acme_entries with %d rows", rep.SweptTables, bigValueRows)
			}
			if c := rep.SweptTables[i].ValuesChanged; c.Phone == 0 || c.Email == 0 || c.KnownUser == 0 {
				t.Errorf("wp_acme_entries changed %+v; want phones, emails, and known users", c)
			}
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
