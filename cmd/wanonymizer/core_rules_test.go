package main_test

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The lists below are the table "What changes" of the spec, written by hand.
// They share nothing with the pack, because a copy of the pack would repeat
// its mistakes.

// A change says what happens to a value.
type change int

const (
	stays change = iota
	words
	email
	address // of the web
	ip
	browser
	emptied
	inside   // only some fields of a serialized value
	password // one invented word that keeps nothing of the old form
)

// A coreTable is a table of WordPress with the changes in it. The name has no
// prefix. A table with the columns key and value holds names and their
// values, and then the changes of the value are by the name.
type coreTable struct {
	name    string
	columns []string
	changes map[string]change // by column
	key     string
	value   string
	keys    map[string]change            // by the key, in which a * stands for any text
	removed []string                     // the keys of the rows that go
	fields  map[string]map[string]change // by the key in the same form, and then by the path
}

var coreTables = []*coreTable{
	{
		name:    "users",
		columns: usersColumns,
		changes: map[string]change{
			"user_login": email, "user_nicename": words, "user_email": email, "user_url": address, "display_name": words,
			"user_pass": emptied, "user_activation_key": emptied,
		},
	},
	{
		name:    "usermeta",
		columns: []string{"umeta_id", "user_id", "meta_key", "meta_value"},
		key:     "meta_key", value: "meta_value",
		keys: map[string]change{
			"first_name": words, "last_name": words, "nickname": words, "description": words,
			"wporg_favorites": emptied, "aim": emptied, "icq": emptied, "jabber": emptied, "msn": emptied, "yim": emptied,
		},
		removed: []string{"session_tokens", "_application_passwords", "_new_email", "community-events-location"},
	},
	{
		name: "comments",
		columns: []string{
			"comment_ID", "comment_post_ID", "comment_author", "comment_author_email", "comment_author_url",
			"comment_author_IP", "comment_date", "comment_date_gmt", "comment_content", "comment_karma",
			"comment_approved", "comment_agent", "comment_type", "comment_parent", "user_id",
		},
		changes: map[string]change{
			"comment_author": words, "comment_author_email": email, "comment_author_url": address,
			"comment_author_IP": ip, "comment_agent": browser,
		},
	},
	{
		// changeOf has the other changes of the type user_request.
		name: "posts",
		columns: []string{
			"ID", "post_author", "post_date", "post_date_gmt", "post_content", "post_title", "post_excerpt",
			"post_status", "comment_status", "ping_status", "post_password", "post_name", "to_ping", "pinged",
			"post_modified", "post_modified_gmt", "post_content_filtered", "post_parent", "guid", "menu_order",
			"post_type", "post_mime_type", "comment_count",
		},
		changes: map[string]change{"post_password": password},
	},
	{
		name:    "postmeta",
		columns: []string{"meta_id", "post_id", "meta_key", "meta_value"},
		key:     "meta_key", value: "meta_value",
		keys:    map[string]change{"_wp_attachment_metadata": inside},
		removed: []string{"_export_*"},
		fields:  map[string]map[string]change{"_wp_attachment_metadata": mediaFields()},
	},
	{
		name: "links",
		columns: []string{
			"link_id", "link_url", "link_name", "link_image", "link_target", "link_description", "link_visible",
			"link_owner", "link_rating", "link_updated", "link_rel", "link_notes", "link_rss",
		},
		changes: map[string]change{
			"link_name": words, "link_description": words, "link_url": address, "link_image": address,
			"link_rss": address, "link_notes": emptied,
		},
	},
	{
		name:    "options",
		columns: []string{"option_id", "option_name", "option_value", "autoload"},
		key:     "option_name", value: "option_value",
		keys: map[string]change{
			"admin_email": email, "new_admin_email": email, "mailserver_login": email, "widget_rss": inside,
			"auth_key": emptied, "auth_salt": emptied, "secure_auth_key": emptied, "secure_auth_salt": emptied,
			"logged_in_key": emptied, "logged_in_salt": emptied, "nonce_key": emptied, "nonce_salt": emptied,
			"secret_key": emptied, "recovery_mode_auth_key": emptied, "recovery_mode_auth_salt": emptied,
			"mailserver_pass": emptied, "connectors_*_api_key": emptied, "wordpress_api_key": emptied,
			"moderation_keys": emptied, "disallowed_keys": emptied,
			"dashboard_widget_options": inside, "connectors_*_application_password": inside,
		},
		removed: []string{
			"adminhash", "recovery_keys", "ftp_credentials", "auto_core_update_notified", "auto_core_update_failed",
			"plugins_delete_result_*", "*_paused_extensions", "recently_edited", "_transient_*", "_site_transient_*",
		},
		fields: map[string]map[string]change{
			"widget_rss": feedFields, "dashboard_widget_options": feedFields,
			"connectors_*_application_password": {"username": emptied, "password": emptied},
		},
	},
	{name: "commentmeta", columns: []string{"meta_id", "comment_id", "meta_key", "meta_value"}, key: "meta_key", value: "meta_value"},
	{name: "termmeta", columns: []string{"meta_id", "term_id", "meta_key", "meta_value"}, key: "meta_key", value: "meta_value"},
	{name: "terms", columns: []string{"term_id", "name", "slug", "term_group"}},
	{name: "term_taxonomy", columns: []string{"term_taxonomy_id", "term_id", "taxonomy", "description", "parent", "count"}},
	{name: "term_relationships", columns: []string{"object_id", "term_taxonomy_id", "term_order"}},
}

// The settings of each feed in the RSS widget, and in the dashboard of a site
// from before WordPress 3.8. The error can name the address of the feed.
var feedFields = map[string]change{"*.url": address, "*.link": address, "*.error": emptied}

// The names, texts, and web addresses of an audio or video file. WordPress
// stores each field that getID3 reads from the file, under the name that
// FrameShortLookup in wp-includes/ID3/module.tag.id3v2.php gives it. Up to
// WordPress 5.2, the lyrics of an ID3v2.2 tag get unsychronised_lyric there,
// without an n. Only a plugin adds the name lyrics.
var (
	mediaNames = []string{
		"artist", "band", "conductor", "remixer", "composer", "lyricist", "original_artist", "original_lyricist",
		"featured_artist", "performer_sort_order", "album_artist_sort_order", "composer_sort_order",
		"publisher", "encoded_by", "file_owner", "involved_people_list", "musician_credits_list",
		"recording_studio", "internet_radio_station_name", "internet_radio_station_owner",
	}
	mediaTexts = []string{
		"title", "subtitle", "album", "title_sort_order", "album_sort_order", "original_album", "original_filename",
		"set_subtitle", "content_group_description", "comment", "lyrics", "unsynchronised_lyric",
		"unsychronised_lyric", "mood", "recording_dates", "copyright", "copyright_message", "produced_notice",
		"text", "terms_of_use",
	}
	mediaAddresses = []string{
		"url_artist", "url_file", "url_source", "url_station", "url_payment", "url_publisher", "url_user",
		"commercial_information", "linked_information",
	}
	imageTexts = []string{"credit", "copyright", "caption", "title", "alt", "keywords"}
)

func mediaFields() map[string]change {
	fields := map[string]change{}
	for _, name := range slices.Concat(mediaNames, mediaTexts, mediaAddresses) {
		fields[name] = emptied
	}
	for _, name := range imageTexts {
		fields["image_meta."+name] = emptied
	}
	return fields
}

// coreTableOf returns the core table that has these columns, or nil.
func coreTableOf(columns []string) *coreTable {
	for _, core := range coreTables {
		if !slices.ContainsFunc(core.columns, func(column string) bool { return !slices.Contains(columns, column) }) {
			return core
		}
	}
	return nil
}

// fits tells if a key is this name, or has the form of this pattern. The
// database finds a name in each letter case.
func fits(pattern, key string) bool {
	pattern, key = strings.ToLower(pattern), strings.ToLower(key)
	start, end, isPattern := strings.Cut(pattern, "*")
	if !isPattern {
		return key == pattern
	}
	return len(key) >= len(start)+len(end) && strings.HasPrefix(key, start) && strings.HasSuffix(key, end)
}

// removes tells if the row must go.
func (c *coreTable) removes(t *testing.T, row map[string]cell) bool {
	t.Helper()
	if c.key == "" {
		return false
	}
	key := row[c.key].value(t)
	return slices.ContainsFunc(c.removed, func(pattern string) bool { return fits(pattern, key) })
}

// changeOf returns what happens to a cell of this row.
func (c *coreTable) changeOf(t *testing.T, row map[string]cell, column string) change {
	t.Helper()
	if c.name == "posts" && row["post_type"].value(t) == "user_request" {
		switch column {
		case "post_title":
			return email
		case "post_password", "post_content":
			return emptied
		}
	}
	if column != c.value || c.value == "" {
		return c.changes[column]
	}
	key := row[c.key].value(t)
	for pattern, what := range c.keys {
		if fits(pattern, key) {
			return what
		}
	}
	return stays
}

// fieldsOf returns what happens inside the value of this key, by the path.
func (c *coreTable) fieldsOf(key string) map[string]change {
	for pattern, fields := range c.fields {
		if fits(pattern, key) {
			return fields
		}
	}
	return nil
}

// checkCore fails when a value, a row, or a table of a dump is not changed as
// the spec says. checkRest compares all else. It returns how many values the
// output has changed, so that a test cannot pass on a dump without one.
func checkCore(t *testing.T, dump, copied string) int {
	t.Helper()
	before, after := tablesIn(t, dump), tablesIn(t, copied)
	if len(before) != len(after) {
		t.Fatalf("the output has %d tables, want %d", len(after), len(before))
	}
	changed := 0
	for i, table := range before {
		if after[i].name != table.name {
			t.Fatalf("the output has the table %s, want %s", after[i].name, table.name)
		}
		core := coreTableOf(table.columns)
		if core == nil {
			if rows := len(after[i].rows); rows > 0 {
				t.Errorf("%s has no rule, and the output has %d of its rows", table.name, rows)
			}
			continue
		}
		rows := slices.DeleteFunc(slices.Clone(table.rows), func(row map[string]cell) bool { return core.removes(t, row) })
		if len(after[i].rows) != len(rows) {
			t.Errorf("%s has %d rows in the output, want %d of %d", table.name, len(after[i].rows), len(rows), len(table.rows))
			continue
		}
		for n, row := range rows {
			for column, old := range row {
				what := core.changeOf(t, row, column)
				if what == stays {
					continue
				}
				name := core.name + "." + column
				var fields map[string]change
				if what == inside {
					fields = core.fieldsOf(row[core.key].value(t))
				}
				if core.key != "" {
					name += " of " + row[core.key].value(t)
				}
				now := after[i].rows[n][column]
				if err := cellError(t, table, column, what, fields, old, now); err != nil {
					t.Errorf("%s, row %d, %s: %v", table.name, n+1, name, err)
				}
				if now.raw != old.raw {
					changed++
				}
			}
		}
	}
	return changed
}

const (
	browserName = `(Edge|Opera|Samsung Internet|Chrome|Firefox|Safari)`
	systemName  = `(Android|iOS|ChromeOS|Windows|macOS|Linux)`
)

var (
	inventedEmail   = regexp.MustCompile(`^[^@\s]+@example\.com$`)
	inventedAddress = regexp.MustCompile(`^(https?:)?//[a-z]{1,63}\.example\.com(:\d+)?([/?#]|$)`)
	wholeEmail      = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)
	shortBrowser    = regexp.MustCompile(`^(` + browserName + `|` + systemName + `|` + browserName + `, ` + systemName + `)?$`)
	// Each text of a common browser or system has one of these words.
	knownBrowser = regexp.MustCompile(`Firefox|Chrome|Safari|Windows|Mac OS X|CrOS|Linux`)

	inventedIPv4 = netip.MustParsePrefix("240.0.0.0/4")
	inventedIPv6 = netip.MustParsePrefix("2001:db8::/32")
)

// cellError says what is wrong with a changed cell, or nothing.
func cellError(t *testing.T, table *table, column string, what change, fields map[string]change, old, now cell) error {
	t.Helper()
	before, after := old.value(t), now.value(t)
	if before == "" { // also NULL
		if now.raw != old.raw {
			return fmt.Errorf("%s became %s, want it unchanged", old.raw, now.raw)
		}
		return nil
	}
	if now.raw == "NULL" {
		return fmt.Errorf("%s became NULL", old.raw)
	}
	if limit := table.lengths[column]; limit > 0 && len([]rune(after)) > limit {
		return fmt.Errorf("%s has more than the %d characters of its column", now.raw, limit)
	}
	if table.types[column] == "tinytext" && len(after) > 255 {
		return fmt.Errorf("%s has more than the 255 bytes of its column", now.raw)
	}
	if what == inside {
		return insideError(before, after, strings.Contains(table.options, "CHARSET=latin1"), fields)
	}
	if what == password {
		return passwordError(before, after, table.lengths[column])
	}
	return valueError(what, before, after)
}

// passwordError says what is wrong with a new post password, or nothing. The
// limit is the length of its column, and 0 when the column has none.
func passwordError(before, after string, limit int) error {
	letters := 12
	if limit > 0 {
		letters = min(letters, limit)
	}
	if !regexp.MustCompile(fmt.Sprintf("^[a-z]{%d}$", letters)).MatchString(after) {
		return fmt.Errorf("%q became %q, want one word of %d small letters", before, after, letters)
	}
	if word := wordThatStays(before, after); word != "" {
		return fmt.Errorf("%q became %q, and the word %q stays", before, after, word)
	}
	return nil
}

// valueError says what is wrong with the new value of a text, or nothing.
func valueError(what change, before, after string) error {
	wrong := func(want string) error { return fmt.Errorf("%q became %q, want %s", before, after, want) }
	switch what {
	case emptied:
		if after != "" {
			return wrong("it empty")
		}
		return nil
	case ip:
		was, err := netip.ParseAddr(before)
		if err != nil {
			if after != "" {
				return wrong("it empty, because it is no address")
			}
			return nil
		}
		is, err := netip.ParseAddr(after)
		if err != nil || was.Is4() && !inventedIPv4.Contains(is) || was.Is6() && !inventedIPv6.Contains(is) || was == is {
			return wrong("another address of the same version, in 240.0.0.0/4 or 2001:db8::/32")
		}
		return nil
	case browser:
		if !shortBrowser.MatchString(after) {
			return wrong("only the name of a browser and of a system")
		}
		if after == "" && knownBrowser.MatchString(before) {
			return wrong("the name of the browser or of its system")
		}
		return nil
	}
	if after == "" {
		return wrong("a replacement")
	}
	if word := wordThatStays(before, after); word != "" {
		return fmt.Errorf("%q became %q, and the word %q stays", before, after, word)
	}
	switch {
	case what == email && strings.Contains(before, "@") || what == words && wholeEmail.MatchString(before):
		if !inventedEmail.MatchString(after) {
			return wrong("an address at example.com")
		}
	case what == address && strings.Contains(before, "//"):
		if !inventedAddress.MatchString(after) {
			return wrong("an address under example.com")
		}
	}
	return nil
}

// insideError says what is wrong with the new form of a serialized value. Its
// lists and objects, and the types of all keys and values, must stay.
func insideError(before, after string, oneByte bool, fields map[string]change) error {
	old, err := partsOf(before, oneByte)
	if err != nil {
		if after != "" {
			return fmt.Errorf("%.200q cannot be read and became %.200q, want it empty", before, after)
		}
		return nil
	}
	if len(old) == 1 && old[0].path == "" && old[0].kind == 's' {
		return innerError(old[0].text, after, oneByte, fields)
	}
	now, err := partsOf(after, oneByte)
	if err != nil {
		return fmt.Errorf("the new value cannot be read: %w\n%q", err, after)
	}
	if len(now) != len(old) {
		return fmt.Errorf("the new value has %d parts, want %d\n%q", len(now), len(old), after)
	}
	for i, part := range old {
		what := changeOfField(fields, part.path)
		switch {
		case now[i].path != part.path || now[i].keys != part.keys || now[i].kind != part.kind:
			return fmt.Errorf("the part %s with the types %s%c became %s with %s%c\n%q",
				part.path, part.keys, part.kind, now[i].path, now[i].keys, now[i].kind, after)
		case what == stays || part.kind != 's' || part.text == "":
			if now[i].text != part.text {
				return fmt.Errorf("the part %s became %q, want %q", part.path, now[i].text, part.text)
			}
		default:
			if err := valueError(what, part.text, now[i].text); err != nil {
				return fmt.Errorf("the part %s: %w", part.path, err)
			}
		}
	}
	return nil
}

// innerError is for a text that is serialized two times. WordPress reads it
// as a text, so the spec names no field in it. But its personal values must
// go: with the whole value, or each one alone.
func innerError(inner, after string, oneByte bool, fields map[string]change) error {
	if after != "" {
		if _, err := leavesOf(after, oneByte); err != nil {
			return fmt.Errorf("the new value cannot be read: %w\n%q", err, after)
		}
	}
	parts, err := leavesOf(inner, oneByte)
	if err != nil {
		return err
	}
	for _, part := range parts {
		if changeOfField(fields, part.path) != stays && part.text != "" && strings.Contains(after, part.text) {
			return fmt.Errorf("the part %s of the inner value stays", part.path)
		}
	}
	return nil
}

// changeOfField finds a path among the fields. A field that is a list has
// each text in it.
func changeOfField(fields map[string]change, path string) change {
	keys := strings.Split(path, ".")
	for field, what := range fields {
		parts := strings.Split(field, ".")
		if len(parts) > len(keys) {
			continue
		}
		same := true
		for i, part := range parts {
			same = same && (part == "*" || part == keys[i])
		}
		if same {
			return what
		}
	}
	return stays
}
