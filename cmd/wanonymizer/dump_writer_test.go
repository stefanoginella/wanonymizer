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

var escaped = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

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
