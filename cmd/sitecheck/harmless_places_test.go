//go:build sites

package main

import (
	"regexp"
	"strings"
	"testing"
)

// WordPress needs these values, and each one is in more than one place. A
// tool that replaces known values or emails can change only one of them:
//
//   - The login "editor" is also the name of a role. The option
//     wp_user_roles defines it, and without that definition, each user with
//     the role has no rights.
//   - WordPress finds the file of an image only through two cells, and
//     logo@2x.png looks like an email address.
//   - WordPress finds the header and the styles of a block theme by the name
//     of the theme in the terms, and by the names of these two posts.
//
// One run for several places, because a run is expensive. In each case, PHP
// can still read the data.
//
// M-002.AC-09 (F-02, F-03, F-06, F-60)
func TestEachChangedPlaceOfAHarmlessValueIsNamed(t *testing.T) {
	rights := regexp.MustCompile(`(s:6:"editor";a:2:\{s:4:"name";s:6:"Editor";s:12:"capabilities";)a:\d+:\{[^}]*\}`)
	cases := []struct {
		name, export string
		change       func(e *exportText, theme map[string]string)
		want         []string
	}{
		{
			"another name", "mysql-phpmyadmin",
			func(e *exportText, theme map[string]string) {
				changeRoles(e, func(old string) string {
					return strings.Replace(old, `s:6:"editor";a:2:`, `s:6:"lumora";a:2:`, 1)
				})
				changeImage(e, "12", "logo@2x.png", "anna@x.test")
				e.change("terms", theme, "name", func(string) string { return "dolor" })
				e.change("posts", map[string]string{"post_type": "wp_template_part"}, "post_name",
					func(string) string { return "mira" })
				e.change("posts", map[string]string{"ID": "17"}, "post_name",
					func(old string) string { return strings.Replace(old, "info", "tavolir", 1) })
			},
			[]string{
				`role\.definitions \(options\.option_value\)`,
				`image\.logo\.file \(postmeta\.meta_value\)`,
				`image\.logo\.file_data \(postmeta\.meta_value\)`,
				`theme\.term_name \(terms\.name\)`,
				`theme\.header \(posts\.post_name\)`,
				`text\.info_address \(posts\.post_name\)`,
			},
		},
		{
			"no rights", "mariadb-mariadb-dump",
			func(e *exportText, theme map[string]string) {
				changeRoles(e, func(old string) string { return rights.ReplaceAllString(old, `${1}a:0:{}`) })
				changeImage(e, "11", "beach", "coast")
				e.change("terms", theme, "slug", func(string) string { return "dolor" })
				e.change("posts", map[string]string{"post_type": "wp_global_styles"}, "post_name",
					func(string) string { return "wp-global-styles-dolor" })
				e.change("posts", map[string]string{"ID": "19"}, "post_name",
					func(old string) string { return strings.Replace(old, "paris", "vexandrilo", 1) })
			},
			[]string{
				`role\.definitions \(options\.option_value\)`,
				`image\.beach\.file \(postmeta\.meta_value\)`,
				`image\.beach\.file_data \(postmeta\.meta_value\)`,
				`theme\.term_slug \(terms\.slug\)`,
				`theme\.styles \(posts\.post_name\)`,
				`text\.paris_address \(posts\.post_name\)`,
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			changed := editExport(t, c.export)
			theme := changed.find("term_taxonomy", map[string]string{"taxonomy": "wp_theme"})[0]
			c.change(changed, map[string]string{"term_id": theme.cells["term_id"].value})

			r := checkSite(t, coreSite, c.export, changed.save())

			checkCode(t, r, 1)
			checkFailed(t, parseReport(t, "changed.sql", r), r, "expected changes", "harmless values")
			for _, want := range c.want {
				checkLine(t, r, `^failed: harmless values: `+want)
			}
		})
	}
}

func changeRoles(e *exportText, to func(string) string) {
	e.t.Helper()
	e.change("options", map[string]string{"option_name": "wp_user_roles"}, "option_value", to)
}

// changeImage gives an image another name in the two cells that name its
// file. The new name has the same length.
func changeImage(e *exportText, id, old, changed string) {
	e.t.Helper()
	for _, key := range []string{"_wp_attached_file", "_wp_attachment_metadata"} {
		e.change("postmeta", map[string]string{"post_id": id, "meta_key": key}, "meta_value",
			func(cell string) string { return strings.ReplaceAll(cell, old, changed) })
	}
}
