package main_test

import (
	"strconv"
	"strings"
)

// These functions write small made-up dumps in the form of mysqldump, for
// the cases that no dump of a real tool has. The number of lines matters to
// the tests of stopped runs, which name the line of an error.

// dumpStart has 5 lines.
const dumpStart = "-- MySQL dump 10.13  Distrib 8.4.13, for Linux (x86_64)\n" +
	"\n" +
	"/*!50503 SET NAMES utf8mb4 */;\n" +
	"/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;\n" +
	"\n"

const dumpEnd = "\n-- Dump completed on 2026-12-31 10:00:00\n"

// createNotes makes a table without a rule. It has 4 lines.
const createNotes = "CREATE TABLE `wp_notes` (\n" +
	"  `id` int NOT NULL,\n" +
	"  `note` text NOT NULL\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"

// smallDump is a complete dump with two users.
var smallDump = dumpStart + createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) + dumpEnd

var (
	vlasta = user{
		"vlasta", "vlasta", "vlasta.odehnal@povidlo.test", "https://povidlo.test/recepty", "Vlasta Odehnal",
	}
	ottokar = user{
		"ottokar-1951", "ottokar-1951", "ottokar@hrncirna.test", "", "Ottokar Ryvola",
	}
)

// A user is a row of a made-up users table.
type user struct{ login, nicename, email, url, name string }

// createUsers makes a users table. It has 13 lines, and one more for each
// extra line, such as a key.
func createUsers(table string, extra ...string) string {
	lines := append([]string{
		"`ID` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`user_login` varchar(60) NOT NULL DEFAULT ''",
		"`user_pass` varchar(255) NOT NULL DEFAULT ''",
		"`user_nicename` varchar(50) NOT NULL DEFAULT ''",
		"`user_email` varchar(100) NOT NULL DEFAULT ''",
		"`user_url` varchar(100) NOT NULL DEFAULT ''",
		"`user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00'",
		"`user_activation_key` varchar(255) NOT NULL DEFAULT ''",
		"`user_status` int NOT NULL DEFAULT '0'",
		"`display_name` varchar(250) NOT NULL DEFAULT ''",
		"PRIMARY KEY (`ID`)",
	}, extra...)
	return "CREATE TABLE `" + table + "` (\n  " + strings.Join(lines, ",\n  ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
}

// insertUsers writes all rows on one line. The first user has the ID 1.
func insertUsers(table string, users ...user) string {
	var line strings.Builder
	line.WriteString("INSERT INTO `" + table + "` VALUES ")
	for i, u := range users {
		if i > 0 {
			line.WriteByte(',')
		}
		line.WriteString(userRow(i+1, u))
	}
	line.WriteString(";\n")
	return line.String()
}

func userRow(id int, u user) string {
	return "(" + strconv.Itoa(id) + "," + quoted(u.login) + ",'$P$Bmade.up.pass'," + quoted(u.nicename) + "," +
		quoted(u.email) + "," + quoted(u.url) + ",'2026-12-31 10:00:00','1700000000:$P$Bmade.up.key',0," +
		quoted(u.name) + ")"
}

var escaped = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\x00", `\0`)

func quoted(value string) string { return "'" + escaped.Replace(value) + "'" }

// madeUpWord returns a word of five letters, a different one for each number
// below 26 to the power of 5.
func madeUpWord(number int) string {
	const words = 26 * 26 * 26 * 26 * 26
	number = number * 1_234_577 % words // no common factor, so no word comes twice
	var word [5]byte
	for i := range word {
		word[i] = byte('a' + number%26)
		number /= 26
	}
	return string(word[:])
}

// madeUpUser returns a user with other values than each other number. Only
// the letters of a word tell two of them apart.
func madeUpUser(number int) user {
	word := madeUpWord(number)
	return user{word, word, word + "@post.test", "https://" + word + ".test", strings.ToUpper(word[:1]) + word[1:]}
}

// The columns of the other core tables, as WordPress 7.2 makes them. Each
// has the value that a made-up row gets when a test gives no other one.
var coreColumns = map[string][]struct{ name, kind, value string }{
	"usermeta": {
		{"umeta_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"user_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"meta_key", "varchar(255) DEFAULT NULL", "''"},
		{"meta_value", "longtext", "''"},
	},
	"comments": {
		{"comment_ID", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"comment_post_ID", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"comment_author", "tinytext NOT NULL", "''"},
		{"comment_author_email", "varchar(100) NOT NULL DEFAULT ''", "''"},
		{"comment_author_url", "varchar(200) NOT NULL DEFAULT ''", "''"},
		{"comment_author_IP", "varchar(100) NOT NULL DEFAULT ''", "''"},
		{"comment_date", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"comment_date_gmt", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"comment_content", "text NOT NULL", "'A made-up comment.'"},
		{"comment_karma", "int NOT NULL DEFAULT '0'", "0"},
		{"comment_approved", "varchar(20) NOT NULL DEFAULT '1'", "'1'"},
		{"comment_agent", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"comment_type", "varchar(20) NOT NULL DEFAULT 'comment'", "'comment'"},
		{"comment_parent", "bigint unsigned NOT NULL DEFAULT '0'", "0"},
		{"user_id", "bigint unsigned NOT NULL DEFAULT '0'", "0"},
	},
	"commentmeta": {
		{"meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"comment_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"meta_key", "varchar(255) DEFAULT NULL", "''"},
		{"meta_value", "longtext", "''"},
	},
	"posts": {
		{"ID", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"post_author", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"post_date", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"post_date_gmt", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"post_content", "longtext NOT NULL", "'A made-up text.'"},
		{"post_title", "text NOT NULL", "'A made-up title'"},
		{"post_excerpt", "text NOT NULL", "''"},
		{"post_status", "varchar(20) NOT NULL DEFAULT 'publish'", "'publish'"},
		{"comment_status", "varchar(20) NOT NULL DEFAULT 'open'", "'open'"},
		{"ping_status", "varchar(20) NOT NULL DEFAULT 'open'", "'open'"},
		{"post_password", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"post_name", "varchar(200) NOT NULL DEFAULT ''", "'a-made-up-title'"},
		{"to_ping", "text NOT NULL", "''"},
		{"pinged", "text NOT NULL", "''"},
		{"post_modified", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"post_modified_gmt", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"post_content_filtered", "longtext NOT NULL", "''"},
		{"post_parent", "bigint unsigned NOT NULL DEFAULT '0'", "0"},
		{"guid", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"menu_order", "int NOT NULL DEFAULT '0'", "0"},
		{"post_type", "varchar(20) NOT NULL DEFAULT 'post'", "'post'"},
		{"post_mime_type", "varchar(100) NOT NULL DEFAULT ''", "''"},
		{"comment_count", "bigint NOT NULL DEFAULT '0'", "0"},
	},
	"postmeta": {
		{"meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"post_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"meta_key", "varchar(255) DEFAULT NULL", "''"},
		{"meta_value", "longtext", "''"},
	},
	"links": {
		{"link_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"link_url", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"link_name", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"link_image", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"link_target", "varchar(25) NOT NULL DEFAULT ''", "''"},
		{"link_description", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"link_visible", "varchar(20) NOT NULL DEFAULT 'Y'", "'Y'"},
		{"link_owner", "bigint unsigned NOT NULL DEFAULT '1'", "1"},
		{"link_rating", "int NOT NULL DEFAULT '0'", "0"},
		{"link_updated", "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'", "'2026-12-31 10:00:00'"},
		{"link_rel", "varchar(255) NOT NULL DEFAULT ''", "''"},
		{"link_notes", "mediumtext NOT NULL", "''"},
		{"link_rss", "varchar(255) NOT NULL DEFAULT ''", "''"},
	},
	"options": {
		{"option_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"option_name", "varchar(191) NOT NULL DEFAULT ''", "''"},
		{"option_value", "longtext NOT NULL", "''"},
		{"autoload", "varchar(20) NOT NULL DEFAULT 'yes'", "'on'"},
	},
	"terms": {
		{"term_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"name", "varchar(200) NOT NULL DEFAULT ''", "'News'"},
		{"slug", "varchar(200) NOT NULL DEFAULT ''", "'news'"},
		{"term_group", "bigint NOT NULL DEFAULT '0'", "0"},
	},
	"term_taxonomy": {
		{"term_taxonomy_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"term_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"taxonomy", "varchar(32) NOT NULL DEFAULT ''", "'category'"},
		{"description", "longtext NOT NULL", "''"},
		{"parent", "bigint unsigned NOT NULL DEFAULT '0'", "0"},
		{"count", "bigint NOT NULL DEFAULT '0'", "0"},
	},
	"term_relationships": {
		{"object_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"term_taxonomy_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"term_order", "int NOT NULL DEFAULT '0'", "0"},
	},
	"termmeta": {
		{"meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT", "1"},
		{"term_id", "bigint unsigned NOT NULL DEFAULT '0'", "1"},
		{"meta_key", "varchar(255) DEFAULT NULL", "''"},
		{"meta_value", "longtext", "''"},
	},
}

// createCore makes a core table with any name, such as wp_comments_old for
// comments. Its first column is the primary key.
func createCore(kind, name string, extra ...string) string {
	var lines []string
	for _, c := range coreColumns[kind] {
		lines = append(lines, "`"+c.name+"` "+c.kind)
	}
	lines = append(append(lines, "PRIMARY KEY (`"+coreColumns[kind][0].name+"`)"), extra...)
	return "CREATE TABLE `" + name + "` (\n  " + strings.Join(lines, ",\n  ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
}

// A rowOf is a made-up row: the texts that matter to a test, by column.
type rowOf map[string]string

// A text that starts with this sign is SQL, and not a text in quotes.
const sql = "\x00"

// insertCore writes all rows on one line. The first row has the ID 1.
func insertCore(kind, name string, rows ...rowOf) string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = coreRow(kind, i+1, row)
	}
	return "INSERT INTO `" + name + "` VALUES " + strings.Join(lines, ",") + ";\n"
}

func coreRow(kind string, id int, row rowOf) string {
	var cells []string
	for i, c := range coreColumns[kind] {
		cell := c.value
		if i == 0 {
			cell = strconv.Itoa(id)
		}
		if text, ok := row[c.name]; ok {
			if raw, isSQL := strings.CutPrefix(text, sql); isSQL {
				cell = raw
			} else {
				cell = quoted(text)
			}
		}
		cells = append(cells, cell)
	}
	return "(" + strings.Join(cells, ",") + ")"
}

// option and meta are rows of the tables that hold a name and its value.
func option(name, value string) rowOf { return rowOf{"option_name": name, "option_value": value} }

func meta(key, value string) rowOf { return rowOf{"meta_key": key, "meta_value": value} }

// withUsers returns a complete dump with two users, because a dump without a
// users table stops the run, and with these statements after them.
func withUsers(statements ...string) string {
	return strings.TrimSuffix(smallDump, dumpEnd) + strings.Join(statements, "") + dumpEnd
}
