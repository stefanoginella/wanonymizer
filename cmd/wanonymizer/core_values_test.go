package main_test

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The forms of an invented word, with small letters and as a name.
const (
	smallWord  = `[a-z]{6,}`
	nameWord   = `[A-Z][a-z]{5,}`
	serverName = `[a-z]{6,}\.example\.com`
)

// These two stand in the place of a form.
const (
	nothing = ""             // the value is empty
	gone    = "the row goes" // and is not in the output
)

// A coreCase is one entry of the table "What changes" of the spec: a row of
// a core table, one of its columns, and the form of the new value.
type coreCase struct {
	kind   string
	row    rowOf
	column string
	form   string
}

func (c coreCase) name() string {
	for _, key := range []string{"option_name", "meta_key"} {
		if name := c.row[key]; name != "" {
			return c.kind + " " + name
		}
	}
	return c.kind + "." + c.column + " " + c.row["post_type"]
}

func userField(key, value, form string) coreCase {
	return coreCase{"usermeta", meta(key, value), "meta_value", form}
}

func postField(key, value, form string) coreCase {
	return coreCase{"postmeta", meta(key, value), "meta_value", form}
}

func setting(name, value, form string) coreCase {
	return coreCase{"options", option(name, value), "option_value", form}
}

func column(kind, column, value, form string) coreCase {
	return coreCase{kind, rowOf{column: value}, column, form}
}

// request is a row of a person who asked for their data. The person of this
// row has another email than those of the other rows.
func request(column, value, form string) coreCase {
	row := rowOf{"post_type": "user_request", "post_title": "svatava@post.test", "post_name": "export_personal_data"}
	row[column] = value
	return coreCase{"posts", row, column, form}
}

// The users table is in TestSevenColumnsOfEachUserAreChangedInEachDump, and
// the inner parts of the media data and of the RSS widget are in
// serialized_values_test.go.
func coreCases() []coreCase {
	const feedURL = "https://news.test/feed?token=abc123"
	feed := php("title", "News", "url", feedURL, "link", "https://news.test/", "items", 10,
		"error", "A feed could not be found at `"+feedURL+"`. Empty body.")
	const newFeed = `a:5:\{s:5:"title";s:4:"News";` +
		`s:3:"url";s:\d+:"https://` + serverName + `/` + smallWord + `\?` + smallWord + `=` + smallWord + `\d{3}";` +
		`s:4:"link";s:\d+:"https://` + serverName + `/[a-z]*";s:5:"items";i:10;s:5:"error";s:0:"";\}`
	cases := []coreCase{
		userField("first_name", "Vlasta", nameWord),
		userField("last_name", "Odehnal-Nová", nameWord+"-"+nameWord),
		userField("nickname", "vlasta77", smallWord+`\d\d`),
		userField("description", "Grows roses &amp; writes, since 2009.",
			nameWord+" "+smallWord+" &amp; "+smallWord+", "+smallWord+` \d{4}\.`),
		userField("wporg_favorites", "vlasta", nothing),
		userField("aim", "vlasta.aim", nothing),
		userField("icq", "123-456-789", nothing),
		userField("jabber", "vlasta@chat.test", nothing),
		userField("msn", "vlasta@msn.test", nothing),
		userField("yim", "vlasta_yim", nothing),
		userField("session_tokens", string(php("made-up-token", php("ip", "203.0.113.61"))), gone),
		userField("_application_passwords", string(php(0, php("name", "Phone of Vlasta"))), gone),
		userField("_new_email", string(php("newemail", "vlasta.neu@post.test")), gone),
		userField("community-events-location", string(php("description", "Kocourkov")), gone),

		column("comments", "comment_author", "Bozena 'Bo' Kolar", nameWord+" '[A-Z][a-z]{5,}' "+nameWord),
		column("comments", "comment_author_email", "bozena.kolar2@post.test", smallWord+`\.`+smallWord+`\d@example\.com`),
		column("comments", "comment_author_url", "https://bozena-kolar.test/o-mne?strana=2",
			"https://"+serverName+"/[a-z]-"+smallWord+`\?`+smallWord+`=\d`),
		column("comments", "comment_author_IP", "203.0.113.5", `2[45]\d\.\d{1,3}\.\d{1,3}\.\d{1,3}`),
		column("comments", "comment_agent", "Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0", "Firefox, Linux"),

		request("post_title", "bozena@post.test", smallWord+`@example\.com`),
		request("post_password", "$generic$made-up-confirm-key", nothing),
		request("post_content", `{"name":"Bozena Kolar"}`, nothing),

		postField("_export_data_raw", string(php("about", "Bozena Kolar")), gone),
		postField("_export_data_grouped", string(php("about", "Bozena Kolar")), gone),
		postField("_export_file_name", "wp-personal-data-file-made-up.zip", gone),
		postField("_export_file_path", "/var/www/exports/made-up.zip", gone),
		postField("_export_file_url", "https://news.test/exports/made-up.zip", gone),

		column("links", "link_name", "Photos of Bozena", nameWord+" "+smallWord+" "+nameWord),
		column("links", "link_description", "Bozena, 3. floor", nameWord+`, \d\. `+smallWord),
		column("links", "link_url", "https://bozena-kolar.test/fotky", "https://"+serverName+"/"+smallWord),
		column("links", "link_image", "https://bozena-kolar.test/portret.jpg", "https://"+serverName+"/"+smallWord+`\.`+smallWord),
		column("links", "link_rss", "http://bozena-kolar.test/feed/", "http://"+serverName+"/"+smallWord+"/"),
		column("links", "link_notes", "Phone: (212) 555-0142", nothing),

		setting("admin_email", "verwaltung@post.test", smallWord+`@example\.com`),
		setting("new_admin_email", "vorstand@post.test", smallWord+`@example\.com`),
		setting("mailserver_login", "posteingang", smallWord),
		setting("widget_rss", string(php(2, feed)), `a:1:\{i:2;`+newFeed+`\}`),
		setting("dashboard_widget_options", string(php("dashboard_recent_comments", php("items", 5), "dashboard_primary", feed)),
			`a:2:\{s:25:"dashboard_recent_comments";a:1:\{s:5:"items";i:5;\}s:17:"dashboard_primary";`+newFeed+`\}`),
		setting("connectors_mail_service_made_up_application_password",
			string(php("username", "vlasta.made-up", "password", "made upxx pass word")),
			`a:2:\{s:8:"username";s:0:"";s:8:"password";s:0:"";\}`),
		setting("adminhash", string(php("newemail", "vorstand@post.test")), gone),
		setting("recovery_keys", string(php("made-up-token", php("hashed_key", "made-up-hash"))), gone),
		setting("ftp_credentials", string(php("hostname", "ftp.post.test", "username", "vlasta")), gone),
		setting("auto_core_update_notified", string(php("email", "vorstand@post.test")), gone),
		setting("auto_core_update_failed", string(php("error_data", "/home/vlasta/www")), gone),
		setting("plugins_delete_result_7", "/home/vlasta/www", gone),
		setting("made-up-session_paused_extensions", string(php("plugin", "/home/vlasta/www")), gone),
		setting("recently_edited", string(php(0, "/home/vlasta/www/wp-content/themes/acme/style.css")), gone),
		setting("_transient_acme_feed", "a cached text of Vlasta", gone),
		setting("_transient_timeout_acme_feed", "1700000000", gone),
		setting("_site_transient_community-events-57cf", string(php("ip", "203.0.113.61")), gone),
		setting("_site_transient_timeout_community-events-57cf", "1700000000", gone),
	}
	// The new password tells nothing about the old one: no sign, no digit, no
	// capital letter, no length, and not that it was an email (D-18).
	for _, value := range []string{"Kirsch-Tor-58", "!#%&/()=7", "x7#Kp!2$", "Jo", "vlasta@post.test"} {
		cases = append(cases, column("posts", "post_password", value, `[a-z]{12}`))
	}
	for _, name := range []string{
		"auth_key", "auth_salt", "secure_auth_key", "secure_auth_salt", "logged_in_key", "logged_in_salt", "nonce_key",
		"nonce_salt", "secret_key", "recovery_mode_auth_key", "recovery_mode_auth_salt", "mailserver_pass",
		"connectors_ai_openai_api_key", "connectors_made_up_service_api_key", "wordpress_api_key",
	} {
		cases = append(cases, setting(name, "made-up 'secret' of "+name, nothing))
	}
	for _, name := range []string{"moderation_keys", "disallowed_keys"} {
		cases = append(cases, setting(name, "casino\ntroll@post.test\n203.0.113.97", nothing))
	}
	return cases
}

// inTables writes the rows of all cases into tables with these names, each in
// an INSERT of its table. The name of a table has a %s for its kind.
func inTables(cases []coreCase, name string) string {
	var dump strings.Builder
	for _, kind := range kindsOf(cases) {
		var rows []rowOf
		for _, c := range cases {
			if c.kind == kind {
				rows = append(rows, c.row)
			}
		}
		table := fmt.Sprintf(name, kind)
		dump.WriteString(createCore(kind, table) + insertCore(kind, table, rows...))
	}
	return dump.String()
}

func kindsOf(cases []coreCase) []string {
	var kinds []string
	for _, c := range cases {
		if !slices.Contains(kinds, c.kind) {
			kinds = append(kinds, c.kind)
		}
	}
	return kinds
}

// The same tables stand three times in the dump: with the usual prefix, with
// another prefix, and as a backup copy with another end of the name.
//
// M-004.AC-01
func TestEachEntryOfTheSpecIsInventedEmptiedOrRemovedInATableWithAnyName(t *testing.T) {
	cases := coreCases()
	names := []string{"wp_%s", "shop7_%s", "wp_%s_old"}
	var tables []string
	for _, name := range names {
		tables = append(tables, inTables(cases, name))
	}
	dump := withUsers(tables...)

	copied, _ := anonymize(t, dump)

	after := map[string]*table{}
	for _, table := range tablesIn(t, copied) {
		after[table.name] = table
	}
	for _, name := range names {
		rows := map[string]int{} // by kind
		for _, c := range cases {
			rows[c.kind]++
			id := strconv.Itoa(rows[c.kind])
			t.Run(fmt.Sprintf(name, c.name()), func(t *testing.T) {
				c.check(t, after[fmt.Sprintf(name, c.kind)], id)
			})
		}
	}
}

// check looks at the row with this ID in the output.
func (c coreCase) check(t *testing.T, table *table, id string) {
	t.Helper()
	first := coreColumns[c.kind][0].name
	i := slices.IndexFunc(table.rows, func(row map[string]cell) bool { return row[first].raw == id })
	if c.form == gone {
		if i >= 0 {
			t.Errorf("the row is still there: %v", table.rows[i])
		}
		return
	}
	if i < 0 {
		t.Fatal("the output has no such row")
	}
	old, got := c.row[c.column], table.rows[i][c.column].value(t)
	if !regexp.MustCompile("^" + c.form + "$").MatchString(got) {
		t.Errorf("%q became %q, want the form %s", old, got, c.form)
	} else if got == old && c.form != nothing { // Some old values already have the wanted form, such as Vlasta.
		t.Errorf("%q stays, want another value", old)
	}
}

// WordPress makes the column longer than the new word. Here it is shorter, and
// then the word fills it.
//
// M-004.AC-01 (D-18)
func TestPostPasswordInAShortColumnBecomesAShorterWord(t *testing.T) {
	var cases []coreCase
	for _, value := range []string{"!#%&/()=7", "x7#Kp!2$", "Jo"} {
		cases = append(cases, column("posts", "post_password", value, `[a-z]{10}`))
	}
	posts := strings.Replace(inTables(cases, "wp_%s"), "`post_password` varchar(255)", "`post_password` varchar(10)", 1)

	copied, _ := anonymize(t, withUsers(posts))

	after := tablesIn(t, copied)[1]
	for i, c := range cases {
		t.Run(c.row[c.column], func(t *testing.T) {
			c.check(t, after, strconv.Itoa(i+1))
		})
	}
}

// M-004.AC-01
func TestEachEntryOfTheSpecIsChangedInEachDump(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, f.path)

			copied, _ := anonymize(t, dump)

			if checkCore(t, dump, copied) == 0 {
				t.Error("the run changed nothing")
			}
		})
	}
}

// M-004.AC-01
func TestEmptyValueAndNullStayAsTheyAre(t *testing.T) {
	var cases []coreCase
	for _, c := range coreCases() {
		if c.form == gone {
			continue
		}
		for _, value := range []string{"", sql + "NULL"} {
			row := maps.Clone(c.row)
			row[c.column] = value
			cases = append(cases, coreCase{c.kind, row, c.column, nothing})
		}
	}
	dump := withUsers(inTables(cases, "wp_%s"))

	copied, _ := anonymize(t, dump)

	checkCore(t, dump, copied) // the other values of these rows
	after := tablesIn(t, copied)
	for i, table := range tablesIn(t, dump) {
		if len(after[i].rows) != len(table.rows) {
			t.Fatalf("%s has %d rows, want %d", table.name, len(after[i].rows), len(table.rows))
		}
		for n, row := range table.rows {
			for column, old := range row {
				if got := after[i].rows[n][column].raw; (old.raw == "''" || old.raw == "NULL") && got != old.raw {
					t.Errorf("%s, row %d, %s: %s became %s", table.name, n+1, column, old.raw, got)
				}
			}
		}
	}
}

// changedOfUsers is the number of changed values in the users table of
// withUsers. One user has no web address.
const changedOfUsers = 13

// A database finds a name in any letter case. Some tools write the name in
// hex, or with a character set before it.
//
// M-004.AC-01
func TestKeyIsFoundInEachWrittenFormAndLetterCase(t *testing.T) {
	key := func(written string) rowOf { return rowOf{"meta_key": sql + written, "meta_value": "Vlasta"} }
	dump := withUsers(
		createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta",
			meta("First_Name", "Vlasta"), key("0x66697273745f6e616d65"), key("X'66697273745f6e616d65'"),
			key("_utf8mb4 'first_name'"), meta("SESSION_TOKENS", "made-up"), key("0x73657373696f6e5f746f6b656e73")),
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			option("Auth_Key", "made-up"), option("_Transient_Acme", "made-up"), option("Connectors_AI_X_Api_Key", "made-up")),
	)

	copied, _ := anonymize(t, dump)

	if got := checkCore(t, dump, copied) - changedOfUsers; got != 6 {
		t.Errorf("the run changed %d values, want 6", got)
	}
	checkRest(t, dump, copied)
}

// The names of the columns decide, also when the INSERT has them in another
// order, or leaves some out.
//
// M-004.AC-01
func TestInsertWithItsColumnsInAnotherOrderIsChanged(t *testing.T) {
	dump := withUsers(
		createCore("usermeta", "wp_usermeta"),
		"INSERT INTO `wp_usermeta` (`meta_value`, `user_id`, `meta_key`) VALUES ('Vlasta',1,'first_name'),('made-up',1,'session_tokens'),('light',1,'admin_color');\n",
		createCore("comments", "wp_comments"),
		"INSERT INTO `wp_comments` (`comment_author_IP`, `comment_content`, `comment_author`) VALUES ('203.0.113.5','A text.','Bozena Kolar');\n",
		createCore("posts", "wp_posts"),
		"INSERT INTO `wp_posts` (`post_type`, `post_title`, `ID`) VALUES ('user_request','bozena@post.test',1),('post','A text for bozena@post.test',2);\n",
	)

	copied, _ := anonymize(t, dump)

	if got := checkCore(t, dump, copied) - changedOfUsers; got != 4 {
		t.Errorf("the run changed %d values, want 4", got)
	}
	checkRest(t, dump, copied)
}

// Without the key, nobody knows which rule a value has.
//
// M-004.AC-01
func TestInsertWithoutTheColumnThatDecidesStopsTheRun(t *testing.T) {
	cases := []struct{ name, kind, insert string }{
		{"key of a user field", "usermeta", "(`user_id`, `meta_value`) VALUES (1,'Vlasta')"},
		{"key of a post field", "postmeta", "(`post_id`, `meta_value`) VALUES (1,'Vlasta')"},
		{"name of an option", "options", "(`option_value`, `autoload`) VALUES ('Vlasta','on')"},
		{"type of a post", "posts", "(`ID`, `post_title`) VALUES (1,'bozena@post.test')"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start := strings.TrimSuffix(smallDump, dumpEnd) + createCore(c.kind, "wp_"+c.kind)

			checkStops(t, start+"INSERT INTO `wp_"+c.kind+"` "+c.insert+";\n"+dumpEnd,
				fmt.Sprintf("line %d: a row does not name its key", strings.Count(start, "\n")+1))
		})
	}
}

// The column holds 255 bytes, and has no number after its type. So many
// short words would become longer, because an invented word has six letters.
//
// M-004.AC-01
func TestLongNameOfACommenterFitsIntoItsColumn(t *testing.T) {
	dump := withUsers(createCore("comments", "wp_comments"), insertCore("comments", "wp_comments",
		rowOf{"comment_author": strings.TrimSpace(strings.Repeat("Bo ", 85))},
		rowOf{"comment_author": strings.Repeat("ž", 127)}))

	copied, _ := anonymize(t, dump)

	checkCore(t, dump, copied)
}
