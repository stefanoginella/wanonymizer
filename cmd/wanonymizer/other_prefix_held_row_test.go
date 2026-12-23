package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// With --prefix wp_2_, a row of the options or sitemeta table of another
// prefix whose value comes before its key, by the column list of the
// INSERT or by the column order of the CREATE TABLE, is held until its
// key is read. Past 64 MiB, the run stops at that row instead of holding
// it whole, and writes nothing of it.
func TestOtherPrefixRowHeldPastTheCapStopsTheRun(t *testing.T) {
	if testing.Short() {
		t.Skip("reads two dumps of more than 64 MiB")
	}
	for _, c := range []struct{ table, before, after string }{
		{"wp_options", q004OptionsTable("wp_options") +
			"INSERT INTO `wp_options` (`option_value`, `option_name`, `autoload`) VALUES ('",
			"','acme_note','on');\n"},
		{"wp_sitemeta", "CREATE TABLE `wp_sitemeta` (`meta_value` longtext, `meta_key` varchar(255), " +
			"`site_id` bigint unsigned NOT NULL, `meta_id` bigint unsigned NOT NULL);\n" +
			"INSERT INTO `wp_sitemeta` VALUES ('",
			"','acme_note',1,1);\n"},
	} {
		t.Run(c.table, func(t *testing.T) {
			in := readerFile(t, io.MultiReader(
				strings.NewReader(stopBase+c.before+otherPrefixCanary),
				repeated(capBytes, ' '),
				strings.NewReader(c.after)))
			r := runCLI(t, []string{"anonymize", "--prefix", "wp_2_", in}, nil, testutil.SeededReader("other prefix held row"))
			// The users of another prefix keep their names, so only the
			// canary of the held row is checked here, not checkFailedRun's.
			mustExit(t, r, 1)
			if !hasLineWith(r.stderr, "wanonymizer: "+in+":", "INSERT: a row whose values before the ones that its rules need take more than 64 MiB") {
				t.Errorf("stderr has no line of the held row's stop; stderr:\n%s", r.stderr)
			}
			assertNoCanary(t, "stderr", r.stderr, otherPrefixCanary)
			assertNoCanary(t, "stdout", r.stdout, otherPrefixCanary)
			if !bytes.HasSuffix(r.stdout, []byte(failureLine+";\n")) {
				t.Errorf("stdout does not end in %q; its end:\n%q", failureLine+";", r.stdout[max(0, len(r.stdout)-200):])
			}
		})
	}
}
