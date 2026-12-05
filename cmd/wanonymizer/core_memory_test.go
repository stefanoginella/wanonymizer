package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	firstPassUsers    = 10000 // the users of the users INSERT
	firstPassUsermeta = 50000 // the usermeta rows, five per user
	firstPassComments = 50000 // the comments, five per user
	// firstPassSessions and firstPassBody are the bytes of each
	// session_tokens value and comment body, so that the usermeta and
	// comments of the dump, which come before their users, hold about
	// 220 MB: clearly over the heap limit, so a run that held them, or
	// the whole file, in memory could not stay under it (M-003 D-09,
	// M-004 D-14).
	firstPassSessions = 14000
	firstPassBody     = 1600
)

// firstPassMinBytes is the smallest dump that the memory test accepts:
// half again the heap limit.
const firstPassMinBytes = heapLimit + heapLimit/2

// writeFirstPassDump writes a dump in mysqldump order (comments and
// usermeta before users) to path: usermeta and comments name a user of
// the users table that comes after them, so the run needs its first
// pass over the FILE (D-09).
func writeFirstPassDump(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path) //nolint:gosec // G304: a file in the test's own temporary folder
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	p := func(format string, args ...any) {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			t.Fatal(err)
		}
	}
	p("%s", stopHeader)
	p("CREATE TABLE `wp_comments` (\n  `comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `comment_post_ID` bigint unsigned NOT NULL DEFAULT '0',\n  `comment_author` tinytext NOT NULL,\n" +
		"  `comment_author_email` varchar(100) NOT NULL DEFAULT '',\n  `comment_author_url` varchar(200) NOT NULL DEFAULT '',\n" +
		"  `comment_author_IP` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n  `comment_content` text NOT NULL,\n" +
		"  `comment_karma` int NOT NULL DEFAULT '0',\n  `comment_approved` varchar(20) NOT NULL DEFAULT '1',\n" +
		"  `comment_agent` varchar(255) NOT NULL DEFAULT '',\n  `comment_type` varchar(20) NOT NULL DEFAULT 'comment',\n" +
		"  `comment_parent` bigint unsigned NOT NULL DEFAULT '0',\n  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  PRIMARY KEY (`comment_ID`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	p("INSERT INTO `wp_comments` VALUES ")
	for i := 1; i <= firstPassComments; i++ {
		if i > 1 {
			p(",")
		}
		u := (i-1)%firstPassUsers + 1
		p("(%d,1,'Rcnry Mem %d','rcnry.mem.%d@mail.test','https://rcnry-mem-%d.test','172.16.%d.%d',"+
			"'2026-01-01 00:00:00','2026-01-01 00:00:00','%s',0,'1',"+
			"'rcnry-agent','comment',0,%d)", i, u, u, u, u/250, u%250, padTo(fmt.Sprintf("Rcnry comment body number %d", i), firstPassBody), u)
	}
	p(";\nCREATE TABLE `wp_usermeta` (\n  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n  `meta_key` varchar(255) DEFAULT NULL,\n" +
		"  `meta_value` longtext,\n  PRIMARY KEY (`umeta_id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	p("INSERT INTO `wp_usermeta` VALUES ")
	keys := []string{"first_name", "last_name", "nickname", "rich_editing", "session_tokens"}
	for i := 1; i <= firstPassUsermeta; i++ {
		if i > 1 {
			p(",")
		}
		key := keys[(i-1)%len(keys)]
		value := fmt.Sprintf("Rcnry-meta-%d", i)
		switch key {
		case "rich_editing":
			// A key the pack keeps byte for byte (AC-01) holds no
			// canary: the value WordPress writes (D-32).
			value = "true"
		case "session_tokens":
			// The bulk of the usermeta bytes: a long list of sessions,
			// removed by rule (D-08).
			value = padTo(fmt.Sprintf("Xcnry-sessions-%d", i), firstPassSessions)
		}
		p("(%d,%d,'%s','%s')", i, (i-1)/len(keys)+1, key, value)
	}
	p(";\n%s", stopUsersTable)
	p("INSERT INTO `wp_users` VALUES ")
	for u := 1; u <= firstPassUsers; u++ {
		if u > 1 {
			p(",")
		}
		p("(%d,'rcnry_mem_%d','$P$Brcnry.mem.%d','rcnry-mem-%d','rcnry.mem.%d@mail.test','https://rcnry-mem-%d.test',"+
			"'2020-01-01 00:00:00','',0,'Rcnry Mem %d')", u, u, u, u, u, u, u)
	}
	p(";\n-- Dump completed\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// padTo returns s followed by " words" up to n bytes.
func padTo(s string, n int) string {
	var b bytes.Buffer
	b.WriteString(s)
	for b.Len() < n {
		b.WriteString(" words")
	}
	return b.String()[:n]
}

// M-004.AC-01 (supersedes M-003.AC-01; risk: memory growth on a
// multi-GB dump; M-003 D-09, M-004 D-14): a FILE whose 50,000 usermeta
// rows and 50,000 comments, about 220 MB, come before their 10,000
// users runs with the first pass and the sweep with the heap under
// 128 MB at its peak, so the run holds neither those rows nor the file
// in memory; the names of the profiles and the comments are their
// users' new names, and the report counts every row.
func TestAnonymizeFirstPassKeepsMemoryBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 220 MB twice; runs without -short")
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "dump.sql")
	writeFirstPassDump(t, in)
	fi, err := os.Stat(in)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() < firstPassMinBytes {
		t.Fatalf("the generated dump has %d MB, want at least %d MB", fi.Size()>>20, firstPassMinBytes>>20)
	}
	reportFile := filepath.Join(dir, "report.json")
	outFile := filepath.Join(dir, "out.sql")

	runtime.GC()
	var peak atomic.Uint64
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(2 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				h := heapBytes()
				for {
					p := peak.Load()
					if h <= p || peak.CompareAndSwap(p, h) {
						break
					}
				}
			}
		}
	}()
	var stdout, stderr bytes.Buffer
	code := run([]string{"anonymize", "--report", reportFile, "-o", outFile, in}, bytes.NewReader(nil), &stdout, &stderr,
		testutil.SeededReader("first pass memory"))
	close(done)
	wg.Wait()
	if code != 0 {
		t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.Bytes())
	}
	peakHeap := peak.Load()
	t.Logf("peak heap %d MB, limit %d MB", peakHeap>>20, heapLimit>>20)
	if peakHeap >= heapLimit {
		t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
	}

	rep := decodeReport(t, readFile(t, reportFile))
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_usermeta" })
	if i < 0 || rep.KeyTables[i].Rows != firstPassUsermeta || rep.KeyTables[i].RowsRemovedByRule != firstPassUsermeta/5 {
		t.Errorf("key_tables = %+v, want wp_usermeta with %d rows, %d removed by rule", rep.KeyTables, firstPassUsermeta, firstPassUsermeta/5)
	}
	j := slices.IndexFunc(rep.RuledTables, func(r jsonUsersTable) bool { return r.Name == "wp_comments" })
	if j < 0 || rep.RuledTables[j].Rows != firstPassComments {
		t.Errorf("ruled_tables = %+v, want wp_comments with %d rows", rep.RuledTables, firstPassComments)
	}

	// User 1's profile and comment names are its new display name and
	// login: the first row of each INSERT belongs to user 1.
	out := readFile(t, outFile)
	assertNoCanary(t, "the output", out, ruledCanary)
	login, name := firstUsersRow(t, out)
	for _, want := range []string{
		fmt.Sprintf("(1,1,'%s',", name),             // comment 1's comment_author
		fmt.Sprintf("(3,1,'nickname','%s')", login), // usermeta row 3, user 1's nickname
	} {
		if !bytes.Contains(out, []byte(want)) {
			t.Errorf("the output does not hold %q", want)
		}
	}
}

// firstUsersRow returns the new login and display name of the first row
// of the wp_users INSERT of a dump of writeFirstPassDump.
func firstUsersRow(t *testing.T, out []byte) (login, name string) {
	t.Helper()
	i := bytes.Index(out, []byte("INSERT INTO `wp_users` VALUES (1,"))
	if i < 0 {
		t.Fatal("the output has no wp_users row of user 1")
	}
	vals := reStringLiteral.FindAllSubmatch(out[i:min(len(out), i+2000)], 8)
	if len(vals) < 8 {
		t.Fatal("the first wp_users row holds fewer than 8 strings")
	}
	return string(vals[0][1]), string(vals[7][1])
}
