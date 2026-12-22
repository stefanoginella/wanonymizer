//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// checkRootedPathReadsTheDump runs anonymize on full, the path of a
// regular dump file with its drive, and on rooted, the same file rooted
// with no drive: the run on rooted reads the file as the run on full
// does, with the same dump and report under the same seeded run key.
func checkRootedPathReadsTheDump(t *testing.T, full, rooted string) {
	t.Helper()
	want := runCLI(t, []string{"anonymize", full}, nil, testutil.SeededReader("rooted path"))
	mustExit(t, want, 0)
	got := runCLI(t, []string{"anonymize", rooted}, nil, testutil.SeededReader("rooted path"))
	mustExit(t, got, 0)
	assertSameBytes(t, "the dump through "+rooted, want.stdout, got.stdout)
	assertSameBytes(t, "the text report through "+rooted, want.stderr, got.stderr)
}

// Finding F-13 (M-011 D-04): on Windows, \dev is a folder like any
// other, so a rooted path with no drive that names a regular dump file,
// under a dev folder too, is read, not refused as a /dev path.
func TestRootedPathWithNoDriveReadsTheDump(t *testing.T) {
	dump := readTestdata(t, "sweep-known-users.sql")
	dir := t.TempDir()
	vol := filepath.VolumeName(dir)
	if len(vol) != 2 || vol[1] != ':' {
		t.Skipf("the temp folder %s is not on a drive letter", dir)
	}
	// A rooted path resolves against the current drive: that of dir.
	t.Chdir(dir)

	t.Run("a dev folder in the temp folder", func(t *testing.T) {
		if err := os.Mkdir(filepath.Join(dir, "dev"), 0o700); err != nil {
			t.Fatal(err)
		}
		full := writeFile(t, filepath.Join(dir, "dev"), "site.sql", dump)
		rooted := strings.TrimPrefix(full, vol)
		if !strings.HasPrefix(rooted, `\`) {
			t.Fatalf("%s is not rooted", rooted)
		}
		checkRootedPathReadsTheDump(t, full, rooted)
	})

	t.Run(`\dev\site.sql`, func(t *testing.T) {
		// Only a dev folder at the drive root gives the spelling that a
		// /dev check refuses; the test makes it only where none exists.
		if err := os.Mkdir(`\dev`, 0o700); err != nil {
			t.Skipf(`cannot make \dev at the root of %s: %v`, vol, err)
		}
		t.Cleanup(func() {
			_ = os.Remove(`\dev\site.sql`)
			_ = os.Remove(`\dev`)
		})
		full := writeFile(t, vol+`\dev`, "site.sql", dump)
		checkRootedPathReadsTheDump(t, full, `\dev\site.sql`)
	})
}
