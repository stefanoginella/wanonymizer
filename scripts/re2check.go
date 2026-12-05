//go:build ignore

// re2check reads a JSON array of regular expressions on stdin and
// writes a JSON array of the same length on stdout: "" for each one
// that Go's regexp (RE2 syntax) compiles, else the compile error.
// scripts/gen-token-patterns.py runs it with go run.
package main

import (
	"encoding/json"
	"os"
	"regexp"
)

func main() {
	var patterns []string
	if err := json.NewDecoder(os.Stdin).Decode(&patterns); err != nil {
		os.Stderr.WriteString("re2check: " + err.Error() + "\n")
		os.Exit(1)
	}
	errs := make([]string, len(patterns))
	for i, p := range patterns {
		if _, err := regexp.Compile(p); err != nil {
			errs[i] = err.Error()
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(errs); err != nil {
		os.Stderr.WriteString("re2check: " + err.Error() + "\n")
		os.Exit(1)
	}
}
