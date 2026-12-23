package dump_test

import "testing"

// Q-012.AC-03 (D-03): spaces and plain comments may stand between the
// partition rule's conditional comment and the delimiter, as UpdraftPlus
// ends each CREATE TABLE with " ;".
func TestReaderPassesSpacesAndCommentsAfterThePartitionRule(t *testing.T) {
	for _, end := range []string{" ;\n", "\n;\n", " /* a comment */ ;\n", " -- a comment\n;\n", " # a comment\n;\n"} {
		t.Run(end, func(t *testing.T) {
			mustRead(t, []byte(stopBase+"CREATE TABLE `x` (`a` int)\n/*!50100 PARTITION BY KEY (`a`)\nPARTITIONS 4 */"+end))
		})
	}
}
