package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

// limit is the longest time for each part of a run: the download of the
// images, the start, the work in the databases, the checks in WordPress, and
// the removal. A whole run of the core site needs some seconds.
const limit = 5 * time.Minute

var errTooLong = fmt.Errorf("the docker command did not end within %s", limit)

// limited gives a part of a run its time limit.
func limited(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeoutCause(ctx, limit, errTooLong)
}

// The databases of a run. WordPress uses the first one, and compose.yaml
// gives it this name.
const (
	changedDatabase   = "wordpress"
	unchangedDatabase = "unchanged"
)

// containers are the containers of one run, from the compose.yaml of the
// site.
type containers struct {
	site    string // the folder
	server  string // the database server, and also the name of its client
	project string
	env     []string
	started bool
}

func newContainers(c call) *containers {
	d := &containers{site: c.site, server: c.build}
	charset := "utf8mb4"
	if c.build == "latin1" {
		d.server, charset = "mariadb", "latin1"
	}
	d.env = append(os.Environ(), "SITE_SERVER="+d.server, "SITE_CHARSET="+charset)
	// Two runs at the same time do not share a container.
	d.project = "wanonymizer-check-" + strings.ToLower(rand.Text()[:12])
	return d
}

// compose runs docker compose and returns its output. When it ends with an
// error code, the error is an exec.ExitError with the error text.
func (d *containers) compose(ctx context.Context, input io.Reader, args ...string) (string, error) {
	args = append([]string{
		"compose", "--progress", "quiet", "--project-name", d.project,
		"--file", filepath.Join(d.site, "compose.yaml"),
	}, args...)
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // the user names the folder
	cmd.Env, cmd.Stdin = d.env, input
	// In a group of its own, docker does not get the Ctrl-C of a terminal.
	// Else it could stop in the middle of a start or of the removal.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.Output()
	if err != nil && ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	return string(out), err
}

// start starts the database server and the web server. It does not wait
// until they are ready.
func (d *containers) start(ctx context.Context) error {
	download, cancel := limited(ctx)
	defer cancel()
	if _, err := d.compose(download, nil, "pull", "--policy", "missing", d.server, "wordpress"); err != nil {
		return explain(err)
	}
	d.started = true
	return d.up(ctx, d.server, "wordpress")
}

// up starts containers, and waits only for those that they depend on. A
// signal does not stop it. Why: a container that docker is making just then
// could stay.
func (d *containers) up(ctx context.Context, services ...string) error {
	ctx, cancel := limited(context.WithoutCancel(ctx))
	defer cancel()
	_, err := d.compose(ctx, strings.NewReader(wordpressFile("copy.yaml")),
		append([]string{"--file", "-", "up", "--detach"}, services...)...)
	return explain(err)
}

// run runs a command in a container and returns what it prints. An error
// has no text of the command, because that can hold data of the dump.
func (d *containers) run(ctx context.Context, service, input string, command ...string) (string, error) {
	out, err := d.compose(ctx, strings.NewReader(input), append([]string{"exec", "-T", service}, command...)...)
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		return "", fmt.Errorf("%s in the container %s ended with %s", command[0], service, exit.ProcessState)
	}
	return out, err
}

// makeDatabase waits for the server and makes the second database.
func (d *containers) makeDatabase(ctx context.Context) error {
	// Over TCP, because the server of the first setup has only a socket.
	_, err := d.compose(ctx, nil, "exec", "-T", d.server, "sh", "-c", `
		export MYSQL_PWD="$MYSQL_ROOT_PASSWORD"
		until "$1" --host=127.0.0.1 --user=root --execute="SELECT 1"; do
			sleep 0.1
		done >/dev/null 2>&1
		exec "$1" --user=root --execute="
			CREATE DATABASE $2;
			GRANT ALL PRIVILEGES ON $2.* TO $MYSQL_USER"`,
		"sh", d.server, unchangedDatabase)
	return explain(err)
}

// remove removes the containers with their networks and volumes, and the
// image that this run built. A signal does not stop it.
func (d *containers) remove(ctx context.Context) error {
	if !d.started {
		return nil
	}
	ctx, cancel := limited(context.WithoutCancel(ctx))
	defer cancel()
	var err error
	for range 2 { // the first try can fail on a container that just stops
		if _, err = d.compose(ctx, nil, "down", "--volumes", "--rmi", "local", "--timeout", "0"); err == nil {
			return nil
		}
	}
	return fmt.Errorf("cannot remove the containers of %s: %w", d.project, explain(err))
}

// explain gives an error the text of docker. It is only for a call that
// gets no text of an export, because docker can repeat what it gets.
func explain(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("there is no docker command")
	}
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		text := []rune(strings.Join(strings.Fields(string(exit.Stderr)), " "))
		if len(text) > 300 { // the cause is at the end
			text = append([]rune("..."), text[len(text)-300:]...)
		}
		return fmt.Errorf("docker ended with %s: %s", exit.ProcessState, cmp.Or(string(text), "no error text"))
	}
	return err
}

// A brokenText is an error in the text that the client of the database
// server got.
type brokenText string

func (b brokenText) Error() string { return string(b) }

// clientError is the start of an error of the client. The rest of the line
// can hold a value, and MariaDB also prints the whole statement before it.
var clientError = regexp.MustCompile(`(?m)^ERROR(?: (\d+) \(\w+\))?(?: at line (\d+))?:`)

// commandsOff is the option that turns the commands of a client off. Why: a
// line of an export, such as "\! <command>", could else run a program in the
// container.
var commandsOff = map[string]string{"mysql": "--skip-commands", "mariadb": "--sandbox"}

// client gives SQL, such as an export, to the client of the database
// server, and returns what it prints, also after an error in the SQL. The
// client runs in the container of the server.
func (d *containers) client(ctx context.Context, database string, sql io.Reader, options ...string) (string, error) {
	// Without this last line, the client did not get or not run all of the
	// text. A text that ends inside a statement gives an error here.
	const end = "all statements ran"
	input := io.MultiReader(sql, strings.NewReader("\nSELECT '"+end+"';\n"))
	out, err := d.compose(ctx, input, slices.Concat([]string{
		"exec", "-T", d.server, "sh", "-c",
		`MYSQL_PWD=$MYSQL_PASSWORD exec "$0" --user="$MYSQL_USER" --batch --skip-column-names "$@"`,
		d.server, commandsOff[d.server],
	}, options, []string{database})...)

	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		code, line := "", ""
		if errs := clientError.FindAllSubmatch(exit.Stderr, -1); errs != nil {
			last := errs[len(errs)-1]
			code, line = string(last[1]), string(last[2])
		}
		switch {
		case line == "" || len(code) == 4 && code[0] == '2': // the connection broke
			return "", fmt.Errorf("the database client in docker ended with %s, error %s",
				exit.ProcessState, cmp.Or(code, "unknown"))
		case code == "":
			return out, brokenText("the client cannot read the text at line " + line)
		}
		return out, brokenText("the statement at line " + line + " gives the error " + code)
	}
	if err != nil {
		return "", err
	}
	out, complete := strings.CutSuffix(out, end+"\n")
	if !complete {
		return out, brokenText("the client stopped before the end")
	}
	return out, nil
}
