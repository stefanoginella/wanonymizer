package main_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// M-003.AC-01, M-004.AC-07
func TestSevenColumnsOfEachUserAreChangedInEachDump(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, f.path)

			copied, printed := anonymize(t, dump)

			checkUsers(t, dump, copied, f.users...)
			checkHidesUsers(t, dump, printed)
		})
	}
}

// M-003.AC-01
func TestUsersTableIsFoundByItsTenColumnsWithAnyName(t *testing.T) {
	const members = "CREATE TABLE `wp_users_club` (\n" +
		"  `user_login` varchar(60) NOT NULL,\n" +
		"  `user_pass` varchar(255) NOT NULL,\n" +
		"  `user_email` varchar(100) NOT NULL\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"INSERT INTO `wp_users_club` VALUES ('bozena','$P$Bmade.up.pass','bozena@povidlo.test');\n"
	// The order of the columns in the INSERT is not that of the table, and
	// three of them are missing.
	const backup = "INSERT INTO `backup of 2019` (`display_name`, `user_pass`, `ID`, `user_email`, `user_login`, " +
		"`user_status`, `user_nicename`) VALUES " +
		"('Vlasta Odehnal','$P$Bmade.up.pass',1,'vlasta.odehnal@povidlo.test','vlasta',0,'vlasta')," +
		"('Ottokar Ryvola','',2,'ottokar@hrncirna.test','ottokar-1951',0,'ottokar-1951');\n"
	dump := dumpStart + members +
		createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) +
		createUsers("staff", "KEY `user_email` (`user_email`)") + insertUsers("staff", ottokar, vlasta) +
		createUsers("backup of 2019") + backup + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)", "staff (2 rows)", "backup of 2019 (2 rows)")
	checkRest(t, dump, copied) // the table with only three of the columns has no rule, so it loses its rows
}

// The forms are quoted text, 0x and X'..' with hex digits, and quoted text
// with a character set before it.
//
// M-003.AC-01
func TestUserIsReplacedInEachWrittenFormOfACell(t *testing.T) {
	// A hex form is the way of some tools to write a binary column.
	forms := strings.NewReplacer(
		"'rose'", "0x726f7365",
		"'rose-paris'", "_binary 'rose-paris'",
		"'rose@povidlo.test'", "X'726f736540706f7669646c6f2e74657374'",
		"'Rose Paris'", "_utf8mb4 'Rose Paris'",
	)
	dump := dumpStart + createUsers("wp_users") + forms.Replace(insertUsers("wp_users", vlasta,
		user{"rose", "rose-paris", "rose@povidlo.test", "", "Rose Paris"})) + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}

// checkHidesUsers fails when a printed text holds a value of the seven
// columns, or a part of one: a word with four or more bytes. A letter that is
// not ASCII has more than one byte.
func checkHidesUsers(t *testing.T, dump, printed string) {
	t.Helper()
	var values []string
	for _, table := range usersIn(t, dump) {
		for _, row := range table.rows {
			for _, column := range changedColumns {
				if c, ok := row[column]; ok && c.value(t) != "" {
					values = append(values, c.value(t))
				}
			}
		}
	}
	if len(values) == 0 {
		t.Fatal("the reader of the test finds no value in the dump")
	}
	// A name such as hand_users is one word.
	word := regexp.MustCompile(`[\pL\pN_]+`)
	words := word.FindAllString(strings.ToLower(printed), -1)
	for _, value := range values {
		parts := slices.DeleteFunc(word.FindAllString(strings.ToLower(value), -1), func(part string) bool {
			return len(part) < 4
		})
		if len(parts) == 0 {
			t.Errorf("the value %q has no word that the test can search", value)
		}
		for _, part := range parts {
			if slices.Contains(words, part) {
				t.Errorf("the printed text holds the word %q of the value %q", part, value)
			}
		}
	}
}
