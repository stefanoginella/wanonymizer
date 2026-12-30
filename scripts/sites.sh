#!/bin/sh
# Prints both counts of sitecheck for each export of a test site: the
# planted values that stay, and the checks that fail in a WordPress copy.
# It goes on after a red export, and fails at the end when one was red. It
# needs Docker, and for the first run also the network. sitecheck removes
# its containers itself, also after Ctrl-C.
# Usage: scripts/sites.sh <site folder>
set -eu

fail() {
	echo "sites: $1" >&2
	exit 1
}

# check_export <export> makes both counts of one export. The name of an
# export starts with its build, as in mysql-adminer.sql.gz.
check_export() {
	file=${1##*/}
	"$work/sitecheck" -build "${file%%-*}" "$site" "$1" "$1"
}

[ "$#" -eq 1 ] || fail 'the call does not name one site folder'
site=$1

set -- "$site"/exports/*
[ -e "$1" ] || fail "there is no export in $site/exports"

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/sites.XXXXXX")
trap 'rm -rf "$work"' EXIT
# After Ctrl-C, sitecheck ends with an exit code and not by the signal, so
# without these lines the loop goes on with the next export.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

go -C "$root" build -o "$work/sitecheck" ./cmd/sitecheck

# All images first, so that a missing one stops the run at once. sitecheck
# stops a download after some minutes, and this one has no limit. The two
# variables change no image, but compose.yaml asks for them.
SITE_SERVER=mysql SITE_CHARSET=utf8mb4 docker compose --progress quiet \
	--project-name wanonymizer-sites --file "$site/compose.yaml" \
	pull --policy missing --ignore-buildable

red=
for export in "$@"; do
	check_export "$export" || red="$red ${export##*/}"
done
[ -z "$red" ] || fail "a count is not zero, or not measured, for:$red"
echo "sites: both counts are zero for $# of $# exports, without the open values"
