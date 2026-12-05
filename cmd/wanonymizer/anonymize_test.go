package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-003.AC-08 (supersedes M-002.AC-01), M-002.AC-03: each input of
// M-002 D-06, in each style, comes out as its expected template: every
// byte that no rule of the core pack changes or removes as it is, each
// users value replaced in its style and fitting its column, the rows
// of the tables without a rule removed with every other statement of
// those tables kept; and a file, stdin, gzip, and -o FILE give the same
// bytes, since these dumps hold no name of M-003 D-09.
func TestAnonymizeWritesTheGoldenDumpOfEachInput(t *testing.T) {
	for _, fx := range fixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			t.Run(fx.name+"/"+style, func(t *testing.T) {
				in := readTestdata(t, fx.name+".sql")
				want := readTestdata(t, fx.name+".want.sql")
				gz := gzipMembers(t, in, fx.secondMember)
				dir := t.TempDir()
				file := writeFile(t, dir, "dump.sql", in)
				gzFile := writeFile(t, dir, "dump.sql.gz", gz)
				outFile := filepath.Join(dir, "out.sql")
				seed := "golden " + fx.name + " " + style
				anonymize := func(args ...string) []string {
					return append(append([]string{"anonymize"}, styleFlag(style)...), args...)
				}

				first := runCLI(t, anonymize(file), nil, testutil.SeededReader(seed))
				mustExit(t, first, 0)
				testutil.MatchGolden(t, want, first.stdout, style)
				assertNoCanary(t, "stdout", first.stdout, ruledCanary, removedCanary)

				variants := []struct {
					name  string
					args  []string
					stdin []byte
				}{
					{"stdin", anonymize(), in},
					{"stdin as -", anonymize("-"), in},
					{"gzip file", anonymize(gzFile), nil},
					{"gzip on stdin", anonymize(), gz},
					{"-o FILE", anonymize(file, "-o", outFile), nil},
				}
				if style == testutil.Realistic {
					variants = append(variants, struct {
						name  string
						args  []string
						stdin []byte
					}{"--style realistic", []string{"anonymize", "--style", "realistic", file}, nil})
				}
				for _, v := range variants {
					r := runCLI(t, v.args, bytes.NewReader(v.stdin), testutil.SeededReader(seed))
					if r.code != 0 {
						t.Errorf("%s: exit code %d, want 0; stderr:\n%s", v.name, r.code, r.stderr)
						continue
					}
					got := r.stdout
					if v.name == "-o FILE" {
						if len(r.stdout) != 0 {
							t.Errorf("-o FILE: %d bytes on stdout, want none", len(r.stdout))
						}
						got = readFile(t, outFile)
					}
					assertSameBytes(t, v.name, first.stdout, got)
				}
			})
		}
	}
}

// M-003.AC-08: with --prefix wp2_, only wp2_users is replaced; wp_users
// is a users table of another prefix, so it has no rule and loses its
// rows (M-002 D-13), plugin column included.
func TestAnonymizePrefixReplacesOnlyTheUsersTableOfThatPrefix(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	want := readTestdata(t, "mysqldump-8.4.prefix-wp2.want.sql")
	file := writeFile(t, t.TempDir(), "dump.sql", in)
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			args := append(append([]string{"anonymize"}, styleFlag(style)...), "--prefix", "wp2_", file)
			r := runCLI(t, args, nil, testutil.SeededReader("prefix "+style))
			mustExit(t, r, 0)
			testutil.MatchGolden(t, want, r.stdout, style)
			assertNoCanary(t, "stdout", r.stdout, ruledCanary, keptCanary, removedCanary)
		})
	}
}
