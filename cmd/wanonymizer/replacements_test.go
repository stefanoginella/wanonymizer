package main

import (
	"crypto/md5" //nolint:gosec // G501: the test checks that no replacement is the MD5 of its original
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // G505: the test checks that no replacement is the SHA-1 of its original
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-002.AC-02: two runs with the real random reader on one dump. Within
// a run, equal logins (here in two users tables) share their login and
// slug, equal emails compared without case share their email, also
// across users tables, and different originals get different values
// (the template groups of MatchGolden). The second run gives other
// values, and no value is the MD5, SHA-1, or SHA-256 hex of an original.
func TestAnonymizeReplacementsHoldWithinARunAndDifferAcrossRuns(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	want := readTestdata(t, "mysqldump-8.4.want.sql")
	file := writeFile(t, t.TempDir(), "dump.sql", in)

	var runs [2]testutil.Replacements
	for i := range runs {
		r := runCLI(t, []string{"anonymize", file}, nil, rand.Reader)
		mustExit(t, r, 0)
		runs[i] = testutil.MatchGolden(t, want, r.stdout, testutil.Realistic)
	}
	if t.Failed() {
		t.FailNow()
	}

	// The cases that the fixture holds on purpose.
	for _, c := range []struct {
		kind, group string
		count       int
	}{
		{testutil.KindLogin, "rcnry_shared", 2},          // wp2_users 8801, wp_users 7302
		{testutil.KindSlug, "rcnry_shared", 2},           // the same two rows
		{testutil.KindEmail, "rcnry.case@mail.test", 2},  // RCnry.Case@Mail.TEST and rcnry.case@mail.test
		{testutil.KindEmail, "rcnry.alice@mail.test", 2}, // wp_users 7301, wp2_users 8803
	} {
		vals := groupValues(runs[0], c.kind, c.group)
		if len(vals) != c.count {
			t.Fatalf("the template holds %d %s values of %s, want %d", len(vals), c.kind, c.group, c.count)
		}
		for _, v := range vals[1:] {
			if v != vals[0] {
				t.Errorf("%s of %s: %q and %q, want one value", c.kind, c.group, vals[0], v)
			}
		}
	}

	// Run 2 differs from run 1 in every value that is not fixed by D-10
	// (user_pass); a realistic display name can repeat by chance, so the
	// names only differ as a whole.
	a, b := runs[0], runs[1]
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("runs hold %d and %d replaced values", len(a), len(b))
	}
	names, sameNames := 0, 0
	for i := range a {
		switch a[i].Kind {
		case testutil.KindLogin, testutil.KindSlug, testutil.KindEmail, testutil.KindURL:
			if a[i].Value == b[i].Value {
				t.Errorf("template line %d: %s %q is the same in both runs", a[i].Line, a[i].Kind, a[i].Value)
			}
		case testutil.KindName:
			names++
			if a[i].Value == b[i].Value {
				sameNames++
			}
		}
	}
	if names == 0 || sameNames == names {
		t.Errorf("all %d display names are the same in both runs", names)
	}

	originals := ruledOriginals(in)
	if len(originals) < 30 {
		t.Fatalf("found %d ruled originals in the fixture, want 30 or more", len(originals))
	}
	digests := plainDigests(originals)
	for _, run := range runs {
		for _, v := range run {
			value := strings.ToLower(v.Value)
			for d, of := range digests {
				if strings.Contains(value, d) {
					t.Errorf("template line %d: %s %q holds a plain hash of %q", v.Line, v.Kind, v.Value, of)
				}
			}
		}
	}
}

func groupValues(r testutil.Replacements, kind, group string) []string {
	var out []string
	for _, v := range r.Of(kind) {
		if v.Group == group {
			out = append(out, v.Value)
		}
	}
	return out
}

var reStringLiteral = regexp.MustCompile(`'((?:[^'\\]|\\.)*)'`)

// ruledOriginals returns the string values of the dump that carry the
// ruled canary: the originals of the replaced and emptied columns,
// written as plain strings (D-12).
func ruledOriginals(dump []byte) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range reStringLiteral.FindAllSubmatch(dump, -1) {
		v := string(m[1])
		if strings.Contains(strings.ToLower(v), ruledCanary) && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// plainDigests maps the lowercase MD5, SHA-1, and SHA-256 hex of each
// original, as it is and in lower case, to that original.
func plainDigests(originals []string) map[string]string {
	out := map[string]string{}
	for _, o := range originals {
		for _, s := range []string{o, strings.ToLower(o)} {
			m := md5.Sum([]byte(s))   //nolint:gosec // G401: see the import
			h1 := sha1.Sum([]byte(s)) //nolint:gosec // G401: see the import
			h2 := sha256.Sum256([]byte(s))
			out[hex.EncodeToString(m[:])] = o
			out[hex.EncodeToString(h1[:])] = o
			out[hex.EncodeToString(h2[:])] = o
		}
	}
	return out
}
