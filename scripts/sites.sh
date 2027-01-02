#!/bin/sh
# Runs wanonymizer on each export of a test site, and prints both counts of
# sitecheck for its output: the planted values that stay, and the checks
# that fail in a WordPress copy. An export is red when wanonymizer stops, or
# when a count is not zero or not measured. The script goes on after a red
# export, and fails at the end when one was red. It needs Docker, and also
# the network when an image is not on this computer yet. sitecheck removes
# its containers itself, also after Ctrl-C.
# Usage: scripts/sites.sh <site folder>
set -eu

fail() {
	echo "sites: $1" >&2
	exit 1
}

# change_export <export> <output> runs wanonymizer. It leaves out the lines
# that a complete run normally prints: what happened to each table, all that
# has no rule, the warning not to share the output, and the number of things
# to check. So all that is shown is an error, a warning about this export, or
# a value that wanonymizer could not read. The last two name no file
# themselves, so they get the name of the export.
change_export() {
	code=0
	"$work/wanonymizer" "$1" -o "$2" 2>"$work/text" || code=$?
	sed -e '/^changed: /d' -e '/^kept by its rules: /d' -e '/^emptied, no rule: /d' \
		-e '/^not changed, no rule: /d' -e '/^not changed: /d' \
		-e '/Do not share it\.$/d' -e '/^check: /d' \
		-e "s/^warning: /&${1##*/}: /" -e "s/^emptied, not readable: /&${1##*/}: /" "$work/text" >&2
	return "$code"
}

# check_export <export> makes both counts of one export. The name of an
# export starts with its build, as in mysql-adminer.sql.gz. The output has
# the same name, and sitecheck prints it.
check_export() {
	file=${1##*/}
	change_export "$1" "$work/changed/$file" || return
	"$work/sitecheck" -build "${file%%-*}" "$site" "$1" "$work/changed/$file"
}

[ "$#" -eq 1 ] || fail 'the call does not name one site folder'
site=$1

set -- "$site"/exports/*
[ -e "$1" ] || fail "there is no export in $site/exports"

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/sites.XXXXXX")
trap 'rm -rf "$work"' EXIT
# After Ctrl-C, both programs end with an exit code and not by the signal,
# so without these lines the loop goes on with the next export.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir "$work/changed"
go -C "$root" build -o "$work" ./cmd/wanonymizer ./cmd/sitecheck

# All images first, so that a missing one stops the run at once. sitecheck
# stops a download after some minutes, and this one has no limit. It starts
# only these services, and wp-cli, which it builds. The two variables change
# no image, but compose.yaml asks for them.
SITE_SERVER=mysql SITE_CHARSET=utf8mb4 docker compose --progress quiet \
	--project-name wanonymizer-sites --file "$site/compose.yaml" \
	pull --policy missing mysql mariadb wordpress

# The image that wp-cli is made from. Without it on this computer, each run
# of sitecheck asks Docker Hub for it, and one refused request is enough for
# a red run.
base=$(sed -n 's/^FROM //p' "$site/Dockerfile")
docker image inspect "$base" >/dev/null 2>&1 || docker pull --quiet "$base" >/dev/null

red=
for export in "$@"; do
	check_export "$export" || red="$red ${export##*/}"
done
[ -z "$red" ] || fail "a count is not zero, or not measured, for:$red"
echo "sites: both counts are zero for $# of $# exports, without the open values"
