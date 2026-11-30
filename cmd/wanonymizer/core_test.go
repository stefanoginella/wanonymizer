package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// coreFixture is a synthetic WordPress 7.1 dump of testdata/, written
// from R-004 with a canary in every ruled column and key and in keys
// without a rule, and its expected template.
type coreFixture struct {
	name string
	// ips are the original IP addresses of the dump: none may be in
	// the output or a report.
	ips []string
}

var coreFixtures = []coreFixture{
	{
		// wp-single-7.1: every core table of a single site, mysqldump
		// order (usermeta and comments before users), and a second
		// install hand_ in hand order (users first), with a comments
		// table whose comment_content declares 20 characters.
		name: "wp-single-7.1",
		ips:  []string{"172.16.5.4", "172.16.5.5", "172.16.5.6", "172.16.9.9", "10.9.8.7", "fd00:1234::abcd"},
	},
	{
		// wp-multisite-7.1: a network of two sites (wp_ and wp_2_), the
		// global tables, and a second network in wp_sitemeta.
		name: "wp-multisite-7.1",
		ips:  []string{"172.16.7.7", "fd00:5678::2", "172.30.4.2"},
	},
}

// coreRun runs anonymize on a fixture as a FILE or on stdin.
func coreRun(t *testing.T, fx coreFixture, style, input, seed string, extra ...string) result {
	t.Helper()
	in := readTestdata(t, fx.name+".sql")
	args := append(append([]string{"anonymize"}, styleFlag(style)...), extra...)
	if input == testutil.FileInput {
		args = append(args, writeFile(t, t.TempDir(), "dump.sql", in))
		return runCLI(t, args, nil, testutil.SeededReader(seed))
	}
	return runCLI(t, args, bytes.NewReader(in), testutil.SeededReader(seed))
}

// M-003.AC-01, M-003.AC-02, M-003.AC-03, M-003.AC-04, M-003.AC-05,
// M-003.AC-06: each WordPress 7.1 fixture, in each style, from a FILE
// and from stdin, comes out as its expected template:
//
//   - usermeta (AC-01): first_name and last_name are the words of the
//     user's new display name and nickname the new login on a FILE,
//     names of their own on stdin and for a user ID with no users row,
//     equal for equal originals; description empty; the D-08 rows and
//     the rows of keys without a rule gone; every core key byte for
//     byte; usermeta before and after its users table.
//   - comments (AC-02): comment_author the user's display name (FILE)
//     or a name equal for equal originals; the email of the same
//     address everywhere, also in another case; a url under
//     example.com; an IP of the D-07 ranges in the original's family,
//     equal for equal originals; comment_agent empty; filler of the
//     original's byte length, cut to the declared length; commentmeta
//     core keys kept, other keys gone.
//   - options and sitemeta (AC-03): the email rules, moderation_keys
//     and disallowed_keys empty, the D-08 rows and transient pairs
//     gone, widget with no _ gone, core options byte for byte,
//     site_admins with the new logins, network_admin_hash gone.
//   - posts and the rest (AC-04): the fixed post_password, privacy
//     requests with the email replacement, [] and an empty password;
//     image_meta fields emptied inside _wp_attachment_metadata; _export_*
//     rows gone; terms kept; termmeta's INSERT gone; link_notes empty.
//   - multisite (AC-05): signups share the users' replacements,
//     registration_log, blogs, site, blogmeta, and the wp_2_ tables.
//   - serialized values (AC-06): site_admins and _wp_attachment_metadata
//     rewritten inside, also double-serialized and with \' and \\ in a
//     login; a wrong length, a C: object, and data after the end
//     emptied.
//
// No ruled or removed canary and no original IP is left in the output.
func TestAnonymizeCoreDumpsMatchTheirTemplates(t *testing.T) {
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
				t.Run(fx.name+"/"+style+"/"+input, func(t *testing.T) {
					want := readTestdata(t, fx.name+".want.sql")
					r := coreRun(t, fx, style, input, "core "+fx.name+" "+style)
					mustExit(t, r, 0)
					testutil.MatchGoldenInput(t, want, r.stdout, style, input)
					assertNoCanary(t, "stdout", r.stdout, ruledCanary, removedCanary)
					assertNoValue(t, "stdout", r.stdout, fx.ips)
				})
			}
		}
	}
}

// M-003.AC-01, AC-02 (D-09): on stdin, with the seed of a FILE run, the
// first and last names, nicknames, and comment authors are names of
// their own, not the users' new names that the FILE run gives them.
func TestAnonymizeOnStdinDrawsProfileAndCommentNamesOfTheirOwn(t *testing.T) {
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			t.Run(fx.name+"/"+style, func(t *testing.T) {
				want := readTestdata(t, fx.name+".want.sql")
				seed := "names " + fx.name + " " + style
				file := coreRun(t, fx, style, testutil.FileInput, seed)
				mustExit(t, file, 0)
				stdin := coreRun(t, fx, style, testutil.StdinInput, seed)
				mustExit(t, stdin, 0)
				fromFile := testutil.MatchGoldenInput(t, want, file.stdout, style, testutil.FileInput)
				fromStdin := testutil.MatchGoldenInput(t, want, stdin.stdout, style, testutil.StdinInput)
				if t.Failed() {
					t.FailNow()
				}
				for _, kind := range []string{testutil.KindFirst, testutil.KindLast, testutil.KindNick, testutil.KindAuthor} {
					// D-35: a synthetic first name is "User" in both
					// runs (M-002 D-04), so only its form is checked.
					if kind == testutil.KindFirst && style == testutil.Synthetic {
						continue
					}
					a, b := fromFile.Of(kind), fromStdin.Of(kind)
					if len(a) == 0 || len(a) != len(b) {
						t.Fatalf("%s: %d values from the FILE run, %d from stdin", kind, len(a), len(b))
					}
					same := true
					for i := range a {
						same = same && a[i].Value == b[i].Value
					}
					if same {
						t.Errorf("%s: stdin gives the FILE run's %d values; want names of their own", kind, len(a))
					}
				}
			})
		}
	}
}

// reBacktickValue finds a value in backticks in the README.
var reBacktickValue = regexp.MustCompile("`([^`]+)`")

// M-003.AC-04 (D-11): every non-empty post_password of a post other than
// a privacy request holds one fixed value, the same in each run, style,
// and fixture, and the README names it.
func TestAnonymizePostPasswordIsTheFixedValueThatTheReadmeNames(t *testing.T) {
	var fixed string
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			for _, seed := range []string{"one", "two"} {
				r := coreRun(t, fx, style, testutil.FileInput, "post password "+seed)
				mustExit(t, r, 0)
				reps := testutil.MatchGolden(t, readTestdata(t, fx.name+".want.sql"), r.stdout, style)
				pass := reps.Of(testutil.KindPostPass)
				if len(pass) == 0 {
					t.Fatalf("%s: the template holds no post_password", fx.name)
				}
				for _, p := range pass {
					if fixed == "" {
						fixed = p.Value
					}
					if p.Value != fixed {
						t.Errorf("%s %s seed %s: post_password %q, want the fixed %q", fx.name, style, seed, p.Value, fixed)
					}
				}
			}
		}
	}
	if fixed == "" {
		t.Fatal("no run gave a post_password")
	}
	readme := readFile(t, filepath.Join("..", "..", "README.md"))
	named := false
	for _, m := range reBacktickValue.FindAllSubmatch(readme, -1) {
		named = named || string(m[1]) == fixed
	}
	if !named {
		t.Errorf("README.md does not name the post password %q in backticks", fixed)
	}
}

// M-003.AC-05, AC-08: with --prefix wp_2_, only the tables of site 2 get
// rules: their rows follow the rules of their single-site form, and the
// global tables and the tables of wp_ have no rule, so their rows are
// removed.
func TestAnonymizePrefixGivesRulesOnlyToTheCoreTablesOfThatPrefix(t *testing.T) {
	fx := coreFixtures[1]
	want := readTestdata(t, fx.name+".prefix-wp2.want.sql")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(style+"/"+input, func(t *testing.T) {
				r := coreRun(t, fx, style, input, "prefix wp_2_ "+style, "--prefix", "wp_2_")
				mustExit(t, r, 0)
				testutil.MatchGoldenInput(t, want, r.stdout, style, input)
				assertNoCanary(t, "stdout", r.stdout, ruledCanary, removedCanary)
				assertNoValue(t, "stdout", r.stdout, fx.ips)
			})
		}
	}
}

// M-003.AC-08: the single-site fixture gives one output from a FILE, a
// gzip FILE, and with -o FILE, and one output on stdin, as - and
// gzip-compressed, which differs from the FILE's only in the names of
// D-09 (its template in the stdin form).
func TestAnonymizeCoreDumpIsTheSameFromEachInputForm(t *testing.T) {
	fx := coreFixtures[0]
	in := readTestdata(t, fx.name+".sql")
	want := readTestdata(t, fx.name+".want.sql")
	gz := gzipMembers(t, in, "")
	dir := t.TempDir()
	file := writeFile(t, dir, "dump.sql", in)
	gzFile := writeFile(t, dir, "dump.sql.gz", gz)
	outFile := filepath.Join(dir, "out.sql")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			seed := "forms " + style
			anonymize := func(args ...string) []string {
				return append(append([]string{"anonymize"}, styleFlag(style)...), args...)
			}
			first := runCLI(t, anonymize(file), nil, testutil.SeededReader(seed))
			mustExit(t, first, 0)
			testutil.MatchGoldenInput(t, want, first.stdout, style, testutil.FileInput)

			gzRun := runCLI(t, anonymize(gzFile), nil, testutil.SeededReader(seed))
			mustExit(t, gzRun, 0)
			assertSameBytes(t, "gzip file", first.stdout, gzRun.stdout)

			oRun := runCLI(t, anonymize(file, "-o", outFile), nil, testutil.SeededReader(seed))
			mustExit(t, oRun, 0)
			if len(oRun.stdout) != 0 {
				t.Errorf("-o FILE: %d bytes on stdout, want none", len(oRun.stdout))
			}
			assertSameBytes(t, "-o FILE", first.stdout, readFile(t, outFile))

			stdin := runCLI(t, anonymize(), bytes.NewReader(in), testutil.SeededReader(seed))
			mustExit(t, stdin, 0)
			testutil.MatchGoldenInput(t, want, stdin.stdout, style, testutil.StdinInput)
			for _, v := range []struct {
				name  string
				args  []string
				stdin []byte
			}{
				{"stdin as -", anonymize("-"), in},
				{"gzip on stdin", anonymize(), gz},
			} {
				r := runCLI(t, v.args, bytes.NewReader(v.stdin), testutil.SeededReader(seed))
				mustExit(t, r, 0)
				assertSameBytes(t, v.name, stdin.stdout, r.stdout)
			}
		})
	}
}
