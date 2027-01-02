package main_test

import (
	"fmt"
	"regexp"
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

// For any other value, signs are only the form. But here they are the whole
// secret, also when they are written as codes. An emoji counts as a letter,
// so it keeps its place.
//
// M-004.AC-01 (F-48)
func TestPostPasswordWithoutALetterOrADigitBecomesAnInventedWord(t *testing.T) {
	passwords := []string{"!!!", "!!!!", "-_-", " ", "%21", "&amp;", "🔑", "🔑!"}
	rows := []rowOf{{"post_password": ""}}
	for _, password := range passwords {
		rows = append(rows, rowOf{"post_password": password})
	}
	for limit, form := range map[int]string{255: "[a-z]{6,}", 5: "[a-z]{1,5}"} {
		t.Run(fmt.Sprintf("column of %d characters", limit), func(t *testing.T) {
			posts := strings.Replace(createCore("posts", "wp_posts"), "`post_password` varchar(255)", fmt.Sprintf("`post_password` varchar(%d)", limit), 1)

			copied, _ := anonymize(t, withUsers(posts, insertCore("posts", "wp_posts", rows...)))

			after := tablesIn(t, copied)[1].rows
			if got := after[0]["post_password"].value(t); got != "" {
				t.Errorf("the empty password became %q", got)
			}
			first := map[string]string{} // the password of each new one
			for i, password := range passwords {
				got := after[i+1]["post_password"].value(t)
				want := form
				if signs, ok := strings.CutPrefix(password, "🔑"); ok {
					want = "[a-z]" + signs
				}
				if !regexp.MustCompile("^" + want + "$").MatchString(got) {
					t.Errorf("%q became %q, want the form %s", password, got, want)
				}
				if other, ok := first[got]; ok {
					t.Errorf("%q and %q both became %q", other, password, got)
				}
				first[got] = password
			}
		})
	}
}
