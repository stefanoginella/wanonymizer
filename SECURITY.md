# Security policy

This page tells which versions get security fixes, which problems to
report in private, and how to do it.

## Supported versions

Only the [newest release](https://github.com/stefanoginella/wanonymizer/releases/latest)
gets fixes. Install it first, and check that the problem is still there.

## What to report in private

Report these problems in private, as a public issue would help an
attacker before a fix is there:

- a replacement that can be reversed: someone who has the output can
  compute or confirm the original value from it;
- a real value of the dump in a report or in an error message, as people
  share these texts;
- a dump that attacks the tool: a file made so that the tool runs code,
  writes a file that you did not name, or uses all the memory;
- a changed release file: a download that does not pass the checks of
  [Verify a download](docs/install.md#verify-a-download).

When you are not sure, report it in private.

## What to report in a public issue

Personal data that stayed in the output is a public bug, not a security
report. Use the
[Bug report form](https://github.com/stefanoginella/wanonymizer/issues/new?template=bug_report.yml),
with made-up values only. The same form is for a dump that does not
import, and for a run that fails.

## How to send a private report

Open the
[private report form](https://github.com/stefanoginella/wanonymizer/security/advisories/new).
You need a GitHub account. The report is not public: you and the
maintainer can read it. Write in it:

- the version, from `wanonymizer --version`, your operating system, and
  how you installed the tool;
- the exact command, with its flags;
- a short input that shows the problem;
- what happens, and what an attacker can do with it.

Use made-up values here too. Never send a real dump or a part of one,
and never paste a real name, email, or key: describe where the value
was, and show the problem with an invented one.

## What answer to expect

One person maintains this project, and answers as soon as possible.
There is no fixed time for an answer. The answer comes in the private
report, and a fix comes in a new release. Please do not publish the
problem before that release.
