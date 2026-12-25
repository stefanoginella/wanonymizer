package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-021.AC-03: a swept value that equals the user_nicename of a user as
// a whole, in any case, holds the new slug of that user's row in
// wp_users: in a column and a key without a rule, and in a string of a
// serialized and of a JSON value, before and after the users table in
// the dump. The slugs are made from the email address and differ from
// the logins. A longer text that holds a slug stays, and so do the
// address of a page (post_name of wp_posts) and of a category (slug of
// wp_terms) with the same text.
func TestAnonymizeReplacesTheSlugOfAUserInASweptValue(t *testing.T) {
	users := []sweptUser{sweptAda, sweptBea}
	const longer = "Kcnry link /author/rcnry-ada-mail-test/ here"
	data := func(slug string) string {
		return phpArr([]phpElem{{"profile", phpStr(slug)}, {"count", "i:3;"}, {"list", phpList(phpStr(slug), phpStr("kcnry"))}})
	}
	doc := func(slug string) string {
		return `{"profile":"` + slug + `","count":3,"list":["` + slug + `","kcnry"]}`
	}

	table := func(name string) string {
		var rows []string
		for i, u := range users {
			for j, slug := range []string{u.nicename, strings.ToUpper(u.nicename)} {
				rows = append(rows, fmt.Sprintf("(%d,%s,%s,%s,%s)", 2*i+j+1, sqlStr(slug), sqlStr(data(slug)), sqlStr(doc(slug)), sqlStr(longer)))
			}
		}
		return ddl(name, []string{
			"`id` int NOT NULL", "`profile` varchar(200) NOT NULL", "`data` longtext NOT NULL", "`doc` longtext NOT NULL", "`note` text NOT NULL",
		}) + insert(name, rows...)
	}
	posts := make([]string, len(users))
	terms := make([]string, len(users))
	for i, u := range users {
		posts[i] = strings.Replace(postRow(i+1, "'Kcnry content'", "'Kcnry title'"), fmt.Sprintf("'kcnry-post-%d'", i+1), sqlStr(u.nicename), 1)
		terms[i] = fmt.Sprintf("(%d,'Kcnry term',%s,0)", i+1, sqlStr(u.nicename))
	}
	in := stopHeader + table("wp_acme_before") +
		optionsDDL("wp_options") + insert("wp_options",
		"(1,'acme_profile',"+sqlStr(sweptAda.nicename)+",'no')", "(2,'acme_profile_b',"+sqlStr(sweptBea.nicename)+",'no')") +
		postsDDL + insert("wp_posts", posts...) +
		ddl("wp_terms", []string{
			"`term_id` bigint unsigned NOT NULL AUTO_INCREMENT", "`name` varchar(200) NOT NULL DEFAULT ''",
			"`slug` varchar(200) NOT NULL DEFAULT ''", "`term_group` bigint NOT NULL DEFAULT '0'",
		}) + insert("wp_terms", terms...) +
		stopUsersTable + usersInsert(users...) + table("wp_acme_visits")

	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, styleFlag(style)...)
			got := newUsers(t, r.stdout, users...)
			for _, name := range []string{"wp_acme_before", "wp_acme_visits"} {
				rows := rowCells(t, r.stdout, name)
				if len(rows) != 2*len(users) {
					t.Fatalf("%s: %d rows, want %d", name, len(rows), 2*len(users))
				}
				for i, row := range rows {
					slug := got[i/2].nicename
					if row[1].val != slug || row[2].val != data(slug) {
						t.Errorf("%s row %d: profile %q, data %q; want the user's new slug %q in both", name, i+1, row[1].val, row[2].val, slug)
					}
					if !json.Valid([]byte(row[3].val)) || row[3].val != doc(slug) {
						t.Errorf("%s row %d: doc %q, want %q", name, i+1, row[3].val, doc(slug))
					}
					if row[4].val != longer {
						t.Errorf("%s row %d: note %q, want the longer text as it is", name, i+1, row[4].val)
					}
				}
			}
			opts := keyValues(t, r.stdout, "wp_options", 1, 2)
			if opts["acme_profile"] != got[0].nicename || opts["acme_profile_b"] != got[1].nicename {
				t.Errorf("keys acme_profile = %q, acme_profile_b = %q; want the new slugs %q and %q",
					opts["acme_profile"], opts["acme_profile_b"], got[0].nicename, got[1].nicename)
			}
			outPosts, outTerms := rowCells(t, r.stdout, "wp_posts"), rowCells(t, r.stdout, "wp_terms")
			if len(outPosts) != len(users) || len(outTerms) != len(users) {
				t.Fatalf("%d posts and %d terms, want %d of each", len(outPosts), len(outTerms), len(users))
			}
			for i, u := range users {
				if outPosts[i][11].val != u.nicename || outTerms[i][2].val != u.nicename {
					t.Errorf("post_name %q, slug of wp_terms %q; want %q as it is", outPosts[i][11].val, outTerms[i][2].val, u.nicename)
				}
			}
		})
	}
}
