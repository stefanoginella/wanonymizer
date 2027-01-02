package dump_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// mysqldump and mariadb-dump put each trigger and view into a conditional
// comment. A */ in a text or a line comment there does not end it. These
// lines are from exports of MySQL 8.4.13 and MariaDB 11.8.10.
//
// M-004.AC-02 (M-003 F-04)
func TestCopyKeepsATriggerOrViewThatHoldsACommentEnd(t *testing.T) {
	for name, text := range map[string]string{
		"trigger of mysqldump":      "DELIMITER ;;\n/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `clean_note` BEFORE INSERT ON `wp_notes` FOR EACH ROW SET NEW.note = REPLACE(NEW.note, '*/', '') */;;\nDELIMITER ;\n",
		"trigger of mariadb-dump":   "DELIMITER ;;\n/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER clean_note BEFORE INSERT ON wp_notes FOR EACH ROW SET NEW.note = REPLACE(NEW.note, '*/', '') \n*/;;\nDELIMITER ;\n",
		"line comment in a trigger": "DELIMITER ;;\n/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `count_job` BEFORE INSERT ON `wp_jobs` FOR EACH ROW BEGIN\n  -- the pattern */5 counts as one\n  SET NEW.n = 1;\nEND */;;\nDELIMITER ;\n",
		"view":                      "/*!50001 CREATE ALGORITHM=UNDEFINED */\n/*!50013 DEFINER=`root`@`localhost` SQL SECURITY DEFINER */\n/*!50001 VIEW `wp_jobs_often` AS select `wp_jobs`.`id` AS `id` from `wp_jobs` where (`wp_jobs`.`plan` = '*/5 * * * *') */;\n",
	} {
		t.Run(name, func(t *testing.T) {
			var copied bytes.Buffer
			if _, err := dump.Copy(&copied, strings.NewReader(text), nil); err != nil {
				t.Fatalf("Copy stopped: %v", err)
			}
			if copied.String() != text {
				t.Errorf("Copy changed %q to %q", text, copied.String())
			}
		})
	}
}
