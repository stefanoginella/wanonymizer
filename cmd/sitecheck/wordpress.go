package main

import (
	"context"
	"embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The PHP files run inside the copy, and copy.yaml is a part of its setup.
//
//go:embed wordpress
var wordpressFiles embed.FS

func wordpressFile(name string) string {
	text, err := wordpressFiles.ReadFile("wordpress/" + name)
	if err != nil {
		panic(err) // the file is not in the program
	}
	return string(text)
}

// homeSpot is the cell with the address of the site.
var homeSpot = spot{"options", "option_value", map[string]string{"option_name": "home"}}

var validAddress = regexp.MustCompile(`^https?://[\w.:/-]+$`)

// personImages returns the IDs of the images that are named after a person.
// The tool changes the name in the dump, but not the file, so such an image
// is missing in a copy.
func personImages(entries []entry) []string {
	var ids []string
	for _, e := range entries {
		for _, p := range e.Places {
			if p.Table == "postmeta" && p.Where["meta_key"] == "_wp_attached_file" {
				ids = append(ids, p.Where["post_id"])
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// A finding is what a check found, such as one of a PHP file.
type finding struct {
	Looked   int      `json:"looked"`   // the number of things that it looked at
	Problems []string `json:"problems"` // without any data of the site
	Skipped  string   `json:"skipped"`  // why it could not look
}

func (f finding) outcome() outcome {
	result := failedIf(f.Problems)
	switch {
	case result.state == failed:
		result.gap = f.Skipped
	case f.Skipped != "":
		return without(f.Skipped)
	case f.Looked == 0:
		return without("there is nothing to look at")
	}
	return result
}

// readFindings reads the answer of a PHP file. It accepts no answer that is
// cut, or that leaves out a check.
func readFindings(answer string, checks []string) (map[string]finding, error) {
	var findings map[string]finding
	err := json.Unmarshal([]byte(answer), &findings, json.RejectUnknownMembers(true))
	complete := err == nil && len(findings) == len(checks)
	for _, name := range checks {
		complete = complete && findings[name].Problems != nil
	}
	if !complete {
		return nil, errors.New("the answer of a PHP file is not complete, or has an unknown form")
	}
	return findings, nil
}

// startCopy starts the rest of the copy, next to its web server. When the
// web server can reach the internet, it stops and says so.
func (d *containers) startCopy(ctx context.Context) (wayOut string, err error) {
	ctx, cancel := limited(ctx)
	defer cancel()
	const name = "way out"
	answer, err := d.run(ctx, "wordpress", wordpressFile("way-out.php"), "php")
	if err != nil {
		return "", fmt.Errorf("the test request to the internet did not run: %w", err)
	}
	findings, err := readFindings(answer, []string{name})
	if err != nil {
		return "", fmt.Errorf("the test request to the internet: %w", err)
	}
	switch result := findings[name].outcome(); result.state {
	case failed:
		return "the copy has a way out to the internet: " + strings.Join(result.reasons, ", "), nil
	case notRun:
		return "", errors.New("the test request to the internet: " + strings.Join(result.reasons, ", "))
	}

	if _, err := d.compose(ctx, nil, "build", "--quiet", "wp-cli"); err != nil {
		return "", explain(err)
	}
	return "", d.up(ctx, "wp-cli")
}

// checkWordPress runs the checks that need WordPress. Those that only read
// come first, because a write can repair or change what they look at. The
// first one runs before WordPress starts, which writes too. The log comes
// last, because it has the errors of all requests.
func (s *summary) checkWordPress(ctx context.Context, d *containers, home string, leftOut []string, expected expectedChanges) {
	ctx, cancel := limited(ctx)
	defer cancel()
	wp := []string{"wp", "eval-file", "-"}
	s.runPHP(ctx, d, "values.php", []string{"readable values"}, "php", "--", unchangedDatabase, expected.file)
	s.checks["start"] = d.openHome(ctx, home)
	if s.checks["start"].state == passed {
		s.runPHP(ctx, d, "read.php", []string{"start", "blocks", "pages", "links and images", "rest api"},
			slices.Concat(wp, []string{unchangedDatabase}, leftOut)...)
		s.runPHP(ctx, d, "admin.php", []string{"login", "admin pages"}, wp...)
		s.runPHP(ctx, d, "write.php", []string{"writing"}, wp...)
	}
	s.checks["php log"] = d.checkLog(ctx)
	s.skipChecks("WordPress does not start")
}

// openHome tells if WordPress starts. WP-CLI could not say why it does not.
func (d *containers) openHome(ctx context.Context, home string) outcome {
	if !validAddress.MatchString(home) {
		return without("the unchanged export names no address of the site")
	}
	status, err := d.run(ctx, "wordpress", "", "curl", "--silent", "--max-time", "60",
		"--output", "/dev/null", "--write-out", "%{http_code}", home+"/")
	if err != nil {
		return without("the home page gives no answer: " + err.Error())
	}
	if status != "200" {
		return failedIf([]string{"the home page has the status " + status})
	}
	return outcome{state: passed}
}

// runPHP gives a PHP file to a command in the container of WP-CLI, and an
// outcome to each of the checks that are in the file.
func (s *summary) runPHP(ctx context.Context, d *containers, file string, checks []string, command ...string) {
	// This is one text, so the start of the second file is left out.
	text := wordpressFile("common.php") + strings.TrimPrefix(wordpressFile(file), "<?php")
	answer, err := d.run(ctx, "wp-cli", text, command...)
	var findings map[string]finding
	if err == nil {
		findings, err = readFindings(answer, checks)
	}
	for _, name := range checks {
		if err != nil {
			s.checks[name] = without(err.Error())
		} else {
			s.checks[name] = findings[name].outcome()
		}
	}
}

// phpLog is the file that copy.yaml names.
const phpLog = "/var/www/html/wp-content/debug.log"

var (
	logEntry = regexp.MustCompile(`(?m)^\[\d\d-[A-Z][a-z]{2}-\d{4} \d\d:\d\d:\d\d [\w/+:-]+\] `)

	// The message can have several lines and can hold data, so only its kind
	// and the place in the code are printed. PHP has a name of its own for
	// code from its standard input, such as values.php.
	phpMessage = regexp.MustCompile(`(?s)^PHP ([A-Z][a-z]+(?: [a-z]+)*):  .* in ([\w./:-]+|Standard input code)(?:\(\d+\) : eval\(\)'d code)? on line (\d+)\s*$`)

	// read.php causes this warning.
	testMessage = regexp.MustCompile(`^PHP Warning:  sitecheck tests the log in \S+/sitecheck-log-test\.php on line \d+\s*$`)

	// WordPress writes this warning when it cannot reach WordPress.org, but
	// only in its debug mode.
	networkMessage = regexp.MustCompile(`^PHP Warning:  (?:get_core_checksums|plugins_api|themes_api|translations_api|wp_update_plugins|wp_update_themes|wp_version_check)\(\): ` +
		regexp.QuoteMeta(`An unexpected error occurred. Something may be wrong with WordPress.org or this server&#8217;s configuration. `+
			`If you continue to have problems, please try the <a href="https://wordpress.org/support/forums/">support forums</a>. `+
			`(WordPress could not establish a secure connection to WordPress.org. Please contact your server administrator.)`) +
		` in /var/www/html/wp-includes/functions\.php on line \d+\s*$`)
)

// checkLog looks at all errors of PHP in both containers.
func (d *containers) checkLog(ctx context.Context) outcome {
	log, err := d.run(ctx, "wordpress", "", "cat", phpLog)
	if err != nil {
		return without("sitecheck cannot read the PHP log: " + err.Error())
	}
	tested := false
	counts := map[string]int{}
	starts := logEntry.FindAllStringIndex(log, -1)
	if log != "" && (len(starts) == 0 || starts[0][0] > 0) {
		counts["a text of an unknown form"]++
	}
	for i, start := range starts {
		end := len(log)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		message := log[start[1]:end]
		switch parts := phpMessage.FindStringSubmatch(message); {
		case testMessage.MatchString(message):
			tested = true
		case networkMessage.MatchString(message):
		case parts != nil:
			file := strings.TrimPrefix(parts[2], "/var/www/html/")
			counts[fmt.Sprintf("%s in %s on line %s", parts[1], file, parts[3])]++
		case strings.HasPrefix(message, "WordPress database error "):
			counts["an error of the database"]++
		default:
			counts["a message that is not from PHP itself"]++
		}
	}
	reasons := counted(counts)
	if len(reasons) == 0 && !tested {
		return without("the log does not hold the warning that sitecheck caused")
	}
	return failedIf(reasons)
}
