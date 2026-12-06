package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// knownSiteUsers is a users table whose administrator has the site URL
// as its user_url, as the WordPress installer writes it, and a display
// name equal to the site's title.
var knownSiteUsers = stopUsersTable + "INSERT INTO `wp_users` VALUES (1,'rcnry_admin','$P$Brcnry.admin.pass'," +
	"'rcnry-admin','rcnry.admin@scnry-mail.it','https://kcnry-site.test','2020-01-02 03:04:05','',0,'Kcnry Site Owner');\n"

// knownSiteOptions are the kept options siteurl, home, and blogname,
// which equal the administrator's URL and display name, and two plugin
// keys with the same values.
var knownSiteOptions = optionsDDL("wp_options") + insert("wp_options",
	"(1,'siteurl','https://kcnry-site.test','yes')",
	"(2,'home','https://kcnry-site.test','yes')",
	"(3,'blogname','Kcnry Site Owner','yes')",
	"(4,'acme_site_link','https://kcnry-site.test','no')",
	"(5,'acme_owner','Kcnry Site Owner','no')")

// knownSitePosts is a post whose kept content and title equal the
// administrator's URL and display name.
var knownSitePosts = postsDDL + insert("wp_posts", postRow(1, "'https://kcnry-site.test'", "'Kcnry Site Owner'"))

// M-004.AC-03 as M-004 D-27 amends it: a value that a rule keeps
// (siteurl, home, and blogname in wp_options, post content and title)
// stays as it is when it equals, as a whole, the URL or the display name
// of a user, as the WordPress installer makes the first admin's URL;
// the plugin keys with the same values, which no rule names, get the
// user's new URL and display name. From a FILE with the users table
// before or after the options, and on stdin with the users table first;
// on stdin with the users table last, the plugin keys stay too (AC-03).
func TestAnonymizeKeepsAKeptValueEqualToAKnownUsersValue(t *testing.T) {
	for _, c := range []struct {
		name, dump string
		input      string
		matched    bool // the plugin keys get the user's replacements
	}{
		{"users first, file", stopHeader + knownSiteUsers + knownSiteOptions + knownSitePosts, testutil.FileInput, true},
		{"users first, stdin", stopHeader + knownSiteUsers + knownSiteOptions + knownSitePosts, testutil.StdinInput, true},
		{"users last, file", stopHeader + knownSiteOptions + knownSitePosts + knownSiteUsers, testutil.FileInput, true},
		{"users last, stdin", stopHeader + knownSiteOptions + knownSitePosts + knownSiteUsers, testutil.StdinInput, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := []string{"anonymize"}
			var stdin []byte
			if c.input == testutil.FileInput {
				args = append(args, writeFile(t, t.TempDir(), "dump.sql", []byte(c.dump)))
			} else {
				stdin = []byte(c.dump)
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("kept site url"))
			mustExit(t, r, 0)
			users := rowCells(t, r.stdout, "wp_users")
			if len(users) != 1 || len(users[0]) != 10 {
				t.Fatalf("wp_users: %v, want 1 row of 10 values", users)
			}
			newURL, newName := users[0][5].val, users[0][9].val
			if newURL == "https://kcnry-site.test" || newName == "Kcnry Site Owner" {
				t.Fatalf("the users rules kept user_url %q or display_name %q", newURL, newName)
			}
			opts := keyValues(t, r.stdout, "wp_options", 1, 2)
			for key, want := range map[string]string{
				"siteurl": "https://kcnry-site.test", "home": "https://kcnry-site.test", "blogname": "Kcnry Site Owner",
			} {
				if opts[key] != want {
					t.Errorf("the kept option %s = %q, want %q as it is", key, opts[key], want)
				}
			}
			wantLink, wantOwner := "https://kcnry-site.test", "Kcnry Site Owner"
			if c.matched {
				wantLink, wantOwner = newURL, newName
			}
			if opts["acme_site_link"] != wantLink || opts["acme_owner"] != wantOwner {
				t.Errorf("plugin keys acme_site_link = %q, acme_owner = %q; want %q and %q",
					opts["acme_site_link"], opts["acme_owner"], wantLink, wantOwner)
			}
			posts := rowCells(t, r.stdout, "wp_posts")
			if len(posts) != 1 || posts[0][4].val != "https://kcnry-site.test" || posts[0][5].val != "Kcnry Site Owner" {
				t.Errorf("wp_posts = %v, want post_content and post_title as they are", posts)
			}
		})
	}
}

// benchmarkRange is the non-routable benchmarking range of RFC 2544,
// from which D-29 takes the IPv4 replacements past the 768 documentation
// addresses.
var benchmarkRange = netip.MustParsePrefix("198.18.0.0/15")

// M-004.AC-02 and M-004.AC-04 as M-004 D-29 amends them for UNIQUE and
// PRIMARY KEY columns, so that the output imports (AC-08): in such a
// column a secret or an address-part hint writes a distinct non-empty
// filler per original, with no byte of it; a phone hint gives 20,000
// distinct 7-digit numbers distinct D-06 numbers; an IP hint gives 2,000
// distinct public IPv4 addresses 2,000 distinct replacements in the
// documentation ranges and, past their 768 addresses, in 198.18.0.0/15;
// and a secret-hinted column without a key is still empty (AC-04).
func TestAnonymizeKeepsTheValuesOfAUniqueColumnDistinct(t *testing.T) {
	const phones, ips = 20000, 2000
	var keyRows, phoneRows, ipRows []string
	for i := 1; i <= 3; i++ {
		keyRows = append(keyRows, fmt.Sprintf("(%d,'Scnry-tok-%d','Scnryville %d','Scnry-secret-%d')", i, i, i, i))
	}
	for i := range phones {
		phoneRows = append(phoneRows, fmt.Sprintf("('%07d',%d)", 3000000+i*37, i))
	}
	for i := range ips {
		ipRows = append(ipRows, fmt.Sprintf("(%d,'93.184.%d.%d')", i+1, i/250, i%250+1))
	}
	in := stopHeader +
		ddl("wp_acme_keys", []string{
			"`id` int NOT NULL", "`api_token` varchar(100) NOT NULL", "`city` varchar(60) NOT NULL", "`client_secret` varchar(100) NOT NULL",
		}, "UNIQUE KEY `api_token` (`api_token`)", "UNIQUE KEY `city_idx` (`city`)") +
		insert("wp_acme_keys", keyRows...) +
		ddl("wp_acme_phones", []string{"`billing_phone` varchar(20) NOT NULL", "`n` int NOT NULL"}) +
		insert("wp_acme_phones", phoneRows...) +
		ddl("wp_acme_blocklist", []string{"`id` int NOT NULL", "`client_ip` varchar(45) NOT NULL"}, "UNIQUE KEY `ip` (`client_ip`)") +
		insert("wp_acme_blocklist", ipRows...)
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	keys := rowCells(t, r.stdout, "wp_acme_keys")
	if len(keys) != 3 {
		t.Fatalf("wp_acme_keys: %d rows, want 3", len(keys))
	}
	for col, name := range map[int]string{1: "api_token", 2: "city"} {
		seen := map[string]bool{}
		for _, row := range keys {
			v := row[col].val
			if v == "" || seen[v] {
				t.Errorf("%s = %q: want a non-empty filler of its own in a UNIQUE column", name, v)
			}
			seen[v] = true
		}
	}
	for _, row := range keys {
		if row[3].raw != "''" {
			t.Errorf("client_secret = %s, want '' (no key on it)", row[3].raw)
		}
	}

	seen := map[string]bool{}
	var twice []string
	for _, row := range rowCells(t, r.stdout, "wp_acme_phones") {
		v := row[0].val
		var n int
		if _, err := fmt.Sscan(row[1].raw, &n); err != nil {
			t.Fatalf("wp_acme_phones n = %q", row[1].raw)
		}
		if orig := fmt.Sprintf("%07d", 3000000+n*37); samePhoneForm(v, orig) != "" {
			t.Errorf("billing_phone %q of %q is %s, want a D-06 number", v, orig, samePhoneForm(v, orig))
		}
		if seen[v] {
			twice = append(twice, v)
		}
		seen[v] = true
	}
	if len(seen) != phones {
		t.Errorf("wp_acme_phones holds %d distinct numbers, want %d; numbers of two originals in its PRIMARY KEY column: %q",
			len(seen), phones, twice[:min(len(twice), 5)])
	}

	seen, twice = map[string]bool{}, nil
	bench := 0
	for _, row := range rowCells(t, r.stdout, "wp_acme_blocklist") {
		v := row[1].val
		a, err := netip.ParseAddr(v)
		switch {
		case err != nil || !a.Is4():
			t.Errorf("client_ip %q is no IPv4 address", v)
		case benchmarkRange.Contains(a):
			bench++
		case !inPrefixes(v, docPrefixes):
			t.Errorf("client_ip %q is in neither the documentation ranges nor 198.18.0.0/15", v)
		}
		if seen[v] {
			twice = append(twice, v)
		}
		seen[v] = true
	}
	if len(seen) != ips || bench < ips-768 {
		t.Errorf("wp_acme_blocklist holds %d distinct addresses, %d of them in 198.18.0.0/15; want %d, at least %d there; "+
			"addresses of two originals in its UNIQUE column: %q", len(seen), bench, ips, ips-768, twice[:min(len(twice), 5)])
	}
}

// M-004.AC-04 as M-004 D-31 amends it: a secret hint on a key without a
// rule, a column, or a field covers every string under it, so each
// string of its serialized or JSON value is empty, integer-keyed lists
// and nested arrays included, and the value keeps its structure; a
// phone hint gives each string under it a D-06 number; a string under a
// field with no hint stays. The SMTP password of WP Mail SMTP (option
// wp_mail_smtp, field smtp, pass), its mail key, and Jetpack's tokens are
// the plugin cases of AC-08.
func TestAnonymizeEmptiesEveryStringUnderASecretHint(t *testing.T) {
	smtp := func(pass string) string {
		return phpArr([]phpElem{
			{"mail", phpArr([]phpElem{{"mailer", phpStr("smtp")}})},
			{"smtp", phpArr([]phpElem{{"host", phpStr("smtp.kcnry-mail.test")}, {"user", phpStr("kcnry-user")}, {"pass", phpStr(pass)}})},
		})
	}
	jetpack := func(blog, user string) string {
		return phpArr([]phpElem{{"blog_token", phpStr(blog)}, {"user_tokens", "a:1:{i:1;" + phpStr(user) + "}"}})
	}
	apiKey := func(live, test string) string {
		return phpArr([]phpElem{{"live", phpStr(live)}, {"test", phpStr(test)}})
	}
	options := []struct{ key, in, want string }{
		{"wp_mail_smtp", smtp("Scnry-pass-77"), smtp("")},
		{"wp_mail_smtp_mail_key", "Scnry-mail-key-77", ""},
		{"jetpack_private_options", jetpack("Scnry.blog.1", "Scnry.user.1"), jetpack("", "")},
		{"acme_api_key", apiKey("Scnry-live-1", "Scnry-test-1"), apiKey("", "")},
		{"acme_passwords", phpList(phpStr("Scnry-p-1"), phpStr("Scnry-p-2")), phpList(phpStr(""), phpStr(""))},
		{"acme_secret", `{"live":"Scnry-live-2","nested":{"k":"Scnry-live-3"},"list":["Scnry-live-4"],"n":3}`,
			`{"live":"","nested":{"k":""},"list":[""],"n":3}`},
	}
	var optRows []string
	for i, o := range options {
		optRows = append(optRows, fmt.Sprintf("(%d,'%s',%s,'no')", i+1, o.key, sqlStr(o.in)))
	}
	optRows = append(optRows, fmt.Sprintf("(%d,'acme_phone',%s,'no')", len(options)+1, sqlStr(phpList(phpStr("5550100"), phpStr("5550101")))))
	settings := func(tokens ...string) string {
		var vals []string
		for _, tk := range tokens {
			vals = append(vals, phpStr(tk))
		}
		return phpArr([]phpElem{{"label", phpStr("Kcnry label")}, {"tokens", phpList(vals...)}})
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options", optRows...) +
		ddl("wp_acme_mailer", []string{
			"`id` int NOT NULL", "`smtp_pass` varchar(100) NOT NULL", "`api_keys` text NOT NULL", "`settings` text NOT NULL",
		}) +
		insert("wp_acme_mailer", "(1,'Scnry-col-pass',"+sqlStr(phpList(phpStr("Scnry-k-1"), phpStr("Scnry-k-2")))+","+
			sqlStr(settings("Scnry-t-1", "Scnry-t-2"))+")")
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for _, o := range options {
		if opts[o.key] != o.want {
			t.Errorf("option %s = %q, want %q", o.key, opts[o.key], o.want)
		}
	}
	phone := opts["acme_phone"]
	if len(phone) != len(`a:2:{i:0;s:7:"5550100";i:1;s:7:"5550101";}`) || !strings.HasPrefix(phone, `a:2:{i:0;s:7:"`) {
		t.Fatalf("option acme_phone = %q, want a list of two 7-digit strings", phone)
	}
	for i, orig := range []string{"5550100", "5550101"} {
		at := strings.Index(phone, fmt.Sprintf("i:%d;s:7:\"", i))
		if at < 0 {
			t.Errorf("option acme_phone = %q has no element %d", phone, i)
			continue
		}
		v := phone[at+len(`i:0;s:7:"`) : at+len(`i:0;s:7:"`)+7]
		if why := samePhoneForm(v, orig); why != "" {
			t.Errorf("option acme_phone element %d = %q (%s), want a D-06 number of %q", i, v, why, orig)
		}
	}

	rows := rowCells(t, r.stdout, "wp_acme_mailer")
	if len(rows) != 1 || len(rows[0]) != 4 {
		t.Fatalf("wp_acme_mailer: %v, want 1 row of 4 values", rows)
	}
	for _, c := range []struct{ col, got, want string }{
		{"smtp_pass", rows[0][1].val, ""},
		{"api_keys", rows[0][2].val, phpList(phpStr(""), phpStr(""))},
		{"settings", rows[0][3].val, settings("", "")},
	} {
		if c.got != c.want {
			t.Errorf("column %s = %q, want %q", c.col, c.got, c.want)
		}
	}
}

// M-004.AC-04 as M-004 D-32 amends it, and AC-08 (settings kept): a name
// hint applies only when its words end the name, so the plugin settings
// email_type, geo_ip_enabled, woocommerce_email_base_color, and the like
// keep their values, as keys, columns, and serialized fields; names that
// end with a hint (acme_billing_phone, billing_email, client_ip) still
// get its replacement.
func TestAnonymizeKeepsSettingsWhoseNameOnlyStartsWithAHintWord(t *testing.T) {
	order := func(email string) string {
		return phpArr([]phpElem{
			{"enabled", phpStr("yes")}, {"email_type", phpStr("html")}, {"billing_email", phpStr(email)},
		})
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options",
		"(1,'woocommerce_new_order_settings',"+sqlStr(order("Scnry Mario"))+",'yes')",
		"(2,'geo_ip_enabled','1','yes')",
		"(3,'woocommerce_email_base_color','#7f54b3','yes')",
		"(4,'acme_phone_format','national','yes')",
		"(5,'acme_password_strength_meter','on','yes')",
		"(6,'acme_api_key_enabled','yes','yes')",
		"(7,'acme_billing_phone','5550100','yes')") +
		ddl("wp_acme_prefs", []string{
			"`id` int NOT NULL", "`email_type` varchar(20) NOT NULL", "`ip_lookup_enabled` varchar(5) NOT NULL", "`client_ip` varchar(45) NOT NULL",
		}) + insert("wp_acme_prefs", "(1,'html','yes','n/a')")
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for key, want := range map[string]string{
		"geo_ip_enabled": "1", "woocommerce_email_base_color": "#7f54b3", "acme_phone_format": "national",
		"acme_password_strength_meter": "on", "acme_api_key_enabled": "yes",
	} {
		if opts[key] != want {
			t.Errorf("option %s = %q, want %q as it is: no hint ends its name", key, opts[key], want)
		}
	}
	settings := phpStrings(t, opts["woocommerce_new_order_settings"])
	if settings["enabled"] != "yes" || settings["email_type"] != "html" {
		t.Errorf("woocommerce_new_order_settings = %q, want enabled yes and email_type html as they are", opts["woocommerce_new_order_settings"])
	}
	if !reHintEmail[testutil.Realistic].MatchString(settings["billing_email"]) {
		t.Errorf("woocommerce_new_order_settings billing_email = %q, want the email hint's replacement", settings["billing_email"])
	}
	if why := samePhoneForm(opts["acme_billing_phone"], "5550100"); why != "" {
		t.Errorf("option acme_billing_phone = %q (%s), want a D-06 number", opts["acme_billing_phone"], why)
	}
	rows := rowCells(t, r.stdout, "wp_acme_prefs")
	if len(rows) != 1 || rows[0][1].val != "html" || rows[0][2].val != "yes" || !inPrefixes(rows[0][3].val, docPrefixes) {
		t.Errorf("wp_acme_prefs = %v, want email_type html and ip_lookup_enabled yes as they are, client_ip a documentation address", rows)
	}
}

// M-004.AC-06 as M-004 D-33 amends it: with --strict, the hex and bit
// literals of a users column that the pack does not name are emptied,
// as its strings are, so the text of a blob written as hex does not
// reach the output; NULL stays, and the report lists the columns as
// emptied. Without --strict the sweep keeps them as they are (only
// string values are swept).
func TestAnonymizeStrictEmptiesHexAndBitLiteralsOfAnUnnamedColumn(t *testing.T) {
	const text = "kcnry.hex@mail.test"
	table := strings.Replace(stopUsersTable, "  PRIMARY KEY",
		"  `acme_blob` blob,\n  `acme_bits` bit(8) DEFAULT NULL,\n  PRIMARY KEY", 1)
	values := [][2]string{
		{"0x" + hex.EncodeToString([]byte(text)), "b'1010'"},
		{"X'" + hex.EncodeToString([]byte(text+"2")) + "'", "0b0101"},
		{"NULL", "NULL"},
	}
	var rows []string
	for i, v := range values {
		row := strings.Replace(stopUsersRow, "'Rcnry Stop Display');", "'Rcnry Stop Display',"+v[0]+","+v[1]+");", 1)
		rows = append(rows, strings.Replace(row, "(7901,'rcnry_stop_login'", fmt.Sprintf("(%d,'rcnry_stop_%d'", 7901+i, i), 1))
	}
	in := stopHeader + table + strings.Join(rows, "")

	r, rep, _ := anonymizeDump(t, in, "--strict")
	got := rowValues(t, r.stdout, "wp_users")
	if len(got) != 3 {
		t.Fatalf("%d rows in the output, want 3", len(got))
	}
	for i, want := range [][2]string{{"''", "''"}, {"''", "''"}, {"NULL", "NULL"}} {
		if n := len(got[i]); n != 12 || got[i][10] != want[0] || got[i][11] != want[1] {
			t.Errorf("--strict row %d: acme_blob, acme_bits = %q; want %s, %s", i+1, got[i][min(10, n):], want[0], want[1])
		}
	}
	upper := bytes.ToUpper(r.stdout)
	for _, s := range []string{text, text + "2"} {
		if bytes.Contains(upper, bytes.ToUpper([]byte(hex.EncodeToString([]byte(s))))) {
			t.Errorf("--strict: the hex of %q is in the output", s)
		}
	}
	if len(rep.UsersTables) != 1 || !slices.Contains(rep.UsersTables[0].Emptied, "acme_blob") ||
		!slices.Contains(rep.UsersTables[0].Emptied, "acme_bits") {
		t.Errorf("--strict users_tables = %+v, want acme_blob and acme_bits emptied", rep.UsersTables)
	}

	r, _, _ = anonymizeDump(t, in)
	got = rowValues(t, r.stdout, "wp_users")
	if len(got) != 3 {
		t.Fatalf("default mode: %d rows in the output, want 3", len(got))
	}
	for i, v := range values {
		if len(got[i]) != 12 || got[i][10] != v[0] || got[i][11] != v[1] {
			t.Errorf("default mode row %d: acme_blob, acme_bits = %q; want %s, %s as they are", i+1, got[i][min(10, len(got[i])):], v[0], v[1])
		}
	}
}
