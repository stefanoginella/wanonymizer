package main_test

import (
	"strings"
	"testing"
)

// The live site shows the name of an author and the biography, and the copy
// has the same rows with invented words. So a reader of the copy can put the
// old and the new words next to each other. None of the pairs may turn a post
// password back. No text of the posts has a name, so the replacement of known
// values inside texts (M-005) changes nothing here.
//
// Risk: a replacement can be turned back. M-004.AC-01 (F-10)
func TestPostPasswordCannotBeReadWithTheWordsOfPublicNames(t *testing.T) {
	const name, biography = "Bozena Kolar", "Cooks povidlo in a small village."
	for _, password := range []string{"Kolar", "kolar-bozena", "Povidlo"} {
		t.Run(password, func(t *testing.T) {
			copied, _ := anonymize(t, dumpStart+
				createUsers("wp_users")+insertUsers("wp_users", user{"editor", "editor", "editor@post.test", "", name})+
				createCore("usermeta", "wp_usermeta")+insertCore("usermeta", "wp_usermeta", meta("description", biography))+
				createCore("posts", "wp_posts")+insertCore("posts", "wp_posts", rowOf{"post_password": password})+dumpEnd)

			p := person{}
			for _, kind := range []string{"users", "usermeta", "posts"} {
				p.add(t, copied, kind, nil)
			}
			if p["post_password"] == "" {
				t.Fatal("the post is not protected any more")
			}
			known := map[string]string{} // the old word of each new one
			for public, invented := range map[string]string{name: p["display_name"], biography: p["description"]} {
				old, now := strings.Fields(strings.Trim(public, ".")), strings.Fields(strings.Trim(invented, "."))
				for i := range old {
					known[strings.ToLower(now[i])] = strings.ToLower(old[i])
				}
			}
			words := strings.Split(strings.ToLower(p["post_password"]), "-")
			for i, word := range words {
				words[i] = known[word]
			}
			if found := strings.Join(words, "-"); found == strings.ToLower(password) {
				t.Errorf("the copy has display_name %q and post_password %q, so the password is %q",
					p["display_name"], p["post_password"], found)
			}
		})
	}
}
