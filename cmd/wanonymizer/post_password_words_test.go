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
			for public, invented := range map[string]string{name: p["display_name"], biography: p["description"]} {
				old := strings.Fields(strings.Trim(public, "."))
				for i, word := range strings.Fields(strings.Trim(invented, ".")) {
					if len(word) > 1 && strings.Contains(p["post_password"], strings.ToLower(word)) {
						t.Errorf("the copy has post_password %q and %q for the public text %q, so the password holds %q",
							p["post_password"], invented, public, old[i])
					}
				}
			}
		})
	}
}

// For any other value, signs are only the form. But here they are the whole
// secret, also when they are written as codes.
//
// M-004.AC-01 (F-48)
func TestPostPasswordWithoutALetterOrADigitBecomesAnInventedWord(t *testing.T) {
	passwords := []string{"!!!", "!!!!", "-_-", " ", "%21", "&amp;", "🔑", "🔑!"}
	rows := []rowOf{{"post_password": ""}}
	for _, password := range passwords {
		rows = append(rows, rowOf{"post_password": password})
	}
	for limit, letters := range map[int]int{255: 12, 5: 5} {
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
				if !regexp.MustCompile(fmt.Sprintf("^[a-z]{%d}$", letters)).MatchString(got) {
					t.Errorf("%q became %q, want %d small letters", password, got, letters)
				}
				if other, ok := first[got]; ok {
					t.Errorf("%q and %q both became %q", other, password, got)
				}
				first[got] = password
			}
		})
	}
}
