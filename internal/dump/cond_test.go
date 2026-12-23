package dump_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-63, D-35: where a conditional comment may be skipped by one
// supported server and run by another, or opens or closes inside a
// statement that sets a mode, a charset, or a variable, or that changes
// a table, the run stops; the forms that the dump tools write pass, the
// partition rule at the end of a CREATE TABLE included (Q-012.AC-03,
// D-01, which replaces M-002 D-41 for it).
// MariaDB skips a five-digit /*! of 50700 or more (F-01).
func TestReaderStopsWhereAServerMaySkipAConditionalComment(t *testing.T) {
	for _, stmt := range []string{
		// Inside a SET, an ALTER, a CREATE TABLE: an item hidden or split.
		"SET sql_mode = /*!99999 'TRADITIONAL', @w = */ 'NO_BACKSLASH_ESCAPES';\n",
		"SET NAMES /*!99999 utf8mb4, @w = */ latin1;\n",
		"/*!40101 SET @a = 1 */, sql_mode = 'ANSI';\n",
		"ALTER TABLE `x` MODIFY `a` int /*!99999 , ENGINE=InnoDB */ FIRST;\n",
		"ALTER TABLE `x` ENGINE=InnoDB /*!40101 , ADD `b` int */;\n",
		"/*!50003 CREATE*/ /*!50003 TABLE `x` (`a` int) */;\n",
		"DROP TABLE `x` /*!40101 , `y` */;\n",
		// At the head: a statement that one server skips.
		"/*!99999 SET sql_mode = 'TRADITIONAL' */;\n",
		"/*M!100100 SET NAMES utf8mb4 */;\n",
		"/*!401011 SET sql_mode = '' */;\n",
		"/*!8040 SET character_set_client = latin1 */;\n",
		"/*!99999 SET @m = @@sql_mode */;\nSET sql_mode = @m;\n",
		"/*!99999 DROP TABLE `x` */;\n",
		"/*!99999 CREATE TABLE `x` (`a` int) */;\n",
		"/*M!100100 ALTER TABLE `x` ADD `b` int */;\n",
		"/*!99999 USE `db` */;\n",
		"/*!80400 DROP TABLE IF EXISTS `x` */;\n",
		"/*!50700 DROP TABLE IF EXISTS `x` */;\n",
		"/*!80000 SET @m = @@sql_mode */;\nSET sql_mode = @m;\n",
		// A skipped part that leaves another statement for one server.
		"/*!99999 CREATE*/ TABLE `x`;\n",
		"/*!99999 CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW */ SET sql_mode = 'NO_BACKSLASH_ESCAPES';\n",
		"CREATE DATABASE `db` /*M!100100 DEFAULT CHARSET utf8mb4 */;\n",
		"CREATE DATABASE `db` /*!80016 DEFAULT ENCRYPTION='X' */;\n",
		"CREATE DATABASE `db` /*!80016  DEFAULT ENCRYPTION='N' */;\n",
		"CREATE DATABASE `db` /*!80016 DEFAULT ENCRYPTION='N' COMMENT 'c' */;\n",
		"CREATE DATABASE `db` /*!80017 DEFAULT ENCRYPTION='N' */;\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
			for _, w := range []string{"'", "`", "@"} {
				if strings.Contains(e.Reason, w) {
					t.Errorf("reason %q holds a byte of the statement", e.Reason)
				}
			}
		})
	}
	for _, stmt := range []string{
		"/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;\n/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;\n",
		"/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;\n" +
			"/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;\n",
		"/*!50503 SET NAMES utf8mb4 */;\n",
		"/*! SET sql_mode = '' */;\n",
		"/*!40000 ALTER TABLE `x` DISABLE KEYS */;\n",
		"/*!50699 DROP TABLE IF EXISTS `x` */;\n",
		"CREATE TABLE `x` (`a` int) /*!50100 PARTITION BY KEY (`a`) */;\n",
		"CREATE DATABASE /*!32312 IF NOT EXISTS*/ `db` /*!40100 DEFAULT CHARACTER SET utf8mb4 */ /*!80016 DEFAULT ENCRYPTION='N' */;\n",
		"CREATE DATABASE `db` /*!80016 DEFAULT ENCRYPTION='Y' */;\n",
		"/*!99999 CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW SET NEW.a = 1 */;\n",
	} {
		t.Run("passes "+stmt, func(t *testing.T) {
			mustRead(t, []byte(stopBase+stmt))
		})
	}
}
