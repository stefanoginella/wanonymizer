#!/bin/sh
# Prints true when the Homebrew tap holds a newer version than the tag,
# else false. After true, the release leaves the recipe in the tap as it
# is. Stops with an error when it cannot tell, so that the release stops
# before it publishes anything.
# Usage: scripts/tap-is-newer.sh <tag> <Git address of the tap>
set -eu
export LC_ALL=C

# GoReleaser writes the recipe to this path in the tap.
recipe=Casks/wanonymizer.rb

fail() {
	echo "tap-is-newer: $1" >&2
	exit 1
}

# is_version accepts one line such as 0.9.0 or 1.0.0-rc.1.
is_version() {
	printf '%s\n' "$1" | awk '
		!/^[0-9]+(\.[0-9]+)?(\.[0-9]+)?([-+][0-9A-Za-z.+-]+)?$/ { bad = 1 }
		END { exit (bad || NR != 1) }'
}

[ "$#" -eq 2 ] || fail 'the call does not name a tag and a tap'
version=${1#v}
tap=$2
is_version "$version" || fail "the tag $1 is not a version"

work=$(mktemp -d "${TMPDIR:-/tmp}/tap-is-newer.XXXXXX")
trap 'rm -rf "$work"' EXIT

# A clone shows the tap as it is now, while a download of the one file can
# be some minutes old. It also tells a missing recipe from a missing tap.
# The tap is public: Git must not ask for a password.
GIT_TERMINAL_PROMPT=0 git clone --quiet --depth 1 -- "$tap" "$work/tap" ||
	fail "cannot read the tap $tap"
if [ ! -e "$work/tap/$recipe" ]; then
	echo "tap-is-newer: the tap has no $recipe yet" >&2
	echo false
	exit
fi

held=$(sed -n 's/^ *version "\([^"]*\)" *$/\1/p' "$work/tap/$recipe")
is_version "$held" || fail "cannot find the version in $recipe of the tap"

# The numbers decide, so 0.10.0 is newer than 0.9.0. A suffix such as
# -rc.1 does not count: GoReleaser never puts a pre-release into the tap.
newer=$(awk -v held="$held" -v version="$version" 'BEGIN {
	sub(/[-+].*/, "", held)
	sub(/[-+].*/, "", version)
	split(held, h, ".")
	split(version, v, ".")
	for (i = 1; i < 3 && h[i] + 0 == v[i] + 0; i++);
	print (h[i] + 0 > v[i] + 0 ? "true" : "false")
}')
if [ "$newer" = true ]; then
	echo "tap-is-newer: the tap holds $held, which is newer than $version," \
		'so the release leaves the recipe as it is' >&2
else
	echo "tap-is-newer: the tap holds $held, whose numbers are not higher" \
		"than those of $version" >&2
fi
echo "$newer"
