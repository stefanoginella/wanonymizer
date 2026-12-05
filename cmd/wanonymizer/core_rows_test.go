package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const optionsTable = "CREATE TABLE `wp_options` (\n" +
	"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
	"  `option_value` longtext NOT NULL,\n" +
	"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
	"  PRIMARY KEY (`option_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"

// insertForm is one way a dump tool of M-002 D-06 writes the rows of an
// INSERT: the bytes before the first row, between rows, and after the
// last one, and how it writes the values of a row.
type insertForm struct {
	name       string
	head, sep  string
	end        string
	valueSep   string
	statements string // the statement word: INSERT INTO, REPLACE INTO, INSERT IGNORE INTO
}

var insertForms = []insertForm{
	{name: "mysqldump", statements: "INSERT INTO", head: "`wp_options` VALUES ", sep: ",", end: ";\n", valueSep: ","},
	{name: "mysqldump --replace", statements: "REPLACE INTO", head: "`wp_options` VALUES ", sep: ",", end: ";\n", valueSep: ","},
	{name: "mysqldump --insert-ignore", statements: "INSERT IGNORE INTO", head: "`wp_options` VALUES ", sep: ",", end: ";\n", valueSep: ","},
	{name: "mariadb-dump", statements: "INSERT INTO", head: "`wp_options` VALUES\n", sep: ",\n", end: ";\n", valueSep: ","},
	{name: "phpMyAdmin", statements: "INSERT INTO",
		head: "`wp_options` (`option_id`, `option_name`, `option_value`, `autoload`) VALUES\r\n",
		sep:  ",\r\n", end: ";\r\n", valueSep: ", "},
	{name: "Adminer", statements: "INSERT INTO",
		head: "`wp_options` (`option_id`, `option_name`, `option_value`, `autoload`) VALUES\n",
		sep:  ",\n",
		end: "\nON DUPLICATE KEY UPDATE `option_id` = VALUES(`option_id`), `option_name` = VALUES(`option_name`), " +
			"`option_value` = VALUES(`option_value`), `autoload` = VALUES(`autoload`);\n",
		valueSep: ",\t"},
	{name: "UpdraftPlus", statements: "INSERT INTO", head: "`wp_options` VALUES ", sep: ",\n ", end: " ;\n", valueSep: ", "},
}

func (f insertForm) row(id int, name, value string) string {
	return "(" + strings.Join([]string{fmt.Sprint(id), "'" + name + "'", "'" + value + "'", "'on'"}, f.valueSep) + ")"
}

func (f insertForm) insert(rows []string) string {
	return f.statements + " " + f.head + strings.Join(rows, f.sep) + f.end
}

// M-004.AC-01 (supersedes M-003.AC-08 and M-003.AC-04; risk: a
// rewritten value breaks the dump): in each INSERT form of the D-06
// tools, a table of keys loses its first, a middle, and its last row
// (remove rules) and keeps the rows of core keys and of a key without a
// rule (swept, M-004 D-01) with every byte around them, so the statement
// stays valid SQL; an INSERT whose every row a rule removes leaves no
// statement, and the bytes after it stay.
func TestAnonymizeRemovesRowsOfKeysInEachInsertForm(t *testing.T) {
	for _, f := range insertForms {
		t.Run(f.name, func(t *testing.T) {
			mixed := []string{
				f.row(1, "auth_key", "xcnry-auth-key"),
				f.row(2, "blogname", "Kcnry Blog"),
				f.row(3, "acme_flag", "kcnry-acme"),
				f.row(4, "siteurl", "https://kcnry.test"),
				f.row(5, "_transient_acme", "xcnry-transient"),
			}
			removed := []string{
				f.row(6, "auth_salt", "xcnry-auth-salt"),
				f.row(7, "secure_auth_key", "xcnry-secure-auth-key"),
			}
			in := stopHeader + optionsTable + f.insert(mixed) + f.insert(removed) + "-- end\n"
			// The removed statement goes from its first keyword through its
			// delimiter; the line end after it stays (M-002 D-16).
			want := stopHeader + optionsTable + f.insert([]string{mixed[1], mixed[2], mixed[3]}) +
				f.end[strings.LastIndex(f.end, ";")+1:] + "-- end\n"
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(in), testutil.SeededReader("forms "+f.name))
			mustExit(t, r, 0)
			if string(r.stdout) != want {
				t.Errorf("output:\n%q\nwant:\n%q", r.stdout, want)
			}
			if s := testutil.OpenAtEnd(r.stdout); s != "" {
				t.Errorf("the output ends inside %s", s)
			}
		})
	}
}

// M-004.AC-01 (supersedes M-003.AC-02) (D-02): in a latin1 dump, a comment body's filler has the
// byte length of the original's latin1 bytes, and the other ruled
// columns of the comment are replaced as in a UTF-8 dump.
func TestAnonymizeFillsALatin1CommentBodyToItsByteLength(t *testing.T) {
	body := "Caff\xe9 rcnry \xe8 bello, s\xec"
	comments := "CREATE TABLE `wp_comments` (\n" +
		"  `comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `comment_post_ID` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  `comment_author` tinytext NOT NULL,\n" +
		"  `comment_author_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `comment_author_url` varchar(200) NOT NULL DEFAULT '',\n" +
		"  `comment_author_IP` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `comment_content` text NOT NULL,\n" +
		"  `comment_karma` int NOT NULL DEFAULT '0',\n" +
		"  `comment_approved` varchar(20) NOT NULL DEFAULT '1',\n" +
		"  `comment_agent` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `comment_type` varchar(20) NOT NULL DEFAULT 'comment',\n" +
		"  `comment_parent` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  PRIMARY KEY (`comment_ID`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=latin1;\n"
	head := "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n/*!40101 SET NAMES latin1 */;\n" + comments
	row := "INSERT INTO `wp_comments` VALUES (1,1,%s,%s,%s,%s,'2026-11-02 10:00:00','2026-11-02 10:00:00',%s,0,'1',%s,'comment',0,0);\n"
	in := head + fmt.Sprintf(row, "'Rcnry Gu\xe9st'", "'rcnry.latin@mail.test'", "'http://rcnry-latin.test'",
		"'172.16.1.2'", "'"+body+"'", "'rcnry-agent'")
	want := head + fmt.Sprintf(row, "{{author - latin 255}}", "{{email rcnry.latin@mail.test 100}}", "{{url 200}}",
		"{{ip4 a 100}}", fmt.Sprintf("{{filler %d 65535}}", len(body)), "''")
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			args := []string{"anonymize"}
			var stdin []byte
			if input == testutil.FileInput {
				args = append(args, writeFile(t, t.TempDir(), "dump.sql", []byte(in)))
			} else {
				stdin = []byte(in)
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("latin1 comment"))
			mustExit(t, r, 0)
			testutil.MatchGoldenInput(t, []byte(want), r.stdout, testutil.Realistic, input)
			assertNoCanary(t, "stdout", r.stdout, ruledCanary)
		})
	}
}
