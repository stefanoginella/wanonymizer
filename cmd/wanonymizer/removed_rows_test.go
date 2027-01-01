package main_test

import (
	"strings"
	"testing"
)

// Each letter is an option: k stays, and r goes. The separator between two
// rows is that of mysqldump or that of mariadb-dump, Adminer, and phpMyAdmin.
//
// M-004.AC-02
func TestInsertIsCompleteAfterSomeOfItsRowsAreGone(t *testing.T) {
	inserts := func(start, separator, end string, rows ...string) string {
		var text strings.Builder
		for _, letters := range rows {
			for i, letter := range letters {
				if i == 0 {
					text.WriteString("INSERT INTO `wp_options` VALUES" + start)
				} else {
					text.WriteString(separator)
				}
				name := map[rune]string{'k': "blogname", 'r': "_transient_made_up"}[letter]
				text.WriteString("(1,'" + name + "','a; (made-up), \\' value','on')")
			}
			if letters != "" {
				text.WriteString(end)
			}
		}
		return text.String()
	}
	cases := []struct {
		name         string
		before, want []string // one text for each INSERT
	}{
		{"no row goes", []string{"kkk"}, []string{"kkk"}},
		{"the first row goes", []string{"rkk"}, []string{"kk"}},
		{"a middle row goes", []string{"krk"}, []string{"kk"}},
		{"the last row goes", []string{"kkr"}, []string{"kk"}},
		{"only one row stays", []string{"rrkrr"}, []string{"k"}},
		{"all rows go", []string{"rrr"}, nil},
		{"each row has its own INSERT", []string{"r", "k", "r", "r", "k"}, []string{"k", "k"}},
		{"a whole INSERT goes between two others", []string{"krk", "rr", "rk"}, []string{"kk", "k"}},
	}
	for _, form := range []struct{ name, start, separator, end string }{
		{"on one line", " ", ",", ";\n"},
		{"on several lines", "\n", ",\n", ";\n"},
		{"with Windows line ends", "\r\n", ",\r\n", ";\r\n"},
		{"with values for the same key", " ", ",", "\nON DUPLICATE KEY UPDATE `option_value` = VALUES(`option_value`);\n"},
	} {
		for _, c := range cases {
			t.Run(c.name+" "+form.name, func(t *testing.T) {
				around := func(rows []string) string {
					return withUsers(createCore("options", "wp_options"), "LOCK TABLES `wp_options` WRITE;\n"+
						"/*!40000 ALTER TABLE `wp_options` DISABLE KEYS */;\n",
						inserts(form.start, form.separator, form.end, rows...),
						"/*!40000 ALTER TABLE `wp_options` ENABLE KEYS */;\nUNLOCK TABLES;\n")
				}

				copied, _ := anonymize(t, around(c.before))

				_, got, _ := strings.Cut(copied, "CREATE TABLE `wp_options`")
				_, want, _ := strings.Cut(around(c.want), "CREATE TABLE `wp_options`")
				if got != want {
					t.Errorf("the output is\n%q\nwant\n%q", got, want)
				}
			})
		}
	}
}

// The rows of a table without a rule can have any form of a value, and a
// table can have rows in several places.
//
// M-004.AC-02, M-004.AC-05
func TestTableWithoutARuleKeepsAllButItsRows(t *testing.T) {
	const create = "DROP TABLE IF EXISTS `wp_acme_leads`;\n" +
		"CREATE TABLE `wp_acme_leads` (\n" +
		"  `id` int unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `email` varchar(100) NOT NULL,\n" +
		"  `photo` blob,\n" +
		"  PRIMARY KEY (`id`),\n" +
		"  UNIQUE KEY `email` (`email`)\n" +
		") ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4;\n" +
		"LOCK TABLES `wp_acme_leads` WRITE;\n"
	const first = "INSERT INTO `wp_acme_leads` VALUES (1,'a (made-up); \\'lead@post.test',_binary '\\0\\''),(2,'it''s',0x00ff);\n"
	const trigger = "UNLOCK TABLES;\nDELIMITER ;;\n" +
		"CREATE TRIGGER `acme_lead` BEFORE INSERT ON `wp_acme_leads` FOR EACH ROW SET NEW.email = LOWER(NEW.email) ;;\n" +
		"DELIMITER ;\n"
	const second = "REPLACE INTO `wp_acme_leads` (`email`, `id`) VALUES\n('lead.3@post.test',3)\n,\n('lead.4@post.test',4);\n"
	const end = "ALTER TABLE `wp_acme_leads`\n  ADD KEY `photo` (`photo`(20));\n"

	copied, _ := anonymize(t, withUsers(create, first, trigger, second, end))

	if _, got, _ := strings.Cut(copied, "DROP TABLE"); "DROP TABLE"+got != create+trigger+end+dumpEnd {
		t.Errorf("the output is\n%q\nwant\n%q", "DROP TABLE"+got, create+trigger+end+dumpEnd)
	}
}
