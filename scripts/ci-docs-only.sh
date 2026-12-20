#!/bin/sh
# Prints true when each file that changed from <base> to <head> ends in
# .md, else false (Q-002): CI then runs only the short Go tests, the doc
# tests among them. Any doubt prints false, so the full checks run: an
# empty or all-zero base (CI found no base), a base or head that is no
# commit here, a failed git diff, or an empty list. It exits 0 for each
# decision, 2 for a wrong call, and can be run by hand on old commits.
# Usage: scripts/ci-docs-only.sh <base> <head>
set -u

if [ "$#" -ne 2 ]; then
	echo "usage: scripts/ci-docs-only.sh <base> <head>" >&2
	exit 2
fi
base=$1
head=$2

# decide <answer> [<why>]: prints the answer, and the why on stderr.
decide() {
	if [ -n "${2-}" ]; then
		echo "ci-docs-only: $2" >&2
	fi
	echo "$1"
	exit 0
}

# An empty base matches too: no digit other than 0.
case $base in
*[!0]*) ;;
*) decide false "no base commit '$base'" ;;
esac
for rev in "$base" "$head"; do
	if ! git rev-parse --verify --quiet "$rev^{commit}" >/dev/null; then
		decide false "'$rev' is no commit here"
	fi
done

# No renames: a file moved out of a .md name shows its new name.
if ! files=$(git diff --no-renames --name-only "$base" "$head" --); then
	decide false "git diff failed"
fi
if [ -z "$files" ]; then
	decide false "no changed file"
fi
# git quotes an unusual name ("a\tb.md"), so it ends in a quote: false.
if printf '%s\n' "$files" | grep -qv '\.md$'; then
	decide false
fi
decide true
