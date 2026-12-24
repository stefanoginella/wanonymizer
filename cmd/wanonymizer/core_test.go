package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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

// coreRun runs anonymize on a fixture as a FILE.
func coreRun(t *testing.T, fx coreFixture, style, seed string, extra ...string) result {
	t.Helper()
	args := append(append([]string{"anonymize"}, styleFlag(style)...), extra...)
	return runDump(t, args, readTestdata(t, fx.name+".sql"), testutil.SeededReader(seed))
}

// M-004.AC-01 (supersedes M-003.AC-01 to AC-05), M-004.AC-02,
// Q-019.AC-01 (supersedes M-004.AC-04), M-004.AC-05, M-003.AC-06,
// M-011.AC-03 (supersedes M-003.AC-01, M-003.AC-02): each WordPress 7.1
// fixture, in each style, from a FILE, comes out as its expected
// template:
//
//   - usermeta (AC-01): first_name and last_name are the words of the
//     user's new display name and nickname the new login, names of their
//     own for a user ID with no users row, equal for equal originals;
//     description empty; the D-08 rows and
//     the rows of keys without a rule gone; every core key byte for
//     byte; usermeta before and after its users table.
//   - comments (AC-02): comment_author the user's display name, or for
//     a guest a name equal for equal originals; the email of the same
//     address everywhere, also in another case; a url under
//     example.com; an IP of the D-07 ranges in the original's family,
//     equal for equal originals; comment_agent empty; filler of the
//     original's byte length, cut to the declared length; commentmeta
//     core keys kept, other keys gone.
//   - options and sitemeta (AC-03): the email rules, moderation_keys
//     and disallowed_keys empty, the D-08 rows and transient pairs
//     gone, widget with no _ gone, core options byte for byte,
//     site_admins with the new logins, network_admin_hash gone.
//   - the rules of D-36 and every kept key (AC-01, AC-03, AC-04):
//     wporg_favorites in usermeta emptied, delete_blog_hash in options
//     and auto_core_update_notified in sitemeta gone, and a row with a
//     kept canary for each kept key and pattern of the pack's tables of
//     keys, byte for byte.
//   - posts and the rest (AC-04): the fixed post_password, privacy
//     requests with the email replacement, [] and an empty password;
//     image_meta fields emptied inside _wp_attachment_metadata, and in
//     an audio attachment's its top-level ID3 text fields (D-38), its
//     technical fields kept; _export_* rows gone; terms kept; termmeta's
//     INSERT gone; link_notes empty.
//   - multisite (AC-05): signups share the users' replacements,
//     registration_log, blogs, site, blogmeta, and the wp_2_ tables.
//   - serialized values (AC-06): site_admins and _wp_attachment_metadata
//     rewritten inside, also double-serialized and with \' and \\ in a
//     login; a wrong length, a C: object, and data after the end
//     emptied.
//   - the sweep (M-004): a plugin table (wp_acme_leads), plugin keys in
//     each table of keys, a plugin column in a users table (acme_note)
//     and in a ruled table (acme_rating, a varchar(20) whose email
//     replacement is cut to fit), and post content, titles, and
//     excerpts, kept and swept: emails at other domains get the email
//     replacement of the same address, phone numbers a number of the
//     same shape, public IPs a documentation address, tokens are cut
//     out, and name-hinted columns, keys, and serialized and JSON fields
//     get their kind's replacement (AC-01, AC-02, AC-04); emails at
//     reserved domains, private addresses, version numbers, order IDs,
//     timestamps, dates, prices, ZIP codes, a UUID, digests, a nonce,
//     and a password hash stay; serialized values, a widget's included,
//     get their new s: lengths, a JSON value stays JSON, a value that
//     starts like JSON but is not is swept as text, and an unreadable
//     serialized value is emptied (AC-05).
//
// No ruled or swept canary, no original IP, and no swept phone number or
// address is left in the output, and every serialized value of the
// output reads whole as PHP reads it.
func TestAnonymizeCoreDumpsMatchTheirTemplates(t *testing.T) {
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			t.Run(fx.name+"/"+style, func(t *testing.T) {
				want := readTestdata(t, fx.name+".want.sql")
				r := coreRun(t, fx, style, "core "+fx.name+" "+style)
				mustExit(t, r, 0)
				testutil.MatchGolden(t, want, r.stdout, style)
				testutil.CheckSerializedValues(t, r.stdout)
				assertNoCanary(t, "stdout", r.stdout, ruledCanary, sweptCanary)
				assertNoValue(t, "stdout", r.stdout, fx.ips)
				assertNoValue(t, "stdout", r.stdout, sweptValues)
			})
		}
	}
}

// reFence is the line of a fenced code block's start or end.
var reFence = regexp.MustCompile("^ {0,3}(```|~~~)")

// backtickSpans returns the text of each code span of a Markdown file,
// as CommonMark pairs them: a run of n backticks opens a span that the
// next run of exactly n closes. The lines of fenced code blocks are not
// text, so their backticks never shift the pairing.
func backtickSpans(md []byte) []string {
	var text strings.Builder
	fence := ""
	for _, line := range strings.Split(string(md), "\n") {
		if m := reFence.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case m[1] == fence:
				fence = ""
			}
			text.WriteString("\n")
			continue
		}
		if fence == "" {
			text.WriteString(line + "\n")
		}
	}
	s := text.String()
	run := func(i int) int {
		n := 0
		for i+n < len(s) && s[i+n] == '`' {
			n++
		}
		return n
	}
	var spans []string
	for i := 0; i < len(s); {
		n := run(i)
		if n == 0 {
			i++
			continue
		}
		start := i + n
		end := -1
		for j := start; j < len(s); {
			m := run(j)
			if m == n {
				end = j
				break
			}
			j += max(m, 1)
		}
		if end < 0 {
			i = start // a run with no closing run is literal text
			continue
		}
		span := strings.ReplaceAll(s[start:end], "\n", " ")
		if len(span) > 2 && span[0] == ' ' && span[len(span)-1] == ' ' && strings.Trim(span, " ") != "" {
			span = span[1 : len(span)-1]
		}
		spans = append(spans, span)
		i = end + n
	}
	return spans
}

// M-004.AC-01 (supersedes M-003.AC-04; D-11): every non-empty
// post_password of a post other than
// a privacy request holds one fixed value, the same in each run, style,
// and fixture, and the README names it.
func TestAnonymizePostPasswordIsTheFixedValueThatTheReadmeNames(t *testing.T) {
	var fixed string
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			for _, seed := range []string{"one", "two"} {
				r := coreRun(t, fx, style, "post password "+seed)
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
	if !slices.Contains(backtickSpans(readme), fixed) {
		t.Errorf("README.md does not name the post password %q in a code span", fixed)
	}
}

// M-004.AC-01 (supersedes M-003.AC-05, M-003.AC-08), M-004.AC-02,
// Q-019.AC-01 (supersedes M-004.AC-04), M-011.AC-03 (supersedes
// M-003.AC-08), Q-010.AC-01, edge: from a FILE, with --prefix wp_2_,
// only the tables of site 2 get rules: their rows follow the rules of
// their single-site form, and the global tables and the tables of wp_
// are tables of another prefix with no rule, so their rows are kept and
// swept by value and by column name: user_email and email hold the
// email replacement, IP a documentation address, and user_pass is empty
// by the secret hint pass (D-31); display_name and activation_key hold
// no hint and nothing that a detector finds, so they stay as they are.
// wp_options and wp_sitemeta also lose the rows of the keys that a
// built-in rule removes, such as network_admin_hash and the site
// transients, and keep the values that a built-in rule replaces, such
// as site_admins (Q-010.AC-01).
func TestAnonymizePrefixGivesRulesOnlyToTheCoreTablesOfThatPrefix(t *testing.T) {
	fx := coreFixtures[1]
	want := readTestdata(t, fx.name+".prefix-wp2.want.sql")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r := coreRun(t, fx, style, "prefix wp_2_ "+style, "--prefix", "wp_2_")
			mustExit(t, r, 0)
			testutil.MatchGolden(t, want, r.stdout, style)
			testutil.CheckSerializedValues(t, r.stdout)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			assertNoValue(t, "stdout", r.stdout, fx.ips)
		})
	}
}

// M-004.AC-01 (supersedes M-003.AC-08), M-011.AC-03 (supersedes
// M-003.AC-08): the single-site fixture gives one output from a FILE, a
// gzip FILE, and with -o FILE.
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
			testutil.MatchGolden(t, want, first.stdout, style)

			gzRun := runCLI(t, anonymize(gzFile), nil, testutil.SeededReader(seed))
			mustExit(t, gzRun, 0)
			assertSameBytes(t, "gzip file", first.stdout, gzRun.stdout)

			oRun := runCLI(t, anonymize(file, "-o", outFile), nil, testutil.SeededReader(seed))
			mustExit(t, oRun, 0)
			if len(oRun.stdout) != 0 {
				t.Errorf("-o FILE: %d bytes on stdout, want none", len(oRun.stdout))
			}
			assertSameBytes(t, "-o FILE", first.stdout, readFile(t, outFile))
		})
	}
}
