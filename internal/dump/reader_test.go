package dump_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// fixtureDir holds the synthetic dumps of the golden-dump tests, one per
// input of D-06.
const fixtureDir = "../../cmd/wanonymizer/testdata"

// canary marks the values that an error must never hold.
const canary = "rcnry"

// readResult is what reading a whole input gave.
type readResult struct {
	tokens []dump.Token // with their raw bytes copied
	raw    []byte       // the raw bytes of the tokens, in order
	err    error        // the error that ended the read, nil at io.EOF
	delims []string     // the delimiter after each DELIMITER line
	r      *dump.Reader
}

func readAll(t *testing.T, input []byte) readResult {
	t.Helper()
	res := readResult{r: dump.NewReader(bytes.NewReader(input), "dump.sql")}
	for {
		tok, err := res.r.Next()
		if errors.Is(err, io.EOF) {
			return res
		}
		if err != nil {
			res.err = err
			return res
		}
		if len(tok.Raw) == 0 {
			t.Fatalf("token %d has no bytes", len(res.tokens))
		}
		tok.Raw = bytes.Clone(tok.Raw)
		res.tokens = append(res.tokens, tok)
		res.raw = append(res.raw, tok.Raw...)
		if tok.Type == dump.TokDelimiterCommand {
			res.delims = append(res.delims, res.r.Delimiter())
		}
	}
}

func mustRead(t *testing.T, input []byte) readResult {
	t.Helper()
	res := readAll(t, input)
	if res.err != nil {
		t.Fatalf("read failed: %v", res.err)
	}
	if !bytes.Equal(res.raw, input) {
		t.Fatalf("the tokens' bytes differ from the input:\ninput  %q\ntokens %q", input, res.raw)
	}
	return res
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, name)) //nolint:gosec // G304: a fixture of the golden-dump tests
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// insertedRows returns, for each INSERT in order, its table and its
// number of rows.
func insertedRows(tokens []dump.Token) []string {
	var out []string
	rows := 0
	for _, tok := range tokens {
		switch {
		case tok.Type == dump.TokRowClose:
			rows++
		case tok.Type == dump.TokDelimiter && tok.Stmt != nil && tok.Stmt.Class == dump.ClassInsert:
			out = append(out, fmt.Sprintf("%s %d", tok.Stmt.Table, rows))
			rows = 0
		}
	}
	return out
}

// statementKinds returns the kind of each statement, in order.
func statementKinds(tokens []dump.Token) []string {
	var out []string
	for _, tok := range tokens {
		if tok.Type == dump.TokDelimiter && tok.Stmt != nil {
			out = append(out, tok.Stmt.Kind)
		}
	}
	return out
}

// M-004.AC-01 (supersedes M-003.AC-08) (risk: a rewritten value breaks the dump): each input of M-002
// D-06 reads to its end, its tokens give back every byte of it, and
// each INSERT gives its table and all of its rows.
func TestReaderReadsEachInputOfD06ByteForByte(t *testing.T) {
	cases := map[string][]string{
		"mysqldump-8.4.sql":            {"wp2_users 3", "wp_acme_visits 3", "wp_users 4"},
		"mariadb-dump-11.8.sql":        {"blog_users 2", "wp_acme_users 2", "wp_users 3"},
		"phpmyadmin-5.2.sql":           {"site2_users 2", "wp_acme_log 4", "wp_users 3"},
		"adminer-6.3.sql":              {"shop_users 2", "wp_acme_queue 2", "wp_users 3"},
		"updraftplus-1.26.sql":         {"wp_users 3", "wp_acme_stats 2", "old_users 2"},
		"mysqldump-replace-latin1.sql": {"wp_acme_cache 2", "wp_users 3", "wpx_users 2"},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			res := mustRead(t, readFixture(t, name))
			if got := insertedRows(res.tokens); !reflect.DeepEqual(got, want) {
				t.Errorf("INSERTs = %q, want %q", got, want)
			}
		})
	}
}

// M-004.AC-01 (supersedes M-003.AC-08, M-002.AC-03): every statement without rows that the dump
// tools write passes through, with its kind; DELIMITER lines set the
// delimiter; the INSERT family of D-11 reads as INSERTs.
func TestReaderPassesTheStatementsWithoutRows(t *testing.T) {
	input := "-- MySQL dump\n" +
		"SET NAMES utf8mb4;\n" +
		"/*!40101 SET @saved_cs_client = @@character_set_client */;\n" +
		"/*!40101 SET character_set_client = @saved_cs_client */;\n" +
		"SET @@session.character_set_client = utf8mb4, sql_mode = '';\n" +
		"SET CHARACTER SET latin1;\n" +
		"CREATE DATABASE /*!32312 IF NOT EXISTS*/ `wordpress`;\n" +
		"USE `wordpress`;\n" +
		"DROP TABLE IF EXISTS `wp_posts`;\n" +
		"CREATE TABLE IF NOT EXISTS `wp_posts` (`ID` bigint NOT NULL);\n" +
		"CREATE TABLE `wp_posts_copy` LIKE `wp_posts`;\n" +
		"ALTER TABLE `wp_posts` ADD PRIMARY KEY (`ID`);\n" +
		"/*!40000 ALTER TABLE `wp_posts` DISABLE KEYS */;\n" +
		"LOCK TABLES `wp_posts` WRITE;\n" +
		"UNLOCK TABLES;\n" +
		"START TRANSACTION;\n" +
		"TRUNCATE TABLE `wp_posts`;\n" +
		"COMMIT;\n" +
		"/*!50001 CREATE ALGORITHM=UNDEFINED */\n" +
		"/*!50013 DEFINER=`root`@`localhost` SQL SECURITY DEFINER */\n" +
		"/*!50001 VIEW `wp_v` AS select 1 AS `a` */;\n" +
		"DROP VIEW IF EXISTS `wp_v`;\n" +
		"DELIMITER ;;\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `t1` BEFORE INSERT ON `wp_posts` FOR EACH ROW BEGIN\n" +
		"  SET NEW.ID = 1;\n" +
		"END */;;\n" +
		"DELIMITER ;\n" +
		"DROP TRIGGER IF EXISTS `t1`;\n" +
		"DELIMITER $$\n" +
		"CREATE DEFINER=CURRENT_USER() PROCEDURE `p1`() BEGIN SELECT 'x'; END$$\n" +
		"CREATE FUNCTION `f1`() RETURNS int DETERMINISTIC RETURN 1$$\n" +
		"CREATE EVENT `e1` ON SCHEDULE EVERY 1 DAY DO DELETE FROM `wp_posts`$$\n" +
		"DELIMITER ;\n" +
		"DROP PROCEDURE IF EXISTS `p1`;\n" +
		"DROP FUNCTION IF EXISTS `f1`;\n" +
		"DROP EVENT IF EXISTS `e1`;\n" +
		"INSERT INTO `wp_posts` VALUES (1);\n" +
		"INSERT IGNORE INTO `wp_posts` VALUES (2);\n" +
		"REPLACE INTO `wp_posts` VALUES (3);\n" +
		"INSERT INTO `wp_posts` (`ID`) VALUES (4) ON DUPLICATE KEY UPDATE `ID` = VALUES(`ID`);\n" +
		"\n-- Dump completed\n"
	res := mustRead(t, []byte(input))

	want := []string{
		"SET NAMES", "SET", "SET", "SET", "SET CHARACTER SET", "CREATE DATABASE", "USE", "DROP TABLE",
		"CREATE TABLE", "CREATE TABLE", "ALTER TABLE", "ALTER TABLE", "LOCK TABLES", "UNLOCK TABLES",
		"START TRANSACTION", "TRUNCATE", "COMMIT", "CREATE VIEW", "DROP VIEW", "CREATE TRIGGER",
		"DROP TRIGGER", "CREATE PROCEDURE", "CREATE FUNCTION", "CREATE EVENT", "DROP PROCEDURE",
		"DROP FUNCTION", "DROP EVENT", "INSERT", "INSERT IGNORE", "REPLACE", "INSERT",
	}
	if got := statementKinds(res.tokens); !reflect.DeepEqual(got, want) {
		t.Errorf("statement kinds:\n got %q\nwant %q", got, want)
	}
	if want := []string{";;", ";", "$$", ";"}; !reflect.DeepEqual(res.delims, want) {
		t.Errorf("delimiters after the DELIMITER lines = %q, want %q", res.delims, want)
	}
	if got, want := insertedRows(res.tokens), []string{"wp_posts 1", "wp_posts 1", "wp_posts 1", "wp_posts 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("INSERTs = %q, want %q", got, want)
	}
}

// M-004.AC-01 (supersedes M-003.AC-08): an INSERT gives its table and column list before its
// first token, and each row value its row and column; the comments and
// spaces between values are not values.
func TestReaderGivesEachRowValueItsRowAndColumn(t *testing.T) {
	input := "INSERT INTO `we``ird` (`ID`, user_login) VALUES\r\n(1,\t'a') ,  /* c */ (2, -- c\n'b');"
	res := mustRead(t, []byte(input))

	first := res.tokens[0]
	if first.Stmt == nil || first.Stmt.Table != "we`ird" || !reflect.DeepEqual(first.Stmt.Columns, []string{"ID", "user_login"}) {
		t.Fatalf("first token's statement = %+v, want table we`ird with columns ID, user_login", first.Stmt)
	}
	var got []string
	for _, tok := range res.tokens {
		if tok.Stmt != first.Stmt {
			t.Errorf("token %q is not in the INSERT", tok.Raw)
		}
		if tok.Column >= 0 {
			got = append(got, fmt.Sprintf("%d.%d=%s", tok.Row, tok.Column, tok.Raw))
		}
	}
	if want := []string{"0.0=1", "0.1='a'", "1.0=2", "1.1='b'"}; !reflect.DeepEqual(got, want) {
		t.Errorf("row values = %q, want %q", got, want)
	}

	plain := mustRead(t, []byte("INSERT INTO wp_users VALUES (1);"))
	if st := plain.tokens[0].Stmt; st.Table != "wp_users" || st.Columns != nil {
		t.Errorf("statement = %+v, want table wp_users and no column list", st)
	}
}

// M-004.AC-01 (supersedes M-003.AC-08) (risk: a rewritten value breaks the dump): each literal
// form of R-003 reads as one row value whose raw bytes are its bytes in
// the input, and decodes to the bytes it stands for, escapes undone.
func TestReaderReadsEachLiteralForm(t *testing.T) {
	cases := []struct {
		lit  string
		typ  dump.TokenType
		want []byte // nil for NULL
	}{
		{`'kcnry\0\n\r\\\'\"\Z end'`, dump.TokString, []byte("kcnry\x00\n\r\\'\"\x1a end")},
		{`'\b\t\x\%\_'`, dump.TokString, []byte("\b\tx\\%\\_")},
		{`'it''s'`, dump.TokString, []byte("it's")},
		{`"say ""hi"" \"x\""`, dump.TokString, []byte(`say "hi" "x"`)},
		{`''`, dump.TokString, []byte{}},
		{"'K\xf6ln'", dump.TokString, []byte("K\xf6ln")},
		{`_binary 'k\0'`, dump.TokString, []byte("k\x00")},
		{`_utf8mb4"x"`, dump.TokString, []byte("x")},
		{`_binary 0x41`, dump.TokHex, []byte("A")},
		{`0x05`, dump.TokHex, []byte{0x05}},
		{`0xabc`, dump.TokHex, []byte{0x0a, 0xbc}},
		{`X'78ff'`, dump.TokHex, []byte{0x78, 0xff}},
		{`x''`, dump.TokHex, []byte{}},
		{`b'101'`, dump.TokBit, []byte{0x05}},
		{`B'100000001'`, dump.TokBit, []byte{0x01, 0x01}},
		{`0b11`, dump.TokBit, []byte{0x03}},
		{`0`, dump.TokNumber, []byte("0")},
		{`-12.5e+3`, dump.TokNumber, []byte("-12.5e+3")},
		{`.5`, dump.TokNumber, []byte(".5")},
		{`NULL`, dump.TokNull, nil},
		{`null`, dump.TokNull, nil},
	}
	for _, c := range cases {
		t.Run(c.lit, func(t *testing.T) {
			res := mustRead(t, []byte("INSERT INTO t VALUES (\n "+c.lit+" );"))
			var values []dump.Token
			for _, tok := range res.tokens {
				if tok.Column >= 0 {
					values = append(values, tok)
				}
			}
			if len(values) != 1 {
				t.Fatalf("got %d row values, want 1", len(values))
			}
			v := values[0]
			if v.Type != c.typ || string(v.Raw) != c.lit {
				t.Errorf("value = type %d raw %q, want type %d raw %q", v.Type, v.Raw, c.typ, c.lit)
			}
			if got := v.Decode(); !bytes.Equal(got, c.want) || (got == nil) != (c.want == nil) {
				t.Errorf("Decode() = %q, want %q", got, c.want)
			}
			if got, want := v.Empty(), c.want != nil && len(c.want) == 0; got != want {
				t.Errorf("Empty() = %v, want %v", got, want)
			}
		})
	}
}

// M-004.AC-01 (supersedes M-003.AC-08): a CREATE TABLE gives each column's name, type, declared
// length, nullability, and default, which the replacements fit and the
// users-table match (D-07) reads.
func TestReaderReadsTheColumnsOfACreateTable(t *testing.T) {
	input := "CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',\n" +
		"  `user_url` varchar(100) DEFAULT NULL,\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  `score` decimal(10,2) DEFAULT -1.50,\n" +
		"  `seen` datetime DEFAULT current_timestamp() ON UPDATE current_timestamp(),\n" +
		"  `kind` enum('a','b') NOT NULL DEFAULT 'a',\n" +
		"  `bits` bit(3) DEFAULT b'101',\n" +
		"  `token` varbinary(16) DEFAULT _binary 'x',\n" +
		"  `total` int GENERATED ALWAYS AS ((`ID` + 1)) VIRTUAL,\n" +
		"  `note` text,\n" +
		"  user_flag tinyint NULL DEFAULT (0),\n" +
		"  PRIMARY KEY (`ID`),\n" +
		"  KEY `user_login_key` (`user_login`),\n" +
		"  CONSTRAINT `chk` CHECK (`user_login` IS NOT NULL)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='users';\n"
	res := mustRead(t, []byte(input))
	end := res.tokens[len(res.tokens)-2] // the delimiter, before the line end
	if end.Type != dump.TokDelimiter || end.Stmt.Class != dump.ClassCreateTable || end.Stmt.Table != "wp_users" {
		t.Fatalf("last statement = %+v, want the CREATE TABLE of wp_users", end.Stmt)
	}
	def := func(s string) []byte { return []byte(s) }
	want := []dump.Column{
		{Name: "ID", Type: "bigint", Length: 20},
		{Name: "user_login", Type: "varchar", Length: 60, Default: def("''")},
		{Name: "user_url", Type: "varchar", Length: 100, Nullable: true, Default: def("NULL")},
		{Name: "user_registered", Type: "datetime", Default: def("'0000-00-00 00:00:00'")},
		{Name: "user_status", Type: "int", Default: def("'0'")},
		{Name: "score", Type: "decimal", Length: 10, Nullable: true, Default: def("-1.50")},
		{Name: "seen", Type: "datetime", Nullable: true, Default: def("current_timestamp()")},
		{Name: "kind", Type: "enum", Default: def("'a'")},
		{Name: "bits", Type: "bit", Length: 3, Nullable: true, Default: def("b'101'")},
		{Name: "token", Type: "varbinary", Length: 16, Nullable: true, Default: def("_binary 'x'")},
		{Name: "total", Type: "int", Nullable: true},
		{Name: "note", Type: "text", Nullable: true},
		{Name: "user_flag", Type: "tinyint", Nullable: true, Default: def("(0)")},
	}
	if got := end.Stmt.Defs; !reflect.DeepEqual(got, want) {
		t.Errorf("columns:\n got %s\nwant %s", columnsText(got), columnsText(want))
	}
}

func columnsText(cols []dump.Column) string {
	var b strings.Builder
	for _, c := range cols {
		fmt.Fprintf(&b, "\n  %s %s(%d) null=%t default=%q", c.Name, c.Type, c.Length, c.Nullable, c.Default)
	}
	return b.String()
}

// stopBase is a valid dump without a canary; each stop case adds its
// statement after it.
const stopBase = "-- MySQL dump\n" +
	"/*!40101 SET NAMES utf8mb4 */;\n" +
	"CREATE TABLE `wp_users` (\n  `ID` bigint NOT NULL,\n  `user_login` varchar(60) NOT NULL DEFAULT ''\n);\n" +
	"INSERT INTO `wp_users` VALUES (1,'base');\n"

// M-002.AC-04: the reader stops on each statement that D-11 stops on,
// on each statement kind outside the allowlist, and on input that it
// cannot read, with an error that names the input, the line on which
// the statement starts, and its kind, and holds no value of the dump.
// A stop in a statement's head returns no token of the statement.
func TestReaderStopsOnAStatementItCannotRead(t *testing.T) {
	type stopCase struct {
		name   string
		before string
		stmt   string
		kind   string
		reason string // the fixed text of the stop
		delim  string // the delimiter at the stop, ";" when empty
		held   bool   // no token of the statement is returned
	}
	cases := []stopCase{
		{name: "EOF inside a row", reason: "the input ends inside the statement", stmt: "INSERT INTO `wp_users` VALUES (2,'rcnry_trunc',", kind: "INSERT"},
		{name: "EOF after a row", reason: "the input ends inside the statement", stmt: "INSERT INTO `wp_users` VALUES (2,'rcnry_a'),", kind: "INSERT"},
		{name: "EOF before the delimiter", reason: "the input ends inside the statement", stmt: "UNLOCK TABLES\n", kind: "UNLOCK TABLES"},
		{name: "unclosed quote", reason: "the input ends inside a quoted string", kind: "INSERT",
			stmt: "INSERT INTO `wp_users` VALUES (3,'rcnry_open);\n/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;\n-- Dump completed\n"},
		{name: "unclosed quoted name", reason: "the input ends inside a quoted name", stmt: "INSERT INTO `wp_users VALUES (4,'rcnry');\n", kind: "INSERT", held: true},
		{name: "unclosed comment", reason: "the input ends inside a comment", stmt: "/* rcnry comment\nUNLOCK TABLES;\n", kind: "comment", held: true},
		{name: "UPDATE", reason: "a statement of a kind that the run does not read", stmt: "UPDATE `wp_users` SET `user_login` = 'rcnry_up' WHERE `ID` = 1;\n", kind: "UPDATE", held: true},
		{name: "DELETE", reason: "a statement of a kind that the run does not read", stmt: "DELETE FROM `wp_users` WHERE `user_login` = 'rcnry_del';\n", kind: "DELETE", held: true},
		{name: "LOAD DATA", reason: "a statement of a kind that the run does not read", stmt: "LOAD DATA INFILE '/tmp/rcnry.txt' INTO TABLE `wp_users`;\n", kind: "LOAD DATA", held: true},
		{name: "INSERT SELECT", reason: "an INSERT ... SELECT copies rows that the run cannot see", stmt: "INSERT INTO `wp_users` SELECT * FROM `x` WHERE `a` = 'rcnry';\n", kind: "INSERT", held: true},
		{name: "INSERT with a column list and SELECT", reason: "an INSERT ... SELECT copies rows that the run cannot see", stmt: "INSERT INTO `wp_users` (`ID`) SELECT 'rcnry';\n", kind: "INSERT", held: true},
		{name: "INSERT SET", reason: "an INSERT ... SET, whose values the run does not read", stmt: "INSERT INTO `wp_users` SET `user_login` = 'rcnry';\n", kind: "INSERT", held: true},
		{name: "INSERT DELAYED", reason: "a form of the statement that the run does not read", stmt: "INSERT DELAYED INTO `wp_users` VALUES (5,'rcnry');\n", kind: "INSERT", held: true},
		{name: "REPLACE SELECT", reason: "an INSERT ... SELECT copies rows that the run cannot see", stmt: "REPLACE INTO `wp_users` SELECT 'rcnry';\n", kind: "REPLACE", held: true},
		{name: "a literal in ON DUPLICATE KEY UPDATE", reason: "a literal value in its ON DUPLICATE KEY UPDATE clause", kind: "INSERT",
			stmt: "INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (6,'a') ON DUPLICATE KEY UPDATE `user_login` = 'rcnry_dup';\n"},
		{name: "NULL in ON DUPLICATE KEY UPDATE", reason: "a literal value in its ON DUPLICATE KEY UPDATE clause", kind: "INSERT",
			stmt: "INSERT INTO `wp_users` VALUES (6,'a') ON DUPLICATE KEY UPDATE `ID` = VALUES(`ID`), `user_login` = NULL;\n"},
		{name: "an expression in ON DUPLICATE KEY UPDATE", reason: "an ON DUPLICATE KEY UPDATE clause other than column = VALUES(column)", kind: "INSERT",
			stmt: "INSERT INTO `wp_users` VALUES (6,'a') ON DUPLICATE KEY UPDATE `user_login` = CONCAT('rcnry', `user_login`);\n"},
		{name: "REPLACE with ON DUPLICATE KEY UPDATE", reason: "a form of the statement that the run does not read", kind: "REPLACE",
			stmt: "REPLACE INTO `wp_users` VALUES (6,'a') ON DUPLICATE KEY UPDATE `ID` = VALUES(`ID`);\n"},
		{name: "a function as a row value", reason: "a row value that is not a literal", stmt: "INSERT INTO `wp_users` VALUES (7, CONCAT('rcnry'));\n", kind: "INSERT"},
		{name: "an expression as a row value", reason: "a row value that is not a literal", stmt: "INSERT INTO `wp_users` VALUES (7, 1+1);\n", kind: "INSERT"},
		{name: "rows of different lengths", reason: "a row whose number of values differs from the first row's", stmt: "INSERT INTO `wp_users` VALUES (8,'a'),(9);\n", kind: "INSERT"},
		{name: "a row longer than its column list", reason: "a row whose number of values differs from its column list", stmt: "INSERT INTO `wp_users` (`ID`) VALUES (10,'rcnry');\n", kind: "INSERT"},
		{name: "an INSERT in a conditional comment", reason: "an INSERT with a conditional comment", stmt: "/*!40000 INSERT INTO `wp_users` VALUES (11,'rcnry') */;\n", kind: "INSERT", held: true},
		{name: "a table name with a database name", reason: "a table name with a database name", stmt: "INSERT INTO `db`.`wp_users` VALUES (12,'rcnry');\n", kind: "INSERT", held: true},
		{name: "an introducer it does not know", reason: "a charset introducer that the run does not know", stmt: "INSERT INTO `wp_users` VALUES (13,_sjis'rcnry');\n", kind: "INSERT"},
		{name: "a hex literal with an odd number of digits", reason: "a hex literal with an odd number of digits or a byte that is not a hex digit", stmt: "INSERT INTO `wp_users` VALUES (14,X'abc');\n", kind: "INSERT"},
		{name: "CREATE TABLE SELECT", reason: "a CREATE TABLE ... SELECT copies rows that the run cannot see", stmt: "CREATE TABLE `wp_copy` SELECT * FROM `wp_users` WHERE `a` = 'rcnry';\n",
			kind: "CREATE TABLE", held: true},
		{name: "CREATE TABLE AS SELECT after its columns", reason: "a CREATE TABLE ... SELECT copies rows that the run cannot see", kind: "CREATE TABLE",
			stmt: "CREATE TABLE `wp_copy` (`a` int) AS SELECT 'rcnry';\n"},
		{name: "CREATE INDEX", reason: "a statement of a kind that the run does not read", stmt: "CREATE INDEX `i` ON `wp_users` (`user_login`);\n", kind: "CREATE INDEX", held: true},
		{name: "a statement it does not know", reason: "a statement of a kind that the run does not read", stmt: "rcnry_word ('rcnry');\n", kind: "statement", held: true},
		{name: "a backslash command", reason: "a backslash outside a string", stmt: "\\! echo rcnry\n", kind: "statement", held: true},
		{name: "a delimiter inside a conditional comment", reason: "the statement ends inside a conditional comment", stmt: "/*!40101 SET @a = 'rcnry'; */;\n", kind: "SET"},
		{name: "a DELIMITER line with a quote", reason: "a DELIMITER line without one delimiter of plain characters", stmt: "DELIMITER '$$'\n", kind: "DELIMITER", held: true},
		{name: "UPDATE in a DELIMITER ;; block", reason: "a statement of a kind that the run does not read", before: stopBase + "DELIMITER ;;\n", kind: "UPDATE", delim: ";;", held: true,
			stmt: "UPDATE `wp_users` SET `user_login` = 'rcnry_delim';;\nDELIMITER ;\n"},
		{name: "UPDATE after CRLF lines", reason: "a statement of a kind that the run does not read", before: "SET a = 1;\r\nSET b = 2;\r\n", kind: "UPDATE", held: true,
			stmt: "UPDATE `wp_users` SET `user_login` = 'rcnry';\r\n"},
		{name: "SET character_set_client", reason: "the charset gbk can hold a backslash byte inside a character", stmt: "/*!40101 SET character_set_client = gbk */;\n", kind: "SET"},
		{name: "SET @@session.character_set_client", reason: "the charset sjis can hold a backslash byte inside a character", stmt: "SET @@session.character_set_client = 'sjis';\n", kind: "SET"},
		{name: "SET character_set_client after another variable", reason: "the charset big5 can hold a backslash byte inside a character", stmt: "SET sql_mode = '', character_set_client = big5;\n", kind: "SET"},
		{name: "SET CHARACTER SET", reason: "the charset utf16 is not byte-based", stmt: "SET CHARACTER SET utf16;\n", kind: "SET CHARACTER SET"},
	}
	// Every charset of D-11, in the plain and the conditional form.
	for i, cs := range []string{"big5", "cp932", "gb18030", "gbk", "sjis", "ucs2", "utf16", "utf16le", "utf32"} {
		stmt := "SET NAMES " + strings.ToUpper(cs) + ";\n"
		if i%2 == 0 {
			stmt = "/*!40101 SET NAMES " + cs + " */;\n"
		}
		reason := "the charset " + cs + " can hold a backslash byte inside a character"
		if i >= 5 {
			reason = "the charset " + cs + " is not byte-based"
		}
		cases = append(cases, stopCase{name: "SET NAMES " + cs, stmt: stmt, kind: "SET NAMES", reason: reason})
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.before == "" {
				c.before = stopBase
			}
			if c.delim == "" {
				c.delim = ";"
			}
			res := readAll(t, []byte(c.before+c.stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a *dump.Error", res.err)
			}
			line := strings.Count(c.before, "\n") + 1
			if e.Input != "dump.sql" || e.Line != line || e.Kind != c.kind {
				t.Errorf("error at %s:%d kind %q, want dump.sql:%d kind %q: %v", e.Input, e.Line, e.Kind, line, c.kind, e)
			}
			if e.Reason != c.reason {
				t.Errorf("reason %q, want %q", e.Reason, c.reason)
			}
			if prefix := fmt.Sprintf("dump.sql:%d: %s: ", line, c.kind); !strings.HasPrefix(e.Error(), prefix) {
				t.Errorf("error %q does not start with %q", e.Error(), prefix)
			}
			if strings.Contains(strings.ToLower(e.Error()), canary) {
				t.Errorf("error %q holds a value of the dump", e.Error())
			}
			if got := res.r.Delimiter(); got != c.delim {
				t.Errorf("delimiter at the stop = %q, want %q", got, c.delim)
			}
			if !bytes.HasPrefix([]byte(c.before+c.stmt), res.raw) {
				t.Errorf("the returned tokens are not a prefix of the input: %q", res.raw)
			}
			if c.held && string(res.raw) != c.before {
				t.Errorf("returned tokens of the refused statement: %q", res.raw[min(len(res.raw), len(c.before)):])
			}
			if _, err := res.r.Next(); err != res.err { //nolint:errorlint // the same error value, by contract
				t.Errorf("the next call returned %v, want the same error", err)
			}
		})
	}
}
