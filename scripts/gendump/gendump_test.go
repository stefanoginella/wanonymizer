package main

// The tests of the dump generator (M-009.AC-07, I-001 D-21). It runs as
//
//	go run ./scripts/gendump -size SIZE -mix MIX [-seed N] [-o FILE]
//
// and writes a synthetic WordPress dump of MIX, at most SIZE bytes and
// close to it, to FILE or stdout. SIZE is a byte count, or a number with
// the suffix KiB, MiB, or GiB (1GiB). MIX is phone-dense (a plugin table
// with a phone number in every row, dates in every post) or
// phone-dense-no-plugin (the same without its plugin table); see
// testutil.PhoneDenseMix and NoPluginMix. N is the seed of every drawn
// value, a uint64 (1 by default): one seed gives the same bytes. Every
// email is at mail.test, and every phone number in the 555 range of the
// North American plan, such as (201) 555-0123.
//
// Its entry point is run(args, stdout, stderr), which returns the exit
// code: 0 on success, 1 when the output cannot be written, 2 on a usage
// error. A SIZE below the smallest dump of MIX, which holds one row of
// each of its tables, is a usage error whose message on stderr gives
// that smallest size as "<n> bytes".

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

var mixes = []string{testutil.PhoneDenseMix, testutil.NoPluginMix}

// generate runs the generator with args and returns its stdout; it fails
// the test unless the run exits 0.
func generate(t *testing.T, args ...string) []byte {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("gendump %q: exit code %d, want 0; stderr:\n%s", args, code, stderr.Bytes())
	}
	return stdout.Bytes()
}

var (
	buildOnce sync.Once
	binPath   string
	buildErr  error
	buildOut  []byte
)

// wanonymizerBinary builds ./cmd/wanonymizer once for the package's tests
// and returns its path.
func wanonymizerBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "gendump-test-")
		if err != nil {
			buildErr = err
			return
		}
		binPath = filepath.Join(dir, "wanonymizer")
		if runtime.GOOS == "windows" {
			binPath += ".exe"
		}
		cmd := exec.Command("go", "build", "-o", binPath, "./cmd/wanonymizer") //nolint:gosec // G204: a path in the test's own temporary folder
		cmd.Dir = filepath.Join("..", "..")
		buildOut, buildErr = cmd.CombinedOutput()
	})
	if buildErr != nil {
		t.Fatalf("go build ./cmd/wanonymizer: %v\n%s", buildErr, buildOut)
	}
	return binPath
}

func TestMain(m *testing.M) {
	code := m.Run()
	if binPath != "" {
		_ = os.RemoveAll(filepath.Dir(binPath))
	}
	os.Exit(code)
}

// anonymizeFile runs the built wanonymizer anonymize on path, with -o in
// the test's folder and a home of its own, and fails the test unless it
// exits 0.
func anonymizeFile(t *testing.T, path string) {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command(wanonymizerBinary(t), "anonymize", "-o", filepath.Join(dir, "out.sql"), path) //nolint:gosec // G204: the binary that the test built
	cmd.Env = append(os.Environ(), "HOME="+dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("wanonymizer anonymize %s: %v; stderr:\n%s", filepath.Base(path), err, stderr.Bytes())
	}
}

// tableRows returns the tables of a dump, in the order of their CREATE
// TABLE, the rows of each, and every string value of its rows, as
// internal/dump reads them; it fails the test when the dump does not
// read.
func tableRows(t *testing.T, sql []byte) (tables []string, rows map[string]int, values []string) {
	t.Helper()
	rows = map[string]int{}
	r := dump.NewReader(bytes.NewReader(sql), "gendump")
	for {
		tok, err := r.Next()
		if errors.Is(err, io.EOF) {
			return tables, rows, values
		}
		if err != nil {
			t.Fatalf("the dump does not read: %v", err)
		}
		if tok.Stmt == nil {
			continue
		}
		switch {
		case tok.Stmt.Class == dump.ClassCreateTable && tok.Type == dump.TokDelimiter:
			if !slices.Contains(tables, tok.Stmt.Table) {
				tables = append(tables, tok.Stmt.Table)
			}
		case tok.Stmt.Class == dump.ClassInsert && tok.Type == dump.TokRowOpen:
			rows[tok.Stmt.Table]++
		case tok.Stmt.Class == dump.ClassInsert && tok.Type == dump.TokString:
			values = append(values, string(tok.Decode()))
		}
	}
}

// M-009.AC-07 (I-001 D-21): each mix at 1 MiB, written to -o FILE, is a
// dump of at most 1 MiB and at least 95% of it, the same bytes as on
// stdout, that the built wanonymizer anonymize reads with exit code 0.
func TestGendumpWritesEachMixWithinTheRequestedSizeAndAnonymizeReadsIt(t *testing.T) {
	const size = 1 << 20
	for _, mix := range mixes {
		t.Run(mix, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "dump.sql")
			if out := generate(t, "-size", "1MiB", "-mix", mix, "-seed", "7", "-o", file); len(out) != 0 {
				t.Errorf("-o FILE: %d bytes on stdout, want none", len(out))
			}
			b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own output file
			if err != nil {
				t.Fatal(err)
			}
			if len(b) > size || len(b) < size*95/100 {
				t.Errorf("-size 1MiB gives %d bytes, want from %d to %d", len(b), size*95/100, size)
			}
			if stdout := generate(t, "-size", strconv.Itoa(size), "-mix", mix, "-seed", "7"); !bytes.Equal(stdout, b) {
				t.Errorf("stdout with -size %d differs from -o FILE with -size 1MiB", size)
			}
			anonymizeFile(t, file)
		})
	}
}

// M-009.AC-07: one seed gives the same bytes twice, and two seeds give
// different bytes, in each mix.
func TestGendumpGivesTheSameBytesForTheSameSeed(t *testing.T) {
	for _, mix := range mixes {
		t.Run(mix, func(t *testing.T) {
			a := generate(t, "-size", "256KiB", "-mix", mix, "-seed", "11")
			b := generate(t, "-size", "256KiB", "-mix", mix, "-seed", "11")
			c := generate(t, "-size", "256KiB", "-mix", mix, "-seed", "12")
			if !bytes.Equal(a, b) {
				t.Error("seed 11 twice gives different bytes")
			}
			if bytes.Equal(a, c) {
				t.Error("seeds 11 and 12 give the same bytes")
			}
		})
	}
}

var (
	// reEmail is an email address in a dump.
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+'-]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+)`)
	// reNANP555 is a North American number in the 555 range, with the
	// byte before and after it.
	reNANP555 = regexp.MustCompile(`(^|[^0-9])((?:\+?1[ .-]?)?\(?[2-9][0-9]{2}\)?[ .-]?555[ .-]?[0-9]{4})($|[^0-9])`)
)

// M-009.AC-07: in each mix, every email is at mail.test, and the sweep's
// phone detector finds no phone number in any string value once the
// numbers in the 555 range are taken out; the phone-dense mix holds
// phone numbers that it finds.
func TestGendumpWritesEmailsOnlyAtMailTestAndPhonesOnlyInThe555Range(t *testing.T) {
	for _, mix := range mixes {
		t.Run(mix, func(t *testing.T) {
			out := generate(t, "-size", "512KiB", "-mix", mix, "-seed", "5")
			emails := reEmail.FindAllSubmatch(out, -1)
			if len(emails) == 0 {
				t.Error("the dump holds no email")
			}
			foreign := 0
			for _, m := range emails {
				if string(bytes.ToLower(m[1])) != "mail.test" {
					foreign++
					if foreign <= 10 {
						t.Errorf("email %q is not at mail.test", m[0])
					}
				}
			}
			if foreign > 10 {
				t.Errorf("and %d more emails that are not at mail.test", foreign-10)
			}
			gen, err := pseudo.New(testutil.SeededReader("gendump scan"), pseudo.Realistic, pseudo.LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			s := sweep.New(gen)
			_, _, values := tableRows(t, out)
			phones, outside := 0, 0
			for _, v := range values {
				if _, c := s.Value(v, "", 0); c.Phone > 0 {
					phones++
				}
				rest := v
				for reNANP555.MatchString(rest) {
					rest = reNANP555.ReplaceAllString(rest, "${1}PHONE${3}")
				}
				if _, c := s.Value(rest, "", 0); c.Phone > 0 {
					outside++
					if outside <= 10 {
						t.Errorf("a phone number outside the 555 range in %q", v)
					}
				}
			}
			if outside > 10 {
				t.Errorf("and %d more values with a phone number outside the 555 range", outside-10)
			}
			if mix == testutil.PhoneDenseMix && phones == 0 {
				t.Error("the phone-dense mix holds no phone number that the sweep finds")
			}
		})
	}
}

// reSmallest is the smallest size that the usage error of a size too
// small gives.
var reSmallest = regexp.MustCompile(`([0-9]+) bytes`)

// M-009.AC-07, edge: a size below the smallest dump of a mix is a usage
// error (exit 2) that gives the smallest size; at that size the dump
// holds exactly one row of each of its tables, anonymize reads it with
// exit code 0, and one byte less is a usage error again. The mix
// without the plugin table has the tables of the phone-dense mix but
// one.
func TestGendumpSmallestSizeHoldsOneRowOfEachTable(t *testing.T) {
	tablesOf := map[string][]string{}
	for _, mix := range mixes {
		t.Run(mix, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run([]string{"-size", "1", "-mix", mix}, &stdout, &stderr); code != 2 {
				t.Fatalf("-size 1: exit code %d, want 2; stderr:\n%s", code, stderr.Bytes())
			}
			m := reSmallest.FindAllSubmatch(stderr.Bytes(), -1)
			if len(m) == 0 {
				t.Fatalf("-size 1: stderr gives no smallest size as <n> bytes:\n%s", stderr.Bytes())
			}
			smallest, err := strconv.Atoi(string(m[len(m)-1][1]))
			if err != nil || smallest < 2 {
				t.Fatalf("smallest size %q", m[len(m)-1][1])
			}
			stdout.Reset()
			stderr.Reset()
			if code := run([]string{"-size", strconv.Itoa(smallest - 1), "-mix", mix}, &stdout, &stderr); code != 2 {
				t.Errorf("-size %d, one byte below the smallest: exit code %d, want 2", smallest-1, code)
			}

			file := filepath.Join(t.TempDir(), "dump.sql")
			generate(t, "-size", strconv.Itoa(smallest), "-mix", mix, "-o", file)
			b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own output file
			if err != nil {
				t.Fatal(err)
			}
			if len(b) > smallest {
				t.Errorf("-size %d gives %d bytes", smallest, len(b))
			}
			tables, rows, _ := tableRows(t, b)
			if len(tables) == 0 {
				t.Fatal("the smallest dump has no table")
			}
			for _, table := range tables {
				if rows[table] != 1 {
					t.Errorf("table %s has %d rows in the smallest dump, want 1", table, rows[table])
				}
			}
			tablesOf[mix] = tables
			anonymizeFile(t, file)
		})
	}
	dense, plain := tablesOf[testutil.PhoneDenseMix], tablesOf[testutil.NoPluginMix]
	if dense == nil || plain == nil {
		return
	}
	var extra []string
	for _, table := range dense {
		if !slices.Contains(plain, table) {
			extra = append(extra, table)
		}
	}
	for _, table := range plain {
		if !slices.Contains(dense, table) {
			t.Errorf("%s has table %s, which %s has not", testutil.NoPluginMix, table, testutil.PhoneDenseMix)
		}
	}
	if len(extra) != 1 {
		t.Errorf("%s has the tables %q more than %s, want its one plugin table", testutil.PhoneDenseMix, extra, testutil.NoPluginMix)
	}
}
