//go:build sites

// This test needs Docker: make sites-test.

package main_test

import (
	"encoding/base64"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readWithPHP gives each value to unserialize of the PHP that runs the test
// sites, and returns what PHP reads, as JSON. It is "false" for a value that
// PHP cannot read, or reads only with a warning.
func readWithPHP(t *testing.T, values []string) []string {
	t.Helper()
	image := regexp.MustCompile(`(?m)^ *image: (wordpress:\S+)$`).
		FindStringSubmatch(readDump(t, filepath.Join(coreSite, "compose.yaml")))
	if image == nil {
		t.Fatal("compose.yaml names no image of WordPress")
	}
	const script = `
		set_error_handler( fn() => throw new Exception() );
		foreach ( file( "php://stdin" ) as $line ) {
			try {
				$value = unserialize( base64_decode( $line ), array( "allowed_classes" => false ) );
				echo json_encode( $value, JSON_INVALID_UTF8_SUBSTITUTE | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ), "\n";
			} catch ( Exception ) {
				echo "false\n";
			}
		}`
	var input strings.Builder
	for _, value := range values {
		input.WriteString(base64.StdEncoding.EncodeToString([]byte(value)) + "\n")
	}
	cmd := exec.Command("docker", "run", "--rm", "--interactive", "--network", "none", image[1], "php", "-r", script)
	cmd.Stdin = strings.NewReader(input.String())
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("docker run: %v", err)
	}
	read := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(read) != len(values) {
		t.Fatalf("PHP gave %d answers, want %d", len(read), len(values))
	}
	return read
}

// In the two dumps, PHP can read each value with a rule for its fields. In a
// latin1 table, it gets one byte for each character of the dump.
//
// M-004.AC-04
func TestPHPReadsEachChangedValue(t *testing.T) {
	pairs := map[rune]byte{}
	for b, special := range windows1252 {
		pairs[special] = b
	}
	for _, name := range []string{"mysql-mysqldump", "latin1-phpmyadmin"} {
		t.Run(name, func(t *testing.T) {
			copied, _ := anonymize(t, readDump(t, export(name)))

			var values, keys []string
			for _, table := range tablesIn(t, copied) {
				core := coreTableOf(table.columns)
				if core.fields == nil {
					continue
				}
				for _, row := range table.rows {
					key := row[core.key].value(t)
					if core.fieldsOf(key) == nil {
						continue
					}
					value := row[core.value].value(t)
					if strings.Contains(table.options, "CHARSET=latin1") {
						var stored []byte
						for _, c := range value {
							if b, ok := pairs[c]; ok {
								stored = append(stored, b)
							} else {
								stored = append(stored, byte(c)) //nolint:gosec // each other character is one byte
							}
						}
						value = string(stored)
					}
					values, keys = append(values, value), append(keys, key)
				}
			}
			if !slices.Contains(keys, "widget_rss") || len(keys) < 4 {
				t.Fatalf("the output has the values %q, want the RSS widget and three images", keys)
			}
			for i, read := range readWithPHP(t, values) {
				var fields map[string]any
				if err := json.Unmarshal([]byte(read), &fields); err != nil {
					t.Errorf("PHP cannot read the value of %s: %q", keys[i], values[i])
				}
				if image, ok := fields["image_meta"].(map[string]any); ok && image["credit"] != "" {
					t.Errorf("PHP reads the credit %q of an image, want it empty", image["credit"])
				}
			}
		})
	}
}
