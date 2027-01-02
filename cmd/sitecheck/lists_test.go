package main

import (
	"net/netip"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	builds  = []string{"mysql", "mariadb", "latin1"}
	persons = []string{"admin", "zoe", "rose", "rose2", "mail", "japan", "reset"}
)

// A name with a dot at the end stands for at least one longer name.
//
// M-002.AC-03
func TestPlantedListsHoldAValueForEachItemOfTheSpec(t *testing.T) {
	inPlanted := map[string][]string{
		"users": {
			"user.admin.new_email", "user.admin.location", "user.zoe.login",
			"user.rose.login", "user.mail.login", "user.mail.nicename",
		},
		"comments": {"comment.note.", "comment.reaction.", "comment.pingback."},
		"posts": {
			"post.text.", "post.revision.", "post.password", "post.draft.",
			"post.private.", "post.footnote.", "post.old_slug.", "post.social_link.",
		},
		"custom fields": {"field.plain", "field.serialized", "field.double", "field.json"},
		"media": {
			"media.title", "media.caption", "media.alt", "media.credit",
			"media.copyright", "media.keywords", "media.file_name",
		},
		"terms, menus, and links": {"term.name", "term.description", "menu.email", "menu.phone", "link."},
		"requests":                {"request.export", "request.erase"},
		"settings": {
			"setting.admin_email", "setting.new_admin_email", "setting.mail_login",
			"setting.mail_password", "setting.blocked_email", "setting.blocked_ip",
			"setting.text_widget.", "setting.block_widget.", "setting.rss_token",
			"setting.cron_email", "setting.ftp.",
		},
		"secrets": {"secret.ai.anthropic", "secret.ai.google", "secret.ai.openai", "secret.akismet"},
	}
	inSecrets := []string{
		"secret.session", "secret.app_password", "secret.email_change",
		"secret.reset_key", "secret.recovery_key",
	}
	for _, person := range persons {
		for _, field := range []string{"email", "first_name", "last_name", "nickname", "description", "url"} {
			inPlanted["users"] = append(inPlanted["users"], "user."+person+"."+field)
		}
		inSecrets = append(inSecrets, "secret.pass."+person)
	}
	for _, comment := range []string{"approved", "waiting", "spam", "trash"} {
		for _, field := range []string{"name", "email", "url", "agent", "ip"} {
			inPlanted["comments"] = append(inPlanted["comments"], "comment."+comment+"."+field)
		}
	}

	var list struct {
		Values []planted `json:"values"`
	}
	readJSON(t, filepath.Join(coreSite, "planted.json"), &list)
	for item, names := range inPlanted {
		for _, name := range names {
			if !holdsName(list.Values, name) {
				t.Errorf("planted.json has no entry %s (%s)", name, item)
			}
		}
	}

	for _, build := range builds {
		file := "secrets-" + build + ".json"
		list.Values = nil
		readJSON(t, filepath.Join(coreSite, file), &list)
		for _, name := range inSecrets {
			if !holdsName(list.Values, name) {
				t.Errorf("%s has no entry %s", file, name)
			}
		}
		keys := map[string]bool{}
		for _, v := range list.Values {
			if strings.HasPrefix(v.Name, "secret.keys.") {
				keys[v.Value] = true
			}
		}
		if len(keys) != 8 {
			t.Errorf("%s holds %d different keys and salts, want 8", file, len(keys))
		}
	}
}

func holdsName(values []planted, name string) bool {
	for _, v := range values {
		if v.Name == name || strings.HasPrefix(v.Name, strings.TrimSuffix(name, ".")+".") {
			return true
		}
	}
	return false
}

// M-002.AC-03
func TestPlantedPeopleHaveTheNamesAndAddressesOfTheSpec(t *testing.T) {
	values := map[string]planted{}
	for _, v := range readPlanted(t, coreSite, "mysql") {
		values[v.Name] = v
	}

	for name, want := range map[string]string{
		"user.zoe.first_name":   "Zoë",
		"user.zoe.last_name":    "Müller-O'Connor",
		"user.zoe.login":        "editor",
		"user.rose.first_name":  "Rose",
		"user.rose.last_name":   "Paris",
		"user.rose.login":       "info",
		"user.rose2.first_name": "Rose",
	} {
		if got := values[name].Value; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{
		"user.zoe.login", "user.rose.login", "user.rose.first_name", "user.rose.last_name", "user.rose2.first_name",
	} {
		if got := values[name].Kind; got != "common" {
			t.Errorf("%s is %q, want a common word", name, got)
		}
	}
	if login := values["user.mail.login"].Value; !strings.Contains(login, "@") {
		t.Errorf("user.mail.login = %q, want an email address", login)
	}
	japan := values["user.japan.first_name"].Value + values["user.japan.last_name"].Value
	if !regexp.MustCompile(`[\p{Han}\p{Hiragana}\p{Katakana}]`).MatchString(japan) {
		t.Errorf("the name of japan is %q, want Japanese text", japan)
	}

	users := map[string]string{}
	for _, person := range persons {
		email := values["user."+person+".email"]
		if other, taken := users[email.Value]; taken {
			t.Errorf("%s and %s have the same email", person, other)
		}
		users[email.Value] = person
		if email.Kind != "unique" {
			t.Errorf("the email of %s is %q, want a unique value", person, email.Kind)
		}
	}

	// Three people who are not users wrote these four comments.
	commenters := map[string]bool{}
	var with4, with6 bool
	for _, comment := range []string{"approved", "waiting", "spam", "trash"} {
		email := values["comment."+comment+".email"]
		if person, taken := users[email.Value]; taken {
			t.Errorf("the %s comment has the email of the user %s", comment, person)
		}
		commenters[email.Value] = true
		if email.Kind != "unique" {
			t.Errorf("the email of the %s comment is %q, want a unique value", comment, email.Kind)
		}
		address, err := netip.ParseAddr(values["comment."+comment+".ip"].Value)
		if err != nil {
			t.Errorf("the address of the %s comment: %v", comment, err)
		}
		with4 = with4 || address.Is4()
		with6 = with6 || address.Is6()
	}
	if len(commenters) < 3 {
		t.Errorf("%d people wrote the comments, want 3", len(commenters))
	}
	if !with4 || !with6 {
		t.Errorf("addresses of comments: IPv4 %t, IPv6 %t, want both", with4, with6)
	}
}

// Without this, a mistake in a list could look like a good count.
//
// M-002.AC-03
func TestEachPlantedValueCanBeSearched(t *testing.T) {
	mark := regexp.MustCompile(`^(M-\d{3})?$`)
	for _, build := range builds {
		seen := map[string]bool{}
		for _, v := range readPlanted(t, coreSite, build) {
			if v.Name == "" || seen[v.Name] {
				t.Errorf("%s: the name %q is empty or used twice", build, v.Name)
			}
			seen[v.Name] = true
			if v.Value == "" || v.Product != "wordpress" || !mark.MatchString(v.Open) {
				t.Errorf("%s: %s has an empty value, another product, or a wrong mark", build, v.Name)
			}
			if v.Kind != "unique" && v.Kind != "common" {
				t.Errorf("%s: %s has the kind %q", build, v.Name, v.Kind)
			}
			if strings.HasPrefix(v.Name, "secret.") && v.Kind != "unique" {
				t.Errorf("%s: %s is a secret, so it must be searched in the whole dump", build, v.Name)
			}
			if len(v.Places) == 0 {
				t.Errorf("%s: %s has no place", build, v.Name)
			}
			for _, p := range v.Places {
				if p.Table == "" || strings.HasPrefix(p.Table, "wp_") || p.Column == "" || len(p.Where) == 0 {
					t.Errorf("%s: %s has an incomplete place", build, v.Name)
				}
			}
		}
	}
}

// The check of the harmless values can only be as good as its list.
//
// M-002.AC-08
func TestHarmlessListHoldsTheValuesOfTheSpec(t *testing.T) {
	var list struct {
		Values []harmless `json:"values"`
	}
	readJSON(t, filepath.Join(coreSite, "harmless.json"), &list)

	for _, want := range []struct{ item, table, value string }{
		{"image name", ".", `beach-1024x1024\.jpg`},
		{"image name with an at sign", ".", `logo@2x\.png`},
		{"amount", ".", `1234567\.89`},
		{"map position", ".", `45\.4642035, 9\.1899820`},
		{"order number", ".", `order-2026-12-24-0815`},
		{"version number", ".", `10\.4\.12\.1`},
		{"10-digit time", ".", `(^|\D)1\d{9}(\D|$)`},
		{"setting email", "^options$", `^no$`},
		{"setting phone_format", "^options$", `^international$`},
		{"info in a page title", "^posts$", `(?i)\binfo\b`},
		{"Paris as a city", "^posts$", `\bParis\b`},
		{"rose as a flower", "^posts$", `\brose\b`},
		{"text with accents", "^posts$", `[à-öø-ÿ]`},
		{"time zone", "^options$", `^Europe/Paris$`},
		{"settings of the page addresses", "^options$", `%[a-z_]+%`},
		{"number of an image", "^posts$", `"id":\d+|wp-image-\d+`},
		{"number of a footnote", "^(posts|postmeta)$", `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-`},
		{"number of a menu", "^posts$", `"ref":\d+`},
	} {
		table, value := regexp.MustCompile(want.table), regexp.MustCompile(want.value)
		found := false
		for _, v := range list.Values {
			found = found || table.MatchString(v.Place.Table) && value.MatchString(v.Value)
		}
		if !found {
			t.Errorf("harmless.json has no value for: %s", want.item)
		}
	}

	roles := 0
	for _, v := range list.Values {
		if v.Place.Table == "usermeta" && strings.Contains(v.Value, `";b:1;`) {
			roles++
		}
	}
	if roles < len(persons) {
		t.Errorf("harmless.json holds the roles of %d users, want %d", roles, len(persons))
	}
}
