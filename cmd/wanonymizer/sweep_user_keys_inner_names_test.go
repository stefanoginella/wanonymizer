package main

import "testing"

// Q-021.AC-04 (D-09, Q-021 F-24): the name that decides for a key can be
// an array key or a JSON property that is not the nearest one: a nearer
// name with no word of a user or of a role decides nothing. A login under
// users.today is a user's, and one under roles.today is a role's, in a
// serialized array, in a serialized object, and in a JSON object.
func TestAnonymizeReadsTheNextNameWhenTheNearestNamesNoUserAndNoRole(t *testing.T) {
	shapes := []struct {
		name string
		wrap func(name, v string) string
		leaf func(key string) string
	}{
		{"array", func(n, v string) string { return phpArr([]phpElem{{n, v}}) },
			func(k string) string { return phpArr([]phpElem{{k, "i:3;"}, {"kcnry", "i:1;"}}) }},
		{"object", func(n, v string) string { return phpStdClass([]phpElem{{n, v}}) },
			func(k string) string { return phpStdClass([]phpElem{{k, "i:3;"}, {"kcnry", "i:1;"}}) }},
		{"json", func(n, v string) string { return `{"` + n + `":` + v + `}` },
			func(k string) string { return `{"` + k + `":3,"kcnry":1}` }},
	}
	runKeyedOptions(t, []sweptUser{sweptAda}, func(got []sweptUser) []keyedOption {
		var out []keyedOption
		for _, s := range shapes {
			in := func(names ...string) func(string) string {
				return func(key string) string {
					v := s.leaf(key)
					for i := len(names) - 1; i >= 0; i-- {
						v = s.wrap(names[i], v)
					}
					return v
				}
			}
			out = append(out,
				// Replaced: users decides, as today names nothing.
				keyedOption{"acme_state_" + s.name, sweptAda.login, got[0].login, in("users", "today")},
				// Kept: roles decides, before the users of the option name.
				keyedOption{"acme_users_" + s.name, sweptAda.login, sweptAda.login, in("roles", "today")})
		}
		return out
	})
}
