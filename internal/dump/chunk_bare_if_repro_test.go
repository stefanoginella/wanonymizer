package dump_test

import "testing"

// A trigger, routine, or event body that is a bare compound statement
// (no BEGIN) holds a ";" that is the body's, and MySQL accepts it.
func TestReaderPassesABareCompoundBodyRepro(t *testing.T) {
	for _, chunk := range []string{
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW IF NEW.a IS NULL THEN SET NEW.a = 0; END IF */;;",
		"CREATE TRIGGER `t` BEFORE INSERT ON `x` FOR EACH ROW IF NEW.a IS NULL THEN SET NEW.a = 0; END IF;;",
		"CREATE PROCEDURE `p`() WHILE 0 DO SELECT 1; END WHILE;;",
	} {
		t.Run(chunk, func(t *testing.T) {
			mustRead(t, []byte(stopBase+"DELIMITER ;;\n"+chunk+"\nDELIMITER ;\n"))
		})
	}
}
