package main_test

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func pack(t *testing.T, text string) string {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.String()
}

// M-003.AC-06
func TestGzipIsReadByItsContentAndWrittenByTheNameOfTheOutput(t *testing.T) {
	dump := readDump(t, export("mysql-mysqldump"))
	// The second part starts inside a value of the users table.
	cut := strings.Index(dump, "Birkenfeldt'")
	if cut < 0 {
		t.Fatal("the dump does not hold the name Birkenfeldt")
	}
	inputs := []struct{ name, file, content string }{
		{"plain", "dump.sql", dump},
		{"gzip", "dump.sql.gz", pack(t, dump)},
		{"gzip of two parts", "dump.sql.gz", pack(t, dump[:cut]) + pack(t, dump[cut:])},
		{"gzip without .gz in its name", "dump.sql", pack(t, dump)},
	}
	for _, input := range inputs {
		for _, output := range []string{"copy.sql", "copy.sql.gz"} {
			t.Run(input.name+" to "+output, func(t *testing.T) {
				folder := newFolder(t, map[string]string{input.file: input.content})

				r := wanonymizer(t, folder, input.file, "-o", output)

				if r.code != 0 {
					t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
				}
				copied := filesIn(t, folder)[output]
				if strings.HasSuffix(output, ".gz") {
					copied = unpack(t, copied)
				}
				checkUsers(t, dump, copied, "wp_users (7 rows)")
				checkRest(t, dump, copied)
			})
		}
	}
}
