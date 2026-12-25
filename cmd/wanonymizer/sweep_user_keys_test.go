package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// keyShape is a serialized or JSON value that holds key as a key, with
// elements in it, before it, and after it that stay.
type keyShape struct {
	name string
	of   func(key string) string
	// under is of inside one more level whose key is outer.
	under func(outer, key string) string
}

var keyShapes = func() []keyShape {
	elems := func(key string) []phpElem {
		return []phpElem{
			{"kcnry_first", "i:1;"},
			{key, phpArr([]phpElem{{"count", "i:3;"}, {"note", phpStr("Kcnry note")}})},
			{"kcnry_last", phpStr("Kcnry end")},
		}
	}
	object := func(key string) string {
		return `{"kcnry_first":1,"` + key + `":{"count":3,"note":"Kcnry note"},"kcnry_last":"Kcnry end"}`
	}
	return []keyShape{
		{"serialized array", func(k string) string { return phpArr(elems(k)) },
			func(o, k string) string { return phpArr([]phpElem{{o, phpArr(elems(k))}, {"kcnry", "b:1;"}}) }},
		{"serialized object", func(k string) string { return phpStdClass(elems(k)) },
			func(o, k string) string { return phpStdClass([]phpElem{{o, phpStdClass(elems(k))}, {"kcnry", "b:1;"}}) }},
		{"JSON object", object,
			func(o, k string) string { return `{"` + o + `":` + object(k) + `,"kcnry":true}` }},
	}
}()

// sameKeyedValue fails when got is not want: the same bytes for a
// serialized value, which its s: lengths are a part of, and the same
// tokens in the same order for JSON.
func sameKeyedValue(t *testing.T, where, got, want string) {
	t.Helper()
	if !strings.HasPrefix(want, "{") {
		if got != want {
			t.Errorf("%s = %q, want %q", where, got, want)
		}
		return
	}
	if diffs := compareJSON(want, got, func(string) bool { return false }); len(diffs) > 0 {
		t.Errorf("%s = %q, want %q: %s", where, got, want, strings.Join(diffs, "; "))
	}
}

// keyedOption is an option of a test: its name, a key, the key that the
// output holds in its place, and the value of the option with a key.
type keyedOption struct {
	name, key, want string
	of              func(key string) string
}

// runKeyedOptions runs the CLI on a dump of users and of the keys without
// a rule that options gives, and checks each value of the output. options
// gets the users of the output, for the keys that it holds.
func runKeyedOptions(t *testing.T, users []sweptUser, options func(got []sweptUser) []keyedOption) {
	t.Helper()
	var rows []string
	for i, o := range options(users) {
		rows = append(rows, fmt.Sprintf("(%d,%s,%s,'no')", i+1, sqlStr(o.name), sqlStr(o.of(o.key))))
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options", rows...) + stopUsersTable + usersInsert(users...)
	r, _, _ := anonymizeDump(t, in)
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	want := options(newUsers(t, r.stdout, users...))
	if len(opts) != len(want) {
		t.Fatalf("wp_options holds %d keys, want %d", len(opts), len(want))
	}
	for _, o := range want {
		sameKeyedValue(t, "option "+o.name, opts[o.name], o.of(o.want))
	}
}

// Q-021.AC-04 (D-03, D-09): the login, email, display name, and slug of
// a user, each the key of a serialized array, of a serialized object, and
// of a JSON object, get the user's new value when the option name, or a
// key around them, holds login, user, author, or a plural of them. The
// other keys and the elements stay, and the s: lengths are right.
func TestAnonymizeReplacesAUsersValueThatIsAKeyUnderANameOfAUser(t *testing.T) {
	naming := []string{"last_login", "loginAttempts", "blocked_logins", "user", "seen_users", "post_author", "top_authors"}
	runKeyedOptions(t, []sweptUser{sweptAda, sweptBea}, func(got []sweptUser) []keyedOption {
		var out []keyedOption
		for who, orig := range []sweptUser{sweptAda, sweptBea} {
			n := got[who]
			for i, v := range [][2]string{
				{orig.login, n.login}, {orig.email, n.email}, {orig.name, n.name}, {orig.nicename, n.nicename},
			} {
				for s, shape := range keyShapes {
					for _, word := range naming {
						out = append(out,
							keyedOption{fmt.Sprintf("acme_%s_%d_%d_%d", word, who, i, s), v[0], v[1], shape.of},
							keyedOption{fmt.Sprintf("acme_state_%d_%s", len(out), shape.name), v[0], v[1],
								func(k string) string { return shape.under(word, k) }})
					}
				}
			}
		}
		return out
	})
}

// Q-021.AC-04 (D-03, D-04, D-09): which names around a key name a user.
// The nearest name with a word of a user or of a role decides, a role
// word wins in one name, and names with neither are passed over. A
// common word, a role, a key under a name with none of the words, and a
// longer key that only holds a login stay; a login in another case is
// that user's, as in a value.
func TestAnonymizeReadsTheNearestNameAroundAKeyThatNamesAUserOrARole(t *testing.T) {
	manager := sweptUser{"shop_manager", "rcnry-manager-nice", "rcnry.manager@mail.test", "Rcnry Manager Person"}
	customer := sweptUser{"customer", "rcnry-customer-nice", "rcnry.customer@mail.test", "Support"}
	in := func(names ...string) func(string) string {
		return func(key string) string {
			v := phpArr([]phpElem{{key, "i:3;"}, {"kcnry", "i:1;"}})
			for i := len(names) - 1; i >= 0; i-- {
				v = phpArr([]phpElem{{names[i], v}})
			}
			return v
		}
	}
	runKeyedOptions(t, []sweptUser{sweptAda, manager, customer}, func(got []sweptUser) []keyedOption {
		ada, boss := got[0], got[1]
		return []keyedOption{
			// Replaced: the nearest such name names a user.
			{"acme_users", sweptAda.login, ada.login, in("counts", "today")},
			{"acme_roles", sweptAda.login, ada.login, in("editor", "users")},
			{"acme_user_roles_b", manager.login, boss.login, in("shop", "users")},
			{"acme_username_hits", sweptAda.login, ada.login, in()},
			{"acme_state", sweptAda.login, ada.login, in("username")},
			{"acme_seen_logins", "RCNRY_ADA", ada.login, in()},
			{"acme_login_text", sweptAda.login, ada.login, func(k string) string {
				return phpArr([]phpElem{{"kcnry", phpStr(in()(k))}})
			}},
			// Kept: a common word.
			{"acme_users_seen", customer.login, customer.login, in()},
			{"acme_author_stats", customer.name, customer.name, in()},
			// Kept: a role.
			{"acme_user_roles", manager.login, manager.login, in()},
			{"acme_user_role", manager.login, manager.login, in()},
			{"acme_user_capabilities", manager.login, manager.login, in()},
			{"acme_login_users", manager.login, manager.login, in("roles")},
			{"acme_login_roles", manager.login, manager.login, in("counts")},
			// Kept: no name of a user around the key.
			{"acme_counts", sweptAda.login, sweptAda.login, in()},
			{"acme_names", sweptAda.name, sweptAda.name, in("today")},
			{"acme_links", sweptAda.nicename, sweptAda.nicename, in()},
			{"acme_mails", sweptAda.email, sweptAda.email, in()},
			// Kept: not equal as a whole.
			{"acme_user_state", sweptAda.login + "_old", sweptAda.login + "_old", in()},
		}
	})
}

// Q-021.AC-04, the main real case: the option limit_login_logged of a
// login plugin is keyed by the IP address, then by the login that failed,
// and holds a count. The address and the login get the replacements that
// they get elsewhere in the dump, and the counts stay.
func TestAnonymizeReplacesTheLoginsOfALogKeyedByAddressAndLogin(t *testing.T) {
	const ip = "81.2.69.142"
	log := func(ip string, a, b string) string {
		entry := func(n int) string {
			return phpArr([]phpElem{{"counter", fmt.Sprintf("i:%d;", n)}, {"unlocked", "b:0;"}, {"gateway", phpStr("wp_kcnry")}})
		}
		return phpArr([]phpElem{{ip, phpArr([]phpElem{{a, entry(3)}, {b, entry(12)}, {"kcnry_nobody", entry(1)}})}})
	}
	doc, err := json.Marshal(map[string]map[string]int{ip: {sweptAda.login: 3}})
	if err != nil {
		t.Fatal(err)
	}
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options",
		"(1,'limit_login_logged',"+sqlStr(log(ip, sweptAda.login, sweptBea.login))+",'no')",
		"(2,'acme_plain','"+ip+"','no')") +
		ddl("wp_acme_stats", []string{"`id` int NOT NULL", "`user_counts` longtext NOT NULL"}) +
		insert("wp_acme_stats", "(1,"+sqlStr(string(doc))+")") +
		stopUsersTable + usersInsert(sweptAda, sweptBea)
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertNoValue(t, "stdout", r.stdout, []string{ip})

	users := newUsers(t, r.stdout, sweptAda, sweptBea)
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	newIP := opts["acme_plain"]
	if !inPrefixes(newIP, replacementPrefixes) {
		t.Fatalf("acme_plain = %q, want an address of the replacements", newIP)
	}
	if want := log(newIP, users[0].login, users[1].login); opts["limit_login_logged"] != want {
		t.Errorf("limit_login_logged = %q, want %q", opts["limit_login_logged"], want)
	}
	stats := rowCells(t, r.stdout, "wp_acme_stats")
	if len(stats) != 1 {
		t.Fatalf("wp_acme_stats: %d rows, want 1", len(stats))
	}
	sameKeyedValue(t, "column user_counts", stats[0][1].val, `{"`+newIP+`":{"`+users[0].login+`":3}}`)
}
