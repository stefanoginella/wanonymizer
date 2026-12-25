package main

import (
	"strings"
	"testing"
)

// Q-021.AC-03 (Q-021 F-11, D-12): inside a swept value, the address of a
// page under post_name stays when it equals the slug of a user, as in
// wp_posts, and a field named slug gets the user's new slug. A login
// under post_name still gets the user's new login.
func TestAnonymizeKeepsAPageAddressInsideSweptValues(t *testing.T) {
	nice := sweptAda.nicename
	php := func(slug, login string) string {
		return phpArr([]phpElem{{"post_name", phpStr(nice)}, {"slug", phpStr(slug)}, {"other", phpArr([]phpElem{{"post_name", phpStr(login)}})}})
	}
	doc := func(slug, login string) string {
		return `{"post_name":"` + nice + `","slug":"` + slug + `","other":{"post_name":"` + login + `"}}`
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options",
		"(1,'acme_post',"+sqlStr(php(nice, sweptAda.login))+",'no')", "(2,'acme_doc',"+sqlStr(doc(nice, sweptAda.login))+",'no')",
		"(3,'post_name',"+sqlStr(nice)+",'no')", "(4,'acme_post_name_old',"+sqlStr(nice)+",'no')") +
		postsDDL + insert("wp_posts", strings.Replace(postRow(1, "'Kcnry content'", "'Kcnry title'"), "'kcnry-post-1'", sqlStr(nice), 1)) +
		stopUsersTable + usersInsert(sweptAda)
	r, _, _ := anonymizeDump(t, in)
	if got := rowCells(t, r.stdout, "wp_posts")[0][11].val; got != nice {
		t.Errorf("wp_posts.post_name = %q, want %q", got, nice)
	}
	n := newUsers(t, r.stdout, sweptAda)[0]
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for key, want := range map[string]string{
		"acme_post": php(n.nicename, n.login), "acme_doc": doc(n.nicename, n.login),
		"post_name": nice, "acme_post_name_old": n.nicename,
	} {
		if opts[key] != want {
			t.Errorf("%s = %q, want %q", key, opts[key], want)
		}
	}
}
