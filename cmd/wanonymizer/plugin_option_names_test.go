package main_test

import (
	"strings"
	"testing"
)

// WordPress puts only numbers into genre_children and default_term_genre. A
// plugin can have an option with such a name and a text in it. The text may only
// stay when the report names the option.
//
// M-004.AC-06 (F-49)
func TestPluginOptionNamedLikeCategoryNumbersIsNotHidden(t *testing.T) {
	for name, value := range map[string]string{
		"camp_children":      "Vlasta Odehnal, born 2019-04-02",
		"default_term_owner": "Vlasta Odehnal",
	} {
		t.Run(name, func(t *testing.T) {
			dump := withUsers(createCore("options", "wp_options"), insertCore("options", "wp_options", option(name, value)))

			copied, printed := anonymize(t, dump)

			if strings.Contains(copied, value) && !strings.Contains(printed, "option "+name) {
				t.Errorf("the value stays, and the report does not name %s:\n%s", name, printed)
			}
		})
	}
}

// WordPress has a fixed list of names that start with _format_, and one of
// those that end with _network_per_page. A plugin can have another one.
//
// M-004.AC-06 (F-49)
func TestPluginKeyNamedLikeAFixedListOfWordPressIsNotHidden(t *testing.T) {
	dump := withUsers(
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta", meta("_format_author", "Vlasta Odehnal")),
		createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", meta("owners_network_per_page", "Vlasta Odehnal")))

	_, printed := anonymize(t, dump)

	for _, line := range []string{"postmeta key _format_author (1 row)\n", "usermeta key owners_network_per_page (1 row)\n"} {
		if want := "not changed, no rule: " + line; !strings.Contains(printed, want) {
			t.Errorf("the printed text has no line %q:\n%s", want, printed)
		}
	}
}
