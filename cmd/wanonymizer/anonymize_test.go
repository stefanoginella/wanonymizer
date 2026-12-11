package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-004.AC-01 (supersedes M-003.AC-08 and M-002.AC-03), M-004.AC-04:
// each input of M-002 D-06, in each style, comes out as its expected
// template: every byte that no rule of the core pack and no detector
// changes as it is, each users value replaced in its style and fitting
// its column, the rows of the tables without a rule kept and swept (an
// email column by its name hint, an ip column a documentation address)
// with every other statement of those tables kept, and the users
// columns that the pack does not name swept (acme_token and acme_city
// emptied by their name hints); and a file, stdin, gzip, and -o FILE
// give the same bytes, since these dumps hold no name of M-003 D-09 and
// no value of a user before its users table.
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
				assertNoCanary(t, "stdout", first.stdout, ruledCanary)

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

// M-004.AC-01 (supersedes M-003.AC-08), M-004.AC-02, M-004.AC-04, edge:
// with --prefix wp2_, only wp2_users gets the users rules; wp_users is a
// users table of another prefix, so it has no rule (M-002 D-13): its
// rows are kept and swept, user_email by its name hint, a login of a
// user of wp2_users as that user's new login (M-004 D-03), and
// user_pass emptied by the secret hint pass (D-31); display_name and
// user_activation_key hold no hint and nothing that a detector finds, so
// they stay as they are.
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
		})
	}
}
