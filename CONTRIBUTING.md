# Contribute to wanonymizer

This page tells how to report a problem or an idea, and how to change the
tool, its tests, or its docs with a pull request. Everyone who takes part
follows the [code of conduct](CODE_OF_CONDUCT.md).

**Never put real data in an issue, a test, or a pull request.** They are
public. Every name, email, phone number, address, and key in them is made
up. A real dump, or a part of one, never belongs there.

## Report a problem or an idea

- A bug, such as personal data that stayed in the output: the
  [Bug report form](https://github.com/stefanoginella/wanonymizer/issues/new?template=bug_report.yml).
  [Test the tool on a real site](docs/tester-guide.md) tells how to find
  the place of a value, and how to show the problem with a made-up dump.
- An idea, such as a plugin that has no rules yet: the
  [Idea form](https://github.com/stefanoginella/wanonymizer/issues/new?template=idea.yml).
- A question:
  [Discussions](https://github.com/stefanoginella/wanonymizer/discussions).
- A security problem: in private, as the
  [security policy](SECURITY.md) tells.

One person maintains this project, so an answer can take some time.

## Which changes need an issue first

| Change | What to do |
|---|---|
| a new pack, or a new behavior, such as a new flag or another replacement | Open an issue with the Idea form, and wait for the answer before you write code. A change that does not fit the project then costs you no work. |
| a small fix, a test, or a docs change | Open a pull request at once. |

When you are not sure, open an issue first.

For a new pack, follow
[A built-in pack for everyone](docs/plugin-guide.md#a-built-in-pack-for-everyone)
instead of the steps below: it has every step, from the issue to the pull
request.

## Set up the project

You need Git, Go, `make`, and `curl`. [Development](docs/development.md)
gives the version of Go, and what else Linux and Windows need.

Fork the repository on GitHub. Then clone your fork, make a branch, and
run the short tests, which must pass before you change anything:

```sh
git clone https://github.com/<your-name>/wanonymizer.git
cd wanonymizer
git switch -c <branch>
go test -short ./...
```

Install the tools of the checks into the folder `bin/` of the clone, on
macOS or Linux:

```sh
make tools
```

The folder `.specstral/`, `AGENTS.md`, and `CLAUDE.md` are for the
maintainer's own way of work. You need no tool for them, and a pull
request leaves them as they are.

## Make the change

- Keep the [rules that no change may break](.specstral/constitution.md#non-negotiables).
  For example, the tool opens no network connection, and no report or
  error holds a value of the dump.
- Add a test for each change of the behavior. For a fix, write a test that
  fails without the fix. The tests are Go tests, in the `_test.go` files
  next to the code.
- For a changed rule of a pack, the test gives each value that must go a
  made-up mark, and checks that no mark is in the output. The plugin
  guide has [an example](docs/plugin-guide.md#step-3-add-a-test), and
  tells which emails and phone numbers to use.
- Change the docs with the behavior. Each topic has one page in `docs/`.
  Change the `README.md` only when it names what you changed: it has at
  most 200 lines.
- Never write that the output is anonymous, or that it meets a law. Say
  what the tool changes and what stays.
- Leave the changelog as it is: the maintainer writes it at the release.

## Run the checks

For a docs change, run the tests of the docs, which take a few seconds.
They check the links of `README.md` and `docs/`:

```sh
go test -short -run 'Docs|Readme' ./cmd/wanonymizer/
```

For every other change, run all the checks:

```sh
make check
```

This takes several minutes. While you work, `go test -short ./...` is
faster. [Development](docs/development.md) tells what each check does,
and how to run only a part of them.

### When a test with recorded outputs fails

Some tests compare a run with outputs that were recorded once, in the
files `m009-base*` and `m011-base*` of the `testdata/` folders. Their
messages name "the base". A change of the output or of a line of the
report can fail them:

- When you did not want to change what the message shows, correct your
  code.
- When you did, leave these tests and their files as they are. Never
  record the files again. Name the tests that fail in the pull request,
  and say why.

The files `*.want.sql` are of another kind: they say what the output of a
test dump must be. When you change a rule, change them too. Those of
WooCommerce, its extensions, and the forms are written by the `gen-*.py`
scripts in the same folder, so change the script.

`make check` stops at the first check that fails. When only these tests
fail, run the checks that come after them:

```sh
make test-memory build deps
```

## Open the pull request

Write each commit message, and the title of the pull request, in the form
of [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/),
with at most 72 characters in the first line:

```text
<type>(<area>): <description>
```

The type is, for example, `feat`, `fix`, `docs`, or `test`. The area is
the part of the code, and you can leave it out with its parentheses. Two
examples are `fix(sweep): find a phone number after a tab` and
`docs: correct a link`.

Push the branch to your fork, and open a pull request to the `main`
branch. Its text starts with a template. Fill in each part: the change and
its reason, the issue, the checks that ran, and the confirmation that no
real data is in it. When a check fails and you do not know why, open the
pull request all the same, and say so.
