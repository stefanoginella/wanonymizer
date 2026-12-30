#!/bin/sh
# Prints true when a pull request only adds or changes Markdown files
# outside testdata/ and testsites/, else false. After true, GitHub skips
# the checks, so each doubt prints false.
# Usage: scripts/markdown-only.sh <merge commit of the pull request>
# GitHub makes this merge commit: its first parent is the base branch, and
# its second parent is the last commit of the pull request.
set -eu
export LC_ALL=C

full() {
	echo "markdown-only: $1, so the checks run in full" >&2
	echo false
	exit
}

[ "$#" -eq 1 ] || full 'the call does not name one commit'
merge=$1
git rev-parse --verify --quiet "$merge^2^{commit}" >/dev/null ||
	full 'the commit is not a merge, or its parents are not here'

# Without renames, a renamed file is a deleted file and an added file.
changes=$(git -c core.quotePath=false diff-tree -r --no-renames \
	"$merge^1" "$merge") || full 'git cannot list the changed files'
[ -n "$changes" ] || full 'no file is changed'

# A line is ":<old mode> <new mode> <old hash> <new hash> <status>", a tab,
# and the path. The mode of a regular file starts with 100, so a link is
# no Markdown file. Git puts a path with a line break in quotes, so such a
# path does not end in .md.
printf '%s\n' "$changes" | awk -F '\t' '
	$1 !~ /^:(000000|100...) 100... .* [AM]$/ ||
	$2 !~ /\.md$/ || $2 ~ /(^|\/)(testdata|testsites)\// { exit 1 }' ||
	full 'the change is not only added or changed Markdown files'
echo true
