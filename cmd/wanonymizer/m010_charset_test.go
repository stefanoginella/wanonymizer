package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The dumps of M-010.AC-03: csUsers users, each with its first_name,
// last_name, and nickname, and csGuests guest comments, whose realistic
// names come from the locale's lists. With this many names, the fr
// lists give names with é and the es lists names with ñ.
const (
	csUsers  = 300
	csGuests = 300
)

// charsetCases are the connection charsets of AC-03: the SET of the
// dump, or none, and the class that writes names in them (D-03).
var charsetCases = []struct{ name, set, class string }{
	{"utf8mb4", "SET NAMES utf8mb4;\n", testutil.CharsetUTF8},
	{"utf8mb3", "SET NAMES utf8mb3;\n", testutil.CharsetUTF8},
	{"utf8", "SET NAMES utf8;\n", testutil.CharsetUTF8},
	{"latin1", "SET NAMES latin1;\n", testutil.CharsetLatin1},
	{"ascii", "SET NAMES ascii;\n", testutil.CharsetASCII},
	{"latin2", "SET NAMES latin2;\n", testutil.CharsetASCII},
	{"none declared", "", testutil.CharsetASCII},
}

// The letters of AC-03 that the non-empty checks look for in each
// locale's names, and their latin1 (cp1252) bytes.
var csLetters = map[string]struct {
	letter string
	latin1 byte
}{
	testutil.LocaleFR: {"é", 0xE9},
	testutil.LocaleES: {"ñ", 0xF1},
}

// csUsersDDL is a users table whose login, slug, email, and URL hold
// any replacement whole, and whose display_name declares display
// characters.
func csUsersDDL(table string, display int) string {
	return ddl(table, []string{
		"`ID` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`user_login` varchar(100) NOT NULL DEFAULT ''",
		"`user_pass` varchar(255) NOT NULL DEFAULT ''",
		"`user_nicename` varchar(100) NOT NULL DEFAULT ''",
		"`user_email` varchar(150) NOT NULL DEFAULT ''",
		"`user_url` varchar(150) NOT NULL DEFAULT ''",
		"`user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
		"`user_activation_key` varchar(255) NOT NULL DEFAULT ''",
		"`user_status` int NOT NULL DEFAULT '0'",
		fmt.Sprintf("`display_name` varchar(%d) NOT NULL DEFAULT ''", display),
	})
}

// csCommentsDDL is wp_comments as WordPress 7.1 writes it.
var csCommentsDDL = ddl("wp_comments", []string{
	"`comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT",
	"`comment_post_ID` bigint unsigned NOT NULL DEFAULT '0'",
	"`comment_author` tinytext NOT NULL",
	"`comment_author_email` varchar(100) NOT NULL DEFAULT ''",
	"`comment_author_url` varchar(200) NOT NULL DEFAULT ''",
	"`comment_author_IP` varchar(100) NOT NULL DEFAULT ''",
	"`comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`comment_content` text NOT NULL",
	"`comment_karma` int NOT NULL DEFAULT '0'",
	"`comment_approved` varchar(20) NOT NULL DEFAULT '1'",
	"`comment_agent` varchar(255) NOT NULL DEFAULT ''",
	"`comment_type` varchar(20) NOT NULL DEFAULT 'comment'",
	"`comment_parent` bigint unsigned NOT NULL DEFAULT '0'",
	"`user_id` bigint unsigned NOT NULL DEFAULT '0'",
})

// csUserRows returns the rows of the users from first to last.
func csUserRows(first, last int) []string {
	var rows []string
	for id := first; id <= last; id++ {
		rows = append(rows, fmt.Sprintf("(%d,'rcnry_cs_%d','$P$Brcnry.cs.pass','rcnry-cs-%d','rcnry.cs.%d@mail.test',"+
			"'https://rcnry-cs-%d.test','2019-03-04 05:06:07','',0,'Rcnry Cs Display %d')", id, id, id, id, id, id))
	}
	return rows
}

// charsetDump returns the dump of AC-03 after set: the users table with
// a display_name of display characters, its usermeta, and the guest
// comments.
func charsetDump(set string, display int) string {
	var meta, comments []string
	for id := 1; id <= csUsers; id++ {
		meta = append(meta,
			fmt.Sprintf("(%d,%d,'first_name','Rcnry Cs First %d')", id*10+1, id, id),
			fmt.Sprintf("(%d,%d,'last_name','Rcnry Cs Last %d')", id*10+2, id, id),
			fmt.Sprintf("(%d,%d,'nickname','rcnry_cs_%d')", id*10+3, id, id))
	}
	for c := 1; c <= csGuests; c++ {
		comments = append(comments, fmt.Sprintf("(%d,1,'Rcnry Cs Guest %d','rcnry.cs.guest.%d@mail.test',"+
			"'https://rcnry-cs-guest-%d.test','10.1.%d.%d','2026-11-02 10:00:00','2026-11-02 10:00:00','Kcnry body %d',"+
			"0,'1','rcnry-agent','comment',0,0)", c, c, c, c, c/256, c%256, c))
	}
	return set + csUsersDDL("wp_users", display) + insert("wp_users", csUserRows(1, csUsers)...) +
		metaDDL("wp_usermeta", "umeta_id", "user_id") + insert("wp_usermeta", meta...) +
		csCommentsDDL + insert("wp_comments", comments...)
}

// csOut is what a run of a charset dump wrote, by row ID: each users
// row's values, its first_name, last_name, and nickname, and each guest
// comment's author, email, and URL.
type csOut struct {
	users                map[string][]cell
	first, last, nick    map[string]string
	author, mail, cmtURL map[string]string
}

// The values of a row of csUsersDDL, by position.
const (
	csLogin   = 1
	csNice    = 3
	csEmail   = 4
	csURL     = 5
	csDisplay = 9
)

// runCharset runs anonymize on a dump as a FILE, with the locale and
// the seeded run key of seed, and reads its rows.
func runCharset(t *testing.T, dump, locale, seed string, tables ...string) csOut {
	t.Helper()
	args := append([]string{"anonymize"}, localeFlag(locale)...)
	r := runCLI(t, append(args, writeFile(t, t.TempDir(), "dump.sql", []byte(dump))), nil, testutil.SeededReader(seed))
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	o := csOut{users: map[string][]cell{}, first: map[string]string{}, last: map[string]string{}, nick: map[string]string{},
		author: map[string]string{}, mail: map[string]string{}, cmtURL: map[string]string{}}
	if len(tables) == 0 {
		tables = []string{"wp_users"}
	}
	for _, table := range tables {
		for _, row := range rowCells(t, r.stdout, table) {
			o.users[row[0].raw] = row
		}
	}
	for _, row := range rowCells(t, r.stdout, "wp_usermeta") {
		m := map[string]map[string]string{"first_name": o.first, "last_name": o.last, "nickname": o.nick}[row[2].val]
		if m != nil {
			m[row[1].raw] = row[3].val
		}
	}
	for _, row := range rowCells(t, r.stdout, "wp_comments") {
		o.author[row[0].raw], o.mail[row[0].raw], o.cmtURL[row[0].raw] = row[2].val, row[3].val, row[4].val
	}
	return o
}

// inClass reports whether got is name, a name of the lists in UTF-8, as
// a run writes it in the charset class (D-03).
func inClass(got, name, class string) bool {
	if class == testutil.CharsetASCII {
		return testutil.SameASCIIName(got, name)
	}
	return got == testutil.EncodeName(name, class)
}

// checkCharsetReference checks the run of the utf8mb4 dump, which the
// runs of the other charsets are compared with: each display name and
// comment author is a given name and a last name of the locale, as
// UTF-8; first_name and last_name are its parts; each login is the
// login form of the name and a tag, in ASCII with a hyphen for each
// space and no apostrophe (D-06), with the slug, email, URL, and
// nickname built from it; and some name holds the locale's letter.
func checkCharsetReference(t *testing.T, ref csOut, locale string) {
	t.Helper()
	if len(ref.users) != csUsers || len(ref.author) != csGuests {
		t.Fatalf("the run wrote %d users and %d comments, want %d and %d", len(ref.users), len(ref.author), csUsers, csGuests)
	}
	letter := 0
	for id, row := range ref.users {
		display, login := row[csDisplay].val, row[csLogin].val
		given, surnames, ok := testutil.SplitDisplayName(locale, display, testutil.CharsetUTF8)
		if !ok {
			t.Errorf("user %s: display_name %q is not a given name and a last name of the %s lists in UTF-8", id, display, locale)
			continue
		}
		last := strings.Join(surnames, " ")
		if strings.Contains(display, csLetters[locale].letter) {
			letter++
		}
		m := testutil.ReRealisticLogin.FindStringSubmatch(login)
		if want := testutil.LoginForm(given) + "." + testutil.LoginForm(last); m == nil || m[1] != want {
			t.Errorf("user %s: user_login %q is not %q and a tag: the ASCII login form of %q", id, login, want, display)
		}
		slug := strings.ReplaceAll(login, ".", "-")
		for _, c := range []struct{ what, got, want string }{
			{"user_nicename", row[csNice].val, slug},
			{"user_email", row[csEmail].val, login + "@example.com"},
			{"user_url", row[csURL].val, "https://example.com/" + slug},
			{"first_name", ref.first[id], given},
			{"last_name", ref.last[id], last},
			{"nickname", ref.nick[id], login},
		} {
			if c.got != c.want {
				t.Errorf("user %s (%q): %s %q, want %q", id, display, c.what, c.got, c.want)
			}
		}
	}
	for id, author := range ref.author {
		if !testutil.DisplayNameOf(locale, author, testutil.CharsetUTF8) {
			t.Errorf("comment %s: comment_author %q is not a name of the %s lists in UTF-8", id, author, locale)
		}
		if !testutil.ReRealisticEmail.MatchString(ref.mail[id]) || !strings.HasPrefix(ref.cmtURL[id], "https://example.com") {
			t.Errorf("comment %s: email %q and URL %q are not ASCII replacements at example.com", id, ref.mail[id], ref.cmtURL[id])
		}
		if m := testutil.ReRealisticLogin.FindStringSubmatch(strings.TrimSuffix(ref.mail[id], "@example.com")); m == nil ||
			!testutil.LoginNameOf(locale, m[1]) {
			t.Errorf("comment %s: email %q is not the login form of a name of the %s lists and a tag", id, ref.mail[id], locale)
		}
		if strings.Contains(author, csLetters[locale].letter) {
			letter++
		}
	}
	if letter == 0 {
		t.Errorf("no display name or comment author of %d holds %s: the %s lists give the run no name with it",
			csUsers+csGuests, csLetters[locale].letter, locale)
	}
}

// M-010.AC-03 (D-03, D-06; risks: a broken dump from a charset, P×I 6;
// a value given back, P×I 6): with --locale fr and es, the same users,
// usermeta, and guest comments under SET NAMES utf8mb4, utf8mb3, utf8,
// latin1, ascii, latin2, and no SET get the same names, written as the
// connection charset holds them: display names, first and last names,
// and comment authors as UTF-8 under the UTF-8 charsets, as cp1252 bytes
// under latin1 (é 0xE9, ñ 0xF1, œ 0x9C), and in their ASCII form under
// any other charset or none; logins, slugs, emails, URLs, and nicknames
// are the same ASCII values in every charset, built from the name with
// a hyphen for each space and no apostrophe. Every value fits its
// column's declared length in characters.
func TestAnonymizeWritesNamesInTheConnectionCharset(t *testing.T) {
	for _, locale := range []string{testutil.LocaleFR, testutil.LocaleES} {
		t.Run(locale, func(t *testing.T) {
			seed := "m010 charset " + locale
			ref := runCharset(t, charsetDump("SET NAMES utf8mb4;\n", 250), locale, seed)
			checkCharsetReference(t, ref, locale)
			if t.Failed() {
				t.FailNow()
			}
			for _, c := range charsetCases {
				t.Run(c.name, func(t *testing.T) {
					o := runCharset(t, charsetDump(c.set, 250), locale, seed)
					letter := 0
					for id, row := range o.users {
						want := ref.users[id]
						display := row[csDisplay].val
						name := want[csDisplay].val
						if !inClass(display, name, c.class) {
							t.Errorf("user %s: display_name %q, want %q as the %s class writes it", id, display, name, c.class)
						}
						if n := testutil.CharCount(display, c.class); n > 250 {
							t.Errorf("user %s: display_name %q has %d characters, over the declared 250", id, display, n)
						}
						given, last, _ := strings.Cut(name, " ")
						if !inClass(o.first[id], given, c.class) || !inClass(o.last[id], last, c.class) {
							t.Errorf("user %s: first_name %q and last_name %q, want %q and %q as the %s class writes them",
								id, o.first[id], o.last[id], given, last, c.class)
						}
						for _, col := range []int{csLogin, csNice, csEmail, csURL} {
							if row[col].val != want[col].val {
								t.Errorf("user %s: value %d is %q, want the ASCII %q of every charset", id, col, row[col].val, want[col].val)
							}
						}
						if o.nick[id] != ref.nick[id] {
							t.Errorf("user %s: nickname %q, want the ASCII %q of every charset", id, o.nick[id], ref.nick[id])
						}
						if c.class == testutil.CharsetLatin1 && strings.IndexByte(display, csLetters[locale].latin1) >= 0 {
							letter++
						}
					}
					for id, author := range o.author {
						if !inClass(author, ref.author[id], c.class) {
							t.Errorf("comment %s: comment_author %q, want %q as the %s class writes it", id, author, ref.author[id], c.class)
						}
						if o.mail[id] != ref.mail[id] || o.cmtURL[id] != ref.cmtURL[id] {
							t.Errorf("comment %s: email %q and URL %q, want the ASCII %q and %q of every charset",
								id, o.mail[id], o.cmtURL[id], ref.mail[id], ref.cmtURL[id])
						}
					}
					if len(o.users) != csUsers || len(o.author) != csGuests {
						t.Errorf("the run wrote %d users and %d comments, want %d and %d", len(o.users), len(o.author), csUsers, csGuests)
					}
					if c.class == testutil.CharsetLatin1 && letter == 0 {
						t.Errorf("no latin1 display_name holds the byte 0x%02X of %s", csLetters[locale].latin1, csLetters[locale].letter)
					}
				})
			}
		})
	}
}

// M-010.AC-03 (D-03): a dump that switches the connection charset from
// utf8mb4 to latin1 between two users tables writes the names of the
// first table as UTF-8 and those of the second as cp1252 bytes: the
// switch changes the bytes of the statements after it only. The logins
// are the same ASCII values in both.
func TestAnonymizeWritesNamesInTheCharsetOfEachStatement(t *testing.T) {
	for _, locale := range []string{testutil.LocaleFR, testutil.LocaleES} {
		t.Run(locale, func(t *testing.T) {
			seed := "m010 charset " + locale
			ref := runCharset(t, charsetDump("SET NAMES utf8mb4;\n", 250), locale, seed)
			half := csUsers / 2
			dump := "SET NAMES utf8mb4;\n" + csUsersDDL("wp_users", 250) + insert("wp_users", csUserRows(1, half)...) +
				"SET NAMES latin1;\n" + csUsersDDL("wpx_users", 250) + insert("wpx_users", csUserRows(half+1, csUsers)...)
			o := runCharset(t, dump, locale, seed, "wp_users", "wpx_users")
			if len(o.users) != csUsers {
				t.Fatalf("the run wrote %d users, want %d", len(o.users), csUsers)
			}
			latin := 0
			for id := 1; id <= csUsers; id++ {
				key := fmt.Sprint(id)
				got, want := o.users[key], ref.users[key]
				class := testutil.CharsetUTF8
				if id > half {
					class = testutil.CharsetLatin1
				}
				if !inClass(got[csDisplay].val, want[csDisplay].val, class) {
					t.Errorf("user %d: display_name %q, want %q as the %s class writes it", id, got[csDisplay].val, want[csDisplay].val, class)
				}
				if got[csLogin].val != want[csLogin].val {
					t.Errorf("user %d: user_login %q, want the ASCII %q of every charset", id, got[csLogin].val, want[csLogin].val)
				}
				if class == testutil.CharsetLatin1 && !utf8.ValidString(got[csDisplay].val) {
					latin++
				}
			}
			if latin == 0 {
				t.Error("no display_name after SET NAMES latin1 holds a cp1252 byte that is not UTF-8")
			}
		})
	}
}

// firstRunes returns the first n characters of s, without the spaces at
// the end of that cut, as the users rule cuts a display_name.
func firstRunes(s string, n int) string {
	r := []rune(s)
	return strings.TrimRight(string(r[:min(n, len(r))]), " ")
}

// M-010.AC-03 (D-03), edge: a display_name of N characters, N chosen so
// that a name's cut ends right after an accented letter, holds each name
// cut to N characters, not N bytes, and never splits a character: the
// first N characters of the name as UTF-8 under utf8mb4, as cp1252 bytes
// under latin1.
func TestAnonymizeCutsANameToItsColumnInCharacters(t *testing.T) {
	for _, locale := range []string{testutil.LocaleFR, testutil.LocaleES} {
		t.Run(locale, func(t *testing.T) {
			seed := "m010 charset " + locale
			ref := runCharset(t, charsetDump("SET NAMES utf8mb4;\n", 250), locale, seed)
			n, at := 0, ""
			for id := 1; id <= csUsers && n == 0; id++ {
				key := fmt.Sprint(id)
				r := []rune(ref.users[key][csDisplay].val)
				for k := 1; k < len(r)-1; k++ {
					if r[k] >= utf8.RuneSelf && r[k+1] != ' ' {
						n, at = k+1, key
						break
					}
				}
			}
			if n == 0 {
				t.Fatalf("no %s display name holds a letter outside ASCII before its last character", locale)
			}
			for _, c := range []struct{ set, class string }{
				{"SET NAMES utf8mb4;\n", testutil.CharsetUTF8},
				{"SET NAMES latin1;\n", testutil.CharsetLatin1},
			} {
				o := runCharset(t, charsetDump(c.set, n), locale, seed)
				for id, row := range o.users {
					got, want := row[csDisplay].val, firstRunes(ref.users[id][csDisplay].val, n)
					if got != testutil.EncodeName(want, c.class) {
						t.Errorf("%s, display_name varchar(%d), user %s: %q, want %q, the first %d characters of %q",
							c.class, n, id, got, testutil.EncodeName(want, c.class), n, ref.users[id][csDisplay].val)
					}
				}
				got := o.users[at][csDisplay].val
				if c.class == testutil.CharsetUTF8 && (!utf8.ValidString(got) || utf8.RuneCountInString(got) != n || len(got) <= n) {
					t.Errorf("display_name varchar(%d), user %s: %q is not %d whole characters of more than %d bytes", n, at, got, n, n)
				}
			}
		})
	}
}
