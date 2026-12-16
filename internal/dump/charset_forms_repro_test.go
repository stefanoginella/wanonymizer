package dump_test

import "testing"

// The D-11 charset stop on forms other than a plain name or string.
func TestCharsetFormsRepro(t *testing.T) {
	for _, stmt := range []string{
		"SET character_set_client = 'sjis';\n", // control: stops
		"SET NAMES _utf8'sjis';\n",
		"SET character_set_client = 0x736a6973;\n",
		"SET character_set_client = 'sj' 'is';\n",
		"SET character_set_client = CONCAT('sj','is');\n",
		"SET character_set_client = _utf8mb4'sjis';\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			if res.err == nil {
				t.Errorf("no stop on %q", stmt)
			}
		})
	}
}
