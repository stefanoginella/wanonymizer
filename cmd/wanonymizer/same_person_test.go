package main_test

import (
	"strings"
	"testing"
)

// A person is the new values of one person, by the column or the key.
type person map[string]string

// add reads the rows of all tables of this kind that have these values. A
// later row replaces the values of an earlier one.
func (p person) add(t *testing.T, text, kind string, where map[string]string) {
	t.Helper()
	found := 0
	for _, table := range tablesIn(t, text) {
		core := coreTableOf(table.columns)
		if core == nil || core.name != kind {
			continue
		}
		for _, row := range table.rows {
			fits := true
			for column, value := range where {
				fits = fits && row[column].value(t) == value
			}
			if !fits {
				continue
			}
			found++
			for column, c := range row {
				name := column
				if core.key != "" && column == core.value {
					name = row[core.key].value(t)
				}
				p[name] = c.value(t)
			}
		}
	}
	if found == 0 {
		t.Fatalf("the output has no row of %s with %v", kind, where)
	}
}

func checkSame(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

// The users 1 to 4 have their first and last name as the display name, the
// user 6 has them in the other order, and the users 2 and 3 wrote a comment.
// The user 5 asked for a copy of their data.
//
// M-004.AC-03
func TestDataOfOnePersonFitsTogetherInTheCoreSite(t *testing.T) {
	for _, name := range []string{"mysql-mysqldump", "latin1-phpmyadmin"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			copied, _ := anonymize(t, readDump(t, export(name)))

			for _, id := range []string{"1", "2", "3", "4", "6"} {
				user := person{}
				user.add(t, copied, "users", map[string]string{"ID": id})
				user.add(t, copied, "usermeta", map[string]string{"user_id": id})
				want := user["first_name"] + " " + user["last_name"]
				if id == "6" {
					want = user["last_name"] + " " + user["first_name"]
				}
				checkSame(t, "display_name of the user "+id, user["display_name"], want)
			}
			for user, comment := range map[string]string{"2": "6", "3": "7"} {
				p := person{}
				p.add(t, copied, "users", map[string]string{"ID": user})
				p.add(t, copied, "comments", map[string]string{"comment_ID": comment})
				checkSame(t, "comment_author of the user "+user, p["comment_author"], p["display_name"])
				checkSame(t, "comment_author_email of the user "+user, p["comment_author_email"], p["user_email"])
				checkSame(t, "comment_author_url of the user "+user, p["comment_author_url"], p["user_url"])
			}
			p := person{}
			p.add(t, copied, "users", map[string]string{"ID": "5"})
			p.add(t, copied, "posts", map[string]string{"post_type": "user_request", "post_name": "export_personal_data"})
			checkSame(t, "post_title of the request", p["post_title"], p["user_email"])
		})
	}
}

// The core site has no person in so many places.
//
// M-004.AC-03
func TestSameValueGetsTheSameReplacementInEachTable(t *testing.T) {
	const mail, page, computer = "bozena@post.test", "https://bozena.test/o-mne", "203.0.113.5"
	comment := rowOf{"comment_author": "Bozena Kolar", "comment_author_email": mail, "comment_author_url": page, "comment_author_IP": computer}
	dump := dumpStart +
		createCore("comments", "wp_comments_old") + insertCore("comments", "wp_comments_old", comment) +
		createCore("options", "wp_options") + insertCore("options", "wp_options", option("admin_email", mail),
		option("new_admin_email", mail), option("mailserver_login", mail), option("widget_rss", string(php(2, php("url", page))))) +
		createCore("posts", "wp_posts") + insertCore("posts", "wp_posts", rowOf{"post_type": "user_request", "post_title": mail}) +
		createCore("links", "wp_links") + insertCore("links", "wp_links", rowOf{"link_name": "Kolar Bozena", "link_url": page}) +
		createCore("usermeta", "wp_usermeta") + insertCore("usermeta", "wp_usermeta",
		meta("first_name", "Bozena"), meta("last_name", "Kolar"), meta("nickname", "bozena"), meta("description", "KOLAR")) +
		createUsers("wp_users") + insertUsers("wp_users", user{"bozena", "bozena", mail, page, "Bozena Kolar"}) +
		createCore("comments", "wp_comments") + insertCore("comments", "wp_comments", comment) + dumpEnd

	copied, _ := anonymize(t, dump)

	p := person{}
	for _, kind := range []string{"options", "posts", "links", "usermeta", "users", "comments"} {
		p.add(t, copied, kind, nil)
	}
	first, last := p["first_name"], p["last_name"]
	checkSame(t, "display_name", p["display_name"], first+" "+last)
	checkSame(t, "comment_author", p["comment_author"], first+" "+last)
	checkSame(t, "link_name", p["link_name"], last+" "+first)
	checkSame(t, "nickname", p["nickname"], strings.ToLower(first))
	checkSame(t, "description", p["description"], strings.ToUpper(last))
	checkSame(t, "user_login", p["user_login"], strings.ToLower(first))
	for _, column := range []string{"admin_email", "new_admin_email", "mailserver_login", "post_title", "comment_author_email"} {
		checkSame(t, column, p[column], p["user_email"])
	}
	for _, column := range []string{"link_url", "comment_author_url"} {
		checkSame(t, column, p[column], p["user_url"])
	}
	leaves, err := leavesOf(p["widget_rss"], false)
	if err != nil {
		t.Fatal(err)
	}
	checkSame(t, "url in widget_rss", leaves[0].text, p["user_url"])
	old := person{}
	old.add(t, strings.Replace(copied, "INSERT INTO `wp_comments` ", "-- ", 1), "comments", nil)
	for column := range comment {
		checkSame(t, column+" in wp_comments_old", old[column], p[column])
	}
	if p["comment_author_IP"] == computer || p["user_email"] == mail {
		t.Error("the run did not change the values")
	}
}
