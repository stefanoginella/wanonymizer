//go:build sites

// This test needs Docker: make sites-test.

package main_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// So many short words give the same invented word more than once, and each
// unique key refuses the import when two users have the same value.
//
// M-003.AC-04
func TestOutputWithUniqueKeysImportsIntoBothServers(t *testing.T) {
	const number = 5_000
	users := []user{
		{"info", "info", "info@a.test", "https://a.test", "Rose"},
		{"info2", "info2", "info@b.test", "https://b.test", "Rose Paris"},
	}
	for i := range number - len(users) {
		users = append(users, madeUpUser(i))
	}
	var inTable, inAlter []string
	for _, column := range replacedColumns {
		key := "UNIQUE KEY `one_" + column + "` (`" + column + "`)"
		inTable = append(inTable, key)
		inAlter = append(inAlter, "ADD "+key)
	}
	dumps := []struct{ name, dump string }{
		{"create_table", dumpStart + createUsers("wp_users", inTable...) + insertUsers("wp_users", users...) + dumpEnd},
		{"alter_table", dumpStart + createUsers("wp_users") + insertUsers("wp_users", users...) +
			"ALTER TABLE `wp_users`\n  " + strings.Join(inAlter, ",\n  ") + ";\n" + dumpEnd},
	}
	copies := map[string]string{}
	for _, d := range dumps {
		copies[d.name], _ = anonymize(t, d.dump)
	}
	compose := startServers(t)

	for _, server := range []string{"mysql", "mariadb"} {
		client := databaseClient(compose, server)
		for _, d := range dumps {
			t.Run(server+" "+d.name, func(t *testing.T) {
				client(t, "", "--execute", "CREATE DATABASE "+d.name)

				client(t, copies[d.name], d.name)

				const count = "SELECT COUNT(*), (SELECT COUNT(DISTINCT INDEX_NAME) FROM information_schema.STATISTICS" +
					" WHERE TABLE_SCHEMA = DATABASE() AND NON_UNIQUE = 0) FROM wp_users"
				// The five keys and the primary key.
				if got := client(t, "", d.name, "--execute", count); got != "5000\t6\n" {
					t.Errorf("the table has %q rows and unique keys, want 5000 and 6", got)
				}
			})
		}
	}
}

// databaseClient returns a function that runs the client of a server with an
// input, and returns what it prints.
func databaseClient(compose func(t *testing.T, input string, args ...string) string, server string) func(t *testing.T, input string, args ...string) string {
	return func(t *testing.T, input string, args ...string) string {
		t.Helper()
		return compose(t, input, append([]string{
			"exec", "-T", server, "sh", "-c",
			`MYSQL_PWD=$MYSQL_ROOT_PASSWORD exec "$0" --user=root --batch --skip-column-names "$@"`, server,
		}, args...)...)
	}
}

// startServers starts the two database servers of the core site, and removes
// them at the end of the test. It returns a function that runs a command of
// docker compose with an input, and returns what it prints.
func startServers(t *testing.T) func(t *testing.T, input string, args ...string) string {
	t.Helper()
	// Two runs at the same time do not share a container.
	project := "wanonymizer-import-" + strings.ToLower(rand.Text()[:12])
	command := func(ctx context.Context, input string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "docker", append([]string{
			"compose", "--progress", "quiet", "--project-name", project,
			"--file", filepath.Join(coreSite, "compose.yaml"),
		}, args...)...)
		// compose.yaml asks for these two. They change nothing here.
		cmd.Env = append(os.Environ(), "SITE_SERVER=mysql", "SITE_CHARSET=utf8mb4")
		cmd.Stdin = strings.NewReader(input)
		cmd.WaitDelay = 10 * time.Second
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if err != nil {
			return stderr.String(), err
		}
		return stdout.String(), nil
	}
	compose := func(t *testing.T, input string, args ...string) string {
		t.Helper()
		out, err := command(t.Context(), input, args...)
		if err != nil {
			t.Fatalf("docker compose %s: %v\n%s", args[0], err, out)
		}
		return out
	}
	t.Cleanup(func() {
		if out, err := command(context.Background(), "", "down", "--volumes", "--timeout", "0"); err != nil {
			t.Errorf("cannot remove the containers of %s: %v\n%s", project, err, out)
		}
	})
	compose(t, "", "pull", "--policy", "missing", "mysql", "mariadb")
	compose(t, "", "up", "--detach", "--wait", "mysql", "mariadb")
	return compose
}
