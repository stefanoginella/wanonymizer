package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// cell is one value of a row of the output: its type, the bytes that
// the output writes, and for a string its decoded bytes (else raw).
type cell struct {
	typ dump.TokenType
	raw string
	val string
}

// rowCells returns the values of each row of table in the dump out,
// which must read back.
func rowCells(t *testing.T, out []byte, table string) [][]cell {
	t.Helper()
	rd := dump.NewReader(bytes.NewReader(out), "out.sql")
	var rows [][]cell
	for {
		tok, err := rd.Next()
		if errors.Is(err, io.EOF) {
			return rows
		}
		if err != nil {
			t.Fatalf("the output does not read back: %v", err)
		}
		if tok.Stmt == nil || tok.Stmt.Class != dump.ClassInsert || tok.Stmt.Table != table {
			continue
		}
		switch {
		case tok.Type == dump.TokRowOpen:
			rows = append(rows, nil)
		case tok.Column >= 0:
			c := cell{typ: tok.Type, raw: string(tok.Raw), val: string(tok.Raw)}
			if tok.Type == dump.TokString {
				c.val = string(tok.Decode())
			}
			rows[len(rows)-1] = append(rows[len(rows)-1], c)
		}
	}
}

// keyValues returns the value of each key of a table of keys in out:
// the column at col of the rows whose column at name holds the key.
func keyValues(t *testing.T, out []byte, table string, name, col int) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, r := range rowCells(t, out, table) {
		if len(r) <= max(name, col) {
			t.Fatalf("a row of %s has %d values", table, len(r))
		}
		m[r[name].val] = r[col].val
	}
	return m
}

// ddl is a CREATE TABLE of table with the column definitions cols, a
// primary key on the first column, and the key lines keys.
func ddl(table string, cols []string, keys ...string) string {
	first := strings.SplitN(strings.TrimPrefix(cols[0], "`"), "`", 2)[0]
	lines := append(slices.Clone(cols), "PRIMARY KEY (`"+first+"`)")
	lines = append(lines, keys...)
	return "CREATE TABLE `" + table + "` (\n  " + strings.Join(lines, ",\n  ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
}

// optionsDDL is the CREATE TABLE of an options table.
func optionsDDL(table string) string {
	return ddl(table, []string{
		"`option_id` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`option_name` varchar(191) NOT NULL DEFAULT ''",
		"`option_value` longtext NOT NULL",
		"`autoload` varchar(20) NOT NULL DEFAULT 'yes'",
	})
}

// metaDDL is the CREATE TABLE of a meta table whose rows belong to the
// owner column.
func metaDDL(table, id, owner string) string {
	return ddl(table, []string{
		"`" + id + "` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`" + owner + "` bigint unsigned NOT NULL DEFAULT '0'",
		"`meta_key` varchar(255) DEFAULT NULL",
		"`meta_value` longtext",
	})
}

// postsDDL is the CREATE TABLE of wp_posts, as WordPress 7.1 writes it.
var postsDDL = ddl("wp_posts", []string{
	"`ID` bigint unsigned NOT NULL AUTO_INCREMENT",
	"`post_author` bigint unsigned NOT NULL DEFAULT '0'",
	"`post_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`post_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`post_content` longtext NOT NULL",
	"`post_title` text NOT NULL",
	"`post_excerpt` text NOT NULL",
	"`post_status` varchar(20) NOT NULL DEFAULT 'publish'",
	"`comment_status` varchar(20) NOT NULL DEFAULT 'open'",
	"`ping_status` varchar(20) NOT NULL DEFAULT 'open'",
	"`post_password` varchar(255) NOT NULL DEFAULT ''",
	"`post_name` varchar(200) NOT NULL DEFAULT ''",
	"`to_ping` text NOT NULL",
	"`pinged` text NOT NULL",
	"`post_modified` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`post_modified_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
	"`post_content_filtered` longtext NOT NULL",
	"`post_parent` bigint unsigned NOT NULL DEFAULT '0'",
	"`guid` varchar(255) NOT NULL DEFAULT ''",
	"`menu_order` int NOT NULL DEFAULT '0'",
	"`post_type` varchar(20) NOT NULL DEFAULT 'post'",
	"`post_mime_type` varchar(100) NOT NULL DEFAULT ''",
	"`comment_count` bigint NOT NULL DEFAULT '0'",
})

// postRow is a row of wp_posts with its content and title, each a SQL
// literal; the content is column 4 and the title column 5.
func postRow(id int, content, title string) string {
	return fmt.Sprintf("(%d,1,'2026-11-01 09:00:00','2026-11-01 09:00:00',%s,%s,'','publish','open','open','',"+
		"'kcnry-post-%d','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=%d',0,'post','',0)",
		id, content, title, id, id)
}

// insert is one INSERT of rows into table.
func insert(table string, rows ...string) string {
	return "INSERT INTO `" + table + "` VALUES " + strings.Join(rows, ",") + ";\n"
}

// phpStrings reads a PHP-serialized array whose keys and values are all
// strings, as PHP's unserialize() does: each s: length must be the byte
// count of its string. It returns the array by key.
func phpStrings(t *testing.T, v string) map[string]string {
	t.Helper()
	fail := func(why string) { t.Fatalf("%s in the serialized value %q", why, v) }
	rest, ok := strings.CutPrefix(v, "a:")
	i := strings.Index(rest, ":{")
	if !ok || i < 0 {
		fail("no array")
	}
	n, err := strconv.Atoi(rest[:i])
	if err != nil {
		fail("a bad count")
	}
	rest = rest[i+2:]
	str := func() string {
		r, ok := strings.CutPrefix(rest, "s:")
		j := strings.Index(r, ":\"")
		if !ok || j < 0 {
			fail("no string")
		}
		l, err := strconv.Atoi(r[:j])
		if err != nil || j+2+l+2 > len(r) || r[j+2+l:j+2+l+2] != "\";" {
			fail("a string whose s: length is not its byte count")
		}
		s := r[j+2 : j+2+l]
		rest = r[j+2+l+2:]
		return s
	}
	m := map[string]string{}
	for range n {
		k := str()
		m[k] = str()
	}
	if rest != "}" {
		fail("bytes after the last element")
	}
	return m
}

// The value forms of the name hints of each style (M-004 D-04): a
// realistic name is one of the default locale, en (M-010.AC-01), in the
// UTF-8 of the test dumps (M-010.AC-03).
var (
	reHintEmail = map[string]*regexp.Regexp{
		testutil.Realistic: testutil.ReRealisticEmail,
		testutil.Synthetic: regexp.MustCompile(`^user-[a-z2-7]{4,}@example\.com$`),
	}
	hintFull = map[string]func(string) bool{
		testutil.Realistic: func(v string) bool { return testutil.DisplayNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) },
		testutil.Synthetic: regexp.MustCompile(`^User [a-z2-7]{4,}$`).MatchString,
	}
	hintFirst = map[string]func(string) bool{
		testutil.Realistic: func(v string) bool { return testutil.GivenNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) },
		testutil.Synthetic: regexp.MustCompile(`^User$`).MatchString,
	}
	hintLast = map[string]func(string) bool{
		testutil.Realistic: func(v string) bool { return testutil.LastNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) },
		testutil.Synthetic: regexp.MustCompile(`^[a-z2-7]{4,}$`).MatchString,
	}
)

// reCutAnyEmail is an email replacement of either style cut to fit a
// column (M-002 D-31): a prefix of its name, its tag, and example.com.
var reCutAnyEmail = regexp.MustCompile(`^[a-z][a-z-]*(?:\.[a-z-]+)?[.-][a-z2-7]{4,}@example\.com$`)

// replacementPrefixes are the ranges of the IP rule's replacements:
// 240.0.0.0/4 (M-010 D-01) and the documentation range of IPv6 (M-003
// D-07).
var replacementPrefixes = []netip.Prefix{
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001:db8::/32"),
}

func inPrefixes(v string, prefixes []netip.Prefix) bool {
	a, err := netip.ParseAddr(v)
	return err == nil && slices.ContainsFunc(prefixes, func(p netip.Prefix) bool { return p.Contains(a) })
}

// samePhoneForm reports why got is not a number of D-06 for orig, or "":
// orig's length and every byte that is no digit, digits elsewhere, and
// not orig.
func samePhoneForm(got, orig string) string {
	if len(got) != len(orig) {
		return "another length"
	}
	if got == orig {
		return "the original"
	}
	for i := 0; i < len(orig); i++ {
		d := orig[i] >= '0' && orig[i] <= '9'
		if d && (got[i] < '0' || got[i] > '9') || !d && got[i] != orig[i] {
			return "another shape"
		}
	}
	return ""
}

// hintCase is one kind of the name hints (D-04): a name that ends with
// a hint of the kind, a value that no value detector matches, and why a
// replacement is not the kind's, or "".
type hintCase struct {
	kind, name, value string
	check             func(style, got string) string
}

func formCheck(res map[string]*regexp.Regexp) func(style, got string) string {
	return func(style, got string) string {
		if !res[style].MatchString(got) {
			return "not the " + style + " form"
		}
		return ""
	}
}

// nameCheck is formCheck for a name: realistic, a name of the locale.
func nameCheck(forms map[string]func(string) bool) func(style, got string) string {
	return func(style, got string) string {
		if !forms[style](got) {
			return "not the " + style + " form"
		}
		return ""
	}
}

func emptyCheck(_, got string) string {
	if got != "" {
		return "not empty"
	}
	return ""
}

var hintCases = []hintCase{
	{"secret", "api_token", "Scnry-secret-77", emptyCheck},
	{"email", "contact_email", "Scnry Mario", formCheck(reHintEmail)},
	{"phone", "billing_phone", "5550100", func(_, got string) string { return samePhoneForm(got, "5550100") }},
	{"IP", "client_ip", "n/a", func(_, got string) string {
		if !inPrefixes(got, replacementPrefixes) {
			return "not an address of 240.0.0.0/4 or 2001:db8::/32"
		}
		return ""
	}},
	{"full name", "full_name", "Scnry Mario Rossi", nameCheck(hintFull)},
	{"first name", "first_name", "Scnry Maria", nameCheck(hintFirst)},
	{"last name", "last_name", "Scnry Rossi", nameCheck(hintLast)},
	{"address part", "city", "Scnryville", emptyCheck},
}

// M-004.AC-04 (D-04), the test design's grid, with M-010.AC-01 and
// M-010.AC-05: each kind of name hint, as a column of a table without a
// rule, a key without a rule, a key of a serialized array, and a JSON
// property, holds its kind's replacement whatever its value: secrets
// and address parts empty, the email rule's replacement, a number of
// D-06 for digits only, an address of 240.0.0.0/4 or 2001:db8::/32, and
// names of the style, of the en lists; the same original gets the same
// replacement in each of the four places, and the serialized and JSON
// values keep their structure.
func TestAnonymizeGivesEachHintKindItsReplacementAsAColumnAKeyAndAField(t *testing.T) {
	cols := []string{"`id` int NOT NULL"}
	row := []string{"1"}
	var ser []phpElem
	js := map[string]string{}
	var options []string
	for i, h := range hintCases {
		cols = append(cols, "`"+h.name+"` varchar(100) NOT NULL DEFAULT ''")
		row = append(row, sqlStr(h.value))
		ser = append(ser, phpElem{h.name, phpStr(h.value)})
		js[h.name] = h.value
		options = append(options, fmt.Sprintf("(%d,'acme_%s',%s,'no')", i+1, h.name, sqlStr(h.value)))
	}
	jsonText, err := json.Marshal(js)
	if err != nil {
		t.Fatal(err)
	}
	cols = append(cols, "`data` longtext", "`form_json` longtext")
	row = append(row, sqlStr(phpArr(ser)), sqlStr(string(jsonText)))
	in := stopHeader + ddl("wp_acme_contacts", cols) + insert("wp_acme_contacts", "("+strings.Join(row, ",")+")") +
		optionsDDL("wp_options") + insert("wp_options", options...)

	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, styleFlag(style)...)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			rows := rowCells(t, r.stdout, "wp_acme_contacts")
			if len(rows) != 1 || len(rows[0]) != len(cols) {
				t.Fatalf("wp_acme_contacts: %d rows, want 1 with %d values", len(rows), len(cols))
			}
			got := rows[0]
			serVals := phpStrings(t, got[len(got)-2].val)
			var jsVals map[string]string
			if err := json.Unmarshal([]byte(got[len(got)-1].val), &jsVals); err != nil {
				t.Fatalf("form_json is no JSON object of strings: %v: %q", err, got[len(got)-1].val)
			}
			opts := keyValues(t, r.stdout, "wp_options", 1, 2)
			for i, h := range hintCases {
				places := []struct{ where, value string }{
					{"column " + h.name, got[1+i].val},
					{"key acme_" + h.name, opts["acme_"+h.name]},
					{"serialized field " + h.name, serVals[h.name]},
					{"JSON property " + h.name, jsVals[h.name]},
				}
				for _, p := range places {
					if why := h.check(style, p.value); why != "" {
						t.Errorf("%s (%s hint) = %q: %q is %s; want the %s hint's replacement", p.where, h.kind, h.value, p.value, why, h.kind)
					}
					if p.value != places[0].value {
						t.Errorf("%s = %q: %q, but %s of the same original holds %q", p.where, h.value, p.value, places[0].where, places[0].value)
					}
				}
			}
		})
	}
}

// sweptEveryKindValues are the phone numbers, public IP addresses, and
// token of the fixture sweep-every-kind: none may be in the output.
var sweptEveryKindValues = []string{
	"+39 312 345 6789", "020 7946 0123", "93.184.216.34", "2a00:1450:4001:82a::200e", fixtureTokens["@@token-stripe@@"],
}

// M-004.AC-01 (supersedes M-002.AC-03, M-003.AC-01 to AC-05, M-003.AC-08):
// the fixture sweep-every-kind holds, in a table without a rule, in a
// plugin key of each table of keys (options, usermeta, postmeta,
// commentmeta, termmeta, and the multisite site 2 options, sitemeta, and
// blogmeta), in a plugin column of a users table and of a ruled table
// (wp_terms), and in post content, one value with an email, a phone
// number with + and in a national form, a public IPv4 and IPv6 address,
// and a token, next to text that no detector changes (an order ID, a
// date, a v-version, a price, an email at a reserved domain, a private
// address); and, in each place but post content, a whole value equal,
// in another case, to the login, email, display name, or URL of a user.
// Each style, from a FILE and from stdin (the users table comes first),
// gives its template: the email of the same address and the user's
// replacements everywhere, D-06 numbers, addresses of 240.0.0.0/4 and
// 2001:db8::/32 (M-010.AC-05), the token cut out, and every other byte as
// it is.
func TestAnonymizeSweepsEveryDetectedKindInEachSweptPlace(t *testing.T) {
	in := readTestdata(t, "sweep-every-kind.sql")
	want := readTestdata(t, "sweep-every-kind.want.sql")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(style+"/"+input, func(t *testing.T) {
				args := append([]string{"anonymize"}, styleFlag(style)...)
				var stdin []byte
				if input == testutil.FileInput {
					args = append(args, writeFile(t, t.TempDir(), "dump.sql", in))
				} else {
					stdin = in
				}
				r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("every kind "+style))
				mustExit(t, r, 0)
				testutil.MatchGoldenInput(t, want, r.stdout, style, input)
				assertNoCanary(t, "stdout", r.stdout, sweptCanary)
				assertNoValue(t, "stdout", r.stdout, sweptEveryKindValues)
			})
		}
	}
}

// M-004.AC-05 (D-09), M-004.AC-07: a value that starts like a serialized
// value and cannot be read whole is empty, and both reports count it by
// table and key or column, in a key without a rule (wp_options
// acme_settings), in a key that a rule keeps (wp_usermeta
// dismissed_wp_pointers), and in a column that a rule keeps (wp_posts
// post_content); the readable values around them stay.
func TestAnonymizeEmptiesAnUnreadableValueInAPluginKeyAKeptKeyAndAKeptColumn(t *testing.T) {
	in := stopHeader +
		optionsDDL("wp_options") +
		insert("wp_options", `(1,'acme_settings','a:2:{s:3:\"bad\";','no')`, `(2,'acme_other','a:1:{s:2:\"ok\";b:1;}','no')`) +
		metaDDL("wp_usermeta", "umeta_id", "user_id") +
		insert("wp_usermeta", `(1,1,'dismissed_wp_pointers','a:1:{s:5:\"oops\";}')`, `(2,1,'rich_editing','true')`) +
		postsDDL +
		insert("wp_posts", postRow(1, `'a:1:{i:0;s:9:\"kcnry\";}'`, "'Kcnry title'"), postRow(2, "'Kcnry plain content'", "'Kcnry two'"))
	r, rep, _ := anonymizeDump(t, in)

	for _, c := range []struct {
		table          string
		name, col      int
		key, want      string
		otherKey, kept string
	}{
		{"wp_options", 1, 2, "acme_settings", "", "acme_other", `a:1:{s:2:"ok";b:1;}`},
		{"wp_usermeta", 2, 3, "dismissed_wp_pointers", "", "rich_editing", "true"},
	} {
		got := keyValues(t, r.stdout, c.table, c.name, c.col)
		if v, ok := got[c.key]; !ok || v != c.want {
			t.Errorf("%s %s = %q (present %v), want it empty", c.table, c.key, v, ok)
		}
		if got[c.otherKey] != c.kept {
			t.Errorf("%s %s = %q, want %q as it is", c.table, c.otherKey, got[c.otherKey], c.kept)
		}
	}
	posts := rowCells(t, r.stdout, "wp_posts")
	if len(posts) != 2 || posts[0][4].raw != "''" || posts[1][4].val != "Kcnry plain content" {
		t.Errorf("wp_posts post_content = %v, want the unreadable one empty and the other as it is", posts)
	}

	want := []jsonUnreadable{
		{Table: "wp_options", Key: "acme_settings", Values: 1},
		{Table: "wp_usermeta", Key: "dismissed_wp_pointers", Values: 1},
		{Table: "wp_posts", Column: "post_content", Values: 1},
	}
	if !sameUnreadable(rep.UnreadableValues, want) {
		t.Errorf("unreadable_values = %+v, want %+v", rep.UnreadableValues, want)
	}
	for _, u := range want {
		found := false
		for _, l := range strings.Split(string(r.stderr), "\n") {
			found = found || word(u.Table).MatchString(l) && word(u.Key+u.Column).MatchString(l) &&
				strings.Contains(strings.ToLower(l), "unreadable") && word(strconv.Itoa(u.Values)).MatchString(l)
		}
		if !found {
			t.Errorf("no line of the text report names the unreadable values of %s, %s, with their count %d; stderr:\n%s",
				u.Table, u.Key+u.Column, u.Values, r.stderr)
		}
	}
}

// M-004.AC-07 (D-03): the text report on stderr gives each swept table
// the values that a known user changed: from a FILE, 4 in the plugin
// table before the users table and 4 in the one after it; on stdin, 0
// before and 4 after.
func TestTheTextReportCountsTheValuesThatAKnownUserChanged(t *testing.T) {
	in := readTestdata(t, "sweep-known-users.sql")
	for _, c := range []struct {
		input  string
		before int
	}{{testutil.FileInput, 4}, {testutil.StdinInput, 0}} {
		t.Run(c.input, func(t *testing.T) {
			args := []string{"anonymize"}
			var stdin []byte
			if c.input == testutil.FileInput {
				args = append(args, writeFile(t, t.TempDir(), "dump.sql", in))
			} else {
				stdin = in
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("known text"))
			mustExit(t, r, 0)
			lines := strings.Split(string(r.stderr), "\n")
			for _, w := range []struct {
				table string
				known int
			}{{"wp_acme_audit", c.before}, {"wp_wpforms_entries", 4}} {
				if !countsLine(lines, []string{w.table}, []string{"swept"}, 5, &jsonCounts{KnownUser: w.known}) {
					t.Errorf("no line of the text report names %s, says swept, and holds its 5 rows and %d known user; stderr:\n%s",
						w.table, w.known, r.stderr)
				}
			}
		})
	}
}

// M-004.AC-02 (each value fits its column), M-004.AC-05: a serialized
// and a JSON value whose email replacement would make it longer than its
// column's declared length are swept again with each string cut to its
// own length: each value fits its column, keeps its structure with the
// s: length of each string equal to its byte count, and holds in place
// of the address an email at example.com no longer than the original,
// the same in both.
func TestAnonymizeRefitsASerializedOrJSONValueThatGrowsPastItsColumn(t *testing.T) {
	const orig = "jo.ab@scnry-mail.it"
	ser := phpArr([]phpElem{{"mail", phpStr(orig)}})
	js := `{"mail":"` + orig + `"}`
	in := stopHeader + ddl("wp_acme_short", []string{
		"`id` int NOT NULL",
		fmt.Sprintf("`meta` varchar(%d) NOT NULL", len(ser)),
		fmt.Sprintf("`doc` varchar(%d) NOT NULL", len(js)),
	}) + insert("wp_acme_short", "(1,"+sqlStr(ser)+","+sqlStr(js)+")")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, styleFlag(style)...)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			rows := rowCells(t, r.stdout, "wp_acme_short")
			if len(rows) != 1 || len(rows[0]) != 3 {
				t.Fatalf("wp_acme_short: %v, want 1 row of 3 values", rows)
			}
			meta, doc := rows[0][1].val, rows[0][2].val
			if len(meta) > len(ser) || len(doc) > len(js) {
				t.Errorf("meta %q (%d of %d) or doc %q (%d of %d) does not fit its column", meta, len(meta), len(ser), doc, len(doc), len(js))
			}
			var d map[string]string
			if err := json.Unmarshal([]byte(doc), &d); err != nil || len(d) != 1 {
				t.Fatalf("doc %q is not a JSON object of one string: %v", doc, err)
			}
			m := phpStrings(t, meta)
			for where, v := range map[string]string{"meta mail": m["mail"], "doc mail": d["mail"]} {
				if len(v) > len(orig) || !reCutAnyEmail.MatchString(v) {
					t.Errorf("%s = %q, want an email replacement at example.com of at most %d characters", where, v, len(orig))
				}
			}
			if m["mail"] != d["mail"] {
				t.Errorf("meta mail %q and doc mail %q differ for one original", m["mail"], d["mail"])
			}
		})
	}
}

// M-004.AC-05: a JSON string that the sweep changes keeps every escape
// of json_encode as written (\/, é, a surrogate pair, \t, \", \\):
// the value differs from the input only in the email, it parses, and it
// parses to the input's structure with only the email changed.
func TestAnonymizeKeepsTheEscapesOfAJSONStringThatItChanges(t *testing.T) {
	const email = "jo@scnry-mail.it"
	raw := `{"msg":"Mail ` + email + ` at https:\/\/kcnry.test\/x été 😀 tab\tq \"x\" \\ end","n":1,"plain":"é\/"}`
	in := stopHeader + ddl("wp_acme_forms", []string{"`id` int NOT NULL", "`payload` longtext NOT NULL"}) +
		insert("wp_acme_forms", "(1,"+sqlStr(raw)+")")
	r, _, _ := anonymizeDump(t, in)
	rows := rowCells(t, r.stdout, "wp_acme_forms")
	if len(rows) != 1 || len(rows[0]) != 2 {
		t.Fatalf("wp_acme_forms: %v, want 1 row of 2 values", rows)
	}
	got := rows[0][1].val
	i := strings.Index(raw, email)
	before, after := raw[:i], raw[i+len(email):]
	if !strings.HasPrefix(got, before) || !strings.HasSuffix(got, after) || len(got) < len(before)+len(after) {
		t.Fatalf("payload %q does not keep the bytes around the email as written", got)
	}
	repl := got[len(before) : len(got)-len(after)]
	if !reHintEmail[testutil.Realistic].MatchString(repl) {
		t.Errorf("the email became %q, want the email rule's replacement", repl)
	}
	if !json.Valid([]byte(got)) {
		t.Fatalf("payload %q is no valid JSON", got)
	}
	var a, b map[string]any
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &b); err != nil {
		t.Fatal(err)
	}
	a["msg"] = strings.Replace(a["msg"].(string), email, repl, 1)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("payload parses to %v, want %v", b, a)
	}
}

// M-004.AC-06 (D-02), M-004.AC-07: with --strict, a column that the pack
// does not name in a table of keys has each string emptied in the rows
// that stay (NULL kept), the rows of keys without a rule are removed,
// and both reports name the column as emptied: the text report in the
// table's block with the 1 value emptied, the JSON in a not_checked line
// that names wp_options.acme_extra.
func TestAnonymizeStrictEmptiesAnUnnamedColumnOfATableOfKeys(t *testing.T) {
	in := stopHeader + ddl("wp_options", []string{
		"`option_id` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`option_name` varchar(191) NOT NULL DEFAULT ''",
		"`option_value` longtext NOT NULL",
		"`autoload` varchar(20) NOT NULL DEFAULT 'yes'",
		"`acme_extra` varchar(100) DEFAULT NULL",
	}) + insert("wp_options",
		"(1,'siteurl','https://kcnry-site.test','yes','kcnry extra one')",
		"(2,'acme_plugin','xcnry-plugin','no','kcnry extra two')",
		"(3,'blogname','Kcnry','yes',NULL)")
	r, rep, _ := anonymizeDump(t, in, "--strict")
	rows := rowCells(t, r.stdout, "wp_options")
	if len(rows) != 2 || rows[0][1].val != "siteurl" || rows[0][4].raw != "''" || rows[1][1].val != "blogname" || rows[1][4].raw != "NULL" {
		t.Errorf("wp_options rows = %v, want siteurl with acme_extra '' and blogname with NULL, acme_plugin removed", rows)
	}
	assertNoCanary(t, "stdout", r.stdout, removedCanary)
	if !bytes.Contains(r.stdout, []byte("'https://kcnry-site.test'")) {
		t.Errorf("siteurl lost its value")
	}
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_options" })
	if i < 0 || rep.KeyTables[i].Rows != 3 || rep.KeyTables[i].RowsRemovedWithoutRule != 1 {
		t.Errorf("key_tables = %+v, want wp_options with 3 rows, 1 removed without a rule", rep.KeyTables)
	}
	if !slices.ContainsFunc(rep.NotChecked, func(l string) bool { return strings.Contains(l, "wp_options.acme_extra") }) {
		t.Errorf("no not_checked line names the emptied column wp_options.acme_extra: %q", rep.NotChecked)
	}
	if !slices.ContainsFunc(strings.Split(string(r.stderr), "\n"), func(l string) bool {
		return word("acme_extra").MatchString(l) && strings.Contains(l, "emptied") && word("1").MatchString(l)
	}) {
		t.Errorf("no line of the text report names acme_extra as emptied with its 1 value; stderr:\n%s", r.stderr)
	}
}

// M-004.AC-01, M-004.AC-02 (charset risk): in a latin1 dump, a value
// that the sweep changes in part keeps every latin1 byte around the
// replaced email and phone number as it is, and the replacements are an
// email at example.com and a D-06 number of the original's shape.
func TestAnonymizeKeepsTheLatin1BytesAroundAReplacedSpan(t *testing.T) {
	const phone = "+39 312 345 6789"
	parts := []string{"'Caf\xe9 mail ", " \xe0 bient\xf4t, appel ", " \xa7 fin'"}
	in := "/*!40101 SET NAMES latin1 */;\n" +
		"CREATE TABLE `wp_acme_notes` (\n  `id` int NOT NULL,\n  `note` text NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=latin1;\n" +
		"INSERT INTO `wp_acme_notes` VALUES (1," + parts[0] + "jo@scnry-mail.it" + parts[1] + phone + parts[2] + ");\n"
	r, _, _ := anonymizeDump(t, in)
	rows := rowCells(t, r.stdout, "wp_acme_notes")
	if len(rows) != 1 || len(rows[0]) != 2 {
		t.Fatalf("wp_acme_notes: %v, want 1 row of 2 values", rows)
	}
	raw := rows[0][1].raw
	rest, ok := strings.CutPrefix(raw, parts[0])
	at := strings.Index(rest, parts[1])
	if !ok || at < 0 {
		t.Fatalf("note %q does not keep the latin1 bytes %q and %q as they are", raw, parts[0], parts[1])
	}
	if email := rest[:at]; !reHintEmail[testutil.Realistic].MatchString(email) {
		t.Errorf("the email became %q, want the email rule's replacement", email)
	}
	rest = rest[at+len(parts[1]):]
	if len(rest) != len(phone)+len(parts[2]) || !strings.HasSuffix(rest, parts[2]) {
		t.Fatalf("note %q does not end with a number of %d bytes and the latin1 bytes %q", raw, len(phone), parts[2])
	}
	if why := samePhoneForm(rest[:len(phone)], phone); why != "" || !strings.HasPrefix(rest, "+39 ") {
		t.Errorf("the phone number became %q (%s), want a D-06 number of %q", rest[:len(phone)], why, phone)
	}
}
