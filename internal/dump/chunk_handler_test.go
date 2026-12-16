package dump_test

import "testing"

// F-68, D-38: a DECLARE ... HANDLER FOR <cond> whose action is a BEGIN ... END block
// (or a bare IF) is valid MySQL; its END must not close the outer BEGIN.
func TestReaderPassesAHandlerWhoseActionIsACompoundStatement(t *testing.T) {
	for _, chunk := range []string{
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW BEGIN DECLARE CONTINUE HANDLER FOR SQLWARNING BEGIN END; SET NEW.a = 1; END */;;",
		"CREATE PROCEDURE `p`() BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN ROLLBACK; END; SELECT 1; END;;",
		"CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR NOT FOUND IF 1 THEN SET @d = 1; END IF; SELECT 1; END;;",
	} {
		t.Run(chunk, func(t *testing.T) {
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}
